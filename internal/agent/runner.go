package agent

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ninofelino12/prd-felino/internal/ai"
	"github.com/ninofelino12/prd-felino/internal/config"
	"github.com/ninofelino12/prd-felino/internal/executor"
	"github.com/ninofelino12/prd-felino/internal/prd"
	"github.com/ninofelino12/prd-felino/internal/session"
	"github.com/ninofelino12/prd-felino/internal/workspace"
)

type Runner struct {
	Cfg      *config.Config
	Client   *ai.Client
	WS       *workspace.Manager
	Exec     *executor.Executor
	Store    *prd.TaskStore
	Progress *session.Progress
	PRDPath  string
	PRDText  string
}

var R *Runner
var stdinReader *bufio.Reader

func RunInteractive() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Println("Config error:", err)
		fmt.Println("Buat .env dengan OPENROUTER_API_KEY. Lanjut mode terbatas.")
		cfg = &config.Config{Model: "openai/gpt-4o-mini", BaseURL: "https://openrouter.ai/api/v1", WorkDir: mustWd()}
	}
	r := &Runner{
		Cfg:      cfg,
		WS:       workspace.New(mustWd()),
		Progress: session.LoadProgress(mustWd()),
		PRDPath:  "prd.md",
	}
	if cfg.APIKey != "" {
		r.Client = ai.New(cfg.APIKey, cfg.Model, cfg.BaseURL)
	}
	r.Exec = executor.New(mustWd(), func(cmd string) bool {
		fmt.Printf("Jalankan command? %s [y/N]: ", cmd)
		return readYes()
	})
	// load store if exists
	storePath := filepath.Join(mustWd(), ".prd-felino", "tasks.json")
	if st, err := prd.LoadStore(storePath); err == nil {
		r.Store = st
		r.Store.Path = storePath
	} else {
		r.Store = prd.NewStore(storePath)
	}
	R = r

	stdinReader = bufio.NewReader(os.Stdin)
	reader := stdinReader
	for {
		fmt.Print("prd-felino> ")
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		handleCommand(r, line)
	}
}

func mustWd() string {
	wd, _ := os.Getwd()
	return wd
}

func readYes() bool {
	if stdinReader == nil {
		stdinReader = bufio.NewReader(os.Stdin)
	}
	line, _ := stdinReader.ReadString('\n')
	line = strings.TrimSpace(strings.ToLower(line))
	return line == "y" || line == "yes"
}

func handleCommand(r *Runner, line string) {
	parts := strings.Fields(line)
	cmd := parts[0]
	switch cmd {
	case "/help", "help":
		fmt.Println("Commands: /prd /tasks /run /run all /next /status /model /exit")
	case "/exit", "exit", "quit":
		os.Exit(0)
	case "/prd":
		path := "prd.md"
		if len(parts) > 1 {
			path = parts[1]
		}
		r.PRDPath = path
		content, err := prd.ReadFile(path)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		r.PRDText = content
		tasks, err := prd.ParseFile(path)
		if err != nil {
			fmt.Println("Parse error:", err)
			return
		}
		r.Store.Tasks = tasks
		r.Store.Path = filepath.Join(mustWd(), ".prd-felino", "tasks.json")
		_ = r.Store.Save()
		fmt.Printf("PRD dibaca. %d task dibuat.\n", len(tasks))
	case "/tasks":
		if r.Store == nil {
			fmt.Println("Belum ada task. Jalankan /prd.")
			return
		}
		fmt.Println(prd.FormatTasks(r.Store.Tasks))
	case "/status":
		if r.Store != nil {
			fmt.Println(r.Store.Summary())
		}
		if r.Progress != nil {
			fmt.Println(r.Progress.Summary())
		}
	case "/model":
		if len(parts) > 1 {
			r.Cfg.SetModel(parts[1])
			if r.Client != nil {
				r.Client.SetModel(parts[1])
			}
			fmt.Println("Model:", r.Cfg.Model)
		} else {
			fmt.Println("Model saat ini:", r.Cfg.Model)
			if r.Client != nil {
				ctx := context.Background()
				models, err := r.Client.ListModels(ctx)
				if err != nil {
					fmt.Println("Gagal list model:", err)
					return
				}
				// print first 30
				n := 30
				if len(models) < n {
					n = len(models)
				}
				for i := 0; i < n; i++ {
					fmt.Println(models[i])
				}
			}
		}
	case "/run", "/next":
		if len(parts) > 1 && parts[1] == "all" {
			runAll(r)
		} else {
			runNext(r)
		}
	default:
		// treat as free chat? send to AI
		if r.Client == nil {
			fmt.Println("AI tidak tersedia (no API key).")
			return
		}
		ctx := context.Background()
		msgs := []ai.Message{{Role: "system", Content: SystemPrompt}, {Role: "user", Content: line}}
		fmt.Print("AI: ")
		_, err := r.Client.Chat(ctx, msgs, func(t string) { fmt.Print(t) })
		fmt.Println()
		if err != nil {
			fmt.Println("Error:", err)
			if strings.Contains(err.Error(), "401") {
				fmt.Println("Hint: periksa OPENROUTER_API_KEY di .env.")
			}
			if strings.Contains(err.Error(), "402") {
				fmt.Println("Hint: tambah kredit OpenRouter atau turunkan max_tokens.")
			}
		}
	}
}

func runNext(r *Runner) {
	if r.Store == nil || len(r.Store.Tasks) == 0 {
		fmt.Println("Belum ada task. Jalankan /prd dulu.")
		return
	}
	t := r.Store.Next()
	if t == nil {
		fmt.Println("Tidak ada task pending. Selesai?")
		return
	}
	runTask(r, t, false)
}

func runTask(r *Runner, t *prd.Task, auto bool) {
	fmt.Printf("Task #%d: %s\n", t.ID, t.Title)
	r.Store.Update(t.ID, prd.StatusInProgress, "", nil)
	_ = r.Store.Save()

	if r.Client == nil {
		fmt.Println("AI tidak tersedia.")
		return
	}

	// Build context
	tree := r.WS.Tree(".", 3)
	filesContext := gatherFiles(r.WS)
	prdSummary := prd.SummarizePRD(r.PRDText)
	if r.PRDText == "" {
		c, _ := prd.ReadFile(r.PRDPath)
		r.PRDText = c
		prdSummary = prd.SummarizePRD(c)
	}

	prompt := TaskPrompt(prdSummary, t.Title, t.Description, tree, filesContext)
	msgs := []ai.Message{
		{Role: "system", Content: SystemPrompt},
		{Role: "user", Content: prompt},
	}
	fmt.Println("--- AI bekerja ---")
	ctx := context.Background()
	resp, err := r.Client.Chat(ctx, msgs, func(tok string) { fmt.Print(tok) })
	fmt.Println()
	fmt.Println("--- selesai ---")
	if err != nil {
		fmt.Println("Error:", err)
		if strings.Contains(err.Error(), "401") {
			fmt.Println("Hint: periksa OPENROUTER_API_KEY di .env.")
		}
		if strings.Contains(err.Error(), "402") {
			fmt.Println("Hint: tambah kredit OpenRouter atau turunkan max_tokens.")
		}
		r.Store.Update(t.ID, prd.StatusFailed, err.Error(), nil)
		_ = r.Store.Save()
		return
	}

	// Parse file changes
	changes := parseChanges(resp)
	applied := []string{}
	if len(changes) == 0 {
		fmt.Println("Tidak ada perubahan file terdeteksi.")
	} else {
		// preview
		for _, c := range changes {
			fmt.Printf("FILE: %s ACTION: %s\n", c.Path, c.Action)
		}
		applyChanges := auto
		if !auto {
			fmt.Print("Terapkan perubahan? [y/N]: ")
			applyChanges = readYes()
		}
		if applyChanges {
			for _, c := range changes {
				switch c.Action {
				case "create", "update":
					if err := r.WS.Write(c.Path, c.Content); err != nil {
						fmt.Println("Write error:", err)
					} else {
						applied = append(applied, c.Path)
					}
				case "delete":
					if err := r.WS.Delete(c.Path); err != nil {
						fmt.Println("Delete error:", err)
					} else {
						applied = append(applied, c.Path)
					}
				}
			}
			// applied already updated
		}
	}

	// commands
	cmds := parseCommands(resp)
	if len(cmds) > 0 {
		fmt.Println("Commands suggested:")
		for _, c := range cmds {
			fmt.Println(" -", c)
		}
		runCmds := auto
		if !auto {
			fmt.Print("Jalankan commands? [y/N]: ")
			runCmds = readYes()
		}
		if runCmds {
			for _, c := range cmds {
				out, err := r.Exec.Run(c)
				fmt.Println(out)
				if err != nil {
					fmt.Println("Cmd error:", err)
				}
			}
		}
	}

	// mark completed
	r.Store.Update(t.ID, prd.StatusCompleted, "done", applied)
	_ = r.Store.Save()
	r.Progress.Record(session.Entry{
		TaskID: t.ID,
		Title:  t.Title,
		Status: string(prd.StatusCompleted),
		Files:  applied,
		Result: "done",
	})
	fmt.Printf("Task #%d selesai.\n", t.ID)
}

func runAll(r *Runner) {
	if r.Store == nil || len(r.Store.Tasks) == 0 {
		fmt.Println("Belum ada task. Jalankan /prd dulu.")
		return
	}
	for {
		t := r.Store.Next()
		if t == nil {
			break
		}
		runTask(r, t, true)
	}
	script := "#!/bin/sh\ngo build -o prd-felino ./cmd/prd-felino\n"
	if err := r.WS.Write("build.sh", script); err != nil {
		fmt.Println("Gagal membuat build script:", err)
	} else {
		_ = os.Chmod(filepath.Join(mustWd(), "build.sh"), 0755)
		fmt.Println("Build script dibuat: build.sh")
	}
}

type change struct {
	Path    string
	Action  string
	Content string
}

func stripCodeFence(s string) string {
	lines := strings.Split(s, "\n")
	// find first non-empty and last non-empty
	start := 0
	for start < len(lines) && strings.TrimSpace(lines[start]) == "" {
		start++
	}
	end := len(lines) - 1
	for end >= 0 && strings.TrimSpace(lines[end]) == "" {
		end--
	}
	if start > end {
		return s
	}
	// Remove a leading markdown code fence if present.
	if strings.HasPrefix(strings.TrimSpace(lines[start]), "```") {
		start++
	}
	// Remove a trailing markdown code fence if present.
	if end >= start && strings.HasPrefix(strings.TrimSpace(lines[end]), "```") {
		end--
	}
	if start > end {
		return s
	}
	// If we moved, rebuild.
	if start > 0 || end < len(lines)-1 {
		out := []string{}
		for i := start; i <= end; i++ {
			out = append(out, lines[i])
		}
		return strings.Join(out, "\n")
	}
	return s
}

func parseChanges(s string) []change {
	var out []change
	lines := strings.Split(s, "\n")
	i := 0
	for i < len(lines) {
		line := strings.TrimSpace(lines[i])
		if strings.HasPrefix(line, "FILE:") {
			c := change{}
			c.Path = strings.TrimSpace(strings.TrimPrefix(line, "FILE:"))
			// next lines
			i++
			for i < len(lines) {
				l := strings.TrimSpace(lines[i])
				if strings.HasPrefix(l, "ACTION:") {
					c.Action = strings.TrimSpace(strings.TrimPrefix(l, "ACTION:"))
					i++
					continue
				}
				if l == "CONTENT:" {
					i++
					// collect until ENDFILE
					var content []string
					for i < len(lines) && strings.TrimSpace(lines[i]) != "ENDFILE" {
						content = append(content, lines[i])
						i++
					}
					c.Content = stripCodeFence(strings.Join(content, "\n"))
					i++ // skip ENDFILE
					break
				}
				i++
			}
			if c.Path != "" {
				out = append(out, c)
			}
		} else {
			i++
		}
	}
	return out
}

func parseCommands(s string) []string {
	var out []string
	in := false
	for _, line := range strings.Split(s, "\n") {
		l := strings.TrimSpace(line)
		if l == "COMMANDS:" {
			in = true
			continue
		}
		if in {
			if strings.HasPrefix(l, "- ") {
				out = append(out, strings.TrimSpace(strings.TrimPrefix(l, "- ")))
			} else if l == "" {
				continue
			} else {
				// stop at blank? keep
			}
		}
	}
	return out
}

func appliedFiles(changes []change) []string {
	var out []string
	for _, c := range changes {
		out = append(out, c.Path)
	}
	sort.Strings(out)
	return out
}

func gatherFiles(ws *workspace.Manager) string {
	// read a few key files
	candidates := []string{"go.mod", "README.md", "prd.md"}
	var b strings.Builder
	for _, c := range candidates {
		if ws.Exists(c) {
			content, _ := ws.Read(c)
			b.WriteString("--- " + c + " ---\n")
			b.WriteString(content + "\n")
		}
	}
	// list root
	entries, _ := ws.List(".")
	b.WriteString("ROOT: " + strings.Join(entries, ", ") + "\n")
	return b.String()
}

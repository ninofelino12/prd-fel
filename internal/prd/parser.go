package prd

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// ParseFile reads a PRD markdown file and returns task titles/descriptions
// derived from checklist items and numbered headings.
func ParseFile(path string) ([]Task, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var tasks []Task
	id := 0
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	// checklist: - [ ] text or - [x] text
	checkRe := regexp.MustCompile(`^\s*[-*]\s*\[[ xX]\]\s*(.+)$`)
	// numbered list: 1. text
	numRe := regexp.MustCompile(`^\s*\d+\.\s+(.+)$`)

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if m := checkRe.FindStringSubmatch(trimmed); m != nil {
			id++
			tasks = append(tasks, Task{
				ID:          id,
				Title:       strings.TrimSpace(m[1]),
				Description: strings.TrimSpace(m[1]),
				Status:      StatusPending,
			})
			continue
		}
		if m := numRe.FindStringSubmatch(trimmed); m != nil {
			// Only treat as task if contains action-ish words? Keep all numbered items under sections.
			// We'll include but may duplicate; dedup by title later. For now include.
		}
	}
	// If no checklist found, fall back to extracting headings as tasks? Keep minimal.
	if len(tasks) == 0 {
		// try numbered items
		f2, _ := os.Open(path)
		defer f2.Close()
		sc2 := bufio.NewScanner(f2)
		sc2.Buffer(make([]byte, 1024*1024), 1024*1024)
		for sc2.Scan() {
			line := strings.TrimSpace(sc2.Text())
			if m := numRe.FindStringSubmatch(line); m != nil {
				id++
				tasks = append(tasks, Task{
					ID:          id,
					Title:       strings.TrimSpace(m[1]),
					Description: strings.TrimSpace(m[1]),
					Status:      StatusPending,
				})
			}
		}
	}

	// Dedup by title
	seen := map[string]bool{}
	var out []Task
	for _, t := range tasks {
		if seen[t.Title] {
			continue
		}
		seen[t.Title] = true
		out = append(out, t)
	}
	for i := range out {
		out[i].ID = i + 1
	}
	return out, nil
}

func ReadFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func SummarizePRD(content string) string {
	// Return first 4000 chars to fit context.
	if len(content) > 4000 {
		return content[:4000] + "\n...[truncated]"
	}
	return content
}

func FormatTasks(tasks []Task) string {
	var b strings.Builder
	for _, t := range tasks {
		fmt.Fprintf(&b, "[%s] #%d %s\n", t.Status, t.ID, t.Title)
	}
	return b.String()
}

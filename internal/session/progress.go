package session

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
)

type Entry struct {
	TaskID    int       `json:"task_id"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	Files     []string  `json:"files"`
	Result    string    `json:"result"`
	Timestamp time.Time `json:"timestamp"`
}

type Progress struct {
	Path    string  `json:"-"`
	Entries []Entry `json:"entries"`
	Current int     `json:"current_task_id"`
}

func LoadProgress(root string) *Progress {
	p := filepath.Join(root, ".prd-felino", "progress.json")
	data, err := os.ReadFile(p)
	pr := &Progress{Path: p}
	if err != nil {
		return pr
	}
	_ = json.Unmarshal(data, pr)
	pr.Path = p
	return pr
}

func (pr *Progress) Save() error {
	if err := os.MkdirAll(filepath.Dir(pr.Path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(pr, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(pr.Path, data, 0644)
}

func (pr *Progress) Record(e Entry) {
	e.Timestamp = time.Now()
	pr.Entries = append(pr.Entries, e)
	pr.Current = e.TaskID
	_ = pr.Save()
}

func (pr *Progress) Summary() string {
	return fmt.Sprintf("entries=%d current_task=%d", len(pr.Entries), pr.Current)
}

// StatusCmd provides `felino status` subcommand (optional).
func StatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Tampilkan progres",
		Run: func(cmd *cobra.Command, args []string) {
			wd, _ := os.Getwd()
			pr := LoadProgress(wd)
			fmt.Println(pr.Summary())
			for _, e := range pr.Entries {
				fmt.Printf("#%d %s [%s] %s\n", e.TaskID, e.Title, e.Status, e.Timestamp.Format(time.RFC3339))
			}
		},
	}
}

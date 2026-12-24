package prd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Status string

const (
	StatusPending    Status = "pending"
	StatusInProgress Status = "in_progress"
	StatusCompleted  Status = "completed"
	StatusFailed     Status = "failed"
)

type Task struct {
	ID           int      `json:"id"`
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	Status       Status   `json:"status"`
	Dependencies []int    `json:"dependencies"`
	Files        []string `json:"files"`
	Result       string   `json:"result"`
}

type TaskStore struct {
	Path  string
	Tasks []Task `json:"tasks"`
}

func NewStore(path string) *TaskStore {
	return &TaskStore{Path: path, Tasks: []Task{}}
}

func LoadStore(path string) (*TaskStore, error) {
	s := NewStore(path)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(data, &s.Tasks); err != nil {
		// maybe wrapped object
		var obj struct {
			Tasks []Task `json:"tasks"`
		}
		if err2 := json.Unmarshal(data, &obj); err2 == nil {
			s.Tasks = obj.Tasks
			return s, nil
		}
		return nil, err
	}
	return s, nil
}

func (s *TaskStore) Save() error {
	if err := os.MkdirAll(filepath.Dir(s.Path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s.Tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.Path, data, 0644)
}

func (s *TaskStore) Add(t Task) {
	if t.ID == 0 {
		t.ID = len(s.Tasks) + 1
	}
	s.Tasks = append(s.Tasks, t)
}

func (s *TaskStore) Next() *Task {
	for i := range s.Tasks {
		if s.Tasks[i].Status == StatusPending || s.Tasks[i].Status == StatusInProgress {
			// check deps
			ok := true
			for _, d := range s.Tasks[i].Dependencies {
				if !s.completed(d) {
					ok = false
					break
				}
			}
			if ok {
				return &s.Tasks[i]
			}
		}
	}
	return nil
}

func (s *TaskStore) completed(id int) bool {
	for _, t := range s.Tasks {
		if t.ID == id && t.Status == StatusCompleted {
			return true
		}
	}
	return false
}

func (s *TaskStore) Update(id int, status Status, result string, files []string) {
	for i := range s.Tasks {
		if s.Tasks[i].ID == id {
			s.Tasks[i].Status = status
			if result != "" {
				s.Tasks[i].Result = result
			}
			if files != nil {
				s.Tasks[i].Files = files
			}
		}
	}
}

func (s *TaskStore) Summary() string {
	p, ip, c, f := 0, 0, 0, 0
	for _, t := range s.Tasks {
		switch t.Status {
		case StatusPending:
			p++
		case StatusInProgress:
			ip++
		case StatusCompleted:
			c++
		case StatusFailed:
			f++
		}
	}
	return fmt.Sprintf("total=%d pending=%d in_progress=%d completed=%d failed=%d", len(s.Tasks), p, ip, c, f)
}

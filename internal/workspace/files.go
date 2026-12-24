package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Manager struct {
	Root string
}

func New(root string) *Manager { return &Manager{Root: root} }

func (m *Manager) abs(rel string) (string, error) {
	rel = strings.TrimSpace(rel)
	if filepath.IsAbs(rel) {
		rel = strings.TrimPrefix(rel, string(filepath.Separator))
	}
	p := filepath.Join(m.Root, rel)
	// ensure within root
	rp, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	rootAbs, _ := filepath.Abs(m.Root)
	if !strings.HasPrefix(rp, rootAbs) {
		return "", fmt.Errorf("path outside workspace: %s", rel)
	}
	return rp, nil
}

func (m *Manager) Read(rel string) (string, error) {
	p, err := m.abs(rel)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (m *Manager) Write(rel, content string) error {
	p, err := m.abs(rel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(content), 0644)
}

func (m *Manager) List(rel string) ([]string, error) {
	p, err := m.abs(rel)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(p)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			name += "/"
		}
		out = append(out, name)
	}
	return out, nil
}

func (m *Manager) Tree(rel string, depth int) string {
	p, err := m.abs(rel)
	if err != nil {
		return err.Error()
	}
	var b strings.Builder
	var walk func(dir string, prefix string, d int)
	walk = func(dir string, prefix string, d int) {
		if d < 0 {
			return
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range entries {
			name := e.Name()
			if strings.HasPrefix(name, ".") && name != ".env.example" {
				// skip hidden except few
				if name != ".prd-felino" {
					continue
				}
			}
			if name == "vendor" || name == "node_modules" {
				continue
			}
			b.WriteString(prefix + name + "\n")
			if e.IsDir() {
				walk(filepath.Join(dir, name), prefix+"  ", d-1)
			}
		}
	}
	walk(p, "", depth)
	return b.String()
}

func (m *Manager) Delete(rel string) error {
	p, err := m.abs(rel)
	if err != nil {
		return err
	}
	return os.Remove(p)
}

func (m *Manager) Exists(rel string) bool {
	p, err := m.abs(rel)
	if err != nil {
		return false
	}
	_, err = os.Stat(p)
	return err == nil
}

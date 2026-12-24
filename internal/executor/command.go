package executor

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Executor struct {
	WorkDir string
	// ApproveFunc returns true if user approves running cmd.
	ApproveFunc func(cmd string) bool
}

func New(workDir string, approve func(string) bool) *Executor {
	return &Executor{WorkDir: workDir, ApproveFunc: approve}
}

func (e *Executor) Run(cmdStr string) (string, error) {
	cmdStr = strings.TrimSpace(cmdStr)
	if cmdStr == "" {
		return "", fmt.Errorf("empty command")
	}
	if e.ApproveFunc != nil && !e.ApproveFunc(cmdStr) {
		return "", fmt.Errorf("command rejected by user")
	}
	cmd := exec.Command("sh", "-c", cmdStr)
	cmd.Dir = e.WorkDir
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	result := string(out)
	if err != nil {
		return result, fmt.Errorf("%w\n%s", err, result)
	}
	return result, nil
}

// Package actions implements the git operations triggered from the UI.
package actions

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

// Push returns the git push command for the repository at path. It is meant
// to be run with the terminal attached (tea.ExecProcess) so that credential
// prompts and SSH passphrases work like in a normal shell.
func Push(path string) *exec.Cmd {
	cmd := exec.Command("git", "push")
	cmd.Dir = path
	return cmd
}

// Pull returns a fast-forward-only git pull command for the repository at
// path, so a pull never creates a surprise merge commit.
func Pull(path string) *exec.Cmd {
	cmd := exec.Command("git", "pull", "--ff-only")
	cmd.Dir = path
	return cmd
}

// Open opens the repository with the platform's default file manager.
func Open(path string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", path)
	case "windows":
		cmd = exec.Command("explorer", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("open %s: %s", path, msg)
	}
	return nil
}

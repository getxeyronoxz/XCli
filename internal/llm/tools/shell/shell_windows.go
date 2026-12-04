//go:build windows

package shell

import (
	"fmt"
	"os"
	"os/exec"
)

// defaultShell returns the shell used to run commands on Windows.
// PowerShell is preferred, cmd.exe is the fallback.
func defaultShell() (string, []string) {
	for _, candidate := range []string{"pwsh.exe", "powershell.exe"} {
		if path, err := exec.LookPath(candidate); err == nil {
			return path, nil
		}
	}
	if shell := os.Getenv("COMSPEC"); shell != "" {
		if _, err := os.Stat(shell); err == nil {
			return shell, nil
		}
	}
	return "cmd.exe", nil
}

// defaultShellArgs returns the arguments used to start the shell.
func defaultShellArgs(path string) []string {
	switch detectShellKind(path) {
	case shellPowerShell:
		return []string{"-NoLogo"}
	default:
		return nil
	}
}

// killChildren terminates the child processes of the shell.
func (s *PersistentShell) killChildren() {
	if s.cmd == nil || s.cmd.Process == nil {
		return
	}

	kill := exec.Command("taskkill", "/T", "/F", "/PID", fmt.Sprintf("%d", s.cmd.Process.Pid))
	_ = kill.Run()
}

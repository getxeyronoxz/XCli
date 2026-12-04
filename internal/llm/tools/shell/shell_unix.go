//go:build !windows

package shell

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

// defaultShell returns the shell used to run commands on Unix-like systems.
func defaultShell() (string, []string) {
	if shell := os.Getenv("SHELL"); shell != "" {
		return shell, nil
	}
	return "/bin/bash", nil
}

// defaultShellArgs returns the arguments used to start the shell.
func defaultShellArgs(path string) []string {
	return []string{"-l"}
}

// killChildren terminates the child processes of the shell.
func (s *PersistentShell) killChildren() {
	if s.cmd == nil || s.cmd.Process == nil {
		return
	}

	pgrepCmd := exec.Command("pgrep", "-P", fmt.Sprintf("%d", s.cmd.Process.Pid))
	output, err := pgrepCmd.Output()
	if err != nil {
		return
	}

	for pidStr := range strings.SplitSeq(string(output), "\n") {
		if pidStr = strings.TrimSpace(pidStr); pidStr != "" {
			var pid int
			fmt.Sscanf(pidStr, "%d", &pid)
			if pid > 0 {
				proc, err := os.FindProcess(pid)
				if err == nil {
					_ = proc.Signal(syscall.SIGTERM)
				}
			}
		}
	}
}

package config

import (
	"os"
	"os/exec"
	"runtime"
)

// defaultShellPath returns the shell used to run commands on the current
// platform. On Windows PowerShell is preferred, cmd.exe is the fallback.
func defaultShellPath() string {
	if runtime.GOOS == "windows" {
		for _, candidate := range []string{"pwsh.exe", "powershell.exe"} {
			if path, err := exec.LookPath(candidate); err == nil {
				return path
			}
		}
		if shell := os.Getenv("COMSPEC"); shell != "" {
			if _, err := os.Stat(shell); err == nil {
				return shell
			}
		}
		return "cmd.exe"
	}

	if shell := os.Getenv("SHELL"); shell != "" {
		return shell
	}
	return "/bin/bash"
}

// defaultShellArgs returns the arguments used to start the default shell.
func defaultShellArgs() []string {
	if runtime.GOOS == "windows" {
		return []string{"-NoLogo"}
	}
	return []string{"-l"}
}

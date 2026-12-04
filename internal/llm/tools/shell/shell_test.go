package shell

import (
	"strings"
	"testing"
)

func TestDetectShellKind(t *testing.T) {
	cases := map[string]shellKind{
		"/bin/bash":                              shellBash,
		"/usr/bin/zsh":                           shellBash,
		"/usr/bin/pwsh":                          shellPowerShell,
		`C:\Program Files\PowerShell\7\pwsh.exe`: shellPowerShell,
		`C:\Windows\System32\cmd.exe`:            shellCMD,
	}

	for path, want := range cases {
		if got := detectShellKind(path); got != want {
			t.Fatalf("detectShellKind(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestWrapCommandUsesShellSyntax(t *testing.T) {
	bash := &PersistentShell{kind: shellBash}
	bashCmd := bash.wrapCommand("echo hi", "/tmp/out", "/tmp/err", "/tmp/cwd", "/tmp/status")
	if !strings.Contains(bashCmd, "eval 'echo hi'") {
		t.Fatalf("bash command = %q", bashCmd)
	}
	if !strings.Contains(bashCmd, "/dev/null") {
		t.Fatalf("bash command should detach stdin: %q", bashCmd)
	}

	powershell := &PersistentShell{kind: shellPowerShell}
	psCmd := powershell.wrapCommand("echo hi", "C:\\out", "C:\\err", "C:\\cwd", "C:\\status")
	if !strings.Contains(psCmd, "& { echo hi }") {
		t.Fatalf("powershell command = %q", psCmd)
	}
	if !strings.Contains(psCmd, "'C:\\out'") {
		t.Fatalf("powershell command should quote paths: %q", psCmd)
	}

	cmd := &PersistentShell{kind: shellCMD}
	cmdCmd := cmd.wrapCommand("echo hi", "C:\\out", "C:\\err", "C:\\cwd", "C:\\status")
	if !strings.Contains(cmdCmd, "echo hi > \"C:\\out\"") {
		t.Fatalf("cmd command = %q", cmdCmd)
	}
	if !strings.Contains(cmdCmd, "%ERRORLEVEL%") {
		t.Fatalf("cmd command should record the exit code: %q", cmdCmd)
	}
}

func TestFilterPowerShellArgs(t *testing.T) {
	got := filterPowerShellArgs([]string{"-NoLogo", "-ExecutionPolicy", "Bypass"})
	want := []string{"Bypass"}
	if len(got) != len(want) {
		t.Fatalf("filterPowerShellArgs() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("filterPowerShellArgs() = %v, want %v", got, want)
		}
	}
}

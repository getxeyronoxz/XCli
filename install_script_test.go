package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Regression: the README's Windows install commands (`irm … | iex` and
// `powershell -File install.ps1`) both died at parse time with
// "Variable reference is not valid. ':' was not followed by a valid
// variable name character" from the "$App: $message" log helpers
// (all three Write-* functions). Parse the script with a real PowerShell
// host so a parse break fails the suite instead of the user's terminal.
func TestInstallScriptParses(t *testing.T) {
	shell, err := exec.LookPath("pwsh")
	if err != nil {
		shell, err = exec.LookPath("powershell")
		if err != nil {
			t.Skip("no PowerShell host available to parse install.ps1")
		}
	}

	path, err := filepath.Abs("install.ps1")
	if err != nil {
		t.Fatal(err)
	}

	script := fmt.Sprintf(
		"$errs=$null; [void][System.Management.Automation.Language.Parser]::ParseFile('%s', [ref]$null, [ref]$errs); if ($errs.Count -gt 0) { $errs | ForEach-Object { Write-Host $_.Message }; exit 1 }",
		strings.ReplaceAll(path, "'", "''"),
	)
	out, err := exec.Command(shell, "-NoProfile", "-Command", script).CombinedOutput()
	if err != nil {
		t.Fatalf("install.ps1 does not parse (%s): %v\n%s", shell, err, out)
	}
}

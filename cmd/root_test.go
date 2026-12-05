package cmd

import (
	"os"
	"strings"
	"testing"
)

// The TUI must open even when no provider is configured (opencode/Crush open
// first and let the user set up a provider inside); only the non-interactive
// modes may fail early, because they have nowhere to show the problem.
func TestProviderRequiredOnlyForNonInteractiveModes(t *testing.T) {
	cases := []struct {
		name     string
		prompt   string
		headless bool
		want     bool
	}{
		{"interactive TUI", "", false, false},
		{"one-shot prompt", "explain this repo", false, true},
		{"headless", "", true, true},
		{"prompt and headless", "hi", true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := providerRequired(tc.prompt, tc.headless); got != tc.want {
				t.Fatalf("providerRequired(%q, %v) = %v, want %v", tc.prompt, tc.headless, got, tc.want)
			}
		})
	}
}

// Running the TUI with piped stdin/stdout hangs inside bubbletea (verified:
// the process sat idle past a 20s timeout). Interactive mode must refuse
// early with a pointer at the modes that work without a terminal instead.
func TestInteractiveModeRequiresTerminal(t *testing.T) {
	if err := checkInteractiveTerminal("", false, false, true); err == nil {
		t.Fatal("piped stdin must be rejected in interactive mode")
	}
	if err := checkInteractiveTerminal("", false, true, false); err == nil {
		t.Fatal("piped stdout must be rejected in interactive mode")
	}

	err := checkInteractiveTerminal("", false, false, false)
	if err == nil {
		t.Fatal("no terminal anywhere must be rejected in interactive mode")
	}
	if !strings.Contains(err.Error(), "-p") || !strings.Contains(err.Error(), "--headless") {
		t.Fatalf("error must point at the non-interactive modes, got %q", err)
	}

	if err := checkInteractiveTerminal("", false, true, true); err != nil {
		t.Fatalf("a real terminal must be accepted: %v", err)
	}
	if err := checkInteractiveTerminal("hi", false, false, false); err != nil {
		t.Fatalf("one-shot mode never needs a terminal: %v", err)
	}
	if err := checkInteractiveTerminal("", true, false, false); err != nil {
		t.Fatalf("headless mode never needs a terminal: %v", err)
	}
}

func TestIsTerminalFileRejectsPipes(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()

	if isTerminalFile(r) {
		t.Fatal("a pipe read end is not a terminal")
	}
	if isTerminalFile(w) {
		t.Fatal("a pipe write end is not a terminal")
	}
}

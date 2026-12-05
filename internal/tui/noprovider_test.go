package tui

import (
	"strings"
	"testing"
)

// With no model configured the TUI still opens (status bar shows "Unknown"),
// so the first screen must tell the user how to fix it — the way
// opencode/Crush land on a provider-setup surface instead of exiting.
func TestNoProviderBanner(t *testing.T) {
	banner := noProviderBanner("")
	if banner == "" {
		t.Fatal("empty model must produce a banner")
	}
	if !strings.Contains(banner, "No model configured") {
		t.Fatalf("banner must name the problem, got %q", banner)
	}
	if !strings.Contains(banner, "ANTHROPIC_API_KEY") {
		t.Fatalf("banner must show how to configure a provider, got %q", banner)
	}

	if got := noProviderBanner("claude-sonnet-4"); got != "" {
		t.Fatalf("configured model must produce no banner, got %q", got)
	}
}

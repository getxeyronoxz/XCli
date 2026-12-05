package tui

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/getxeyronoxz/xcli/internal/llm/models"
	"github.com/getxeyronoxz/xcli/internal/tui/theme"

	"github.com/getxeyronoxz/xcli/internal/app"
	"github.com/getxeyronoxz/xcli/internal/config"
)

// Step 11 of the migration plan needs the real TUI to start and render. This
// drives the app model through the same message sequence bubbletea sends at
// startup — WindowSize, then the key presses for the model, help and theme
// dialogs — so a panic in View() or a nil-panel Update() fails the suite
// instead of the user's terminal.
func TestAppModelRendersAtStartup(t *testing.T) {
	// viper's AutomaticEnv uses the XCLI prefix, so these steer the config
	// loader into the temp dir and at a resolvable model. The agent is built
	// from config, so the smoke test needs a known model rather than a live
	// credential.
	dir := t.TempDir()
	t.Setenv("XCLI_DATA_DIRECTORY", dir)
	t.Setenv("XCLI_MODEL", string(models.Claude37Sonnet))
	t.Setenv("ANTHROPIC_API_KEY", "smoke-test-placeholder")
	t.Setenv("ANTHROPIC_BASE_URL", "http://127.0.0.1:4000")
	// SetTheme persists to the config file, and os.UserHomeDir reads USERPROFILE
	// on Windows, so HOME alone is not enough — without this the test writes the
	// real ~/.xcli.json and leaks across runs.
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)

	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("UserHomeDir: %v", err)
	}
	if home != dir {
		t.Skipf("cannot sandbox the home directory (got %q, want %q)", home, dir)
	}

	// app.New spawns initLSPClients, which ranges over config.Get().LSP, so the
	// config must be loaded before the app is constructed.
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if _, err := config.Load(wd, false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}

	conn, err := sql.Open("sqlite3", filepath.Join(dir, "xcli.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer conn.Close()

	a, err := app.New(context.Background(), conn)
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	m := New(a).(*appModel)

	// Update has a value receiver and hands back a boxed appModel copy, so the
	// same pattern has to read the copy back out of the tea.Model interface.
	// Dialogs close by emitting a command that bubbletea delivers as the next
	// message, so the returned command is executed and fed straight back in.
	step := func(msg tea.Msg) {
		for range 4 {
			next, cmd := m.Update(msg)
			if next == nil {
				t.Fatal("Update returned a nil model")
			}
			typed, ok := next.(appModel)
			if !ok {
				t.Fatalf("Update returned %T, want appModel", next)
			}
			m = &typed
			if cmd == nil {
				return
			}
			msg = cmd()
		}
	}

	// A zero-size terminal is what the model sees before the first
	// WindowSizeMsg; rendering before that must not divide by zero.
	if v := m.View(); v.Content == "" {
		t.Error("View() before sizing rendered nothing")
	}
	if m.View().AltScreen != true {
		t.Error("View() does not request the alternate screen")
	}

	step(tea.WindowSizeMsg{Width: 100, Height: 40})
	if m.View().Content == "" {
		t.Fatal("View() after sizing rendered nothing")
	}

	// Each dialog must open and close without panicking on an uninitialised
	// component. Help toggles on its own key; the rest close on esc.
	type toggle struct {
		name   string
		open   string
		closes string
		isOpen func() bool
	}
	for _, tg := range []toggle{
		{"model dialog", "ctrl+o", "esc", func() bool { return m.showModelDialog }},
		{"theme dialog", "ctrl+t", "esc", func() bool { return m.showThemeDialog }},
		{"help", "ctrl+h", "ctrl+h", func() bool { return m.showHelp }},
		{"command dialog", "ctrl+k", "esc", func() bool { return m.showCommandDialog }},
	} {
		if tg.isOpen() {
			t.Fatalf("%s opened before its key was pressed", tg.name)
		}
		open, _ := press(tg.open)
		step(open)
		if !tg.isOpen() {
			t.Fatalf("%s did not open on %s", tg.name, tg.open)
		}
		if m.View().Content == "" {
			t.Fatalf("View() with the %s open rendered nothing", tg.name)
		}
		closeKey, _ := press(tg.closes)
		step(closeKey)
		if tg.isOpen() {
			t.Fatalf("%s did not close on %s", tg.name, tg.closes)
		}
	}

	// The theme switch must actually repaint: moving down in the dialog and
	// confirming has to change the palette the renderer reads, or every
	// "colour renders" claim is unverified. SetTheme persists to the config
	// file, and config.Load is a package-level singleton, so pin a known
	// starting theme and restore it afterwards to keep runs hermetic.
	original := theme.CurrentThemeName()
	t.Cleanup(func() { _ = theme.SetTheme(original) })
	if err := theme.SetTheme("gruvbox"); err != nil {
		t.Fatalf("set start theme: %v", err)
	}

	openTheme, _ := press("ctrl+t")
	step(openTheme)
	down, _ := press("j")
	step(down)
	enter, _ := press("enter")
	step(enter)
	if got := theme.CurrentThemeName(); got == "gruvbox" {
		t.Errorf("theme did not change: still %q", got)
	}
	if m.showThemeDialog {
		t.Error("theme dialog stayed open after selecting a theme")
	}
}

func press(s string) (tea.KeyPressMsg, string) {
	switch s {
	case "ctrl+o":
		return tea.KeyPressMsg{Code: 'o', Mod: tea.ModCtrl}, "ctrl+o"
	case "ctrl+t":
		return tea.KeyPressMsg{Code: 't', Mod: tea.ModCtrl}, "ctrl+t"
	case "ctrl+h":
		return tea.KeyPressMsg{Code: 'h', Mod: tea.ModCtrl}, "ctrl+h"
	case "ctrl+k":
		return tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl}, "ctrl+k"
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}, "esc"
	case "j":
		return tea.KeyPressMsg{Code: 'j', Text: "j"}, "j"
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}, "enter"
	}
	return tea.KeyPressMsg{}, s
}

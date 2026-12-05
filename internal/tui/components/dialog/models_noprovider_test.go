package dialog

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

// Regression for the no-provider first screen: the TUI now opens before a
// model is configured, so Ctrl+O can be the first key pressed. With no
// provider the dialog has an empty provider name and no models; rendering
// sliced provider[:1] and Enter indexed models[0], both panicking.
func TestModelDialogWithNoProviderDoesNotPanic(t *testing.T) {
	m := &modelDialogCmp{}

	if v := m.ViewString(); v == "" {
		t.Fatal("empty dialog rendered nothing")
	}

	// Enter with no models must be a no-op, not an index panic.
	if next, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}); next == nil || cmd != nil {
		t.Fatalf("Enter with no models: next=%v cmd=%v, want model and nil cmd", next != nil, cmd)
	}

	// Navigation over an empty list must stay put, not wrap to index -1
	// (which then panics when the visible slice is rendered).
	m.Update(tea.KeyPressMsg{Code: 'k', Text: "k"})
	m.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
	if m.selectedIdx != 0 || m.scrollOffset != 0 {
		t.Fatalf("navigation on empty list moved selection: idx=%d offset=%d", m.selectedIdx, m.scrollOffset)
	}
	if v := m.ViewString(); v == "" {
		t.Fatal("dialog rendered nothing after navigation")
	}
}

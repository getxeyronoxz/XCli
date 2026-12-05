package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

// Pins the two bubbletea v2 key-API assumptions the TUI relies on.
//
// v1's KeyMsg was a concrete struct type, so a plain switch on it caught every
// key event. In v2 KeyMsg is an interface implemented by both KeyPressMsg and
// KeyReleaseMsg, and the space key renders as "space" rather than " ". The
// modal dialogs in this package assert on the interface, so both press and
// release events must keep flowing through those assertions.
func TestSpaceKeyString(t *testing.T) {
	press := tea.KeyPressMsg{Code: ' ', Text: " "}
	if got := press.String(); got != "space" {
		t.Errorf("KeyPressMsg{Code: ' ', Text: \" \"}.String() = %q, want %q", got, "space")
	}
}

func TestKeyMsgInterfaceSatisfiedByPressAndRelease(t *testing.T) {
	var press tea.KeyMsg = tea.KeyPressMsg{Code: ' ', Text: " "}
	var release tea.KeyMsg = tea.KeyReleaseMsg{Code: ' ', Text: " "}

	if _, ok := press.(tea.KeyPressMsg); !ok {
		t.Error("KeyPressMsg does not satisfy the KeyMsg interface as a KeyPressMsg")
	}
	if _, ok := release.(tea.KeyReleaseMsg); !ok {
		t.Error("KeyReleaseMsg does not satisfy the KeyMsg interface as a KeyReleaseMsg")
	}
}

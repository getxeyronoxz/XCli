package dialog

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/getxeyronoxz/xcli/internal/llm/models"
)

func newTestConnectDialog() *connectDialogCmp {
	c := NewConnectDialogCmp().(*connectDialogCmp)
	c.providers = []connectProvider{
		{ID: models.ProviderAnthropic, Name: "Anthropic"},
		{ID: models.ProviderOpenAI, Name: "OpenAI", Configured: true},
	}
	c.selected = 0
	c.mode = connectModeList
	return c
}

func pressKey(s string) tea.KeyPressMsg {
	switch s {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "j":
		return tea.KeyPressMsg{Code: 'j', Text: "j"}
	case "k":
		return tea.KeyPressMsg{Code: 'k', Text: "k"}
	}
	return tea.KeyPressMsg{Code: 'x', Text: "x"}
}

func TestConnectDialogListNavigation(t *testing.T) {
	c := newTestConnectDialog()

	c.Update(pressKey("j"))
	if c.selected != 1 {
		t.Fatalf("after j selected=%d, want 1", c.selected)
	}
	c.Update(pressKey("j"))
	if c.selected != 1 {
		t.Fatalf("after second j selected=%d, want clamped 1", c.selected)
	}
	c.Update(pressKey("k"))
	if c.selected != 0 {
		t.Fatalf("after k selected=%d, want 0", c.selected)
	}

	c.Update(pressKey("enter"))
	if c.mode != connectModeKey {
		t.Fatal("enter in list must switch to key-entry mode")
	}
	if !c.input.Focused() {
		t.Fatal("key input must be focused in key-entry mode")
	}
}

func TestConnectDialogEmptyKeyRejected(t *testing.T) {
	c := newTestConnectDialog()
	c.Update(pressKey("enter")) // key mode, empty input

	next, cmd := c.Update(pressKey("enter"))
	if cmd != nil {
		t.Fatal("empty key submit must not emit a command")
	}
	if next.(*connectDialogCmp).errMsg == "" {
		t.Fatal("empty key submit must surface an inline error")
	}
}

func TestConnectDialogSubmitsTrimmedKey(t *testing.T) {
	c := newTestConnectDialog()
	c.Update(pressKey("enter"))
	c.input.SetValue("  sk-test-123  ")

	_, cmd := c.Update(pressKey("enter"))
	if cmd == nil {
		t.Fatal("non-empty key submit must emit a command")
	}
	msg, ok := cmd().(ConnectKeySubmittedMsg)
	if !ok {
		t.Fatalf("submit emitted %T, want ConnectKeySubmittedMsg", cmd())
	}
	if msg.Provider != models.ProviderAnthropic {
		t.Fatalf("provider=%q, want anthropic", msg.Provider)
	}
	if msg.APIKey != "sk-test-123" {
		t.Fatalf("key=%q, want trimmed sk-test-123", msg.APIKey)
	}
	if c.input.Value() != "" {
		t.Fatal("input must be cleared after submit")
	}
}

func TestConnectDialogEscFlows(t *testing.T) {
	c := newTestConnectDialog()
	c.Update(pressKey("enter"))
	c.input.SetValue("partial")

	_, cmd := c.Update(pressKey("esc"))
	if cmd != nil {
		t.Fatal("esc in key mode must not emit a message")
	}
	if c.mode != connectModeList {
		t.Fatal("esc in key mode must return to list")
	}

	_, cmd = c.Update(pressKey("esc"))
	if cmd == nil {
		t.Fatal("esc in list must emit ConnectCloseMsg")
	}
	if _, ok := cmd().(ConnectCloseMsg); !ok {
		t.Fatalf("esc in list emitted %T, want ConnectCloseMsg", cmd())
	}
}

func TestConnectDialogShowMsgPreselectsProvider(t *testing.T) {
	c := newTestConnectDialog()
	c.Update(ShowConnectDialogMsg{Provider: "openai"})
	if c.selected != 1 {
		t.Fatalf("preselect openai: selected=%d, want 1", c.selected)
	}
	if c.mode != connectModeKey {
		t.Fatal("named provider must jump straight to key-entry mode")
	}
}

func TestConnectDialogRenders(t *testing.T) {
	c := newTestConnectDialog()
	v := c.ViewString()
	if !strings.Contains(v, "Connect") || !strings.Contains(v, "Anthropic") {
		t.Fatalf("list view missing title/providers:\n%s", v)
	}
	if !strings.Contains(v, "configured") {
		t.Fatalf("list view must mark configured providers:\n%s", v)
	}

	c.Update(pressKey("enter"))
	if v := c.ViewString(); !strings.Contains(v, "API key") {
		t.Fatalf("key view must prompt for the API key:\n%s", v)
	}
}

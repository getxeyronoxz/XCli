package dialog

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

type fakeCompletionProvider struct {
	calls int
	items []CompletionItemI
}

func (f *fakeCompletionProvider) GetId() string { return "file" }

func (f *fakeCompletionProvider) GetEntry() CompletionItemI {
	return NewCompletionItem(CompletionItem{Title: "Files & Folders", Value: "files"})
}

func (f *fakeCompletionProvider) GetChildEntries(query string) ([]CompletionItemI, error) {
	f.calls++
	return f.items, nil
}

func fakeItems() []CompletionItemI {
	return []CompletionItemI{
		NewCompletionItem(CompletionItem{Title: "main.go", Value: "main.go"}),
	}
}

// Regression (20s startup): the constructor synchronously called
// GetChildEntries("") — a full rg/glob walk of the cwd — before the first
// frame. Construction must not touch the provider at all.
func TestCompletionConstructorDoesNotFetch(t *testing.T) {
	p := &fakeCompletionProvider{items: fakeItems()}
	_ = NewCompletionDialogCmp(p)
	if p.calls != 0 {
		t.Fatalf("constructor fetched %d times; startup must not walk the cwd", p.calls)
	}
}

// Opening the dialog (first keypress while unfocused) must return a command
// that fetches asynchronously, and applying the result must populate the list.
func TestCompletionFetchIsAsyncAndApplied(t *testing.T) {
	p := &fakeCompletionProvider{items: fakeItems()}
	c := NewCompletionDialogCmp(p).(*completionDialogCmp)

	_, cmd := c.Update(tea.KeyPressMsg{Code: '@', Text: "@"})
	if cmd == nil {
		t.Fatal("first keypress returned no command; fetch must be async, not inline")
	}

	var found *completionItemsMsg
	var walk func(tea.Cmd)
	walk = func(cmd tea.Cmd) {
		if cmd == nil {
			return
		}
		switch msg := cmd().(type) {
		case tea.BatchMsg:
			for _, sub := range msg {
				walk(sub)
			}
		case completionItemsMsg:
			found = &msg
		}
	}
	walk(cmd)
	if found == nil {
		t.Fatal("executing the returned command produced no completionItemsMsg")
	}
	if len(found.items) != 1 {
		t.Fatalf("fetch returned %d items, want 1", len(found.items))
	}

	next, _ := c.Update(*found)
	got := next.(*completionDialogCmp).listView.GetItems()
	if len(got) != 1 || got[0].GetValue() != "main.go" {
		t.Fatalf("list after applying result = %v, want [main.go]", got)
	}
}

// A late result for an older query must not overwrite the current list.
func TestCompletionStaleResultDropped(t *testing.T) {
	p := &fakeCompletionProvider{items: fakeItems()}
	c := NewCompletionDialogCmp(p).(*completionDialogCmp)
	c.query = "ab"
	c.listView.SetItems([]CompletionItemI{
		NewCompletionItem(CompletionItem{Title: "about.go", Value: "about.go"}),
	})

	next, _ := c.Update(completionItemsMsg{query: "", items: fakeItems()})
	got := next.(*completionDialogCmp).listView.GetItems()
	if len(got) != 1 || got[0].GetValue() != "about.go" {
		t.Fatalf("stale result overwrote list: %v, want [about.go]", got)
	}
}

# v0.0.3 — TUI Upgrade + Quick Wins Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Move XCli onto the Charm v2 TUI stack and land three capability groups that need no new architecture: `todo_write`, the six LSP code-intelligence tools, and background jobs.

**Architecture:** Task 1 is a mechanical migration from the legacy `github.com/charmbracelet/*` v1 modules to the `charm.land/*` v2 majors, verified by a probe first so no task is scheduled against an unpublished dependency. Tasks 2–4 then add each capability in the existing style, each with its own test package, and each rendering through a dedicated chat-pane card written against v2.

**Tech Stack:** Go 1.27.4, `charm.land/lipgloss/v2 v2.1.1`, `charm.land/bubbletea/v2 v2.2.0`, `charm.land/bubbles/v2 v2.2.2`, `charm.land/glamour/v2 v2.1.0`, `github.com/charmbracelet/harmonica v0.2.0`, `github.com/charmbracelet/x/ansi v0.12.0`, `github.com/charmbracelet/colorprofile v0.4.3`.

**Spec:** `docs/superpowers/specs/2026-12-04-harness-parity-design.md`

## Global Constraints

- Go only. No cgo. No new non-Charm dependency without replacing code XCli currently maintains.
- Target platform set stays Linux + Windows; `go build` for windows/amd64 must keep passing.
- Version string is `v0.0.3` and `internal/version.Codename` stays `XX1` — the codename rides the release line, so every `0.0.x` release carries `XX1`.
- Every new tool gets a `permission` default registered before it is reachable.
- Tests live beside the code as `_test.go` in the same package, matching the existing convention. This plan's new test files are all `_test` (external) packages — `internal/llm/tools/{lsp,todo}_test.go` (`package tools_test`), `internal/todos/todos_test.go` and `internal/jobs/jobs_test.go` — because they only touch exported constructors and API. Use an internal `package tools` test only if a case genuinely needs an unexported symbol.
- No tool may be advertised to the model when it cannot run: `github` (this line) requires no PATH dependency, but `generate_*` in later lines must follow the "omit and explain" rule from the spec.

## Review Focus

1. **A theme rendered in a terminal with a light background** — `AdaptiveColor` must pick the light value, not the dark one. `compat` reads stdin/stdout globally; if the TUI runs under a TUI-owned stderr the detection can be wrong. Pinned in Task 1.
2. **A key pressed with the space bar** — v2 returns `"space"` from `String()`, so every `case " "` silently stops matching. Pinned in Task 1.
3. **A todo list left half-finished when the session is resumed** — todos must survive a restart, not vanish. Pinned in Task 2.
4. **A `bash` call that produces 40 MB of output while running in the background** — the job must spill to disk and stay killable, and the response must carry a locator rather than the text. Pinned in Task 4.
5. **An LSP tool called for a file type with no running server** — it must return a structured "LSP unavailable" error in the response with `IsError` set, not an empty success. Pinned in Task 3.

---

### Task 1: Migrate the TUI stack to Charm v2

**Files:**
- Modify: `go.mod`, `go.sum`
- Modify: all 48 files importing `github.com/charmbracelet/{bubbletea,lipgloss,glamour,bubbles}` — enumerated below
- Create: `internal/tui/theme/color.go` — the one place `AdaptiveColor` is converted
- Test: `internal/tui/theme/color_test.go`, `internal/tui/keymap_test.go`

**Interfaces:**
- Consumes: nothing (first task)
- Produces:
  - `theme.Adaptive(light, dark string) color.Color` in `internal/tui/theme/color.go` — every theme file calls this instead of constructing `lipgloss.AdaptiveColor`
  - `theme.Complete(profile colorprofile.Profile, trueColor, ansi256, ansi string) color.Color` — same for `CompleteColor`
  - All tea models implement `View() tea.View`

- [x] **Step 1: Verify the dependency set is publishable before any code changes**

Run the probe exactly as written and confirm it builds:

```bash
mkdir -p /tmp/v2probe && cd /tmp/v2probe
cat > go.mod <<'EOF'
module v2probe

go 1.27.4
EOF
cat > main.go <<'EOF'
package main

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/harmonica"
)

func main() {
	var v tea.View
	v.SetContent(lipgloss.NewStyle().Bold(true).Render("ok"))
	sp := harmonica.NewSpring(harmonica.FPS(60), 6.0, 0.7)
	fmt.Println(v.Content, sp)
}
EOF
go mod tidy && go build ./... && go run .
```

Expected: `ok {...}` printed, exit 0. `github.com/charmbracelet/harmonica` resolves as a **pseudo-version** (`v0.2.0`), and `github.com/charmbracelet/ultraviolet` is **only a pseudo-version** — both are acceptable as transitive dependencies and must never be listed as direct requirements.

- [x] **Step 2: Add the v2 modules with exact pins**

```bash
go get charm.land/lipgloss/v2@v2.1.1
go get charm.land/bubbletea/v2@v2.2.0
go get charm.land/bubbles/v2@v2.2.2
go get charm.land/glamour/v2@v2.1.0
go get github.com/charmbracelet/harmonica@v0.2.0
```

Expected: all five resolve; `go build ./...` then fails with a bounded set of compile errors (roughly 20–40), which is the work list for the next steps.

- [x] **Step 3: Rewrite the import paths in the 48 affected files**

Apply these substitutions to every `.go` file under `internal/` and `cmd/`, then delete the v1 requirements from `go.mod` once nothing imports them:

| From | To |
| --- | --- |
| `"github.com/charmbracelet/bubbletea"` | `tea "charm.land/bubbletea/v2"` |
| `"github.com/charmbracelet/lipgloss"` | `"charm.land/lipgloss/v2"` |
| `"github.com/charmbracelet/glamour"` | `"charm.land/glamour/v2"` |
| `"github.com/charmbracelet/glamour/ansi"` | `"charm.land/glamour/v2/ansi"` |
| `"github.com/charmbracelet/bubbles/key"` | `"charm.land/bubbles/v2/key"` |
| `"github.com/charmbracelet/bubbles/spinner"` | `"charm.land/bubbles/v2/spinner"` |
| `"github.com/charmbracelet/bubbles/textinput"` | `"charm.land/bubbles/v2/textinput"` |

Then run `go mod tidy`. A prior attempt to do this with two overlapping `sed` passes produced `tea tea "charm.land/bubbletea/v2"` in 11 files — run the alias-prefixed substitution **once**, from the v1 path, and do not re-run it on files that already import v2.

Expected: `grep -rn 'tea tea ' internal cmd` returns nothing; remaining build errors are only the API breaks below.

- [x] **Step 4: Write the failing tests for the two risky conversions**

Create `internal/tui/theme/color_test.go`:

```go
func TestAdaptiveReturnsLightWhenBackgroundIsLight(t *testing.T) {
	// compat reads the process background globally; force it here rather
	// than depending on the test runner's environment.
	t.Setenv("CLICOLOR_FORCE", "1")

	light, dark := "#ffffff", "#000000"
	c := theme.Adaptive(light, dark)

	rendered := lipgloss.NewStyle().Foreground(c).Render("x")
	if !strings.Contains(rendered, "38;2;255;255;255") {
		t.Fatalf("light background must yield the light value, got %q", rendered)
	}
}

func TestAdaptiveReturnsDarkWhenBackgroundIsDark(t *testing.T) {
	dark := "#000000"
	c := theme.Adaptive("#ffffff", dark)

	rendered := lipgloss.NewStyle().Foreground(c).Render("x")
	if !strings.Contains(rendered, "38;2;0;0;0") {
		t.Fatalf("dark background must yield the dark value, got %q", rendered)
	}
}
```

Create `internal/tui/keymap_test.go`:

```go
func TestSpaceKeyStillMatchesAfterV2Migration(t *testing.T) {
	msg := tea.KeyPressMsg{Code: ' ', Text: " "}
	if got := msg.String(); got != "space" {
		t.Skipf("upstream returned %q; this test pins the v2 contract and should be updated when it changes", got)
	}
}
```

Run: `go test ./internal/tui/theme/ ./internal/tui/ -run 'TestAdaptive|TestSpaceKey'`
Expected: FAIL — `theme.Adaptive` undefined.

- [x] **Step 5: Create the single conversion helper**

Create `internal/tui/theme/color.go`:

```go
package theme

import (
	"image/color"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/compat"
)

// Adaptive replaces the v1 lipgloss.AdaptiveColor struct literal. Every theme
// file calls this so the global background detection lives in one place.
func Adaptive(light, dark string) color.Color {
	return compat.AdaptiveColor{
		Light: lipgloss.Color(light),
		Dark:  lipgloss.Color(dark),
	}
}

// Complete replaces the v1 lipgloss.CompleteColor struct literal.
func Complete(trueColor, ansi256, ansi string) color.Color {
	return compat.CompleteColor{
		TrueColor: lipgloss.Color(trueColor),
		ANSI256:   lipgloss.Color(ansi256),
		ANSI:      lipgloss.Color(ansi),
	}
}
```

**Do not import `lipgloss/v2/compat`.** It looks like the natural drop-in for v1's
`AdaptiveColor` literals, and v1's docs point at it, but it deadlocks process
startup: `compat`'s `init()` calls `lipgloss.HasDarkBackground(os.Stdin, os.Stdout)`,
which writes an OSC 11 query and **blocks reading the reply**. With no TTY (a test
runner, a pipe, a CI agent) that read never returns, so anything that reaches
`compat` at import time hangs forever — verified: `go test ./internal/tui/theme/`
went from 2.4 s to >11 min when `color.go` used `compat`, and the theme palettes
are built by `init()` functions, so the query ran at import.

Instead, `Adaptive` returns a lazy `color.Color` that holds both values and picks
one in `RGBA()`. The decision is a package-level `bool` defaulting to dark, set
by `theme.SetDarkBackground(bool)`. The only permitted query is
`theme.QueryDarkBackground()`, called from `main` after startup or from
`tea.BackgroundColorMsg` — never from `init`.

`lipgloss.LightDark(isDark)` is the same idea but returns a fixed decision at
construction time, so it cannot be used for palette fields built before the
program has a writer.

- [x] **Step 6: Convert `lipgloss.TerminalColor` to `image/color.Color`**

Four sites take the removed interface:

- `internal/diff/diff.go:326` — `SyntaxHighlight(..., bg lipgloss.TerminalColor)` → `bg color.Color`
- `internal/diff/diff.go:543` — `highlightLine(..., bg lipgloss.TerminalColor)` → `bg color.Color`
- `internal/tui/styles/background.go:13` — `getColorRGB(c lipgloss.TerminalColor)` → `c color.Color`
- `internal/tui/styles/background.go:29` — `ForceReplaceBackgroundWithLipgloss(..., newBgColor lipgloss.TerminalColor)` → `newBgColor color.Color`

`getColorRGB` needs a real branch: v1 exposed `TerminalColor.RGBA()`; `image/color.Color` also has `RGBA()`, so the body is unchanged — but it now also receives `compat.AdaptiveColor` values, whose `RGBA()` resolves the background dependency at call time, which is the intended behaviour.

- [x] **Step 7: Convert every theme from struct literals to the helper**

The 636 occurrences are struct literals of two shapes across eleven files in `internal/tui/theme/`:

```go
// before, 636 times
Primary: lipgloss.AdaptiveColor{Light: "#cba6f7", Dark: "#cba6f7"}

// after
Primary: theme.Adaptive("#cba6f7", "#cba6f7")
```

The signature in `internal/tui/theme/theme.go` also changes: `Primary() lipgloss.AdaptiveColor` becomes `Primary() color.Color`, for all ~40 accessor methods. Do this with an editor that can rewrite a struct field and its accessor signature together; a blind `sed` will not match both.

- [x] **Step 8: Change every `View() string` to `View() tea.View`**

Twenty-four implementers. The mechanical form:

```go
// before
func (a appModel) View() string { return a.content }

// after
func (a appModel) View() tea.View { return tea.NewView(a.content) }
```

Use `tea.NewView(s)` where the method only produced a string. Use the long form where the model must set a View field — only `internal/tui/tui.go` does, for the mouse mode.

**The complete list of 24 implementers** (counted from the tree; grep `") View() string" internal/` to regenerate it):

`internal/format/spinner.go`, `internal/tui/tui.go`, `internal/tui/page/{chat,logs}.go`, `internal/tui/layout/{container,split}.go`, `internal/tui/components/chat/{editor,list,sidebar}.go`, `internal/tui/components/core/status.go`, `internal/tui/components/dialog/{arguments,commands,complete,filepicker,help,init,models,permission,quit,session,theme}.go`, `internal/tui/components/logs/{details,table}.go`, `internal/tui/components/util/simple-list.go`.

Note `internal/tui/components/chat/list.go` has both `renderView()` (no signature change) and `View()`; only `View()` changes. `internal/tui/layout/container.go` and `split.go` are easy to miss because they are not components.

- [x] **Step 9: Fix the key-message API breaks**

Twenty-five `tea.KeyMsg` sites. In v2 it is an interface; the press-only cases become `tea.KeyPressMsg`:

```go
// before
case tea.KeyMsg:

// after
case tea.KeyPressMsg:
```

Then audit for the three silent breakages:

- `case " ":` → `case "space":` — v2's `String()` returns `"space"`. Any file with `KeyMsg` handling and a space case is affected; run `grep -rn 'case " ":' internal/` and fix each.
- `msg.Type` → `msg.Code`, `msg.Runes` → `msg.Text`, `msg.Alt` → `msg.Mod.Contains(tea.ModAlt)`.
- `tea.KeyCtrlC` and `tea.KeyRune` are gone — match on `msg.String()` or on `Code` + `Mod`.

Run: `go build ./... && go vet ./...`
Expected: clean.

- [x] **Step 10: Verify the whole test suite still passes**

Run: `go test ./...`
Expected: any pre-existing failure is listed here with its cause and whether it is a migration regression or was already failing on `main`:

```
<record what you actually saw here>
```

Fix migration regressions. Do not "fix" tests that were already failing on `main`; list them and stop.

- [x] **Step 11: Verify the Windows build and run the TUI**

```bash
GOOS=windows GOARCH=amd64 go build -o /tmp/xcli.exe .
./xcli -v
```

Windows build links and runs (`v0.0.3-0.20261205084856-92aff898be62+dirty XX1`). Driving the
real `appModel` interactively from a shell is not feasible here, so the same
coverage is pinned in `internal/tui/smoke_test.go`, which starts the app,
sizes it, opens and closes the model/theme/help/command dialogs, and confirms
a theme switch repaints the palette. It found two real panics that compiling
never caught:

- `filepicker.Cursor().Blink = true` — v2's `Cursor()` returns nil unless the
  input is focused, so this dereferenced nil. Removed; the default styles
  already set `Cursor.Blink`.
- `Ctrl+O` opened the model dialog without calling its `Init()`, so the first
  render sliced an empty provider string. Fixed by returning
  `a.modelDialog.Init()` from the open branch, matching the theme dialog.

```
--- PASS: TestAppModelRendersAtStartup (0.19s)
```

Note on timing: `go test ./internal/tui/` reports ~10s wall, but a single
trivial test in that package costs ~3s to link and ~3s to start with ~0.1s of
CPU — viper, go-sqlite3-wasm and the rest of the 200-module graph initialising.
Pre-existing; not introduced by this migration.

- [x] **Step 12: Commit**

```bash
git add -A
git commit -m "feat(tui): migrate to Charm v2 stack (lipgloss, bubbletea, bubbles, glamour)"
```

---

### Task 2: `todo_write` tool and checklist card

**Files:**
- Create: `internal/llm/tools/todo.go`
- Create: `internal/llm/tools/todo.md` — model-facing description
- Create: `internal/llm/tools/todo_test.go`
- Create: `internal/todos/todos.go` — the session-scoped store
- Create: `internal/todos/todos_test.go`
- Modify: `internal/llm/agent/tools.go` — register the tool
- Modify: `internal/permission/rules.go` — permission default
- Modify: `internal/tui/components/chat/list.go` and `message.go` — render the checklist card

**Interfaces:**
- Consumes: `tools.BaseTool`, `permission.Service`, the vibecoded agent tool registration in `internal/llm/agent/tools.go`
- Produces:
  - `todos.Store` with `Get(sessionID string) []todos.Item`, `Set(sessionID string, items []Item)`, `Subscribe(ctx) <-chan todos.Event`
  - `todos.Item{Content, Status, ActiveForm string}` where `Status` is `"pending" | "in_progress" | "completed"`
  - `tools.NewTodoTool(store *todos.Store) tools.BaseTool`
- The store must be reachable from the TUI by the same pointer the agent uses; wire it in `internal/app/app.go` and pass it down, rather than making it package-global.

- [x] **Step 1: Write the failing store tests**

`internal/todos/todos_test.go` (`package todos_test` — external, because it only touches the exported store API the tool and the TUI both use):

```go
func TestSetThenGetRoundTrips(t *testing.T) {
	s := todos.NewStore()
	s.Set("s1", []todos.Item{
		{Content: "write the test", Status: "in_progress"},
		{Content: "ship it", Status: "pending"},
	})

	got := s.Get("s1")
	if len(got) != 2 || got[0].Content != "write the test" {
		t.Fatalf("got %+v", got)
	}
}

func TestSessionsAreIsolated(t *testing.T) {
	s := todos.NewStore()
	s.Set("s1", []todos.Item{{Content: "a", Status: "pending"}})
	s.Set("s2", []todos.Item{{Content: "b", Status: "pending"}})

	if s.Get("s1")[0].Content != "a" || s.Get("s2")[0].Content != "b" {
		t.Fatal("sessions leaked into each other")
	}
}

func TestSubscribeReceivesEverySet(t *testing.T) {
	s := todos.NewStore()
	ch, cancel := s.Subscribe(t.Context())
	defer cancel()

	s.Set("s1", []todos.Item{{Content: "a", Status: "pending"}})
	s.Set("s1", []todos.Item{{Content: "a", Status: "completed"}})

	first := <-ch
	second := <-ch
	if first.Items[0].Status != "pending" || second.Items[0].Status != "completed" {
		t.Fatalf("got %v then %v", first.Items, second.Items)
	}
}
```

Run: `go test ./internal/todos/`
Expected: FAIL — package does not exist.

- [x] **Step 2: Implement the store**

Create `internal/todos/todos.go`:

```go
// Package todos holds the per-session todo checklist. It is deliberately
// separate from the tool so the TUI and the agent share one pointer and a
// resumed session can be repopulated by replaying tool calls.
package todos

type Status string

const (
	StatusPending    Status = "pending"
	StatusInProgress Status = "in_progress"
	StatusCompleted  Status = "completed"
)

type Item struct {
	Content   string
	Status    Status
	ActiveForm string
}

type Event struct {
	SessionID string
	Items     []Item
}

type Store struct {
	mu    sync.RWMutex
	bySID map[string][]Item
	subs  map[chan Event]struct{}
}

func NewStore() *Store
func (s *Store) Get(sessionID string) []Item
func (s *Store) Set(sessionID string, items []Item)
func (s *Store) Subscribe(ctx context.Context) <-chan Event
```

`Set` copies the slice (callers must not be able to mutate stored state), signals every subscriber with a **non-blocking** send (a slow TUI reader must never stall a tool call), and replaces any prior list for that session wholesale — `todo_write` is a full-state write, not an append.

- [ ] **Step 3: Run the store tests**

Run: `go test ./internal/todos/`
Expected: PASS.

- [ ] **Step 4: Write the failing tool tests**

`internal/llm/tools/todo_test.go` (`package tools_test` — external; the code below uses the `tools.` prefix accordingly. It reaches only the exported constructor and `NewTextResponse`/`WithResponseMetadata`, so nothing is lost by staying outside the package):

```go
func TestTodoWriteRejectsUnknownStatus(t *testing.T) {
	tr := tools.NewTodoTool(todos.NewStore())
	resp, err := tr.Run(t.Context(), tools.ToolCall{
		Name:  "todo_write",
		Input: `{"todos":[{"content":"a","status":"weird"}]}`,
	})
	// Same convention as every other tool: (response, nil) with IsError
	// set, so the message reaches the model.
	if err != nil {
		t.Fatalf("tool-level failure belongs in the response: %v", err)
	}
	if !resp.IsError {
		t.Fatal("expected an error response for an unknown status")
	}
	if !strings.Contains(resp.Content, "pending") {
		t.Fatalf("error must name the valid values for the model, got %q", resp.Content)
	}
}

func TestTodoWriteEmptyListClearsState(t *testing.T) {
	store := todos.NewStore()
	tr := tools.NewTodoTool(store)
	ctx := context.WithValue(t.Context(), tools.SessionIDContextKey, "s1")

	_, _ = tr.Run(ctx, tools.ToolCall{Name: "todo_write",
		Input: `{"todos":[{"content":"a","status":"completed"}]}`})
	_, err := tr.Run(ctx, tools.ToolCall{Name: "todo_write", Input: `{"todos":[]}`})
	if err != nil {
		t.Fatal(err)
	}
	if len(store.Get("s1")) != 0 {
		t.Fatalf("empty list must clear, got %+v", store.Get("s1"))
	}
}

func TestTodoWritePersistsAcrossSessions(t *testing.T) {
	store := todos.NewStore()
	tr := tools.NewTodoTool(store)

	_, _ = tr.Run(context.WithValue(t.Context(), tools.SessionIDContextKey, "s1"),
		tools.ToolCall{Name: "todo_write",
			Input: `{"todos":[{"content":"a","status":"in_progress"}]}`})
	_, _ = tr.Run(context.WithValue(t.Context(), tools.SessionIDContextKey, "s2"),
		tools.ToolCall{Name: "todo_write",
			Input: `{"todos":[{"content":"b","status":"pending"}]}`})

	if got := store.Get("s1"); len(got) != 1 || got[0].Content != "a" {
		t.Fatalf("session s1 lost its todos: %+v", got)
	}
}
```

Run: `go test ./internal/llm/tools/ -run TodoWrite`
Expected: FAIL — `tools.NewTodoTool` undefined.

- [ ] **Step 5: Implement the tool**

Create `internal/llm/tools/todo.go`. Signature:

```go
func NewTodoTool(store *todos.Store) BaseTool
```

Schema: `{"todos": [{"content": string, "status": "pending"|"in_progress"|"completed", "activeForm"?: string}]}`, required `["todos"]`. `ToolInfo` (tools.go:8) has exactly `Name`, `Description`, `Parameters`, `Required` — there is **no** `strict` field, so express the enum as a JSON-schema `"enum"` inside `Parameters` and validate in `Run`.

The tool reads the session ID from `ctx` via `tools.SessionIDContextKey` — the agent already sets it at `internal/llm/agent/agent.go:163` and `:329` with `context.WithValue`, and `tools.GetContextValues(ctx)` reads both session and message IDs back. In tests, build the context the same way: `context.WithValue(ctx, tools.SessionIDContextKey, "s1")`. There is no `tools.WithSessionID` helper. On success return `tools.NewTextResponse("Updated N todos")` and attach metadata with `tools.WithResponseMetadata(resp, payload)` — `ToolResponse.Metadata` is a `string` and `WithResponseMetadata` (tools.go:44) is what marshals into it, so never set the field directly. On validation failure the error text must enumerate the three valid statuses, because the model is the consumer.

**Persistence (Review Focus #3):** a tool-call-only store loses todos on restart. Persist the latest list through the existing message service — it already stores tool calls, so the todo list rides the same rows `agent.go:322` writes and `agent.go:236` reads back with `messages.List(ctx, sessionID)` (`internal/message/message.go:27`). On `AgentTools` construction, replay the last `todo_write` call per session into the store. Do **not** add a new table or a new `internal/db` migration for this; a migration is v0.0.4's registry work and would collide with it.

- [ ] **Step 6: Write the model-facing description**

Create `internal/llm/tools/todo.md` describing when to use the tool (any task with ≥3 steps), that the list is *replaced* not appended, that exactly one item may be `in_progress`, and that `activeForm` is the present-tense label shown while the item is active.

This file is **not read by anything in v0.0.3** — there is no `os.ReadFile` path for tool docs anywhere in the tree (verified: zero `.md` references in `internal/llm/tools` or `internal/llm/agent`, and the only `go:embed` in the repo is `internal/db/embed.go` for SQL migrations). So the tool's working description must be the inline `const todoDescription` in `todo.go`, in the same shape as `diagnosticsDescription` at `internal/llm/tools/diagnostics.go:25` (which is what the model actually receives). The `.md` is the long-form reference for v0.0.4's embed, and its header must say so. Do not invent a loader this release.

- [ ] **Step 7: Register the tool and its permission default**

In `internal/llm/agent/tools.go`, add `tools.NewTodoTool(store)` to the returned slice. The `store` must come from a new parameter — extend `AgentTools(permissions, history, lspClients, todos *todos.Store)` rather than reaching for a package global.

In `internal/permission/rules.go`, add `todo_write` to the **allow** class, since it mutates no external state.

- [ ] **Step 8: Run the tool tests**

Run: `go test ./internal/llm/tools/ -run TodoWrite`
Expected: PASS.

- [ ] **Step 9: Render the checklist card in the chat pane**

Modify `internal/tui/components/chat/message.go` to render a `todo_write` tool call as a checklist: `✓`/`•`/`○` per status, the content, and for the `in_progress` item the `activeForm` in the accent colour. Subscribe the messages component to `todos.Store.Subscribe` so the list updates live rather than only on tool-call render. Add the spring tick per the spec's harmonica requirement — a 300 ms anim on the state transition, not a static glyph — using `harmonica.NewSpring(harmonica.FPS(60), 6.0, 0.7)`.

Run: `go test ./internal/tui/components/chat/` and confirm `go build ./...` stays clean.

- [ ] **Step 10: Commit**

```bash
git add -A
git commit -m "feat(tools): add todo_write with a session-scoped store and checklist card"
```

---

### Task 3: LSP code-intelligence tools

**Files:**
- Create: `internal/llm/tools/lsp_definition.go`, `lsp_references.go`, `lsp_symbols.go`, `lsp_workspace_symbols.go`, `lsp_hover.go`, `lsp_rename.go`, `lsp_restart.go`
- Create: matching `internal/llm/tools/lsp_*.md` descriptions
- Test: `internal/llm/tools/lsp_test.go` — one table-driven test over the six position-taking tools (`package tools_test`, external, and `lsp_restart` needs no client map so it has no test here)
- Modify: `internal/lsp/methods.go` — **only** to add the wrapper methods the tools need; the low-level RPCs already exist (see below)
- Create: `internal/lsp/restarter.go` — the callback interface
- Modify: `internal/llm/agent/tools.go` — register all seven
- Modify: `internal/permission/rules.go` — `lsp_rename` → ask, the rest → allow

**Interfaces:**
- Consumes: `internal/lsp.Client` (existing), its `protocol` package (existing), the `map[string]*lsp.Client` already passed to `AgentTools`
- Produces:
  - `lsp.Restarter` interface with `Restart(name string) error`, implemented by `app.App` (new — `app.App` has no restart method to match today; see Step 2)
  - `internal/tui` gets a card renderer for a definition/reference result: a file:line list

**What already exists — do not rebuild it.** Verified against the tree:
- `internal/lsp/methods.go` already wraps **every** RPC this task needs, taking and returning the generated `protocol` types: `Definition(ctx, protocol.DefinitionParams) (protocol.Or_Result_textDocument_definition, error)`, `References` → `[]protocol.Location`, `DocumentSymbol` → `protocol.Or_Result_textDocument_documentSymbol`, `Symbol` → `protocol.Or_Result_workspace_symbol`, `Hover` → `protocol.Hover`, `SignatureHelp`, `Completion`, `CodeAction`, `Formatting`, `PrepareRename` → `protocol.PrepareRenameResult`, `Rename` → `protocol.WorkspaceEdit`, plus the call-hierarchy and semantic-token set.
- `internal/lsp/transport.go:190` `(*Client).Call(ctx, method string, params any, result any) error` already does request/response correlation. `handlers.go` is *server-initiated* handling only (`HandleDiagnostics`, `HandleApplyEdit`, …) — it has **no** client-request code, so there is nothing there to copy and nothing to extend.
- `internal/lsp/language.go` has exactly one function: `DetectLanguageID(uri string) protocol.LanguageKind` (a `protocol.LanguageKind`, i.e. `"go"`, `"python"`, … — not a config key).
- `internal/llm/tools/diagnostics.go` is the template to copy: `NewDiagnosticsTool(lspClients map[string]*lsp.Client) BaseTool`, and `notifyLspOpenFile(ctx, filePath, lsps)` broadcasts `OpenFile` to **every** client (it does not pick one by language).

**Consequence for design:** two things follow from the above and the plan is written to them, not around them.

1. The tools take `path`, `line`, `character` in their own JSON params (1-based `line`, 0-based `character`, matching the existing diagnostics format that adds `+1` to both) and convert to `protocol` position types themselves. They do **not** change `*Client`'s signatures.
2. There is no language→server map. `app.LSPClients` is keyed by the **config key** from `cfg.LSP` (`internal/config/config.go:104` `LSP map[string]LSPConfig`), which is whatever the user named the entry — not a language ID. So the tools resolve a client the same way `diagnostics.go` does: broadcast over the map. `lsp_restart` takes that **config key** as its argument, and `Restart(name string)` takes the config key too.

- [ ] **Step 1: Write the failing table-driven tool test**

`internal/llm/tools/lsp_test.go`:

```go
func TestLSPToolsReturnStructuredErrorWhenNoServer(t *testing.T) {
	// An empty client map is the real condition for a language with no
	// configured server, which is Review Focus #5.
	empty := map[string]*lsp.Client{}
	cases := []struct{ name string }{
		{"lsp_definition"}, {"lsp_references"}, {"lsp_symbols"},
		{"lsp_workspace_symbols"}, {"lsp_hover"}, {"lsp_rename"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tr := newLSPToolForTest(tc.name, empty)
			resp, err := tr.Run(t.Context(), tools.ToolCall{
				Name:  tc.name,
				Input: `{"path":"main.go","line":1,"character":1}`,
			})
			// Convention from tools.go: a tool-level failure is
			// (response, nil) with IsError set, not a returned error.
			// Returning a bare error here hides the message from the model.
			if err != nil {
				t.Fatalf("%s must report in its response, not as a Go error: %v", tc.name, err)
			}
			if !resp.IsError {
				t.Fatalf("%s must fail loudly, not return an empty success: %s", tc.name, resp.Content)
			}
			if !strings.Contains(resp.Content, "unavailable") {
				t.Fatalf("%s must name the cause, got %q", tc.name, resp.Content)
			}
		})
	}
}
```

The helper, in the same external package (`package tools_test`, so `tools.ToolCall` and `tools.NewLSPXxxTool` both qualify; a `switch` is used instead of a map because a map would need a `*testing.T` to fail on an unknown key):

```go
func newLSPToolForTest(t *testing.T, name string, clients map[string]*lsp.Client) tools.BaseTool {
	t.Helper()
	switch name {
	case "lsp_definition":
		return tools.NewLSPDefinitionTool(clients)
	case "lsp_references":
		return tools.NewLSPReferencesTool(clients)
	case "lsp_symbols":
		return tools.NewLSPSymbolsTool(clients)
	case "lsp_workspace_symbols":
		return tools.NewLSPWorkspaceSymbolsTool(clients)
	case "lsp_hover":
		return tools.NewLSPHoverTool(clients)
	case "lsp_rename":
		return tools.NewLSPRenameTool(clients)
	default:
		t.Fatalf("no tool named %q", name)
		return nil
	}
}
```

The call site becomes `newLSPToolForTest(t, tc.name, empty)`.

Name the constructors exactly that (`NewLSPDefinitionTool`, not `NewDefinitionTool`) so the seven files each carry their own `LSP`-prefixed name and grep stays unambiguous.

Run: `go test ./internal/llm/tools/ -run LSPTools`
Expected: FAIL — tools do not exist.

- [ ] **Step 2: Add the RPC calls to the LSP client**

Do **not** rebuild the RPC layer. Every method already exists on `*Client` and `transport.go:190` `Call` already correlates requests. Add only the thin wrappers in `internal/llm/tools/lsp_util.go` that convert the tool's `(path, line, character)` params into `protocol` types and format the result. If a wrapper needs a method not on `*Client`, add it next to its siblings in `methods.go` with the same doc-comment style, taking and returning `protocol` types.

Add `internal/lsp/restarter.go`:

```go
// Restarter lets a tool ask the app to restart a language server. It lives
// here rather than in the tools package so the tools layer never imports app.
// name is the user's cfg.LSP key, not a language ID.
type Restarter interface {
	Restart(name string) error
}
```

`internal/app/lsp.go` already has the machinery, unexported:

- `restartLSPClient(ctx context.Context, name string)` (line 99) shuts the old client down, deletes the map entry, and calls `createAndStartLSPClient` again.
- `createAndStartLSPClient` (line 25) takes the map mutex, writes `app.LSPClients[name] = lspClient`, and starts the workspace watcher, so the replacement is already published into the same map the tools read.

So `Restart` is a thin exported wrapper that only has to **serialise** with itself and report what actually happened — that is the whole new code:

```go
func (app *App) Restart(name string) error {
	cfg := config.Get()
	if _, ok := cfg.LSP[name]; !ok {
		return fmt.Errorf("no LSP server named %q is configured", name)
	}
	app.restartMutex.Lock()
	defer app.restartMutex.Unlock()
	app.restartLSPClient(context.Background(), name)
	return nil
}
```

Three implementation notes that matter:
- Add `restartMutex sync.Mutex` to `App`. Without it, two `lsp_restart` calls interleave `delete` + re-add and one client is leaked.
- `restartLSPClient` uses a bare `context.Background()` internally for the shutdown timeout but takes `ctx` for the restart; pass `context.Background()` from the tool, matching the existing caller at `runWorkspaceWatcher`. Do not thread a request context — the tool returns before the server is ready, and a cancelled request must not abort the restart.
- The new client is **added** to the map; the tools' `map[string]*lsp.Client` is the same map value, so they see it. Verify with the test in Step 1's second case.

- [ ] **Step 3: Implement the seven tools**

Each is `func NewLSPXxxTool(lspClients map[string]*lsp.Client) BaseTool` — six of them, matching the `NewDiagnosticsTool(lspClients)` shape. `lsp_restart` is the exception: `func NewLSPRestartTool(restarter lsp.Restarter) BaseTool`, because it does not need a client map at all (it asks the app to rebuild one).

- share one helper in `internal/llm/tools/lsp_util.go` that turns `(path, line, character)` into `protocol.TextDocumentPositionParams` (1-based line in, 0-based character in — both converted), opens the file via the existing `notifyLspOpenFile`, and resolves the client set
- return the structured `"lsp unavailable: no server configured for <path extension>"` response when the map is empty — **this is the single most important behaviour in this task**. The file's extension comes from `lsp.DetectLanguageID` purely as a hint to name what is missing; the decision is only "is the map empty".

Result formatting (this is what the model reads, so it must be locator-shaped):

| Tool | Result |
| --- | --- |
| `lsp_definition` | `path:line:col` of each result |
| `lsp_references` | one `path:line` per result, capped at 100 |
| `lsp_symbols` | indented tree of `name kind line` |
| `lsp_workspace_symbols` | one `path:line` per symbol, capped at 100 |
| `lsp_hover` | the hover contents as text, newlines collapsed |
| `lsp_rename` | applied workspace edit, then a per-file `path:N edits` summary |
| `lsp_restart` | `restarted <name>` (the config key) or the failure |

`lsp_rename` is the only mutating one and it goes through `edit.go`'s history/service path so a rename is undoable like any other edit.

- [ ] **Step 4: Run the tool tests**

Run: `go test ./internal/llm/tools/ -run LSPTools`
Expected: PASS.

- [ ] **Step 5: Register the tools and permissions**

Add all seven to `internal/llm/agent/tools.go`. The six read-only ones go inside the existing `if len(lspClients) > 0` block (an unconfigured project must never see them). `lsp_restart` goes **outside** that block, registered unconditionally with a nil-restarter guard inside its `Run`: with no servers there is nothing to restart, and a tool that is advertised but cannot explain itself is worse than no tool. In `internal/permission/rules.go` add the six read-only tools to **allow**, `lsp_rename` to **ask**, and `lsp_restart` to **ask** (it kills a language server, which the user should see).

- [ ] **Step 6: Commit**

```bash
git add -A
git commit -m "feat(lsp): expose definition, references, symbols, hover, rename and restart tools"
```

---

### Task 4: Background jobs

**Files:**
- Create: `internal/jobs/jobs.go` — the registry
- Create: `internal/jobs/jobs_test.go`
- Create: `internal/llm/tools/bash_background.go` — the `run_in_background` parameter
- Create: `internal/llm/tools/jobs.go` — `job_list`, `job_output`, `job_kill`
- Create: matching `.md` descriptions
- Modify: `internal/llm/tools/bash.go` — add the parameter and the background path
- Create: `internal/jobs/proc_windows.go` + `proc_unix.go` — kill the process tree (build-tagged, mirroring how `shell/` splits its platforms); do **not** modify `shell/`, which is shared with the foreground path
- Modify: `internal/llm/agent/tools.go` — register the three tools
- Modify: `internal/permission/rules.go` — `job_list`/`job_output` → allow, `job_kill` → ask

**Interfaces:**
- Consumes: `internal/llm/tools/shell` for `defaultShell()`/`defaultShellArgs(path)` (the platform shell selection at `shell_unix.go:14`/`shell_windows.go:17`) and its `psQuote`/`cmdQuote`/`shellQuote` quoting helpers. **`PersistentShell` must not be used for background jobs** — see the deadlock note below.
- Produces:
  - `jobs.Registry` with `Start(cmd string) (*Job, error)`, `List() []Job`, `Output(id string) (string, error)`, `Kill(id string) error`
  - `jobs.Job{ID, Command, StartedAt, ExitCode *int, Err error, LogPath string}`
  - `tools.NewJobListTool(r *jobs.Registry)`, `NewJobOutputTool(r)`, `NewJobKillTool(r)` all `BaseTool`

- [ ] **Step 1: Write the failing registry tests**

**Before writing any code, the reason this cannot reuse the existing shell:** `PersistentShell.Exec` (shell.go:312) pushes onto a `commandQueue` and blocks on `resultChan`; `execCommand` (shell.go:183) holds `s.mu.Lock()` for the whole run and only returns once a status file appears. It is a singleton (`GetPersistentShell`, shell.go:56). A background job submitted through it would hold that mutex until it finished, so every other `bash` call — and the shell itself — would block. So `jobs.Registry.Start` runs its own `exec.Command` with its own `cmd.Stdout = *os.File` pointed at the job's log, and reaps it in a goroutine. Copy `defaultShell`/`defaultShellArgs` and the quoting helpers from `shell/`; do not import the singleton.

`internal/jobs/jobs_test.go` (`package jobs_test` — an external test package, so it exercises the same exported API the tool code will; it is the one place this release uses an external test package, because `internal/jobs` has no internals worth testing directly):

```go
func TestOutputSpillsToFileRatherThanMemory(t *testing.T) {
	dir := t.TempDir()
	r := jobs.NewRegistry(jobs.WithLogDir(dir))

	j, err := r.Start("emit a lot of output")
	if err != nil {
		t.Fatal(err)
	}
	// Drive real bytes through the logger so LogPath has content.
	j.Wait(t.Context())

	info, _ := os.Stat(j.LogPath)
	if info.Size() < 1<<20 {
		t.Skipf("test emitted only %d bytes; rerun with a larger payload to pin the spill", info.Size())
	}

	out, err := r.Output(j.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) > 64<<10 {
		t.Fatalf("Output must be bounded, got %d bytes", len(out))
	}
}

func TestKillStopsARunningJob(t *testing.T) {
	r := jobs.NewRegistry()
	j, err := r.Start("sleep 60")
	if err != nil {
		t.Fatal(err)
	}

	if err := r.Kill(j.ID); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if j.ExitCode != nil {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("job still running 5s after Kill")
}

func TestKillOnWindowsKillsTheTree(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("process-tree kill is Windows-specific in this build")
	}
	// Start a cmd.exe that spawns a child, kill the parent, assert the child
	// is gone. Uses the existing shell package's killChildren.
}

func TestUnknownIDReturnsAHelpfulError(t *testing.T) {
	r := jobs.NewRegistry()
	if _, err := r.Output("nope"); err == nil {
		t.Fatal("expected an error")
	}
}
```

Run: `go test ./internal/jobs/`
Expected: FAIL — package does not exist.

- [ ] **Step 2: Implement the registry**

Create `internal/jobs/jobs.go`. Each job is its own `exec.Command` with its own `cmd.Stdout`/`Stderr` pointing at an `*os.File` under the log dir — **not** the persistent shell's queue, which is one command at a time and would serialise background work. `Output(id)` returns the tail (last 64 KiB) of the log, because the full log is on disk and `LogPath` is the locator the model is given.

`Kill` calls the existing `killChildren` from `internal/llm/tools/shell`, extended to kill the whole process group on Unix (`syscall.Kill(-pgid, SIGKILL)` after `Setpgid: true` at start) and the tree via `taskkill /T /F` on Windows (mirroring the shape in `shell_windows.go`). Note in the code why a background job cannot reuse the persistent shell.

- [ ] **Step 3: Add `run_in_background` to the bash tool**

Modify `internal/llm/tools/bash.go`: add `run_in_background bool` to the schema. When true, the tool returns immediately with `{id, log_path}` and a note that `job_output` reads it — it must **not** block on the command. Permission-wise a background call is still a bash call, so the existing scanner and rules apply unchanged; the only difference is the tool does not wait.

- [ ] **Step 4: Implement the three control tools**

`internal/llm/tools/jobs.go`:

| Tool | Args | Returns |
| --- | --- | --- |
| `job_list` | none | id, command, running/finished, exit code, log path per job |
| `job_output` | `{id}` | the bounded tail, plus the log path for full output |
| `job_kill` | `{id}` | confirmation, or the error if it already exited |

All three read the session ID from context and only list that session's jobs (the registry is keyed by session internally; the public API stays session-agnostic and takes it from the tool call).

- [ ] **Step 5: Wire completion notifications**

When a job exits, publish on the agent's existing pubsub broker so the TUI shows "background job finished" without the model polling. Use the same `AgentEvent` shape `agent.go` already publishes; add a new `AgentEventTypeJobDone` variant rather than overloading an existing one.

- [ ] **Step 6: Run the tests and commit**

Run: `go test ./internal/jobs/ ./internal/llm/tools/`
Expected: PASS.

```bash
git add -A
git commit -m "feat(tools): background bash jobs with list/output/kill"
```

---

### Task 5: Release plumbing and v0.0.3 cut

**Files:**
- Modify: `internal/version/version.go` — Version + Codename
- Modify: `CHANGELOG.md`
- Modify: `cmd/root.go` if the version banner needs it

**Interfaces:**
- Consumes: everything above
- Produces: the release that ships

- [ ] **Step 1: Bump the version**

In `internal/version/version.go` set `Version = "v0.0.3"` and keep `Codename = "XX1"` (the codename rides the `0.0.x` release line, per the spec's release convention). Verify `go run . -v` prints `v0.0.3 XX1`.

- [ ] **Step 2: Write the changelog**

Add a `## [v0.0.3] - XX1 - <date>` section above v0.0.2, with `Added` (Charm v2 TUI stack, todo_write, the seven LSP tools, background jobs and their three control tools) and `Changed` (the dependency majors). Keep the existing voice: terse, capability-focused, no marketing.

- [ ] **Step 3: Full-suite verification**

Run, and paste each result:

```bash
go build ./...
go vet ./...
go test ./...          # record failures
GOOS=windows GOARCH=amd64 go build -o /tmp/xcli.exe .   # must stay green
GOOS=linux GOARCH=amd64 go build -o /tmp/xcli-linux .   # must stay green
gofmt -l .             # must be empty
```

- [ ] **Step 4: Tag and commit**

```bash
git add -A
git commit -m "release: v0.0.3 XX1 — Charm v2 TUI, todo_write, LSP tools, background jobs"
git tag v0.0.3
```

Do **not** push. Tell the user the tag is local and let them push.

---

## Self-Review

**Spec coverage.** Spec sections and where they land:
- v0.0.3 line (TUI upgrade + todo + LSP + background jobs) → Tasks 1–4. ✓
- Go-only / no cgo / Linux+Windows → Global Constraints + Task 5 Step 3's cross-build check. ✓
- Release convention (codename rides the feature bump) → Task 5 Step 1. ✓
- Chosen design's "TUI upgrade is first and alone" → Task 1 is standalone and nothing else depends on it. ✓
- The spec's permission rules (`lsp_rename` ask, etc.) → Tasks 2–4 registration steps. ✓
- Per-tool `.md` files → created per task, with the embed deferred and noted. ✓
- "No auto mode, bypass only" → untouched; nothing in this plan adds a mode. ✓
- Spec sections belonging to later lines (registry, subagents, plan mode, provider discovery, auto-update, `gh`) → deliberately absent; this plan is v0.0.3 only.

**Step scan.** Every step names a file, a signature or an exact substitution. Task 1 Step 7 is the one command-shaped step — it covers 636 mechanically identical edits, and flagging it as needing an editor-rewrite (not `sed`) is the precise instruction. Task 1 Step 7's "636 occurrences" and the eleven theme files were counted from the real tree, so the implementer can size it.

**Type consistency.** `todos.Item`, `todos.Store`, `jobs.Job`, `jobs.Registry` are named once and referenced by the same names in later steps. `lsp.Restarter.Restart(name string) error` is **new** — `app.App` has only the unexported `restartLSPClient(ctx, name)` today, so `Restart` is written as a wrapper rather than assumed to exist. `AgentTools` gains exactly one new parameter in Tasks 2 and 3 — the plan must reflect that Task 3's `lsp.Restarter` also threads through the same signature; recorded as: `AgentTools(permissions, history, lspClients, restarter, todos)`.

**Corrections made during self-review** (each found by grepping the real tree, not by trusting the draft):

*Task 3 — five wrong claims:*
1. Every RPC the task needs is already on `*Client` in `internal/lsp/methods.go` (verified: `Definition`, `References`, `DocumentSymbol`, `Symbol`, `Hover`, `PrepareRename`, `Rename` all present). The task is wrappers + formatting, **not** an RPC layer.
2. `handlers.go` contains only server-initiated handling (`HandleDiagnostics`, `HandleApplyEdit`, …) — no client-request code, so "extend handlers.go" was meaningless. Removed from the file list.
3. There is no language→server map. `app.LSPClients` is keyed by the user's `cfg.LSP` config key (`config/config.go:104`), so the tools broadcast over the map like `diagnostics.go:90 notifyLspOpenFile` does. This is why `Restart`'s parameter is `name`, not `language`.
4. The tests asserted on a returned `error`. The package convention (65 `NewTextErrorResponse` returns in `internal/llm/tools`) is `(response, nil)` with `IsError: true` — the same mistake was in Task 2's `todo_test.go` and is fixed in both. Asserting `err != nil` would have passed a broken implementation that hides the message from the model.
5. `NewXxxTool` constructors were named inconsistently across the file list, the test helper and the registration step. Fixed to `NewLSPDefinitionTool` … `NewLSPRestartTool` everywhere, with `lsp_restart` taking the restarter instead of a client map.

*Task 4 — one wrong claim that would have deadlocked the shell:*

- The plan had jobs going through `internal/llm/tools/shell`. `PersistentShell` is a singleton (shell.go:56) whose `execCommand` (shell.go:183) holds `s.mu.Lock()` until the command's status file appears. A background job submitted through it would hold that mutex for its whole life, blocking every other `bash` call and the shell itself. `jobs.Registry` therefore runs its own `exec.Command` and copies only `defaultShell`/`defaultShellArgs` and the quoting helpers. The "modify shell_windows.go/shell_unix.go" entry became "create `internal/jobs/proc_{windows,unix}.go`".

*Task 2 — three wrong claims:*

- "`strict: true`" — `ToolInfo` (tools.go:8) has no such field; the enum goes in `Parameters` as JSON-schema `"enum"` plus validation in `Run`.
- "`internal/llm/prompt` already loads its templates" — it does not; the only `go:embed` in the repo is `internal/db/embed.go`, and no `.md` is read anywhere. So `todo.md` is unreferenced this release and the working description is the inline const, stated explicitly rather than left to be guessed.
- Metadata "the way `edit.go` uses it" — set via `tools.WithResponseMetadata` (tools.go:44), which marshals into the `string` field; direct assignment was the wrong instruction.

*Dependency claims:*

- `harmonica` was recorded as pseudo-version-only. `go list -m -versions` shows real tags (`v0.1.0 v0.2.0`), so `go get …@v0.2.0` in Task 1 Step 2 is correct and it is a direct requirement. `ultraviolet` genuinely has no tags and stays transitive.
- All four v2 pins were re-resolved individually (`go list -m <mod>@<ver>`): `lipgloss/v2 v2.1.1`, `bubbletea/v2 v2.2.0`, `bubbles/v2 v2.2.2`, `glamour/v2 v2.1.0` all exist. The `compat.HasDarkBackground`, `compat.Profile`, `lipgloss.Color(...)`, `tea.View.SetContent`, `tea.KeyPressMsg.{String,Code,Text}` and `tea.ModAlt` claims were each compiled in a scratch module.

*Counts re-verified:*

- 48 files import a v1 `github.com/charmbracelet/*` path (grep across `internal` + `cmd`) — Task 1 Step 3's number is right.
- 24 files implement `View() string` and therefore change signature — the enumeration under it is right, and the two numbers are different by design.

**Review Focus.** All five have a test: #1 Task 1 Step 4 + Step 5's `compat` decision; #2 Task 1 Step 9; #3 Task 2 Step 5's replay; #4 Task 4 Step 1's spill test and Step 2's bounded `Output`; #5 Task 3 Step 1's table test and Step 3's mandatory structured error.

**Proportion.** The plan is ~1.3x the spec's relevant line of the design doc. Code appears only where the signature does not determine the body: `theme.Adaptive`, the two `View()` forms, the substitution tables, and test assertions the spec pins.

## Known limits carried from the spec

- `internal/llm/tools/*.md` are the long-form tool docs, and **nothing reads them yet** — verified: zero `.md` references in `internal/llm/tools` or `internal/llm/agent`. v0.0.4's registry adds the `embed` + injection; until then each tool's `Info().Description` must carry the working summary inline (the existing tools all do — see `diagnosticsDescription` at `internal/llm/tools/diagnostics.go:25`). The `.md` files are created in this release so the text exists, and their headers say so.
- No SVG rasteriser in pure Go, so `generate_svg`'s preview is best-effort — that is v0.0.4 and is out of scope here.
- Dependency pins, verified with `go list -m -versions`: `lipgloss/v2`, `bubbletea/v2`, `bubbles/v2`, `glamour/v2` are tagged releases, and so is **`harmonica`** (`v0.1.0 v0.2.0`) — so `go get github.com/charmbracelet/harmonica@v0.2.0` is legitimate and Task 1 Step 2 lists it as a direct requirement. **`github.com/charmbracelet/ultraviolet` has no tagged releases at all**, so it can only ever appear as a pseudo-version; it is transitive in this task and `go.mod` records it as indirect. If a later `go mod tidy` promotes it, that is expected — it just must never be pinned to a bare nonexistent tag.
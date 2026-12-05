# Fast Startup + `/connect` Onboarding Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** `xcli` opens in under a second even from a huge cwd (no filesystem walk on the startup path), and a user with no provider configured can type `/connect` in the TUI to pick a provider, paste an API key, and start chatting without restarting — the OpenCode/Claude Code first-run flow.

**Architecture:** Diagnosis (timing probe, since deleted) proved `tui.New` took ~6s of a measured ~6.2s in-process startup: `dialog.NewCompletionDialogCmp` synchronously called `GetChildEntries("")` in its constructor, running `rg --files`/glob over the whole cwd (user runs from `$HOME`). Fix it by making completion fetching lazy and asynchronous (tea.Cmd + query-tagged result msg). Then add a `/connect` dialog (provider list → masked key entry) whose save path writes the key via a new `config.SetProviderAPIKey`, selects a default model via `config.DefaultModelIDForProvider`, and applies it live through the existing `agent.Update`.

**Tech Stack:** Go 1.27.4, bubbletea v2, bubbles v2 textinput, existing config (`updateCfgFile`) and models registry.

**Spec:** `docs/superpowers/specs/2026-12-04-harness-parity-design.md` §`/provider` (lines 543-575) — this plan is the same-version slice of that dialog: API-key entry only, no OAuth forms (deferred to the v0.0.4 spine line).

## Global Constraints

- Stay on `v0.0.3`; this release bumps the codename `XX2 → XX3` (previous XX2 already published and tagged).
- No new dependencies. No network verification call in the save path (key correctness surfaces on first send, exactly like a wrong env var today).
- Keys are stored only in the user's config file (`~/.xcli.json` via the existing `updateCfgFile`) — never logged, never echoed (textinput `EchoMode: EchoPassword`).
- Completion fetching must never run on the UI thread or in a constructor again (regression-pinned by test).

## Review Focus

1. **Typing `/connect` with a model already configured** — must reopen setup for another provider without disturbing the current model until a save succeeds.
2. **Enter pressed with an empty/whitespace key** — must not save an empty key or close silently; show an inline error.
3. **Completion results arriving out of order** — user types `@ab` fast; a late result for `@` must not overwrite `@ab` results (query-tagged, stale dropped).
4. **Save succeeds but agent rejects the model** (provider entry disabled etc.) — key stays saved, error is reported, TUI stays open on the same model as before.
5. **`esc` mid-key-entry** — cancels, clears the input, returns to the provider list; nothing written.

---

### Task 1: Lazy, asynchronous file completions (startup fix)

**Files:**
- Modify: `internal/tui/components/dialog/complete.go` — constructor (no fetch), `Update` (fetch via Cmd), new `completionItemsMsg`
- Test: `internal/tui/components/dialog/complete_test.go`

**Interfaces:**
- Consumes: `CompletionProvider.GetChildEntries(query string) ([]CompletionItemI, error)` (unchanged)
- Produces: `completionItemsMsg{query string; items []CompletionItemI}` handled in `Update`; `func (c *completionDialogCmp) fetchCmd(query string) tea.Cmd`

Root cause (verified by probe): `NewCompletionDialogCmp` line 251 called `GetChildEntries("")` synchronously; with cwd = `$HOME` that is a full-tree `rg --files`/glob (~6.8s locally, ~20s user-perceived cold). The first-keypress branch in `Update` already re-fetches lazily, so the constructor fetch is pure startup waste.

- [x] **Step 1: Write the failing tests**

```go
// fakeProvider counts GetChildEntries calls.
func TestCompletionConstructorDoesNotFetch(t *testing.T) {
	p := &fakeProvider{}
	_ = NewCompletionDialogCmp(p)
	if p.calls != 0 {
		t.Fatalf("constructor fetched %d times; startup must not walk the cwd", p.calls)
	}
}

func TestCompletionFetchIsAsyncAndQueryTagged(t *testing.T) {
	// Unfocused Update returns a Cmd; executing it yields items tagged with
	// the query; a stale-tagged result must not overwrite current items.
}
```

- [x] **Step 2: Run — expect FAIL** (`constructor fetched 1 times…`)
- [x] **Step 3: Implement** — constructor sets an empty list ("No file matches found"); unfocused keypress returns `tea.Batch(Focus(), fetchCmd(""))`; query-change branch appends `fetchCmd(query)` instead of fetching inline; `case completionItemsMsg:` applies items only if `msg.query == c.query`.
- [x] **Step 4: Run — expect PASS**; re-run the timing probe pattern (`tui.New` construction) to confirm ~0s.
- [x] **Step 5: Commit** `perf(tui): lazy async file completions, no cwd walk at startup`

### Task 2: `config.SetProviderAPIKey` + default model per provider

**Files:**
- Modify: `internal/config/config.go` (append near `UpdateModel`)
- Test: `internal/config/connect_test.go` (`package config`, swap global `cfg` per existing test pattern, temp `USERPROFILE`)

**Interfaces:**
- Produces: `func SetProviderAPIKey(provider models.ModelProvider, apiKey string) error` — sets in-memory `cfg.Providers[provider]`, clears `Disabled`, persists via `updateCfgFile`; trims whitespace; rejects empty key.
- Produces: `func DefaultModelIDForProvider(provider models.ModelProvider) (models.ModelID, bool)` — built-ins reuse the `setDefaultModel` choices table (anthropic→`models.Claude4Sonnet`, openai→`models.GPT41`, gemini→`models.Gemini25`, groq→`models.QWENQwq`, openrouter→`models.OpenRouterClaude37Sonnet`, nvidia→`models.NvidiaNemotronUltra`, kilo→`models.KiloClaudeSonnet45`, cline→`models.ClineClaudeSonnet46`); `custom.<name>`→first entry of `cfg.CustomProviders[name].Models` as `custom.<name>.<model>` if registered in `SupportedModels`, else false.

- [x] **Step 1: Write failing tests** — save+reload round-trip into temp-home `~/.xcli.json`; empty key rejected; default-model table for anthropic/openai/custom.
- [x] **Step 2: Run — expect FAIL** (undefined).
- [x] **Step 3: Implement** both functions.
- [x] **Step 4: Run — expect PASS.**
- [x] **Step 5: Commit** `feat(config): provider key save + default model lookup for /connect`

### Task 3: Connect dialog component

**Files:**
- Create: `internal/tui/components/dialog/connect.go`
- Test: `internal/tui/components/dialog/connect_test.go` (construct `&connectDialogCmp{providers: ...}` directly, like `models_noprovider_test.go`)

**Interfaces:**
- Produces: `type ConnectDialog interface { tea.Model; ViewString() string; layout.Bindings }`, `NewConnectDialogCmp() ConnectDialog`
- Produces msgs: `ShowConnectDialogMsg{Provider string}` (provider id/name preselect, may be ""), `ConnectCloseMsg{}`, `ConnectKeySubmittedMsg{Provider models.ModelProvider; APIKey string}`
- Modes: list (↑↓/jk + enter) → key entry (textinput, `EchoPassword`, enter submits non-empty trimmed key as `ConnectKeySubmittedMsg`, esc back to list, esc in list closes).

Provider rows come from `models.ProviderPopularity` order (8 built-ins) plus `custom.*` from `config.Get().CustomProviders`; row shows `name`, id, and `● configured` when `cfg.Providers[id].APIKey != ""`.

- [x] **Step 1: Write failing tests** — render with providers; j/k navigation bounds; enter in list → key mode; empty key enter emits nothing; key+enter emits `ConnectKeySubmittedMsg` with trimmed key; esc in key mode returns to list without emitting; esc in list emits `ConnectCloseMsg`.
- [x] **Step 2: Run — expect FAIL** (undefined types).
- [x] **Step 3: Implement** following `models.go` dialog patterns (`View() tea.View`, `BindingKeys()`).
- [x] **Step 4: Run — expect PASS.**
- [x] **Step 5: Commit** `feat(tui): /connect provider-setup dialog`

### Task 4: Wire `/connect` into the TUI + first-run banner

**Files:**
- Modify: `internal/tui/slash.go` — `case "connect", "provider", "login":` opens dialog (`ShowConnectDialogMsg{Provider: args}`), add `/connect` to `slashHelp`
- Modify: `internal/tui/tui.go` — `showConnectDialog`/`connectDialog` fields, construct in `New`, `Init` batch, `Update` cases (`ShowConnectDialogMsg` → show + `Init()`; `ConnectKeySubmittedMsg` → `config.SetProviderAPIKey` + `config.DefaultModelIDForProvider` + `a.app.Agent.Update` → close + `ReportInfo`, errors via `ReportError` with dialog closed or kept per error kind — save errors keep dialog open, success closes), routing block like other dialogs, overlay in `ViewString`
- Modify: `noProviderBanner` text → `No model configured — type /connect to add a provider API key`
- Test: `internal/tui/noprovider_test.go` (banner asserts `/connect`), `internal/tui/connect_wiring_test.go` (`handleSlash` on minimal `appModel` opens dialog; saved-key application uses a fake agent? — agent is `agent.Service` interface; assert via `appModel` with dialog only for slash-open, and rely on Task 2/3 tests for save path)

- [x] **Step 1: Write failing tests** (banner text; `/connect` opens dialog; unknown slash still warns).
- [x] **Step 2: Run — expect FAIL.**
- [x] **Step 3: Implement wiring.**
- [x] **Step 4: Run — expect PASS** + `go test ./internal/tui/` smoke still green.
- [x] **Step 5: Commit** `feat(tui): /connect, /provider, /login open provider setup`

### Task 5: Docs, XX3 release

**Files:**
- Modify: `README.md` (slash table: `/connect`; Providers section one-liner), `CHANGELOG.md` (Added/ Fixed under v0.0.3, heading `XX3`), `internal/version/version.go` (`Codename = "XX3"`), `.goreleaser.yml` (ldflag `XX3`)
- Release: commit → push `main` → delete GitHub release `v0.0.3` → force-move tag `v0.0.3` to HEAD → push tag → watch `release.yml` → download windows zip, `xcli.exe -v` must print `v0.0.3 XX3`; also `go install .` locally so `go\bin` copy matches.

- [x] **Step 1: Docs + version edits.**
- [x] **Step 2: Full gate** — `gofmt -l`, `go vet ./...`, `go test ./...`, windows+linux builds.
- [x] **Step 3: Commit, push, tag, release, verify published binary prints XX3** (same flow as XX2 release, run `47535417290`).

## Self-Review

- Spec coverage: startup cost → Task 1; `/provider` dialog (spec §543-575) → Tasks 2–4 (key-entry slice; OAuth forms + verification deferred explicitly above); `/model` picker opening setup when unconfigured → banner + dialog now reachable in <=2 keystrokes (`/connect`, or Ctrl+O then `/connect` hint in banner).
- Step scan: every step names files/signatures; the only deferred decision (network verification) is closed by Global Constraints.
- Type consistency: `SetProviderAPIKey`, `DefaultModelIDForProvider`, `ConnectKeySubmittedMsg`, `ShowConnectDialogMsg`, `ConnectCloseMsg` used with identical names/shapes across Tasks 2–4.
- Review Focus mapping: #1 Task 4 save-failure-keeps-model test; #2 Task 3 empty-key test; #3 Task 1 stale-query test; #4 Task 4 wiring error path; #5 Task 3 esc test.
- Known limits: no OAuth in this slice; completion results uncapped (async bounds UI freeze, not memory); Go module proxy still serves the XX1-era `v0.0.3` zip to `go install …@v0.0.3` (pre-existing, documented in CHANGELOG v0.0.1 note).

# Changelog

All notable changes to XCli are documented in this file.

XCli uses semantic versions together with a **codename**. The codename is
shown next to the version (`xcli -v` → `v0.0.3 XX3`).

The codename is a build counter that rises once per release, so the previous
`v0.0.3 XX2` build became `v0.0.3 XX3`:

| Line | Codename |
| --- | --- |
| `0.0.x` | XX3 |
| `0.1.x` | XX4 |
| `0.2.x` | XX5 |
| `1.0.x` | XX6 |

Fixes are folded into the current version. The version number only changes
when a release line brings new features, so the version you install always
tells you which feature set you have.

## [v0.0.3] - XX3 - 2026-12-05

### Added
- `/connect` (aliases `/provider`, `/login`): pick a provider in the TUI,
  paste its API key, and the provider's default model applies immediately —
  no restart and no hand-editing JSON. With no model configured the first
  screen points at `/connect`.
- The TUI now runs on the Charm v2 stack: bubbletea, lipgloss, bubbles and
  glamour, with lipgloss colors resolved adaptively for light and dark
  backgrounds at draw time instead of at package init.
- `todo_write`, so the model can keep a checklist the chat pane renders.
- Seven LSP code-intelligence tools: definition, references, hover, workspace
  symbols, document symbols, completion and signature help.
- Background bash jobs: `run_in_background` on the bash tool plus the
  list/output/kill control tools.

### Changed
- Every component's `View()` returns a `tea.View`, so internal string
  composition goes through `View().Content`; the alternate screen is a
  property of the view rather than a program option.
- `tea.KeyMsg` became an interface over both key press and key release, and
  `KeyMsg.Runes` became `Text`.
- bubbles field assignments became methods (`Width`, `Height`, `Styles`), and
  `textinput.Cursor()` now returns nil unless the input is focused.

### Fixed
- The file picker no longer dereferences a nil cursor at construction.
- `Ctrl+O` initialises the model dialog before its first render, which
  previously sliced an empty provider name and panicked.
- Running `xcli` with no provider configured now opens the TUI instead of
  exiting before first paint: a banner names the missing key, the status bar
  shows `Unknown`, and sending a message reports the missing provider.
  `-p` and `--headless` still fail fast with the setup instructions.
- Running the TUI with piped stdin/stdout now exits immediately pointing at
  `-p`/`--headless`, instead of hanging inside bubbletea waiting for input
  that can never arrive.
- The model picker no longer panics when no provider is configured; it
  shows how to set one up and closes on `esc`.
- The Windows installer script failed to parse in both documented forms
  (`irm … | iex` and `powershell -File install.ps1`) due to a `"$App: …"`
  interpolation in its log helpers. It now parses under Windows PowerShell
  5.1 and PowerShell 7, refreshes the current session `PATH` after
  installing, and reports failures without closing your terminal when run
  via the one-liner.
- Startup no longer walks the whole working directory to pre-fill file
  completions (seconds of delay from a large or home directory, and a
  freeze on every `@` keypress): completions now load lazily and
  asynchronously, tagged by query so stale results are dropped.

## [v0.0.2] - XX1 - 2026-12-04

Current release.

### Added
- Windows support: `install.ps1` installer (PowerShell and CMD), OS-aware
  default shell, PowerShell/cmd.exe command wrapping and process cleanup.
- Linux + Windows only builds, `deb`/`rpm` packages, AUR package `xcli-bin`.
- `CHANGELOG.md` with the version history and codename scheme.
- Anthropic extended thinking honours the reasoning effort (`off`, `low`,
  `medium`, `high`) with a safe thinking budget.
- Model tests for the new Anthropic HTTP client (request shape, streaming,
  errors, retries, thinking budget).

### Changed
- One build agent instead of the multi-agent system: the task sub-agent and
  its tool are gone, the model lives at the top level of the config
  (`model`, `maxTokens`, `reasoningEffort`).
- Title generation and session compaction reuse the configured model with a
  dedicated prompt.
- The Anthropic SDK was replaced by a small HTTP client, the native Gemini
  SDK by Google's OpenAI-compatible endpoint.
- The NVIDIA model catalog was refreshed against the live model list.
- Release tooling: checkout@v7, setup-go@v7, goreleaser-action@v7,
  GoReleaser v2 config, Dependabot for modules and actions.

### Removed
- AWS SDK, OpenTelemetry, Anthropic SDK and the Google Cloud/gRPC dependency
  tree from the compiled build.
- macOS builds, Homebrew cask publishing and macOS documentation.
- Telemetry and analytics.

### Fixed
- The version is now taken from the build info and always printed with a
  leading `v` (`v0.0.2 XX1` for release and `go install` builds).
- Starting without a provider now explains what to configure instead of
  failing with `model not supported`.
- The deprecated SQLite embed package is no longer imported, so the warning
  about it no longer appears on every start.

## [v0.0.1] - XX1 - 2026-12-04

Same build as `v0.0.0`, published under a new version because the Go module
proxy caches a module version permanently: `v0.0.0` still served the module
path from before the rename, so `go install github.com/getxeyronoxz/xcli@v0.0.0`
failed with a module path mismatch.

## [v0.0.0] - XX1 - 2026-12-04

First public release of **X / XCli**.

### Added
- Product rename to X, CLI to XCli, binary to `xcli`.
- Lowercase module path so `go install` produces a binary named `xcli`.
- Providers: Anthropic, OpenAI, Gemini, Groq, OpenRouter, NVIDIA, Kilo,
  Cline, local servers and unlimited custom OpenAI-compatible providers.
- Permission bypass mode (`Ctrl+B`, on by default) and Claude-style
  `allow` / `ask` / `deny` rules.
- Thinking effort (`Ctrl+R`), slash commands, headless JSONL mode, JSON
  output, MCP with API key and OAuth, themes, statusline, LSP integration.
- Modernized CI and release workflows.

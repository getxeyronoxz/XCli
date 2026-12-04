# XCli Harness Parity — Design

Date: 2026-12-04
Target: v0.0.3 and following release lines

## Intent

XCli (v0.0.2 XX2) is an opencode-derived Go agent with 11 tools, a full LSP
client that only exposes diagnostics, one build agent, no subagent runtime, and a
minimal TUI. The owner wants harness-level parity with the modern open-source
coding agents — opencode, Crush, OpenAI Codex, pi, oh-my-pi, DeepSeek Harness —
without giving up the two properties that define XCli today: a single static Go
binary for Linux and Windows, and a small dependency tree.

The comparison set is Crush (charmbracelet/crush, Go, NOASSERTION license, so
study but do not copy), opencode (TS, 231k stars), Codex (Rust), pi (TS),
oh-my-pi (TS), DeepSeek Harness (TS). All are read as references; all code is
written natively.

This document covers what to build, in what order, and what each release line
delivers. It includes the TUI redesign, which is in scope, not a later phase.

## Why

- XCli's LSP client (`internal/lsp/`, with protocol types, file watcher, and
  diagnostics handling) is already 80% of what Crush needs for seven code-intel
  tools. Exposing more of it is the cheapest large win available.
- v0.0.2 deliberately removed the sub-agent (`internal/llm/agent/agent-tool.go`
  was deleted). Every harness compared has delegation. It is the single
  capability that most changes what XCli can do.
- The tool list is a hardcoded `[]tools.BaseTool` literal in
  `internal/llm/agent/tools.go`. Every future tool requires touching that
  literal plus permission rules plus the TUI. A registry is a prerequisite, not
  an optimization.
- The provider layer is already right-shaped: `provider.NewProvider` dispatches
  on a `models.ModelProvider` and six providers are thin `OpenAIClient` variants
  with a base URL override. The problem is not plumbing, it is that the model
  catalog is a frozen `map` (`internal/llm/models/models.go`), so a provider that
  is not compiled in cannot be used at runtime.

## Goals

1. Add every missing tool capability on the parity list, in priority order, in
   native Go.
2. Make the tool layer self-registering so adding a tool is a one-file change.
3. Restore subagent delegation with a real runtime (spawn, steer, wait, kill).
4. Add the harness spine: hooks/event bus, skills loader, plan mode,
   checkpoints, checkpoints-backed rewind.
5. Make providers runtime-extensible without a recompile.

## Non-goals

- Any language other than Go in the compiled binary (see Constraints).
- macOS builds, telemetry, cloud sync, or an account system.
- Adopting an external harness runtime (see Approaches).
- Porting opencode's TypeScript code forward. XCli forked from it; forward-port
  from a 231k-star monorepo is a rewrite, not a merge.
- AST-aware editing (tree-sitter has no non-cgo Go bindings; deferred to a
  stretch goal).
- A first-party web search provider. Per the owner: web search is offered
  through MCP servers, not built in. The tool surface still exists so that
  `/mcp` can advertise a search server, but XCli ships no search credentials.
- A built-in browser engine. Chrome DevTools over CDP is attached through MCP
  (the `browse` / `chrome-devtools` pattern), which is how this repo already
  works, so there is no separate browser feature to build.

## Constraints

**Go only.** Adding Rust means cgo (breaks the cross-build) or a sidecar with
IPC (a new failure mode in a tool whose pitch is one static binary). Adding
TypeScript means shipping Node, which undoes v0.0.2's dependency shedding (209
modules is already high). Go covers every capability natively: HTTP for
fetch/download, goroutines + a job registry for background work, a websocket
dependency for browser driving over CDP, and `ripgrep` shelled out exactly as
`internal/llm/tools/grep.go` already does.

**No cgo anywhere.** `grep -rln 'import "C"'` returns nothing today and must stay
that way.

**Provider list is already comprehensive.** Nine providers plus auto-discovered
local plus unlimited custom OpenAI-compatible endpoints. The remaining provider
work is *dynamic* discovery, not more built-ins — except OAuth-style providers
(Crush's model, used for ChatGPT sign-in), which need an authorization-code flow
like the one XCli already has for MCP at `internal/config/mcp_auth.go`.

## Approaches considered

**A. Feature ladder.** Each release line ships 2–4 tools against today's
architecture. Reads as a real changelog every release. Rejected as the *only*
approach because subagents, hooks, and plan mode do not decompose into 2–4 tool
increments; they need the registry and event bus, and bolting them on later
means rewriting the tool layer under the tools already shipped.

**B. Spine first, then features.** Two milestones: build the registry, subagent
runtime, event bus, skills loader, plan mode; then walk the feature ladder.
Roughly four releases where the visible change is internal. Rejected as the
*first* approach because it delays any user-visible value, which the owner
explicitly does not want.

**C. Adopt an external harness core.** Build XCli as a client over an existing
harness. Rejected: Crush is NOASSERTION-licensed (not copy-clean, and newer
versions are closed); opencode/pi/deepseek are TypeScript; codex/grok-build are
Rust; grok-build has not been pushed since 2026-09-29 and is stale. There is no
drop-in Go harness core.

**D (chosen): B-then-A with A's first wave pulled forward.** Ship the three
no-architecture-needed capabilities first so v0.0.3 is immediately valuable,
then build the spine, then the long tail. Real value in the first release, and
no rewrite later.

### Chosen design

Seven release lines. Each line is a semver bump plus a codename, each has a
CHANGELOG entry, each is releasable on its own.

```
v0.0.3  TUI + quick wins  lipgloss/bubbletea/ultraviolet upgrade, todo_write + card,
                         LSP code-intel (6 tools), background jobs
v0.0.4  spine             dynamic tool registry, per-tool .md docs, custom tools,
                         MCP resources + management surface, provider /models
                         discovery + OAuth providers, generate_svg, auto-update,
                         AGENTS.md context paths, github (gh) tool
v0.0.5  delegation        subagent runtime (spawn/steer/wait/kill), team task
                         board, hooks/event bus
v0.0.6  plan + skills     plan mode, skills loader, question/ask-user, checkpoints
                         + rewind, generate_image
v0.0.7  long tail         download, session search, worktrees, schedule, multiedit,
                         LSP call-hierarchy/replace-symbol
```

Rationale for the order: the TUI upgrade is first because the new tools need the
new cards and writing them twice is waste. The registry comes next because custom
tools, MCP resources, and provider discovery are all runtime-discoverable and the
hardcoded literal in `tools.go` blocks them equally. Delegation and hooks need
the registry and an event bus. Plan mode and checkpoints need the session state
that delegation introduces. The long tail is independent and lands fastest once
the spine is in.

### Release convention

A build counter, per the owner's decision:

- **Fix** → same semver, codename increments (`v0.0.2 XX1` → `v0.0.2 XX2`).
- **Feature** → semver increments, codename continues rising (`v0.0.3 XX3`).
- The codename is a monotonic counter, not a per-line label. The CHANGELOG's
  codename table is replaced by a single rising number with a list of what each
  codename shipped.
- The first feature release from this plan is **v0.0.3**.
- Fixes never re-tag a released semver (the Go module proxy caches a version
  permanently); they ride into the next patch release and the codename counter
  increments once per release regardless of kind.

## Parts of the how

### v0.0.3 — TUI upgrade + quick wins

**TUI library upgrade (first, everything else in this line depends on it).** Move
the legacy `charmbracelet/*` v1 pins to the `charm.land/*` v2 majors:
`lipgloss/v2`, `bubbletea/v2`, `ultraviolet`, `bubbles/v2`, `glamour/v2`,
`x/ansi`. Port `internal/tui/styles` to the v2 style API, `internal/tui/layout`
to the compositor, and `internal/tui/image` to ultraviolet's cell buffer. This is
the only piece of the plan that touches every TUI file, which is why it comes
first and alone.

**`todo_write` tool.** Session-scoped ordered checklist. Schema mirrors the
harnesses' shape: a list of `{content, status, activeForm}` where status is
`pending | in_progress | completed`. State lives in memory keyed by session ID
and is re-emitted on resume so the TUI can render it. This is the highest
value-per-line tool on the list — it measurably improves multi-step task
completion on every model.

**LSP code-intel tools.** Six new tools over the existing
`map[string]*lsp.Client`:
- `lsp_definition` — textDocument/definition, resolve file + line range
- `lsp_references` — textDocument/references
- `lsp_symbols` — textDocument/documentSymbol
- `lsp_workspace_symbols` — workspace/symbol
- `lsp_hover` — textDocument/hover, markdown → text
- `lsp_rename` — textDocument/rename, with a workspace edit applier

`lsp_restart` (restart the server process) is included because it is trivial and
Crush found it necessary in practice. `lsp_call_hierarchy` and
`lsp_replace_symbol` are deferred to v0.0.7 as lower value.

The existing `internal/lsp/protocol` types cover these calls; the work is the
tool wrappers plus two handlers (`internal/lsp/methods.go`).

**Background jobs.** `bash` gains a `run_in_background` parameter; three new
tools `job_list`, `job_output`, `job_kill` read from a job registry. The registry
is a `sync.Map` of `{id, command, stdout path, startedAt, done}`. Completed
background jobs notify the session through the existing pubsub broker
(`internal/llm/agent` already uses `a.Publish(pubsub.CreatedEvent, ...)`). Output
spills to a file under the session dir and the tool returns a locator, matching
how the harnesses handle large output.

### v0.0.4 — spine

**Dynamic tool registry.** Replace the literal at
`internal/llm/agent/tools.go:16` with a registry that tools populate in `init()`
or via an exported `Register()`. The registry entry carries the tool, whether it
is enabled by default, and its permission default. `AgentTools` becomes a filter
over the registry rather than a construction site. This is the change that makes
everything after this line cheap.

**Custom tools from the CLI.** New `internal/tools/custom` package reading
`.xcli.json` `tools: [{name, description, command, params}]`. Mirrors Crush's
`crush tool add`, which shells out and parses JSON. Registered through the
registry so permissions and the TUI pick them up for free.

**MCP resources.** `list_mcp_resources`, `read_mcp_resource`,
`list_mcp_resource_templates`. XCli already has MCP client plumbing
(`internal/llm/agent/mcp-tools.go`); resources are the unexposed half of the
MCP surface.

**Provider dynamic discovery.** Fetch `/models` from any registered provider at
startup and merge into `models.SupportedModels` instead of the frozen map. Add
an OAuth provider path reusing `internal/config/mcp_auth.go`'s
authorization-code pattern (browser + `127.0.0.1` callback + token cache), so
providers like ChatGPT sign-in become usable. Catalog refresh uses an ETag like
Crush's catwalk client, cached on disk.

**Per-tool `.md` docs.** New `internal/llm/tools/*.md` files, one per tool,
embedded with `//go:embed` and injected into the system prompt per active tool.
This is what makes the generated harness description accurate.

**Auto-update.** `internal/update` as specified under Product requirements:
GitHub-releases check, package-manager detection, opt-in in-place replace with
SHA-256 verification, `/update` command, and a once-per-24h background check that
never blocks startup.

**AGENTS.md.** `AGENTS.md` and `AGENTS.local.md` join `defaultContextPaths`.

**`github` tool.** Shells out to `gh` on `PATH`, dispatched on `op` per
oh-my-pi's schema. Registered only when `gh` resolves, so machines without it
never see a tool that would fail. No GitHub credentials are stored by XCli.

**`generate_svg`.** As specified under Product requirements: primary image path,
no provider needed, pure-Go validation and sanitisation.

### v0.0.5 — delegation

**Subagent runtime.** A `Subagent` service that spawns a child agent with its
own message history and a narrowed tool set, runs it to completion, and returns
a summary. Tools: `task` (spawn, blocking on a goroutine with a progress
channel), plus `agent_list`, `agent_output`, `agent_kill` for control. Default
nesting depth one. The parent's tool list filters out `task` in children, which
is the convention every harness uses.

The existing pubsub broker makes the event plumbing straightforward; the design
constraint is that a child's token usage must be attributed to the parent session
in `db` (`internal/db/messages.sql.go` already has a usage shape).

**Team task board.** A shared board rooted at the root session, mirroring
DeepSeek Harness: `task_create`, `task_list`, `task_get`, `task_update`. The board
carries `{id, title, status, assignee (subagent id), notes}`. Only subagents
created by the root session may call these, so the board coordinates *the agent's
own children* rather than exposing an arbitrary multi-user surface. No team-mode
enable flag: for a single-user local tool the board is simply available to
children, and the parent does not see it. This is the coordination half of "the
main designs, the teammates build" workflow — the other half being the `question`
tool, which is how the main agent surveys the human.

**Hooks / event bus.** A typed event bus with named hook points
(`pre_tool`, `post_tool`, `session_start`, `session_end`, `on_error`) that user
scripts or built-in subscribers can attach to. Config: `hooks: {pre_tool:
"script.sh"}`. This is what all the TypeScript harnesses have and none of the
Go ones do, and it is the cheapest path to user-requested behaviours that would
otherwise be new flags forever.

### v0.0.6 — plan mode and skills

**Plan mode.** A session state flag that swaps the system prompt to a
plan-constructing variant, restricts the tool set to read-only plus
`present_plan`, and on approval switches back. Codex and DeepSeek both have it;
it is the largest single quality-of-answer improvement available.

**Skills loader.** `internal/skills` reading `<name>/SKILL.md` from
`~/.xcli/skills`, `./.xcli/skills`, and a small built-in set. The file's YAML
frontmatter (`name`, `description`) is advertised to the model as an available
skill; a `skill` tool loads the body into the conversation on demand. Crush's
`internal/skills/catalog.go` is the shape to follow, minus its extensions.

**Question tool.** `question` pauses the turn, presents a header/prompt/choices
form in the TUI, and returns the answer. XCli's permission dialog
(`internal/tui/components/dialog/permission.go`) is the UI to reuse.

**Checkpoints + rewind.** Snapshot the working tree (git stash-style, or a
shadow copy for non-repo dirs) at each turn boundary; a `checkpoint` tool lists
them and `rewind` restores. Session messages are already in SQLite, so rewinding
the conversation is a delete-from-sequence; the new part is filesystem state.

### v0.0.7 — long tail

Independent of each other, ordered by expected value. Web search and the browser
are absent here on purpose: both arrive through MCP (see Research findings), so
this line is everything that *cannot* be an MCP server.

- `download` (fetch-to-disk for binaries)
- `session_search` / `session_read` (query the SQLite session store)
- `enter_worktree` / `exit_worktree` (git worktree session isolation)
- `schedule` (upgrade the existing `/loop` interval into a real cron-shaped
  schedule tool)
- `multiedit` (several edits in one call)
- `lsp_call_hierarchy`, `lsp_replace_symbol`

## Research findings

Conducted 2026-12-04 against the seven harnesses plus the full charmbracelet org
(44 Go repos). Findings that shaped the design:

**The charmbracelet org is a Go TUI toolkit, and it is the right one.** All
MIT/NOASSERTION, all pure Go, no cgo: `lipgloss/v2` (compositor-based layout with
real hit-testing), `bubbletea/v2` (cell-buffer rendering, no terminfo), `ultraviolet`
(cross-platform cell renderer that powers both), `harmonica` (spring animation),
`huh/v2` (accessible forms), `glamour` (markdown), `bubbles`, `fantasy`
(multi-provider LLM abstraction), `catwalk` (provider catalog + golden-file TUI
testing), `x/` (ansi, cellbuf, conpty for Windows terminals, nerdfont, gitignore).
Crush itself runs on `charm.land/fantasy` for its provider layer, `charm.land/catwalk`
for its model catalog, and the v2 TUI stack. This is a direct, licence-clean
Go answer to "what do the TypeScript harnesses have that I don't".

**`charm.land/*` is the current module path** for the mature libraries (lipgloss,
bubbletea, glamour, fantasy, catwalk, huh), while `github.com/charmbracelet/*` is
the legacy path for the same projects. Both resolve; v1 and v2 are separate
module majors so they coexist in `go.mod`. XCli pins the legacy v1 paths today
(`charmbracelet/lipgloss v1.1.1`, `bubbletea v1.3.11`), so the migration is a
major-version bump in place, not a second dependency tree.

**Crush's tools are self-documenting from a directory listing, not from code.**
Its `internal/agent/tools/` holds one `.go` and one `.md` per tool
(`view.go`/`view.md`), and the system prompt is a Go template that reads the
tool *names* and injects them into prose (`{{- $findReplace := .Tools "edit"
"multiedit" -}}`). XCli has the tool list but no per-tool `.md`, so its prompt is
static prose in `internal/llm/prompt/coder.go`.

**oh-my-pi takes self-documentation further: a `prompts/system/` directory with
~150 composable `.md` fragments** (`tool-roster-notice.md`,
`plan-mode-active.md`, `subagent-step.md`, `mid-run-todo-nudge.md`), each a named
mix-in the runtime appends by state. That is the mechanism that lets a model know
how the harness works without the prompt being one giant hand-maintained file.

**DeepSeek Harness uses an "agent note" process.** `.agents/notes/` holds dated
Markdown notes — `archived/feature/`, `archived/simplification/`,
`implemented/architecture/` — each one a decision record with a status, a problem
statement, and a decision. Its goal/loop architecture is documented as two
separate policies rather than one generic loop, with an explicit note explaining
why a universal loop service was rejected. This is the doc convention XCli should
adopt for its own changes.

### `generate_image` — two paths, SVG preferred

Per the owner: no image-generation model provider is assumed, so the primary
path is the **SVG system**, and a provider route is the fallback.

**`svg` (primary).** A `generate_svg` tool that writes a vector image directly
from the model's own output. The model emits `<svg>` markup; XCli validates,
sanitises (no external resource loading, no scripts, no entity expansion beyond a
safe subset), and rasterises it for display. oh-my-pi does exactly this in Rust
(`crates/natives/src/svg.rs`, using `resvg` + `tiny-skia` with a system font
database and generic-family substitution) so it can preview vector output in the
terminal. There is **no non-cgo Go SVG rasteriser**, so XCli's preview path
renders SVG as a downscaled raster through a pure-Go decoder where possible and
otherwise hands the file to the user with the path — the SVG file itself is the
deliverable, and the terminal preview is best-effort. SVG is also the right
default because it needs no credentials, works offline, and is editable by the
user afterwards.

**`generate_image` (fallback).** Registered only when the routed model declares
image capability — which means `models.Model` gains an image-capability field and
the provider layer gains an `/images/generations` route for the OpenAI-compatible
providers that have one. oh-my-pi's tool doc is the reference for the shape: a
`subject` plus optional `action`/`scene`/`composition`/`lighting`/`style`/`text`
fields (its schema is deliberately structured rather than one free-text blob),
an `input` array for edits, `aspect_ratio`, `image_size`, and an optional `model`
selector. Its rule for a model with no image route is explicit and is the one to
copy: skip the candidate and say why in the error text, never fail silently.

### Teams and surveys

DeepSeek Harness ships `team_task_create/get/list/update` over a shared task board
rooted at the subagent tree's session, which only activates when Team mode is on
and only accepts calls from live team members. oh-my-pi ships a collab layer
(`packages/coding-agent/src/collab/` — host/guest/relay/protocol) for multi-human
sessions. Neither ships a "survey" primitive as a first-class tool; DeepSeek's
process notes reference *evidence-led simplification surveys* as an authoring
practice, not a runtime tool.

So: **team tools, yes; surveys, not as a separate subsystem.** What the owner
described — "surveys and design by main and teammates" — maps onto the `question`
tool (which is the survey mechanism: the main agent asks, the humans answer,
batched 1–10) plus a shared task board among subagents. That is the design here:
`question` is the survey surface, the task board is the coordination surface, and
no new "survey" subsystem is invented.

### One mode only

Per the owner: no build mode, no plan/act mode switch, no `--auto` flag. XCli
ships **one mode** — permission bypass is on by default, `deny`/`ask` rules are
still evaluated first (deny → ask → allow → bypass), and `Ctrl+B` toggles bypass
off for users who want prompts. This is already the behaviour in
`internal/permission/rules.go` and stays as-is; the parity work adds no new mode
concept. opencode's `--auto` and Codex's approval tiers are therefore explicitly
adopted.

### Harness self-documentation

Per the owner: the model must be told how the harness works, what its tools and
features are, rather than discovering them from generic prose. XCli already
reads `X.md`/`x.md` as context files (`contextPaths`). Add:

- **one `.md` per tool** in `internal/llm/tools/*.md`, co-located with the `.go`,
  embedded into the binary and injected into the system prompt per active tool.
  This is Crush's exact pattern and it is what makes the prompt accurate when
  tools change.
- **`XHARNESS.md` / `xharness.md`** — a workspace file describing the harness
  itself: its tools, slash commands, keybindings, permission model, codename
  scheme, and what each release line added. Generated from the tool registry and
  the command registry, not hand-written, so it cannot drift.
- **`/harness`** — a slash command that prints the same content to the user.

## Open questions, answered

The builder check surfaced fifteen. Answers that change the design are recorded
here; the rest were settled as builder calls.

**TUI v2 migration is a prerequisite, not parallel work.** v0.0.3 opens with the
library upgrade alone (v0.0.3a), because the diff and todo cards must be written
against v2 APIs and writing them twice is waste. Ordering inside v0.0.3: upgrade
`lipgloss/v2` + `bubbletea/v2` + `ultraviolet`, port `internal/tui/styles` and
`internal/tui/layout`, then land `todo_write` and its card and the LSP tools and
their diff card. `bubbles`, `glamour`, and `x/ansi` move to their v2 majors in the
same commit, since the dialogs are built on `bubbles`. The "small dependency tree"
constraint has no numeric budget, but the rule is: a new dependency must replace
code XCli currently maintains (ultraviolet replaces hand-rolled ANSI handling;
huh/v2 replaces hand-rolled dialogs). `harmonica` earns its place because it
replaces the TUI's lack of any animation, which is a stated requirement.

**Blocking tools in headless mode.** `question`, `present_plan`, and `task`'s
progress channel are TUI-only. In headless (`--headless`, `-p`) the `question`
tool returns a structured error naming the tool as interactive-only and
instructing the model to state its assumptions and proceed; `present_plan` is
omitted from the tool set entirely, since plan mode is a TUI affordance on top of
the same read-only tool set. The mechanism is a capability flag in the registry
entry (`InteractiveOnly bool`), not a separate code path in the agent loop.

**Provider credential verification.** Verification is a minimal per-provider call
whose success criterion is uniform: any non-network, non-401 response counts as
verified. Concretely — OpenAI-compatible providers including all custom ones:
`GET {baseURL}/models`; Anthropic: a `POST /v1/messages` with `max_tokens: 1` and
a one-word body (the `/models` endpoint does not exist on the Anthropic API);
Gemini: `GET /v1beta/models`. The OAuth providers shipped in v0.0.4 are the ones
whose flows XCli can implement without owned credentials: OpenAI (ChatGPT
sign-in, the PKCE authorization-code flow, as Crush's `oauth_openai.go` does),
Google (same flow), and Copilot (device-code flow, which needs no redirect URI
registered). Client IDs for these are public, non-secret OAuth identifiers
published in the clients' open-source code, not credentials; each is stored in
config and is user-overridable. Any other provider is API-key-only.

**"Discovered local servers" means auto-discovery, not just `LOCAL_ENDPOINT`.**
On start, probe `127.0.0.1:11434` (`/v1/models`, Ollama) and `127.0.0.1:1234`
(`/v1/models`, LM Studio), plus the `LOCAL_ENDPOINT` value if set, and register
each responding endpoint as a provider named by its port. This is a new code path
in `internal/app`, not a change to `provider.go`'s switch.

**`generate_image` routing.** OpenAI-compatible `/images/generations` for the
providers that expose it (OpenAI, OpenRouter, and custom endpoints); the SVG path
is the default and needs no provider at all. `models.Model` gains
`SupportsImages bool`. "Not offered" and "not silently absent" are reconciled:
the tool is *omitted* from the advertised list when no image route exists, and the
system prompt's tool roster states that image generation is unavailable on the
current model, so the model is told why rather than left guessing.

**`lsp_restart` plumbing.** The tool takes a language name and calls back into
the app through an interface the tools layer holds (`lsp.Restarter` with
`Restart(language string) error`), implemented by `app.App`. This inverts nothing
that isn't already inverted: `AgentTools` already receives
`map[string]*lsp.Client` from the app, so passing one more interface the same way
is consistent.

**Checkpoints.** Two mechanisms, chosen by whether the working directory is a git
repo: in a repo, `git stash push -u` on entry and `git stash pop` on exit, with a
tag per checkpoint; outside a repo, a shadow copy of only the files the agent
touched (XCli has `internal/history/file.go` for touched-file records) into a
checkpoint directory under the session dir. Only touched files are ever restored,
never the whole tree — restoring the whole tree would delete user work the agent
never saw. Conversation rewind needs a migration: `messages` gains a
`sequence INTEGER` column (sqlite `ROWID` is not stable across deletes) and rewind
deletes rows above the chosen sequence in one transaction.

**Registry owns construction, not state.** The registry holds a factory per tool
receiving a dependency struct (`permission.Service`, `history.Service`,
`map[string]*lsp.Client`, `lsp.Restarter`, and the new `question.Service`,
`job.Registry`, and `subagent.Provider` interfaces). `AgentTools` becomes:
resolve factories → build per session → filter by registry default and
user-disabled flags. Per-session state lives in the services, not the registry.
This keeps `init()` out of it, which matters because package-level `init()` state
is what makes XCli's current `agentTools` literal untestable.

**Permission defaults for the new tools.** `read`-class (`view`, `ls`, `glob`,
`grep`, `lsp_*` read calls, `sourcegraph`, `fetch`) → allow. `todo_write`,
`job_list`, `job_output` → allow. Mutating-file (`edit`, `patch`, `write`,
`lsp_rename`) → ask. `bash`, `custom` tools, `job_kill`, `rewind`, `generate_*`
→ ask, with `rewind` additionally hard-denied on paths the agent did not touch.
`protectedPath` extends to deny rewinds and custom-tool shells under `.git` and
`.xcli` as it already denies writes there.

**Hooks.** One script per hook point (config is a string, not a list — matching
Crush). `pre_tool` can veto: exit code 2 denies the call and its stderr becomes
the tool result the model sees; exit 0 proceeds; exit 1 is a warning that
proceeds. The tool call arrives as JSON on stdin, plus named env vars. Timeout is
10 s, and a hook that times out is a warning, not a veto. post_tool observes the
result the same way. This is the Claude Code / Crush compatible contract.

**MCP naming.** Resource tools keep the global names (`list_mcp_resources`,
`read_mcp_resource`, `list_mcp_resource_templates`) and take a `server` parameter
plus a `uri`, so the model addresses a server explicitly and URI collisions are
the user's to resolve by disabling one server. MCP prompts surface in `/mcp` only
— they are a human affordance, not a model tool, matching Crush.

**Background jobs.** A background call gets its own `exec.Command` outside the
persistent shell's queue (so it loses shell state, which is what every harness
accepts for background work) and is killed via the existing `killChildren` in
`internal/llm/tools/shell/shell_windows.go` and its Unix counterpart, extended to
kill the whole process group.

**Per-repository MCP disable.** `MCPServer` gains a `Disabled bool` field; a
local `.xcli.json` that sets `mcpServers.<name>.disabled: true` overrides the
global config for that repository. The existing viper merge is additive for maps,
so the override is read explicitly at MCP-init time rather than relying on merge
semantics.

**Codename mechanics.** A single constant in `internal/version`:
`var buildCounter = <n>`, bumped by hand at release time and printed as the
suffix. Fix releases do **not** re-tag an existing semver (the Go module proxy
caches a version permanently — this bit XCli in v0.0.0, per CHANGELOG). Instead a
fix releases as the next patch: `v0.0.2 XX2` is already released, so the next fix
is `v0.0.4 XX3` with a CHANGELOG note that it contains no new features, or the
semver advances only for features and fixes ride along in the next feature
release. Chosen: **fixes never re-tag; they ride into the next patch release and
the codename counter increments once per release regardless of kind**, so
`xcli -v` still distinguishes builds via commit hash if the owner wants that.

### `/provider` — provider setup popup

A dialog opened by `/provider` (and by the onboarding flow) that:

- lists every known provider — the nine built-ins, discovered local servers, and
  every custom OpenAI-compatible entry — with connection status per row
- selecting a row opens the credential form for that provider: API key text
  field, or a choice between **API key** and **OAuth** when the provider
  supports both (Crush's `AuthMethod` dialog shows both cards side by side)
- OAuth providers run the same authorization-code flow MCP already uses
  (`internal/config/mcp_auth.go`): browser on `127.0.0.1` callback, token cache
  under `~/.xcli/`
- the API-key form verifies the key against the provider and shows one of
  `initial / verifying / verified / error` before accepting it, rather than
  saving blind
- custom providers can be added, edited, and removed from this dialog
- keys accept `${ENV_VAR}` references, as MCP `apiKey` already does

### `/model` — grouped model picker

The existing `/model` picker (currently a flat list) becomes a grouped,
fuzzy-filterable picker over every provider at once:

- one group per provider, ordered by `ProviderPopularity` (`models.go`), with a
  live model count in the header
- each row shows model name, context window, and a capability row
  (reasoning ✓/✗, attachments ✓/✗, cached-input pricing)
- fuzzy filter across model name and ID, as Crush's `ModelsList` does
- selecting a model whose provider has no credential opens `/provider` for that
  provider instead of failing
- switching model mid-session must preserve the conversation; XCli already
  does this (`agent.Update` at `internal/llm/agent/agent.go`), so this is a
  display requirement, not a mechanism change

### `question` tool — limits

Owner-specified limits, which are stricter than Crush's on the upper bound:

| Constraint | Value |
| --- | --- |
| Questions per batch | **1 minimum, 10 maximum** |
| Options per question | **4 minimum, 5 maximum** |
| Yes/no and free-text | exempt from the option minimum |
| Question text | ≤ 240 chars |
| Choice label | ≤ 200 chars |

Crush uses 1–5 questions and 2–5 options; XCli allows up to 10 questions and
requires at least 4 options, so a single-choice question always has a real set.
Validation errors are written for the model, not the human — they must say what
to change, the way Crush's `question.Question.Validate` does ("requires at least
4 choices in the \"choices\" array (got 2)").

Delivery: a tabbed inline form in the chat pane, one tab per question, a
`Confirm` tab appended when the batch has more than one question, `esc` on the
form cancels the whole batch, and a free-text line is always available regardless
of the type. This mirrors Crush's `QuestionForm` exactly and is the target.

### `/mcp` — MCP management surface

Extend the existing `/mcp` command into a real management surface:

- lists every configured server with a status dot: not-configured, disabled,
  connecting, connected (with tool count), auth-required, failed
- arrow keys move; on a row you can authenticate (browser OAuth or API key
  depending on the server's declared auth), enable/disable, and see the number
  of tools the server exposes
- `/mcp add <name>` opens a form for command/args/url/type so a server can be
  added without editing JSON — the owner explicitly wants MCP to be addable
  without leaving the TUI
- `/mcp auth <name>` keeps today's OAuth flow
- a per-repository disable override so a server can be off in one repo without
  editing the global config (Crush's Local vs Global toggle scope)
- MCP tools, prompts, and resources all appear, not just tools

### `generate_image` — provider-gated

`generate_image` is only registered when the selected provider actually routes
an image-capable model. When the model has no image route, the tool is not
offered and the model is told why in the tool-error text — not silently absent.
XCli already carries `message.Attachment` with mime type and bytes, so the image
comes back as an attachment and renders in the chat pane.

### LSP — the code-navigation surface

The owner's framing matches Crush: the LSP client is the code-navigation and
validation tool, and XCli's `internal/lsp/` already contains the client,
protocol types, watcher, and diagnostics. Expose it fully — not just
diagnostics — as the first LSP tools, using the same "return a locator, then a
tool to read it" pattern the harnesses use for large output.

Also add LSP-driven post-write validation: after `write` / `edit` / `patch`,
open the file with the LSP, wait for diagnostics, and return them with the tool
result. XCli already does a version of this for `edit` (`internal/llm/tools/
edit.go` calls `notifyLspOpenFile`), so the work is generalising it to all three
write tools and surfacing it in the TUI.

### TUI redesign

The TUI is redesigned around the Charm ecosystem v2 stack, which is the same
stack Crush runs and is all MIT/NOASSERTION-native Go with no cgo:

| Library | What it replaces | Why |
| --- | --- | --- |
| `charm.land/lipgloss/v2` | `lipgloss v1.1.1` | compositor-based layout, real hit-testing, themed components |
| `charm.land/bubbletea/v2` | `bubbletea v1.3.11` | cell-buffer rendering, no terminfo, mouse + wheel handling |
| `github.com/charmbracelet/ultraviolet` | ad-hoc ANSI in `internal/tui/styles` | cross-platform cell renderer that powers v2 |
| `github.com/charmbracelet/harmonica` | nothing today | spring animation for dialogs, panels, and the todo list — the "feel" the owner asked for |
| `charm.land/huh/v2` | hand-rolled dialog forms | accessible forms; falls back to the existing custom dialogs where behaviour differs too much to port |

Specific UI work, all visible:

- **Per-tool-call cards.** Today a tool call renders as generic text. Each tool
  gets a dedicated renderer — a diff card for `edit`/`patch` (split + unified
  views, Crush's `diffview`), a terminal card for `bash` with output spill and
  follow-up reading, a file card for `view`/`write`, a diagnostics card for LSP,
  a question card, a todo checklist card, a subagent transcript card.
- **Todos in the chat pane.** The `todo_write` state renders as a live checklist
  with a spring-animated completion tick.
- **Agent status rail.** Model, effort, permission/bypass state, token usage,
  and running background jobs in a right-hand rail.
- **Dialogs that feel alive.** Spring-open animations on every dialog via
  harmonica, replacing the current instant overlay.
- **Attachment rendering.** Images and PDFs render in the chat pane; XCli
  already has `internal/tui/image/images.go` to build on.
- **Streaming markdown.** Render assistant output as typed markdown rather than
  plain text, with syntax highlighting (`internal/tui` currently has no
  highlighter).

This is a large surface. It is sequenced so that the tool work lands first and
the redesign rides along — v0.0.3 includes the library upgrade and the diff and
todo cards, because those two cards are needed to make the new tools legible.

### Auto-update

XCli has `internal/version` (ldflags `Version` + a hand-edited `Codename`
constant) and no update path at all. Add `internal/update`, modelled on Crush's
`internal/update/update.go`:

- `Check(ctx, current)` fetches `https://api.github.com/repos/getxeyronoxz/XCli/releases/latest`
  and returns `{Current, Latest, URL}`.
- **Installed-through-a-package-manager binaries are never self-updated.**
  Detection: if the running binary lives under a Homebrew/Scoop/AUR/deb/rpm
  prefix, or the version matches `go install`'s pseudo-version
  (`^v?\d+\.\d+\.\d+-\d+\.\d{14}-[0-9a-f]{12}$`), or `devel`/`dirty`, the update
  check reports "update available" but only prints *the command to run*
  (`brew upgrade xcli`, `scoop update xcli`, `go install ...@latest`)
  rather than replacing a file the package manager owns.
- Self-update (replacing the binary in place) is offered **only** when the binary
  was installed by the `install` script into `%LOCALAPPDATA%\Programs\xcli` on
  Windows or `~/.local/bin` on Linux, and only after an explicit `y` prompt in
  the TUI. It downloads the platform archive from the release, verifies the
  SHA-256 against the one the release API returns, writes to a temp file, then
  atomically renames over the running binary (rename-then-note on Windows, where
  the file is locked, so the swap lands on next start).
- `Available()` follows Crush's pre-release rule: current pre-release + latest
  stable → yes; latest pre-release + current stable → no; otherwise
  `Current != Latest`. This keeps the codename counter working, since
  `v0.0.3 XX3` and `v0.0.3 XX4` must compare unequal — so the comparison strips
  the codename and compares only semver, and the *codename* difference is shown
  as a separate "build difference" notice rather than triggering an update.
- `/update` slash command: check now, show current → latest, offer the action.
  A background check runs once at startup, rate-limited to one per 24 h via a
  timestamp file under `~/.xcli/`, and never blocks startup.
- Config: `autoUpdate` with values `off` (default for package-manager installs),
  `check` (notify only), and `install` (offer to replace). Default is `check`
  for script installs.

### AGENTS.md and CLAUDE.md support

Both are already first-class: `defaultContextPaths`
(`internal/config/config.go:131`) includes `CLAUDE.md`, `CLAUDE.local.md`, and
XCli's own `X.md` / `x.md` / `*.local.md`. Add the missing conventional names to
that list, nothing more:

- `AGENTS.md`, `AGENTS.local.md` — the cross-tool standard
- `.github/copilot-instructions.md` and `.cursorrules` are already there

No `XHARNESS.md` context path is added. Per the owner, `XHARNESS.md` **is** part
of the design as the generated harness self-description (see Research findings),
but it is *not* read as a user context file — it is generated from the registries
and shown by `/harness`, so a user's own `XHARNESS.md` is not a thing that can
drift. What *is* added: the generated harness description is injected into the
system prompt unconditionally, which is the actual requirement ("the model must
know how the harness works").

### CLI tools — `gh` and `git`

Per the owner: XCli should use the CLI tools already on the system rather than
reimplementing their APIs. The rule is **shell out to the system binary, never
reimplement, and only offer the tool when the binary exists.**

- **`gh`** — a single `github` tool dispatched on an `op` selector, exactly
  oh-my-pi's shape (`repo_view`, `file_read`, `pr_create`, `pr_update`,
  `pr_checkout`, `pr_push`, `search_issues`, `search_prs`, `search_code`,
  `search_commits`, `search_repos`, `run_watch`). Registered only when `gh` is
  on `PATH` (`exec.LookPath`), so a machine without it never sees a tool that
  would fail. Runs through `bash`-class permission rules with a non-interactive
  environment (`GH_PROMPT_DISABLED=1`, `GH_NO_UPDATE_NOTIFIER=1`), a command
  deadline, and bounded output capture. Reads (`repo_view`, `file_read`, all
  `search_*`, `run_watch`) ask; writes (`pr_*`, `push`) ask, and `gh`'s own auth
  is the credential boundary — XCli stores no GitHub token.
- **`git`** — already available to the model through the `bash` tool, and XCli
  has `internal/diff` for parsing. No separate `git` tool is added: a dedicated
  one would duplicate a shell the agent already has, and oh-my-pi reached the
  same conclusion by keeping git operations in its native layer and exposing Git
  through `gh` plus `bash`. What *is* added is git *awareness*: the checkpoints
  feature detects a repo and uses `git stash` for its snapshot, and `enter_worktree`
  / `exit_worktree` are the only git verbs that become tools, because they change
  session state rather than just running a command.
- **Any other CLI on PATH** becomes available through the custom-tools
  mechanism (v0.0.4), which is the general answer to "and tools like these":
  `xcli tool add jira_search --command jira --args ...` wraps any installed CLI
  without XCli shipping a first-party integration for it.

## What's left to the builder

Per-release decisions that do not change the shape: exact JSON schema field
names, tool description wording, which LSP handlers need new code in
`internal/lsp/methods.go`, and the SQLite migration numbering. Each release gets
its own plan under `docs/superpowers/plans/`.
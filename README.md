# X (XCli)

A terminal-based AI coding assistant. The product is **X**, the CLI is **XCli**, the binary is **`xcli`**.

Supported platforms: **Linux** (Arch, Ubuntu and other distributions) and **Windows** (PowerShell and CMD).

## Install

### Linux

```bash
curl -fsSL https://raw.githubusercontent.com/getxeyronoxz/XCli/refs/heads/main/install | bash
```

`deb` and `rpm` packages are attached to every release. An AUR package (`xcli-bin`) is prepared and published once AUR credentials are added.

### Windows

```powershell
irm https://raw.githubusercontent.com/getxeyronoxz/XCli/refs/heads/main/install.ps1 | iex
```

Or download `install.ps1` first, then run it from PowerShell or from CMD:

```powershell
Invoke-WebRequest https://raw.githubusercontent.com/getxeyronoxz/XCli/refs/heads/main/install.ps1 -OutFile install.ps1
powershell -ExecutionPolicy Bypass -File .\install.ps1
```

The installer puts `xcli.exe` in `%LOCALAPPDATA%\Programs\xcli` and adds it to your user `PATH`. If your current terminal does not pick `xcli` up right away, open a new one.

### Go

```bash
go install github.com/getxeyronoxz/xcli@latest
```

Check the installed version:

```bash
xcli -v   # v0.0.3 XX3
```

## Run

```bash
xcli                              # interactive TUI
xcli -p "explain this repo"       # one-shot prompt, prints the answer
xcli -p "..." -f json             # JSON output
xcli --headless                   # JSONL stdin/stdout mode
xcli -c /path/to/project          # run in another directory
```

| Flag | Meaning |
| --- | --- |
| `-p, --prompt` | Run one prompt non-interactively |
| `-f, --output-format` | `text` or `json` |
| `-q, --quiet` | Hide the spinner in non-interactive mode |
| `-c, --cwd` | Working directory |
| `--headless` | JSONL mode: one JSON request per stdin line, one JSON event per stdout line |
| `-d, --debug` | Debug logging |
| `-v, --version` | Version (`v0.0.3 XX3`) |

Headless mode reads JSONL from stdin and emits JSON objects (`type`, `session_id`, optional `role`/`content`/`error`), ending with `{"type":"result"}`.

## Providers

Set the API key for the provider you use. Keys can also be set in `.xcli.json` under `providers.<provider>.apiKey`. Or type `/connect` in the TUI to pick a provider and paste its key — it is saved to `~/.xcli.json` and applied immediately, no restart needed.

| Provider | Env var | Notes |
| --- | --- | --- |
| Anthropic | `ANTHROPIC_API_KEY` | Claude models |
| OpenAI | `OPENAI_API_KEY` | GPT models |
| Google Gemini | `GEMINI_API_KEY` | Gemini models |
| Groq | `GROQ_API_KEY` | OpenAI-compatible endpoint |
| OpenRouter | `OPENROUTER_API_KEY` | OpenAI-compatible endpoint |
| NVIDIA | `NVIDIA_API_KEY` | `https://integrate.api.nvidia.com/v1` |
| Kilo | `KILO_API_KEY` | `https://ai-gateway.kilo.ai/api/v1` |
| Cline | `CLINE_API_KEY` | OpenAI-compatible endpoint |

Local models (LM Studio / Ollama-style servers) are discovered automatically when `LOCAL_ENDPOINT` is set.

### Custom providers

Any number of OpenAI-compatible endpoints can be added. Model IDs are fetched from `/models` automatically; list them manually with `models` if the endpoint does not expose them.

```json
{
  "customProviders": {
    "myprovider": {
      "name": "My Provider",
      "baseURL": "https://api.example.com/v1",
      "apiKey": "${MY_PROVIDER_API_KEY}",
      "headers": { "X-Title": "XCli" },
      "models": ["model-a", "model-b"]
    }
  }
}
```

Custom models appear in the picker as `custom.<name>.<model>`.

## Configuration

XCli reads, in order of increasing precedence:

- `$HOME/.xcli.json`
- `$XDG_CONFIG_HOME/xcli/.xcli.json`
- `./.xcli.json`

| Key | Meaning |
| --- | --- |
| `providers` | Per-provider `apiKey` / `disabled` |
| `customProviders` | User-defined OpenAI-compatible providers |
| `model` | Model ID used by the build agent (there is a single agent) |
| `maxTokens` | Maximum tokens per request |
| `reasoningEffort` | `low`, `medium` or `high` for models that support reasoning |
| `permissions` | `allow` / `ask` / `deny` tool rules (see below) |
| `mcpServers` | MCP server definitions |
| `env` | Extra environment variables set before providers start |
| `autoCompact` | Auto-summarize when the context window fills (default on) |
| `tui.theme` | Theme name |
| `customThemes` | Named color palettes shown in the theme picker |
| `statusline` | `{ "enabled": true, "format": "{model} / {effort}" }` — `{model}`, `{effort}`, `{theme}`, `{session}` |
| `contextPaths` | Files/directories loaded as project context (`X.md`/`x.md` included by default) |
| `shell` | Shell used by the bash tool (defaults to PowerShell or CMD on Windows, `$SHELL` on Linux) |
| `lsp` | Language servers to start |

### Keybindings

Keybindings live in `~/.config/xcli/cli.json` (or `$XDG_CONFIG_HOME/xcli/cli.json`), separate from `.xcli.json`. `XCLI_CLI_CONFIG_CONTENT` can inject the same JSON inline.

```json
{
  "keybinds": {
    "quit": ["ctrl+c"],
    "models": ["ctrl+o"],
    "thinking": "ctrl+r",
    "bypass": "ctrl+b"
  }
}
```

IDs: `quit`, `help`, `switch_session`, `commands`, `filepicker`, `models`, `thinking`, `bypass`, `switch_theme`, `logs`.

## Permissions

`Ctrl+B` toggles permission bypass. **Bypass is on by default** and only skips prompts — rules are evaluated first, in this order: **deny → ask → allow → bypass**.

```json
{
  "permissions": {
    "allow": ["Bash(go test *)", "Read(./src/**)"],
    "ask": ["Bash(git commit *)"],
    "deny": ["Bash(git push *)", "Read(./.env)"]
  }
}
```

- `deny` always blocks, even with bypass on.
- `ask` always prompts, even with bypass on.
- `allow` auto-approves matching calls.
- Writes to `.git/` and `.xcli/` are blocked by default.

Rules are `Tool` or `Tool(specifier)` with `*` wildcards. Bash rules match command text (compound commands are checked part by part), file rules match paths, `WebFetch(domain:example.com)` matches a URL host, MCP rules match `mcp__<server>__<tool>`. `/permissions` prints the active counts and bypass state.

## Slash commands

| Command | Meaning |
| --- | --- |
| `/connect [provider]` | Provider setup: pick a provider, paste its API key (aliases: `/provider`, `/login`) |
| `/init` | Generate a project context file |
| `/loop [interval] [prompt]` | Re-run a prompt on an interval (default `1m`) |
| `/goal [condition\|clear]` | Keep working until the condition is met |
| `/compact` | Summarize the session into a new one |
| `/new`, `/clear` | Start a fresh session |
| `/model [id]` | Show the model picker or switch model |
| `/effort [level]` | Show or set reasoning effort (`off`, `low`, `medium`, `high`) |
| `/status` | Model, effort, bypass, loop and goal state |
| `/permissions` | Permission rule counts and bypass state |
| `/mcp [auth <name>]` | List MCP servers or sign in with browser OAuth |
| `/help` | Command list |

## Keybindings (defaults)

| Key | Action |
| --- | --- |
| `ctrl+c` | Quit |
| `ctrl+s` | Switch session |
| `ctrl+k` | Commands |
| `ctrl+f` | File picker |
| `ctrl+o` | Model picker |
| `ctrl+r` | Cycle thinking effort |
| `ctrl+b` | Toggle permission bypass |
| `ctrl+t` | Switch theme |
| `ctrl+l` | Logs |

## MCP

```json
{
  "mcpServers": {
    "local": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-filesystem", "/tmp"]
    },
    "remote": {
      "type": "sse",
      "url": "https://mcp.example.com/sse",
      "apiKey": "${MCP_API_KEY}"
    },
    "oauth": {
      "type": "sse",
      "url": "https://mcp.example.com/sse",
      "oauth": {
        "clientId": "...",
        "clientSecret": "...",
        "authUrl": "https://mcp.example.com/authorize",
        "tokenUrl": "https://mcp.example.com/token",
        "scopes": ["read"]
      }
    }
  }
}
```

- `apiKey` accepts `${ENV_VAR}` references.
- OAuth servers use the authorization-code flow with a `127.0.0.1` callback; run `/mcp auth <name>` to sign in through the browser. Tokens are cached in `~/.xcli/mcp-tokens.json`.

## Development

```bash
git clone https://github.com/getxeyronoxz/XCli.git
cd XCli
go build ./...
go test ./...
go run .            # run from source
```

Requires Go 1.27.4 or newer.

## Changelog

Every change is listed in [CHANGELOG.md](CHANGELOG.md). Fixes are folded into
the current version, the version number only changes when a release line
brings new features. Each release line has a codename: `0.0.x` is `XX3`,
`0.1.x` is `XX4`, and so on.

## License

MIT — see [LICENSE](LICENSE). Original project: [opencode-ai/opencode](https://github.com/opencode-ai/opencode) (MIT, Kujtim Hoxha).

package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/getxeyronoxz/xcli/internal/config"
	"github.com/getxeyronoxz/xcli/internal/llm/models"
	"github.com/getxeyronoxz/xcli/internal/session"
	"github.com/getxeyronoxz/xcli/internal/tui/components/chat"
	"github.com/getxeyronoxz/xcli/internal/tui/components/dialog"
	"github.com/getxeyronoxz/xcli/internal/tui/util"
)

const slashHelp = "/connect [provider] /init /loop [interval] [prompt] /goal [condition|clear] /compact /new|/clear /model [id] /effort [level] /status /permissions /mcp [auth <name>] /help"

// handleSlash runs a command typed at the start of the editor input.
func (a *appModel) handleSlash(text string) (tea.Model, tea.Cmd) {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return a, nil
	}
	name := strings.ToLower(strings.TrimPrefix(fields[0], "/"))
	args := strings.TrimSpace(strings.TrimPrefix(text, fields[0]))

	switch name {
	case "help":
		return a, util.ReportInfo("Commands: " + slashHelp)

	case "init":
		cmd, ok := a.findCommand("init")
		if !ok {
			return a, util.ReportWarn("init command not available")
		}
		return a, cmd.Handler(cmd)

	case "compact":
		return a, util.CmdHandler(startCompactSessionMsg{})

	case "new", "clear", "reset":
		return a.clearSession()

	case "connect", "provider", "login":
		// First-run setup (and re-connect): pick a provider, paste its API
		// key, save applies live. Optional arg pre-selects the provider.
		return a, util.CmdHandler(dialog.ShowConnectDialogMsg{Provider: strings.TrimSpace(args)})

	case "model":
		return a.slashModel(args)

	case "effort":
		return a.slashEffort(args)

	case "status":
		return a.slashStatus()

	case "permissions":
		rules := config.Get().Permissions
		return a, util.ReportInfo(fmt.Sprintf("Permissions: allow=%d ask=%d deny=%d (bypass=%t)", len(rules.Allow), len(rules.Ask), len(rules.Deny), a.app.Permissions.IsBypass()))

	case "mcp":
		fields := strings.Fields(args)
		if len(fields) > 0 && strings.EqualFold(fields[0], "auth") {
			if len(fields) < 2 {
				return a, util.ReportWarn("Usage: /mcp auth <server-name>")
			}
			name := fields[1]
			server, ok := config.Get().MCPServers[name]
			if !ok {
				return a, util.ReportWarn("MCP server not found: " + name)
			}
			if err := config.MCPSignIn(name, server); err != nil {
				return a, util.ReportError(err)
			}
			return a, util.ReportInfo("Signed in to MCP server " + name)
		}
		count := len(config.Get().MCPServers)
		return a, util.ReportInfo(fmt.Sprintf("MCP servers configured: %d (use /mcp auth <name> to sign in)", count))

	case "loop":
		return a.slashLoop(args)

	case "goal":
		return a.slashGoal(args)

	default:
		return a, util.ReportWarn("Unknown command: /" + name + "  |  " + slashHelp)
	}
}

func (a *appModel) clearSession() (tea.Model, tea.Cmd) {
	if a.loopCancel != nil {
		a.loopCancel()
		a.loopCancel = nil
	}
	a.loopPrompt = ""
	a.goal = ""
	a.goalCheckPending = false
	a.selectedSession = session.Session{}
	return a, util.CmdHandler(chat.SessionClearedMsg{})
}

func (a *appModel) slashModel(args string) (tea.Model, tea.Cmd) {
	if args == "" {
		a.showModelDialog = true
		return a, nil
	}
	needle := strings.ToLower(args)
	var foundID models.ModelID
	var foundName string
	for id, model := range models.SupportedModels {
		if strings.ToLower(string(id)) == needle {
			foundID, foundName = id, model.Name
			break
		}
		if strings.Contains(strings.ToLower(string(id)), needle) {
			foundID, foundName = id, model.Name
		}
	}
	if foundID == "" {
		return a, util.ReportWarn("Model not found: " + args)
	}
	if _, err := a.app.Agent.Update(foundID); err != nil {
		return a, util.ReportError(err)
	}
	return a, util.ReportInfo("Model changed to " + foundName)
}

// handleConnectSubmit persists a /connect key and applies it live: save to
// config, then switch the agent to the provider's default model. The dialog
// always closes; failures are reported in the status bar with the key saved
// state explained (a failed model switch leaves the previous model active).
func (a appModel) handleConnectSubmit(msg dialog.ConnectKeySubmittedMsg) (tea.Model, tea.Cmd) {
	a.showConnectDialog = false

	if err := config.SetProviderAPIKey(msg.Provider, msg.APIKey); err != nil {
		return a, util.ReportError(fmt.Errorf("saving key for %s: %w", msg.Provider, err))
	}

	modelID, ok := config.DefaultModelIDForProvider(msg.Provider)
	if !ok {
		return a, util.ReportInfo(fmt.Sprintf("Key saved for %s — pick a model with /model", msg.Provider))
	}
	model, err := a.app.Agent.Update(modelID)
	if err != nil {
		return a, util.ReportError(fmt.Errorf("key saved for %s, but model switch failed: %w", msg.Provider, err))
	}
	return a, util.ReportInfo(fmt.Sprintf("Connected to %s — model: %s", msg.Provider, model.Name))
}

func (a *appModel) slashEffort(args string) (tea.Model, tea.Cmd) {
	if args == "" {
		effort := config.Get().ReasoningEffort
		if effort == "" {
			effort = "off"
		}
		return a, util.ReportInfo("Thinking effort: " + effort)
	}
	effort := strings.ToLower(args)
	if effort == "off" || effort == "none" || effort == "0" {
		effort = ""
	}
	if effort != "" && effort != "low" && effort != "medium" && effort != "high" {
		return a, util.ReportWarn("Effort must be off, low, medium or high")
	}
	if err := a.app.Agent.SetReasoningEffort(effort); err != nil {
		return a, util.ReportError(err)
	}
	label := effort
	if label == "" {
		label = "off"
	}
	return a, util.ReportInfo("Thinking effort: " + label)
}

func (a *appModel) slashStatus() (tea.Model, tea.Cmd) {
	cfg := config.Get()
	model := a.app.Agent.Model()
	effort := cfg.ReasoningEffort
	if effort == "" {
		effort = "off"
	}
	loop := "off"
	if a.loopPrompt != "" {
		loop = a.loopInterval.String()
	}
	goal := "none"
	if a.goal != "" {
		goal = a.goal
	}
	status := fmt.Sprintf("Model: %s | Effort: %s | Bypass: %t | Loop: %s | Goal: %s", model.Name, effort, a.app.Permissions.IsBypass(), loop, goal)
	return a, util.ReportInfo(status)
}

func (a *appModel) slashLoop(args string) (tea.Model, tea.Cmd) {
	if args == "" || strings.EqualFold(args, "stop") || strings.EqualFold(args, "off") || strings.EqualFold(args, "cancel") {
		if a.loopCancel != nil {
			a.loopCancel()
			a.loopCancel = nil
		}
		a.loopPrompt = ""
		return a, util.ReportInfo("Loop stopped")
	}

	interval := time.Minute
	prompt := args
	fields := strings.Fields(args)
	if len(fields) > 1 {
		if duration, err := time.ParseDuration(fields[0]); err == nil && duration >= time.Second {
			interval = duration
			prompt = strings.TrimSpace(strings.TrimPrefix(args, fields[0]))
		}
	}
	if prompt == "" {
		prompt = "Continue the current task and report progress."
	}

	if a.loopCancel != nil {
		a.loopCancel()
	}
	_, cancel := context.WithCancel(context.Background())
	a.loopCancel = cancel
	a.loopInterval = interval
	a.loopPrompt = prompt

	return a, tea.Batch(
		util.CmdHandler(chat.SendMsg{Text: prompt}),
		tea.Tick(interval, func(time.Time) tea.Msg { return loopTickMsg{} }),
		util.ReportInfo(fmt.Sprintf("Loop every %s: %s", interval, prompt)),
	)
}

func (a *appModel) slashGoal(args string) (tea.Model, tea.Cmd) {
	if args == "" {
		if a.goal == "" {
			return a, util.ReportInfo("No goal set")
		}
		return a, util.ReportInfo("Goal: " + a.goal)
	}
	clearWords := map[string]bool{"clear": true, "stop": true, "off": true, "reset": true, "none": true, "cancel": true}
	if clearWords[strings.ToLower(args)] {
		a.goal = ""
		a.goalCheckPending = false
		return a, util.ReportInfo("Goal cleared")
	}

	a.goal = args
	a.goalCheckPending = false
	return a, tea.Batch(
		util.CmdHandler(chat.SendMsg{Text: "Goal: " + args + "\nWork until this condition is met. When it is met, reply exactly GOAL_MET."}),
		util.ReportInfo("Goal set: "+args),
	)
}

package dialog

import (
	"cmp"
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/getxeyronoxz/xcli/internal/config"
	"github.com/getxeyronoxz/xcli/internal/llm/models"
	"github.com/getxeyronoxz/xcli/internal/tui/layout"
	"github.com/getxeyronoxz/xcli/internal/tui/styles"
	"github.com/getxeyronoxz/xcli/internal/tui/theme"
	"github.com/getxeyronoxz/xcli/internal/tui/util"
)

// ShowConnectDialogMsg opens the provider-setup dialog, optionally jumping
// straight to key entry for the named provider (id or display name).
type ShowConnectDialogMsg struct {
	Provider string
}

// ConnectCloseMsg closes the connect dialog without changes.
type ConnectCloseMsg struct{}

// ConnectKeySubmittedMsg carries a submitted provider + API key to the app
// model, which persists it and applies the default model.
type ConnectKeySubmittedMsg struct {
	Provider models.ModelProvider
	APIKey   string
}

type connectProvider struct {
	ID         models.ModelProvider
	Name       string
	Configured bool
}

type connectMode int

const (
	connectModeList connectMode = iota
	connectModeKey
)

const connectDialogWidth = 52

// ConnectDialog is the /connect provider-setup dialog: pick a provider,
// paste its API key, done. The app model owns persistence and model
// switching; this component only collects the selection and key.
type ConnectDialog interface {
	tea.Model
	layout.Bindings
	ViewString() string
}

type connectDialogCmp struct {
	providers []connectProvider
	mode      connectMode
	selected  int
	input     textinput.Model
	errMsg    string
}

type connectKeyMap struct {
	Up     key.Binding
	Down   key.Binding
	Enter  key.Binding
	Escape key.Binding
}

var connectKeys = connectKeyMap{
	Up:     key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑", "previous provider")),
	Down:   key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓", "next provider")),
	Enter:  key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "continue")),
	Escape: key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back/close")),
}

func NewConnectDialogCmp() ConnectDialog {
	ti := textinput.New()
	ti.EchoMode = textinput.EchoPassword
	ti.CharLimit = 512
	ti.Placeholder = "paste API key"
	ti.SetWidth(44)

	return &connectDialogCmp{
		providers: connectProviders(),
		mode:      connectModeList,
		input:     ti,
	}
}

func (c *connectDialogCmp) Init() tea.Cmd {
	c.providers = connectProviders()
	if c.selected >= len(c.providers) {
		c.selected = max(0, len(c.providers)-1)
	}
	return nil
}

func (c *connectDialogCmp) enterKeyMode() tea.Cmd {
	c.mode = connectModeKey
	c.errMsg = ""
	c.input.Reset()
	return c.input.Focus()
}

func (c *connectDialogCmp) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case ShowConnectDialogMsg:
		c.providers = connectProviders()
		c.mode = connectModeList
		c.selected = 0
		c.errMsg = ""
		if msg.Provider != "" {
			for i, p := range c.providers {
				if strings.EqualFold(string(p.ID), msg.Provider) || strings.EqualFold(p.Name, msg.Provider) {
					c.selected = i
					return c, c.enterKeyMode()
				}
			}
		}
		return c, nil

	case tea.WindowSizeMsg:
		if msg.Width > 12 {
			c.input.SetWidth(min(44, msg.Width-8))
		}
		return c, nil

	case tea.KeyPressMsg:
		if c.mode == connectModeKey {
			switch {
			case key.Matches(msg, connectKeys.Escape):
				c.mode = connectModeList
				c.errMsg = ""
				c.input.Reset()
				c.input.Blur()
				return c, nil
			case key.Matches(msg, connectKeys.Enter):
				keyText := strings.TrimSpace(c.input.Value())
				if keyText == "" {
					c.errMsg = "API key is empty — paste a key or press esc"
					return c, nil
				}
				if len(c.providers) == 0 {
					return c, nil
				}
				provider := c.providers[c.selected].ID
				c.input.Reset()
				return c, util.CmdHandler(ConnectKeySubmittedMsg{Provider: provider, APIKey: keyText})
			default:
				var cmd tea.Cmd
				c.input, cmd = c.input.Update(msg)
				return c, cmd
			}
		}

		switch {
		case key.Matches(msg, connectKeys.Up):
			if c.selected > 0 {
				c.selected--
			}
		case key.Matches(msg, connectKeys.Down):
			if c.selected < len(c.providers)-1 {
				c.selected++
			}
		case key.Matches(msg, connectKeys.Enter):
			if len(c.providers) > 0 {
				return c, c.enterKeyMode()
			}
		case key.Matches(msg, connectKeys.Escape):
			return c, util.CmdHandler(ConnectCloseMsg{})
		}
	}
	return c, nil
}

func (c *connectDialogCmp) ViewString() string {
	t := theme.CurrentTheme()
	baseStyle := styles.BaseStyle()

	var lines []string
	if c.mode == connectModeKey && len(c.providers) > 0 {
		p := c.providers[c.selected]
		lines = append(lines,
			baseStyle.Foreground(t.Primary()).Bold(true).Render("Connect "+p.Name),
			"",
			baseStyle.Render("API key for "+string(p.ID)+":"),
			c.input.View(),
		)
		if c.errMsg != "" {
			lines = append(lines, baseStyle.Foreground(t.Error()).Render(c.errMsg))
		}
		lines = append(lines,
			"",
			baseStyle.Foreground(t.TextMuted()).Render("enter save · esc back — stored in ~/.xcli.json, never printed"),
		)
	} else {
		lines = append(lines,
			baseStyle.Foreground(t.Primary()).Bold(true).Render("Connect a provider"),
			baseStyle.Foreground(t.TextMuted()).Render("Select a provider, then paste its API key."),
			"",
		)
		if len(c.providers) == 0 {
			lines = append(lines, baseStyle.Render("No providers available."))
		}
		for i, p := range c.providers {
			row := "  " + p.Name
			if p.Configured {
				row += "  ● configured"
			}
			row += "  (" + string(p.ID) + ")"
			style := baseStyle.Width(connectDialogWidth)
			if i == c.selected {
				style = style.Background(t.Primary()).Foreground(t.Background()).Bold(true)
				row = "▸ " + strings.TrimPrefix(row, "  ")
			}
			lines = append(lines, style.Render(row))
		}
		lines = append(lines,
			"",
			baseStyle.Foreground(t.TextMuted()).Render("↑↓ select · enter continue · esc close"),
		)
	}

	content := lipgloss.JoinVertical(lipgloss.Left, lines...)
	return baseStyle.Padding(1, 2).
		Border(lipgloss.RoundedBorder()).
		BorderBackground(t.Background()).
		BorderForeground(t.TextMuted()).
		Width(lipgloss.Width(content) + 4).
		Render(content)
}

func (c *connectDialogCmp) View() tea.View {
	return tea.NewView(c.ViewString())
}

func (c *connectDialogCmp) BindingKeys() []key.Binding {
	return layout.KeyMapToSlice(connectKeys)
}

// connectProviders lists every usable provider: built-ins in popularity
// order, then custom providers by name. Configured means a key is stored.
func connectProviders() []connectProvider {
	cfg := config.Get()

	ids := make([]models.ModelProvider, 0, len(models.ProviderPopularity))
	for id := range models.ProviderPopularity {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b models.ModelProvider) int {
		return cmp.Compare(models.ProviderPopularity[a], models.ProviderPopularity[b])
	})

	var out []connectProvider
	seen := make(map[models.ModelProvider]bool)
	for _, id := range ids {
		seen[id] = true
		out = append(out, connectProvider{
			ID:         id,
			Name:       providerDisplayName(id, cfg),
			Configured: providerConfigured(id, cfg),
		})
	}

	if cfg != nil {
		names := make([]string, 0, len(cfg.CustomProviders))
		for name := range cfg.CustomProviders {
			names = append(names, name)
		}
		slices.Sort(names)
		for _, name := range names {
			id := models.ModelProvider("custom." + name)
			if seen[id] {
				continue
			}
			out = append(out, connectProvider{
				ID:         id,
				Name:       providerDisplayName(id, cfg),
				Configured: providerConfigured(id, cfg),
			})
		}
	}
	return out
}

func providerConfigured(id models.ModelProvider, cfg *config.Config) bool {
	if cfg == nil {
		return false
	}
	p, ok := cfg.Providers[id]
	return ok && p.APIKey != "" && !p.Disabled
}

func providerDisplayName(id models.ModelProvider, cfg *config.Config) string {
	if cfg != nil && strings.HasPrefix(string(id), "custom.") {
		if custom, ok := cfg.CustomProviders[strings.TrimPrefix(string(id), "custom.")]; ok && custom.Name != "" {
			return custom.Name
		}
	}
	s := string(id)
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// Package config manages application configuration from various sources.
package config

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/getxeyronoxz/xcli/internal/llm/models"
	"github.com/getxeyronoxz/xcli/internal/logging"
	"github.com/spf13/viper"
)

// MCPType defines the type of MCP (Model Control Protocol) server.
type MCPType string

// Supported MCP types
const (
	MCPStdio MCPType = "stdio"
	MCPSse   MCPType = "sse"
)

// MCPServer defines the configuration for a Model Control Protocol server.
type MCPServer struct {
	Command string            `json:"command"`
	Env     []string          `json:"env"`
	Args    []string          `json:"args"`
	Type    MCPType           `json:"type"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
	APIKey  string            `json:"apiKey,omitempty"`
	OAuth   *MCPOAuth         `json:"oauth,omitempty"`
}

// Provider defines configuration for an LLM provider.
type Provider struct {
	APIKey   string `json:"apiKey"`
	Disabled bool   `json:"disabled"`
}

// CustomProvider describes a user-defined OpenAI-compatible provider.
type CustomProvider struct {
	Name     string            `json:"name,omitempty"`
	BaseURL  string            `json:"baseURL"`
	APIKey   string            `json:"apiKey,omitempty"`
	Models   []string          `json:"models,omitempty"`
	Headers  map[string]string `json:"headers,omitempty"`
	Disabled bool              `json:"disabled,omitempty"`
}

// Data defines storage configuration.
type Data struct {
	Directory string `json:"directory,omitempty"`
}

// LSPConfig defines configuration for Language Server Protocol integration.
type LSPConfig struct {
	Disabled bool     `json:"enabled"`
	Command  string   `json:"command"`
	Args     []string `json:"args"`
	Options  any      `json:"options"`
}

// TUIConfig defines the configuration for the Terminal User Interface.
type TUIConfig struct {
	Theme string `json:"theme,omitempty"`
}

// ShellConfig defines the configuration for the shell used by the bash tool.
type ShellConfig struct {
	Path string   `json:"path,omitempty"`
	Args []string `json:"args,omitempty"`
}

// FormatterConfig defines an optional formatter command for agents to use.
type FormatterConfig struct {
	Command string `json:"command,omitempty"`
	Enabled bool   `json:"enabled,omitempty"`
}

// StatuslineConfig controls the optional custom status line.
type StatuslineConfig struct {
	Enabled bool   `json:"enabled,omitempty"`
	Format  string `json:"format,omitempty"`
}

// Permissions holds Claude-style allow/ask/deny tool rules.
type Permissions struct {
	Allow []string `json:"allow,omitempty"`
	Ask   []string `json:"ask,omitempty"`
	Deny  []string `json:"deny,omitempty"`
}

// Config is the main configuration structure for the application.
type Config struct {
	Data            Data                              `json:"data"`
	WorkingDir      string                            `json:"wd,omitempty"`
	MCPServers      map[string]MCPServer              `json:"mcpServers,omitempty"`
	Providers       map[models.ModelProvider]Provider `json:"providers,omitempty"`
	CustomProviders map[string]CustomProvider         `json:"customProviders,omitempty"`
	LSP             map[string]LSPConfig              `json:"lsp,omitempty"`
	Debug           bool                              `json:"debug,omitempty"`
	DebugLSP        bool                              `json:"debugLSP,omitempty"`
	ContextPaths    []string                          `json:"contextPaths,omitempty"`
	TUI             TUIConfig                         `json:"tui"`
	Shell           ShellConfig                       `json:"shell,omitempty"`
	AutoCompact     bool                              `json:"autoCompact,omitempty"`
	Env             map[string]string                 `json:"env,omitempty"`
	Model           string                            `json:"model,omitempty"`
	MaxTokens       int64                             `json:"maxTokens,omitempty"`
	ReasoningEffort string                            `json:"reasoningEffort,omitempty"`
	Formatter       FormatterConfig                   `json:"formatter,omitempty"`
	OutputStyle     string                            `json:"outputStyle,omitempty"`
	Statusline      StatuslineConfig                  `json:"statusline,omitempty"`
	Permissions     Permissions                       `json:"permissions,omitempty"`
	CustomThemes    map[string]map[string]any         `json:"customThemes,omitempty"`
}

// Application constants
const (
	defaultDataDirectory = ".xcli"
	defaultLogLevel      = "info"
	appName              = "xcli"

	MaxTokensFallbackDefault = 4096
)

var defaultContextPaths = []string{
	".github/copilot-instructions.md",
	".cursorrules",
	".cursor/rules/",
	"CLAUDE.md",
	"CLAUDE.local.md",
	"x.md",
	"x.local.md",
	"X.md",
	"X.local.md",
}

// Global configuration instance
var cfg *Config

// Load initializes the configuration from environment variables and config files.
// If debug is true, debug mode is enabled and log level is set to debug.
// It returns an error if configuration loading fails.
func Load(workingDir string, debug bool) (*Config, error) {
	if cfg != nil {
		return cfg, nil
	}

	cfg = &Config{
		WorkingDir: workingDir,
		MCPServers: make(map[string]MCPServer),
		Providers:  make(map[models.ModelProvider]Provider),
		LSP:        make(map[string]LSPConfig),
	}

	configureViper()
	setDefaults(debug)

	// Read global config
	if err := readConfig(viper.ReadInConfig()); err != nil {
		return cfg, err
	}

	// Load and merge local config
	mergeLocalConfig(workingDir)

	applyEnv()

	setProviderDefaults()

	// Apply configuration to the struct
	if err := viper.Unmarshal(cfg); err != nil {
		return cfg, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	applyDefaultValues()
	registerCustomProviders()
	applyUserDefaults()
	defaultLevel := slog.LevelInfo
	if cfg.Debug {
		defaultLevel = slog.LevelDebug
	}
	if os.Getenv("XCLI_DEV_DEBUG") == "true" {
		loggingFile := fmt.Sprintf("%s/%s", cfg.Data.Directory, "debug.log")
		messagesPath := fmt.Sprintf("%s/%s", cfg.Data.Directory, "messages")

		// if file does not exist create it
		if _, err := os.Stat(loggingFile); os.IsNotExist(err) {
			if err := os.MkdirAll(cfg.Data.Directory, 0o755); err != nil {
				return cfg, fmt.Errorf("failed to create directory: %w", err)
			}
			if _, err := os.Create(loggingFile); err != nil {
				return cfg, fmt.Errorf("failed to create log file: %w", err)
			}
		}

		if _, err := os.Stat(messagesPath); os.IsNotExist(err) {
			if err := os.MkdirAll(messagesPath, 0o756); err != nil {
				return cfg, fmt.Errorf("failed to create directory: %w", err)
			}
		}
		logging.MessageDir = messagesPath

		sloggingFileWriter, err := os.OpenFile(loggingFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o666)
		if err != nil {
			return cfg, fmt.Errorf("failed to open log file: %w", err)
		}
		// Configure logger
		logger := slog.New(slog.NewTextHandler(sloggingFileWriter, &slog.HandlerOptions{
			Level: defaultLevel,
		}))
		slog.SetDefault(logger)
	} else {
		// Configure logger
		logger := slog.New(slog.NewTextHandler(logging.NewWriter(), &slog.HandlerOptions{
			Level: defaultLevel,
		}))
		slog.SetDefault(logger)
	}

	// Validate configuration
	if err := Validate(); err != nil {
		return cfg, fmt.Errorf("config validation failed: %w", err)
	}

	return cfg, nil
}

// applyEnv sets extra environment variables from config before provider defaults run.
func applyEnv() {
	for key, value := range viper.GetStringMapString("env") {
		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, value)
		}
	}
}

// applyUserDefaults applies top-level model defaults from config.
func applyUserDefaults() {
	if cfg == nil {
		return
	}
	if cfg.Model != "" && !viper.InConfig("model") {
		if modelInfo, exists := models.SupportedModels[models.ModelID(cfg.Model)]; exists {
			cfg.Model = string(modelInfo.ID)
			if modelInfo.DefaultMaxTokens > 0 && cfg.MaxTokens <= 0 {
				cfg.MaxTokens = modelInfo.DefaultMaxTokens
			}
		}
	}
}

// registerCustomProviders makes user-defined OpenAI-compatible providers available
// to the model picker and the provider factory.
func registerCustomProviders() {
	for name, custom := range cfg.CustomProviders {
		if custom.BaseURL == "" {
			continue
		}
		id := models.ModelProvider("custom." + name)
		modelIDs := custom.Models
		if len(modelIDs) == 0 {
			modelIDs = models.FetchOpenAIModels(custom.BaseURL, custom.APIKey)
		}
		models.RegisterCustomProvider(id, custom.Name, custom.BaseURL, custom.Headers, modelIDs)
		if _, ok := cfg.Providers[id]; !ok {
			cfg.Providers[id] = Provider{APIKey: custom.APIKey, Disabled: custom.Disabled}
		}
	}
}

// configureViper sets up viper's configuration paths and environment variables.
func configureViper() {
	viper.SetConfigName(fmt.Sprintf(".%s", appName))
	viper.SetConfigType("json")
	viper.AddConfigPath("$HOME")
	viper.AddConfigPath(fmt.Sprintf("$XDG_CONFIG_HOME/%s", appName))
	viper.AddConfigPath(fmt.Sprintf("$HOME/.config/%s", appName))
	viper.SetEnvPrefix(strings.ToUpper(appName))
	viper.AutomaticEnv()
}

// setDefaults configures default values for configuration options.
func setDefaults(debug bool) {
	viper.SetDefault("data.directory", defaultDataDirectory)
	viper.SetDefault("contextPaths", defaultContextPaths)
	viper.SetDefault("tui.theme", "xcli")
	viper.SetDefault("autoCompact", true)

	// Set default shell from environment or fallback to the platform shell
	viper.SetDefault("shell.path", defaultShellPath())
	viper.SetDefault("shell.args", defaultShellArgs())

	if debug {
		viper.SetDefault("debug", true)
		viper.Set("log.level", "debug")
	} else {
		viper.SetDefault("debug", false)
		viper.SetDefault("log.level", defaultLogLevel)
	}
}

// setProviderDefaults configures LLM provider defaults based on provider provided by
// environment variables and configuration file.
func setProviderDefaults() {
	// Set all API keys we can find in the environment
	// Note: Viper does not default if the json apiKey is ""
	if apiKey := os.Getenv("ANTHROPIC_API_KEY"); apiKey != "" {
		viper.SetDefault("providers.anthropic.apiKey", apiKey)
	}
	if apiKey := os.Getenv("OPENAI_API_KEY"); apiKey != "" {
		viper.SetDefault("providers.openai.apiKey", apiKey)
	}
	if apiKey := os.Getenv("GEMINI_API_KEY"); apiKey != "" {
		viper.SetDefault("providers.gemini.apiKey", apiKey)
	}
	if apiKey := os.Getenv("GROQ_API_KEY"); apiKey != "" {
		viper.SetDefault("providers.groq.apiKey", apiKey)
	}
	if apiKey := os.Getenv("OPENROUTER_API_KEY"); apiKey != "" {
		viper.SetDefault("providers.openrouter.apiKey", apiKey)
	}
	if apiKey := os.Getenv("NVIDIA_API_KEY"); apiKey != "" {
		viper.SetDefault("providers.nvidia.apiKey", apiKey)
	}
	if apiKey := os.Getenv("KILO_API_KEY"); apiKey != "" {
		viper.SetDefault("providers.kilo.apiKey", apiKey)
	}
	if apiKey := os.Getenv("CLINE_API_KEY"); apiKey != "" {
		viper.SetDefault("providers.cline.apiKey", apiKey)
	}
	// Use this order to set the default model
	// 1. Anthropic
	// 2. OpenAI
	// 3. Google Gemini
	// 4. Groq
	// 5. OpenRouter
	// 6. NVIDIA
	// 7. Kilo
	// 8. Cline

	// Anthropic configuration
	if key := viper.GetString("providers.anthropic.apiKey"); strings.TrimSpace(key) != "" {
		viper.SetDefault("model", models.Claude4Sonnet)
		return
	}

	// OpenAI configuration
	if key := viper.GetString("providers.openai.apiKey"); strings.TrimSpace(key) != "" {
		viper.SetDefault("model", models.GPT41)
		return
	}

	// Google Gemini configuration
	if key := viper.GetString("providers.gemini.apiKey"); strings.TrimSpace(key) != "" {
		viper.SetDefault("model", models.Gemini25)
		return
	}

	// Groq configuration
	if key := viper.GetString("providers.groq.apiKey"); strings.TrimSpace(key) != "" {
		viper.SetDefault("model", models.QWENQwq)
		return
	}

	// OpenRouter configuration
	if key := viper.GetString("providers.openrouter.apiKey"); strings.TrimSpace(key) != "" {
		viper.SetDefault("model", models.OpenRouterClaude37Sonnet)
		return
	}

	// NVIDIA configuration
	if key := viper.GetString("providers.nvidia.apiKey"); strings.TrimSpace(key) != "" {
		viper.SetDefault("model", models.NvidiaNemotronUltra)
		return
	}

	// Kilo configuration
	if key := viper.GetString("providers.kilo.apiKey"); strings.TrimSpace(key) != "" {
		viper.SetDefault("model", models.KiloClaudeSonnet45)
		return
	}

	// Cline configuration
	if key := viper.GetString("providers.cline.apiKey"); strings.TrimSpace(key) != "" {
		viper.SetDefault("model", models.ClineClaudeSonnet46)
		return
	}
}

// readConfig handles the result of reading a configuration file.
func readConfig(err error) error {
	if err == nil {
		return nil
	}

	// It's okay if the config file doesn't exist
	if _, ok := err.(viper.ConfigFileNotFoundError); ok {
		return nil
	}

	return fmt.Errorf("failed to read config: %w", err)
}

// mergeLocalConfig loads and merges configuration from the local directory.
func mergeLocalConfig(workingDir string) {
	local := viper.New()
	local.SetConfigName(fmt.Sprintf(".%s", appName))
	local.SetConfigType("json")
	local.AddConfigPath(workingDir)

	// Merge local config if it exists
	if err := local.ReadInConfig(); err == nil {
		viper.MergeConfigMap(local.AllSettings())
	}
}

// applyDefaultValues sets default values for configuration fields that need processing.
func applyDefaultValues() {
	// Set default MCP type if not specified
	for k, v := range cfg.MCPServers {
		if v.Type == "" {
			v.Type = MCPStdio
			cfg.MCPServers[k] = v
		}
	}
}

// validateModel checks the configured model and its provider, applying defaults
// where needed. There is a single agent, so the model is configured at the top
// level of the config file.
func validateModel(cfg *Config) error {
	modelID := models.ModelID(cfg.Model)
	if modelID == "" {
		if !setDefaultModel(cfg) {
			// No provider is configured yet. This is not a config error: the
			// user may set a key later or use the model picker.
			logging.Warn("no provider configured, set an API key or a model in the config")
			return nil
		}
		logging.Info("set default model", "model", cfg.Model)
		modelID = models.ModelID(cfg.Model)
	}

	// Check if model exists
	model, modelExists := models.SupportedModels[modelID]
	if !modelExists {
		logging.Warn("unsupported model configured, reverting to default",
			"configured_model", modelID)

		if !setDefaultModel(cfg) {
			return fmt.Errorf("no valid provider available")
		}
		logging.Info("set default model", "model", cfg.Model)
		model, modelExists = models.SupportedModels[models.ModelID(cfg.Model)]
		if !modelExists {
			return fmt.Errorf("no valid provider available")
		}
	}

	// Check if provider for the model is configured
	provider := model.Provider
	providerCfg, providerExists := cfg.Providers[provider]

	if !providerExists {
		// Provider not configured, check if we have environment variables
		apiKey := getProviderAPIKey(provider)
		if apiKey == "" {
			logging.Warn("provider not configured for model, reverting to default",
				"model", modelID,
				"provider", provider)

			if !setDefaultModel(cfg) {
				return fmt.Errorf("no valid provider available")
			}
			logging.Info("set default model", "model", cfg.Model)
			return nil
		}
		// Add provider with API key from environment
		cfg.Providers[provider] = Provider{
			APIKey: apiKey,
		}
		logging.Info("added provider from environment", "provider", provider)
	} else if providerCfg.Disabled || providerCfg.APIKey == "" {
		// Provider is disabled or has no API key
		logging.Warn("provider is disabled or has no API key, reverting to default",
			"model", modelID,
			"provider", provider)

		if !setDefaultModel(cfg) {
			return fmt.Errorf("no valid provider available")
		}
		logging.Info("set default model", "model", cfg.Model)
		return nil
	}

	// Validate max tokens
	if cfg.MaxTokens <= 0 {
		logging.Warn("invalid max tokens, setting to default",
			"model", modelID,
			"max_tokens", cfg.MaxTokens)

		if model.DefaultMaxTokens > 0 {
			cfg.MaxTokens = model.DefaultMaxTokens
		} else {
			cfg.MaxTokens = MaxTokensFallbackDefault
		}
	} else if model.ContextWindow > 0 && cfg.MaxTokens > model.ContextWindow/2 {
		// Ensure max tokens doesn't exceed half the context window (reasonable limit)
		logging.Warn("max tokens exceeds half the context window, adjusting",
			"model", modelID,
			"max_tokens", cfg.MaxTokens,
			"context_window", model.ContextWindow)

		cfg.MaxTokens = model.ContextWindow / 2
	}

	// Validate reasoning effort for models that support reasoning
	if model.CanReason {
		effort := strings.ToLower(cfg.ReasoningEffort)
		if effort != "" && effort != "low" && effort != "medium" && effort != "high" {
			logging.Warn("invalid reasoning effort, setting to medium",
				"model", modelID,
				"reasoning_effort", cfg.ReasoningEffort)
			effort = "medium"
		}
		if effort == "" && (provider == models.ProviderOpenAI || provider == models.ProviderLocal) {
			// Set default reasoning effort for models that support it
			logging.Info("setting default reasoning effort for model that supports reasoning",
				"model", modelID)
			effort = "medium"
		}
		cfg.ReasoningEffort = effort
	} else if cfg.ReasoningEffort != "" {
		// Model doesn't support reasoning but reasoning effort is set
		logging.Warn("model doesn't support reasoning but reasoning effort is set, ignoring",
			"model", modelID,
			"reasoning_effort", cfg.ReasoningEffort)
		cfg.ReasoningEffort = ""
	}

	return nil
}

// Validate checks if the configuration is valid and applies defaults where needed.
func Validate() error {
	if cfg == nil {
		return fmt.Errorf("config not loaded")
	}

	// Validate the configured model and its provider
	if err := validateModel(cfg); err != nil {
		return err
	}

	// Validate providers
	for provider, providerCfg := range cfg.Providers {
		if providerCfg.APIKey == "" && !providerCfg.Disabled {
			fmt.Printf("provider has no API key, marking as disabled %s", provider)
			logging.Warn("provider has no API key, marking as disabled", "provider", provider)
			providerCfg.Disabled = true
			cfg.Providers[provider] = providerCfg
		}
	}

	// Validate LSP configurations
	for language, lspConfig := range cfg.LSP {
		if lspConfig.Command == "" && !lspConfig.Disabled {
			logging.Warn("LSP configuration has no command, marking as disabled", "language", language)
			lspConfig.Disabled = true
			cfg.LSP[language] = lspConfig
		}
	}

	return nil
}

// getProviderAPIKey gets the API key for a provider from environment variables
func getProviderAPIKey(provider models.ModelProvider) string {
	switch provider {
	case models.ProviderAnthropic:
		return os.Getenv("ANTHROPIC_API_KEY")
	case models.ProviderOpenAI:
		return os.Getenv("OPENAI_API_KEY")
	case models.ProviderGemini:
		return os.Getenv("GEMINI_API_KEY")
	case models.ProviderGROQ:
		return os.Getenv("GROQ_API_KEY")
	case models.ProviderOpenRouter:
		return os.Getenv("OPENROUTER_API_KEY")
	case models.ProviderNVIDIA:
		return os.Getenv("NVIDIA_API_KEY")
	case models.ProviderKilo:
		return os.Getenv("KILO_API_KEY")
	case models.ProviderCline:
		return os.Getenv("CLINE_API_KEY")
	}
	return ""
}

// setDefaultModel picks a default model based on the providers that are
// configured. There is a single agent, so one model is enough.
func setDefaultModel(cfg *Config) bool {
	type choice struct {
		model     models.ModelID
		maxTokens int64
		effort    string
	}

	choices := []choice{
		{models.Claude4Sonnet, 5000, ""},
		{models.GPT41, 5000, "medium"},
		{models.OpenRouterClaude37Sonnet, 5000, "medium"},
		{models.Gemini25, 5000, ""},
		{models.QWENQwq, 5000, ""},
		{models.NvidiaNemotronUltra, 5000, ""},
		{models.KiloClaudeSonnet45, 5000, "medium"},
		{models.ClineClaudeSonnet46, 5000, "medium"},
	}

	for _, item := range choices {
		modelInfo, ok := models.SupportedModels[item.model]
		if !ok {
			continue
		}
		providerCfg, exists := cfg.Providers[modelInfo.Provider]
		if !exists || providerCfg.Disabled || providerCfg.APIKey == "" {
			continue
		}
		cfg.Model = string(item.model)
		cfg.MaxTokens = item.maxTokens
		cfg.ReasoningEffort = item.effort
		return true
	}

	return false
}

func updateCfgFile(updateCfg func(config *Config)) error {
	if cfg == nil {
		return fmt.Errorf("config not loaded")
	}

	// Get the config file path
	configFile := viper.ConfigFileUsed()
	var configData []byte
	if configFile == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("failed to get home directory: %w", err)
		}
		configFile = filepath.Join(homeDir, fmt.Sprintf(".%s.json", appName))
		logging.Info("config file not found, creating new one", "path", configFile)
		configData = []byte(`{}`)
	} else {
		// Read the existing config file
		data, err := os.ReadFile(configFile)
		if err != nil {
			return fmt.Errorf("failed to read config file: %w", err)
		}
		configData = data
	}

	// Parse the JSON
	var userCfg *Config
	if err := json.Unmarshal(configData, &userCfg); err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	updateCfg(userCfg)

	// Write the updated config back to file
	updatedData, err := json.MarshalIndent(userCfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configFile, updatedData, 0o644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// SetReasoningEffort updates the thinking effort in memory.
// An empty effort means thinking is off.
func SetReasoningEffort(effort string) error {
	if cfg == nil {
		return fmt.Errorf("config not loaded")
	}
	cfg.ReasoningEffort = effort
	return nil
}

// CycleReasoningEffort cycles off -> low -> medium -> high -> off and returns the new value.
func CycleReasoningEffort() string {
	efforts := []string{"", "low", "medium", "high"}
	current := ""
	if cfg != nil {
		current = cfg.ReasoningEffort
	}
	next := ""
	for i, effort := range efforts {
		if effort == current {
			next = efforts[(i+1)%len(efforts)]
			break
		}
	}
	if cfg != nil {
		_ = SetReasoningEffort(next)
	}
	return next
}

// Get returns the current configuration.
// It's safe to call this function multiple times.
func Get() *Config {
	return cfg
}

// WorkingDirectory returns the current working directory from the configuration.
func WorkingDirectory() string {
	if cfg == nil {
		panic("config not loaded")
	}
	return cfg.WorkingDir
}

// UpdateModel switches the model used by the agent and persists the choice.
func UpdateModel(modelID models.ModelID) error {
	if cfg == nil {
		panic("config not loaded")
	}

	existingModel := cfg.Model
	existingMaxTokens := cfg.MaxTokens
	existingEffort := cfg.ReasoningEffort

	model, ok := models.SupportedModels[modelID]
	if !ok {
		return fmt.Errorf("model %s not supported", modelID)
	}

	providerCfg, exists := cfg.Providers[model.Provider]
	if !exists || providerCfg.Disabled || providerCfg.APIKey == "" {
		return fmt.Errorf("provider %s is not configured", model.Provider)
	}

	maxTokens := model.DefaultMaxTokens
	if maxTokens <= 0 {
		maxTokens = existingMaxTokens
	}
	if maxTokens <= 0 {
		maxTokens = MaxTokensFallbackDefault
	}

	cfg.Model = string(modelID)
	cfg.MaxTokens = maxTokens

	if err := validateModel(cfg); err != nil {
		// revert config update on failure
		cfg.Model = existingModel
		cfg.MaxTokens = existingMaxTokens
		cfg.ReasoningEffort = existingEffort
		return fmt.Errorf("failed to update model: %w", err)
	}
	if models.ModelID(cfg.Model) != modelID {
		// validateModel reverted to another model, restore the previous state
		cfg.Model = existingModel
		cfg.MaxTokens = existingMaxTokens
		cfg.ReasoningEffort = existingEffort
		return fmt.Errorf("model %s is not available", modelID)
	}

	return updateCfgFile(func(config *Config) {
		config.Model = cfg.Model
		config.MaxTokens = cfg.MaxTokens
		config.ReasoningEffort = cfg.ReasoningEffort
	})
}

// SetProviderAPIKey stores a provider API key (trimmed, non-empty) in the
// config file and in memory, enabling the provider. Used by /connect; the
// key then applies to new processes via the normal config load.
func SetProviderAPIKey(provider models.ModelProvider, apiKey string) error {
	if cfg == nil {
		return fmt.Errorf("config not loaded")
	}
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return fmt.Errorf("api key is empty")
	}

	// Persist first so a failed write does not leave memory ahead of disk.
	if err := updateCfgFile(func(config *Config) {
		if config.Providers == nil {
			config.Providers = make(map[models.ModelProvider]Provider)
		}
		p := config.Providers[provider]
		p.APIKey = apiKey
		p.Disabled = false
		config.Providers[provider] = p
	}); err != nil {
		return err
	}

	if cfg.Providers == nil {
		cfg.Providers = make(map[models.ModelProvider]Provider)
	}
	p := cfg.Providers[provider]
	p.APIKey = apiKey
	p.Disabled = false
	cfg.Providers[provider] = p
	return nil
}

// DefaultModelIDForProvider returns the model /connect should select after
// a key for provider is saved. Built-ins reuse the same defaults as
// setDefaultModel; custom providers use their first registered model.
func DefaultModelIDForProvider(provider models.ModelProvider) (models.ModelID, bool) {
	defaults := map[models.ModelProvider]models.ModelID{
		models.ProviderAnthropic:  models.Claude4Sonnet,
		models.ProviderOpenAI:     models.GPT41,
		models.ProviderGemini:     models.Gemini25,
		models.ProviderGROQ:       models.QWENQwq,
		models.ProviderOpenRouter: models.OpenRouterClaude37Sonnet,
		models.ProviderNVIDIA:     models.NvidiaNemotronUltra,
		models.ProviderKilo:       models.KiloClaudeSonnet45,
		models.ProviderCline:      models.ClineClaudeSonnet46,
	}
	if id, ok := defaults[provider]; ok {
		if _, exists := models.SupportedModels[id]; exists {
			return id, true
		}
		return "", false
	}
	if cfg == nil {
		return "", false
	}
	if custom, ok := cfg.CustomProviders[strings.TrimPrefix(string(provider), "custom.")]; ok && len(custom.Models) > 0 {
		id := models.ModelID(string(provider) + "." + custom.Models[0])
		if _, exists := models.SupportedModels[id]; exists {
			return id, true
		}
	}
	return "", false
}

// UpdateTheme updates the theme in the configuration and writes it to the config file.
func UpdateTheme(themeName string) error {
	if cfg == nil {
		return fmt.Errorf("config not loaded")
	}

	// Update the in-memory config
	cfg.TUI.Theme = themeName

	// Update the file config
	return updateCfgFile(func(config *Config) {
		config.TUI.Theme = themeName
	})
}

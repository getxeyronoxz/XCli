package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type cliConfig struct {
	Keybinds map[string]any `json:"keybinds"`
}

var (
	cliOnce   sync.Once
	cliLoaded cliConfig
)

func loadCLIConfig() {
	data, err := os.ReadFile(cliConfigPath())
	if err == nil {
		_ = json.Unmarshal(data, &cliLoaded)
	}
	if inline := os.Getenv("XCLI_CLI_CONFIG_CONTENT"); inline != "" {
		var merged cliConfig
		if json.Unmarshal([]byte(inline), &merged) == nil {
			if cliLoaded.Keybinds == nil {
				cliLoaded.Keybinds = map[string]any{}
			}
			for key, value := range merged.Keybinds {
				cliLoaded.Keybinds[key] = value
			}
		}
	}
}

func cliConfigPath() string {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err == nil {
			base = filepath.Join(home, ".config")
		}
	}
	return filepath.Join(base, "xcli", "cli.json")
}

// CLIKeybinds returns configured key overrides by command ID.
func CLIKeybinds() map[string][]string {
	cliOnce.Do(loadCLIConfig)
	result := map[string][]string{}
	for name, value := range cliLoaded.Keybinds {
		switch typed := value.(type) {
		case string:
			result[name] = []string{typed}
		case []any:
			keys := []string{}
			for _, item := range typed {
				if key, ok := item.(string); ok {
					keys = append(keys, key)
				}
			}
			if len(keys) > 0 {
				result[name] = keys
			}
		case []string:
			result[name] = typed
		}
	}
	return result
}

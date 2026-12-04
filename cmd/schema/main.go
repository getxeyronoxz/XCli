package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/getxeyronoxz/XCli/internal/config"
	"github.com/getxeyronoxz/XCli/internal/llm/models"
)

// JSONSchemaType represents a JSON Schema type
type JSONSchemaType struct {
	Type                 string           `json:"type,omitempty"`
	Description          string           `json:"description,omitempty"`
	Properties           map[string]any   `json:"properties,omitempty"`
	Required             []string         `json:"required,omitempty"`
	AdditionalProperties any              `json:"additionalProperties,omitempty"`
	Enum                 []any            `json:"enum,omitempty"`
	Items                map[string]any   `json:"items,omitempty"`
	OneOf                []map[string]any `json:"oneOf,omitempty"`
	AnyOf                []map[string]any `json:"anyOf,omitempty"`
	Default              any              `json:"default,omitempty"`
}

func main() {
	schema := generateSchema()

	// Pretty print the schema
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(schema); err != nil {
		fmt.Fprintf(os.Stderr, "Error encoding schema: %v\n", err)
		os.Exit(1)
	}
}

func generateSchema() map[string]any {
	schema := map[string]any{
		"$schema":     "http://json-schema.org/draft-07/schema#",
		"title":       "XCli Configuration",
		"description": "Configuration schema for the XCli application",
		"type":        "object",
		"properties":  map[string]any{},
	}

	// Add Data configuration
	schema["properties"].(map[string]any)["data"] = map[string]any{
		"type":        "object",
		"description": "Storage configuration",
		"properties": map[string]any{
			"directory": map[string]any{
				"type":        "string",
				"description": "Directory where application data is stored",
				"default":     ".xcli",
			},
		},
		"required": []string{"directory"},
	}

	// Add working directory
	schema["properties"].(map[string]any)["wd"] = map[string]any{
		"type":        "string",
		"description": "Working directory for the application",
	}

	// Add debug flags
	schema["properties"].(map[string]any)["debug"] = map[string]any{
		"type":        "boolean",
		"description": "Enable debug mode",
		"default":     false,
	}

	schema["properties"].(map[string]any)["debugLSP"] = map[string]any{
		"type":        "boolean",
		"description": "Enable LSP debug mode",
		"default":     false,
	}

	schema["properties"].(map[string]any)["contextPaths"] = map[string]any{
		"type":        "array",
		"description": "Context paths for the application",
		"items": map[string]any{
			"type": "string",
		},
		"default": []string{
			".github/copilot-instructions.md",
			".cursorrules",
			".cursor/rules/",
			"CLAUDE.md",
			"CLAUDE.local.md",
			"x.md",
			"x.local.md",
			"X.md",
			"X.local.md",
		},
	}

	schema["properties"].(map[string]any)["tui"] = map[string]any{
		"type":        "object",
		"description": "Terminal User Interface configuration",
		"properties": map[string]any{
			"theme": map[string]any{
				"type":        "string",
				"description": "TUI theme name",
				"default":     "xcli",
				"enum": []string{
					"xcli",
					"catppuccin",
					"dracula",
					"flexoki",
					"gruvbox",
					"monokai",
					"onedark",
					"tokyonight",
					"tron",
				},
			},
		},
	}

	// Add MCP servers
	schema["properties"].(map[string]any)["permissions"] = map[string]any{
		"type":        "object",
		"description": "Claude-style tool rules; deny wins, then ask, then allow, then session mode",
		"properties": map[string]any{
			"allow": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Auto-approved tool rules, e.g. Bash(go test *)"},
			"ask":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Rules that always prompt, even in bypass mode"},
			"deny":  map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Rules that always block, even in bypass mode"},
		},
	}

	schema["properties"].(map[string]any)["env"] = map[string]any{
		"type":                 "object",
		"description":          "Extra environment variables applied before provider setup",
		"additionalProperties": map[string]any{"type": "string"},
	}

	schema["properties"].(map[string]any)["model"] = map[string]any{
		"type":        "string",
		"description": "Default model ID for the coder agent",
	}

	schema["properties"].(map[string]any)["defaultAgent"] = map[string]any{
		"type":        "string",
		"description": "Default agent name (currently coder)",
		"default":     "coder",
	}

	schema["properties"].(map[string]any)["formatter"] = map[string]any{
		"type": "object",
		"properties": map[string]any{
			"command": map[string]any{"type": "string", "description": "Formatter command for agents to use"},
			"enabled": map[string]any{"type": "boolean", "default": false},
		},
	}

	schema["properties"].(map[string]any)["outputStyle"] = map[string]any{
		"type":        "string",
		"description": "Preferred response style",
	}

	schema["properties"].(map[string]any)["statusline"] = map[string]any{
		"type": "object",
		"properties": map[string]any{
			"enabled": map[string]any{"type": "boolean", "default": false},
			"format": map[string]any{
				"type":        "string",
				"description": "Status line template with {model}, {effort}, {theme}, {session}",
			},
		},
	}

	schema["properties"].(map[string]any)["customThemes"] = map[string]any{
		"type":        "object",
		"description": "User-defined color palettes; keys map to BaseTheme color names",
		"additionalProperties": map[string]any{
			"type":                 "object",
			"additionalProperties": map[string]any{},
		},
	}

	schema["properties"].(map[string]any)["mcpServers"] = map[string]any{
		"type":        "object",
		"description": "Model Control Protocol server configurations",
		"additionalProperties": map[string]any{
			"type":        "object",
			"description": "MCP server configuration",
			"properties": map[string]any{
				"command": map[string]any{
					"type":        "string",
					"description": "Command to execute for the MCP server",
				},
				"env": map[string]any{
					"type":        "array",
					"description": "Environment variables for the MCP server",
					"items": map[string]any{
						"type": "string",
					},
				},
				"args": map[string]any{
					"type":        "array",
					"description": "Command arguments for the MCP server",
					"items": map[string]any{
						"type": "string",
					},
				},
				"type": map[string]any{
					"type":        "string",
					"description": "Type of MCP server",
					"enum":        []string{"stdio", "sse"},
					"default":     "stdio",
				},
				"url": map[string]any{
					"type":        "string",
					"description": "URL for SSE type MCP servers",
				},
				"headers": map[string]any{
					"type":        "object",
					"description": "HTTP headers for SSE type MCP servers (values may use ${ENV_VAR})",
					"additionalProperties": map[string]any{
						"type": "string",
					},
				},
				"apiKey": map[string]any{
					"type":        "string",
					"description": "Bearer token sent as Authorization header (may use ${ENV_VAR})",
				},
				"oauth": map[string]any{
					"type":        "object",
					"description": "Browser sign-in (OAuth Authorization Code flow)",
					"properties": map[string]any{
						"clientId":     map[string]any{"type": "string"},
						"clientSecret": map[string]any{"type": "string"},
						"authUrl":      map[string]any{"type": "string"},
						"tokenUrl":     map[string]any{"type": "string"},
						"scopes":       map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
						"redirectUri":  map[string]any{"type": "string"},
					},
				},
			},
			"required": []string{"command"},
		},
	}

	// Add providers
	providerSchema := map[string]any{
		"type":        "object",
		"description": "LLM provider configurations",
		"additionalProperties": map[string]any{
			"type":        "object",
			"description": "Provider configuration",
			"properties": map[string]any{
				"apiKey": map[string]any{
					"type":        "string",
					"description": "API key for the provider",
				},
				"disabled": map[string]any{
					"type":        "boolean",
					"description": "Whether the provider is disabled",
					"default":     false,
				},
			},
		},
	}

	// Add known providers
	knownProviders := []string{
		string(models.ProviderAnthropic),
		string(models.ProviderOpenAI),
		string(models.ProviderGemini),
		string(models.ProviderGROQ),
		string(models.ProviderOpenRouter),
		string(models.ProviderNVIDIA),
		string(models.ProviderKilo),
		string(models.ProviderCline),
	}

	providerSchema["additionalProperties"].(map[string]any)["properties"].(map[string]any)["provider"] = map[string]any{
		"type":        "string",
		"description": fmt.Sprintf("Provider type: %v. Custom providers use custom.<name>.", knownProviders),
	}

	schema["properties"].(map[string]any)["providers"] = providerSchema

	schema["properties"].(map[string]any)["customProviders"] = map[string]any{
		"type":        "object",
		"description": "User-defined OpenAI-compatible providers (multiple allowed)",
		"additionalProperties": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"name":    map[string]any{"type": "string", "description": "Display name"},
				"baseURL": map[string]any{"type": "string", "description": "Base URL of the OpenAI-compatible API"},
				"apiKey":  map[string]any{"type": "string", "description": "API key (bearer token)"},
				"models": map[string]any{
					"type":        "array",
					"description": "Model IDs; leave empty to auto-fetch from /models",
					"items":       map[string]any{"type": "string"},
				},
				"headers": map[string]any{
					"type":                 "object",
					"description":          "Extra HTTP headers",
					"additionalProperties": map[string]any{"type": "string"},
				},
				"disabled": map[string]any{"type": "boolean", "default": false},
			},
			"required": []string{"baseURL"},
		},
	}

	// Add agents
	agentSchema := map[string]any{
		"type":        "object",
		"description": "Agent configurations",
		"additionalProperties": map[string]any{
			"type":        "object",
			"description": "Agent configuration",
			"properties": map[string]any{
				"model": map[string]any{
					"type":        "string",
					"description": "Model ID for the agent",
				},
				"maxTokens": map[string]any{
					"type":        "integer",
					"description": "Maximum tokens for the agent",
					"minimum":     1,
				},
				"reasoningEffort": map[string]any{
					"type":        "string",
					"description": "Reasoning effort for models that support it (OpenAI, Anthropic)",
					"enum":        []string{"low", "medium", "high"},
				},
			},
			"required": []string{"model"},
		},
	}

	// Add model enum
	modelEnum := []string{}
	for modelID := range models.SupportedModels {
		modelEnum = append(modelEnum, string(modelID))
	}
	agentSchema["additionalProperties"].(map[string]any)["properties"].(map[string]any)["model"].(map[string]any)["enum"] = modelEnum

	// Add specific agent properties
	agentProperties := map[string]any{}
	knownAgents := []string{
		string(config.AgentCoder),
		string(config.AgentTask),
		string(config.AgentTitle),
	}

	for _, agentName := range knownAgents {
		agentProperties[agentName] = map[string]any{
			"$ref": "#/definitions/agent",
		}
	}

	// Create a combined schema that allows both specific agents and additional ones
	combinedAgentSchema := map[string]any{
		"type":                 "object",
		"description":          "Agent configurations",
		"properties":           agentProperties,
		"additionalProperties": agentSchema["additionalProperties"],
	}

	schema["properties"].(map[string]any)["agents"] = combinedAgentSchema
	schema["definitions"] = map[string]any{
		"agent": agentSchema["additionalProperties"],
	}

	// Add LSP configuration
	schema["properties"].(map[string]any)["lsp"] = map[string]any{
		"type":        "object",
		"description": "Language Server Protocol configurations",
		"additionalProperties": map[string]any{
			"type":        "object",
			"description": "LSP configuration for a language",
			"properties": map[string]any{
				"disabled": map[string]any{
					"type":        "boolean",
					"description": "Whether the LSP is disabled",
					"default":     false,
				},
				"command": map[string]any{
					"type":        "string",
					"description": "Command to execute for the LSP server",
				},
				"args": map[string]any{
					"type":        "array",
					"description": "Command arguments for the LSP server",
					"items": map[string]any{
						"type": "string",
					},
				},
				"options": map[string]any{
					"type":        "object",
					"description": "Additional options for the LSP server",
				},
			},
			"required": []string{"command"},
		},
	}

	return schema
}

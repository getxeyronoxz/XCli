package models

const ProviderKilo ModelProvider = "kilo"

const (
	KiloClaudeSonnet45 ModelID = "kilo.claude-sonnet-4.5"
	KiloGPT5           ModelID = "kilo.gpt-5"
	KiloGemini25Pro    ModelID = "kilo.gemini-2.5-pro"
	KiloDeepSeekV32    ModelID = "kilo.deepseek-v3.2"
)

var KiloModels = map[ModelID]Model{
	KiloClaudeSonnet45: {
		ID:               KiloClaudeSonnet45,
		Name:             "Kilo: Claude Sonnet 4.5",
		Provider:         ProviderKilo,
		APIModel:         "anthropic/claude-sonnet-4.5",
		ContextWindow:    200000,
		DefaultMaxTokens: 8192,
		CanReason:        true,
	},
	KiloGPT5: {
		ID:               KiloGPT5,
		Name:             "Kilo: GPT-5",
		Provider:         ProviderKilo,
		APIModel:         "openai/gpt-5",
		ContextWindow:    128000,
		DefaultMaxTokens: 8192,
		CanReason:        true,
	},
	KiloGemini25Pro: {
		ID:               KiloGemini25Pro,
		Name:             "Kilo: Gemini 2.5 Pro",
		Provider:         ProviderKilo,
		APIModel:         "google/gemini-2.5-pro",
		ContextWindow:    200000,
		DefaultMaxTokens: 8192,
		CanReason:        true,
	},
	KiloDeepSeekV32: {
		ID:               KiloDeepSeekV32,
		Name:             "Kilo: DeepSeek V3.2",
		Provider:         ProviderKilo,
		APIModel:         "deepseek/deepseek-v3.2",
		ContextWindow:    128000,
		DefaultMaxTokens: 8192,
		CanReason:        true,
	},
}

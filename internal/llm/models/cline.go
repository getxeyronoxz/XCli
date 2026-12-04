package models

const ProviderCline ModelProvider = "cline"

const (
	ClineClaudeSonnet46 ModelID = "cline.claude-sonnet-4-6"
	ClineGPT5           ModelID = "cline.gpt-5"
	ClineMiniMaxM25     ModelID = "cline.minimax-m2.5"
)

var ClineModels = map[ModelID]Model{
	ClineClaudeSonnet46: {
		ID:               ClineClaudeSonnet46,
		Name:             "Cline: Claude Sonnet 4.6",
		Provider:         ProviderCline,
		APIModel:         "anthropic/claude-sonnet-4-6",
		ContextWindow:    200000,
		DefaultMaxTokens: 8192,
		CanReason:        true,
	},
	ClineGPT5: {
		ID:               ClineGPT5,
		Name:             "Cline: GPT-5",
		Provider:         ProviderCline,
		APIModel:         "openai/gpt-5",
		ContextWindow:    128000,
		DefaultMaxTokens: 8192,
		CanReason:        true,
	},
	ClineMiniMaxM25: {
		ID:               ClineMiniMaxM25,
		Name:             "Cline: MiniMax M2.5 (free)",
		Provider:         ProviderCline,
		APIModel:         "minimax/minimax-m2.5",
		ContextWindow:    128000,
		DefaultMaxTokens: 4096,
	},
}

package models

const ProviderNVIDIA ModelProvider = "nvidia"

const (
	NvidiaLlama33      ModelID = "nvidia.llama-3.3-70b-instruct"
	NvidiaNemotronNano ModelID = "nvidia.nemotron-3-nano-30b-a3b"
	NvidiaDeepSeekR1   ModelID = "nvidia.deepseek-r1"
	NvidiaQwen3Coder   ModelID = "nvidia.qwen3-coder-480b-a35b-instruct"
	NvidiaKimiK2Think  ModelID = "nvidia.kimi-k2-thinking"
)

var NvidiaModels = map[ModelID]Model{
	NvidiaLlama33: {
		ID:               NvidiaLlama33,
		Name:             "NVIDIA: Llama 3.3 70B",
		Provider:         ProviderNVIDIA,
		APIModel:         "meta/llama-3.3-70b-instruct",
		ContextWindow:    128000,
		DefaultMaxTokens: 4096,
	},
	NvidiaNemotronNano: {
		ID:               NvidiaNemotronNano,
		Name:             "NVIDIA: Nemotron 3 Nano",
		Provider:         ProviderNVIDIA,
		APIModel:         "nvidia/nemotron-3-nano-30b-a3b",
		ContextWindow:    128000,
		DefaultMaxTokens: 4096,
		CanReason:        true,
	},
	NvidiaDeepSeekR1: {
		ID:               NvidiaDeepSeekR1,
		Name:             "NVIDIA: DeepSeek R1",
		Provider:         ProviderNVIDIA,
		APIModel:         "deepseek-ai/deepseek-r1",
		ContextWindow:    128000,
		DefaultMaxTokens: 4096,
		CanReason:        true,
	},
	NvidiaQwen3Coder: {
		ID:               NvidiaQwen3Coder,
		Name:             "NVIDIA: Qwen3 Coder 480B",
		Provider:         ProviderNVIDIA,
		APIModel:         "qwen/qwen3-coder-480b-a35b-instruct",
		ContextWindow:    128000,
		DefaultMaxTokens: 4096,
	},
	NvidiaKimiK2Think: {
		ID:               NvidiaKimiK2Think,
		Name:             "NVIDIA: Kimi K2 Thinking",
		Provider:         ProviderNVIDIA,
		APIModel:         "moonshotai/kimi-k2-thinking",
		ContextWindow:    128000,
		DefaultMaxTokens: 4096,
		CanReason:        true,
	},
}

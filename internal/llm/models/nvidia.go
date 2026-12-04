package models

const ProviderNVIDIA ModelProvider = "nvidia"

const (
	NvidiaNemotronUltra     ModelID = "nvidia.nemotron-3-ultra-550b-a55b"
	NvidiaNemotronLightning ModelID = "nvidia.nemotron-3.5-lightning-30b-a3b"
	NvidiaNemotronNanoOmni  ModelID = "nvidia.nemotron-3-nano-omni-30b-a3b-reasoning"
	NvidiaNemotronSuperVL   ModelID = "nvidia.nemotron-3.5-super-vl-120b-a12b"
	NvidiaKimiK31Pro        ModelID = "nvidia.kimi-k3.1-pro"
	NvidiaMistralLarge      ModelID = "nvidia.mistral-large-4-1t-a52b"
	NvidiaMiniMaxM31Flash   ModelID = "nvidia.minimax-m3.1-flash"
	NvidiaStep5             ModelID = "nvidia.step-5-preview"
)

var NvidiaModels = map[ModelID]Model{
	NvidiaNemotronUltra: {
		ID:               NvidiaNemotronUltra,
		Name:             "NVIDIA: Nemotron 3 Ultra 550B",
		Provider:         ProviderNVIDIA,
		APIModel:         "nvidia/nemotron-3-ultra-550b-a55b",
		ContextWindow:    128000,
		DefaultMaxTokens: 8192,
	},
	NvidiaNemotronLightning: {
		ID:               NvidiaNemotronLightning,
		Name:             "NVIDIA: Nemotron 3.5 Lightning 30B",
		Provider:         ProviderNVIDIA,
		APIModel:         "nvidia/nemotron-3.5-lightning-30b-a3b",
		ContextWindow:    128000,
		DefaultMaxTokens: 8192,
	},
	NvidiaNemotronNanoOmni: {
		ID:               NvidiaNemotronNanoOmni,
		Name:             "NVIDIA: Nemotron 3 Nano Omni 30B",
		Provider:         ProviderNVIDIA,
		APIModel:         "nvidia/nemotron-3-nano-omni-30b-a3b-reasoning",
		ContextWindow:    128000,
		DefaultMaxTokens: 8192,
		CanReason:        true,
	},
	NvidiaNemotronSuperVL: {
		ID:               NvidiaNemotronSuperVL,
		Name:             "NVIDIA: Nemotron 3.5 Super VL 120B",
		Provider:         ProviderNVIDIA,
		APIModel:         "nvidia/nemotron-3.5-super-vl-120b-a12b",
		ContextWindow:    128000,
		DefaultMaxTokens: 8192,
	},
	NvidiaKimiK31Pro: {
		ID:               NvidiaKimiK31Pro,
		Name:             "NVIDIA: Kimi K3.1 Pro",
		Provider:         ProviderNVIDIA,
		APIModel:         "moonshotai/kimi-k3.1-pro",
		ContextWindow:    1048576,
		DefaultMaxTokens: 8192,
		CanReason:        true,
	},
	NvidiaMistralLarge: {
		ID:               NvidiaMistralLarge,
		Name:             "NVIDIA: Mistral Large 4 1T",
		Provider:         ProviderNVIDIA,
		APIModel:         "mistralai/mistral-large-4-1t-a52b",
		ContextWindow:    128000,
		DefaultMaxTokens: 8192,
	},
	NvidiaMiniMaxM31Flash: {
		ID:               NvidiaMiniMaxM31Flash,
		Name:             "NVIDIA: MiniMax M3.1 Flash",
		Provider:         ProviderNVIDIA,
		APIModel:         "minimaxai/minimax-m3.1-flash",
		ContextWindow:    128000,
		DefaultMaxTokens: 8192,
	},
	NvidiaStep5: {
		ID:               NvidiaStep5,
		Name:             "NVIDIA: Step 5 Preview",
		Provider:         ProviderNVIDIA,
		APIModel:         "stepfun-ai/step-5-preview",
		ContextWindow:    128000,
		DefaultMaxTokens: 8192,
	},
}

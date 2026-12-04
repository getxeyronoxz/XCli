package config

import (
	"testing"

	"github.com/getxeyronoxz/xcli/internal/llm/models"
)

func TestRegisterCustomProviders(t *testing.T) {
	oldCfg := cfg
	defer func() { cfg = oldCfg }()

	cfg = &Config{
		Providers: make(map[models.ModelProvider]Provider),
		CustomProviders: map[string]CustomProvider{
			"demo": {
				Name:    "Demo",
				BaseURL: "http://127.0.0.1:1/v1",
				Models:  []string{"model-one"},
			},
		},
	}

	registerCustomProviders()

	id := models.ModelID("custom.demo.model-one")
	if _, ok := models.SupportedModels[id]; !ok {
		t.Fatalf("custom model %s was not registered", id)
	}
	providerID := models.ModelProvider("custom.demo")
	if models.CustomBaseURL[providerID] != "http://127.0.0.1:1/v1" {
		t.Fatalf("custom base URL not registered")
	}
	if _, ok := cfg.Providers[providerID]; !ok {
		t.Fatalf("custom provider not enabled in config")
	}
}

func TestCycleReasoningEffort(t *testing.T) {
	oldCfg := cfg
	defer func() { cfg = oldCfg }()

	cfg = &Config{Agents: map[AgentName]Agent{AgentCoder: {ReasoningEffort: ""}}}
	want := []string{"low", "medium", "high", ""}
	for _, expected := range want {
		if got := CycleReasoningEffort(AgentCoder); got != expected {
			t.Fatalf("CycleReasoningEffort() = %q, want %q", got, expected)
		}
	}
}

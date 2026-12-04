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

	cfg = &Config{ReasoningEffort: ""}
	want := []string{"low", "medium", "high", ""}
	for _, expected := range want {
		if got := CycleReasoningEffort(); got != expected {
			t.Fatalf("CycleReasoningEffort() = %q, want %q", got, expected)
		}
	}
}

func TestValidateModelKeepsConfiguredModel(t *testing.T) {
	oldCfg := cfg
	defer func() { cfg = oldCfg }()

	cfg = &Config{
		Model:     string(models.NvidiaNemotronUltra),
		MaxTokens: 4096,
		Providers: map[models.ModelProvider]Provider{
			models.ProviderNVIDIA: {APIKey: "test-key"},
		},
	}

	if err := validateModel(cfg); err != nil {
		t.Fatalf("validateModel failed: %v", err)
	}
	if cfg.Model != string(models.NvidiaNemotronUltra) {
		t.Fatalf("model = %q, want %q", cfg.Model, models.NvidiaNemotronUltra)
	}
	if cfg.MaxTokens != 4096 {
		t.Fatalf("max tokens = %d, want 4096", cfg.MaxTokens)
	}
}

func TestValidateModelFallsBackToConfiguredProvider(t *testing.T) {
	oldCfg := cfg
	defer func() { cfg = oldCfg }()

	cfg = &Config{
		Model: string(models.NvidiaNemotronUltra),
		Providers: map[models.ModelProvider]Provider{
			models.ProviderAnthropic: {APIKey: "test-key"},
		},
	}

	if err := validateModel(cfg); err != nil {
		t.Fatalf("validateModel failed: %v", err)
	}
	if cfg.Model != string(models.Claude4Sonnet) {
		t.Fatalf("model = %q, want %q", cfg.Model, models.Claude4Sonnet)
	}
}

func TestValidateModelWithoutProviderDoesNotFail(t *testing.T) {
	oldCfg := cfg
	defer func() { cfg = oldCfg }()

	cfg = &Config{Providers: map[models.ModelProvider]Provider{}}

	if err := validateModel(cfg); err != nil {
		t.Fatalf("validateModel failed: %v", err)
	}
	if cfg.Model != "" {
		t.Fatalf("model = %q, want an empty model", cfg.Model)
	}
}

func TestUpdateModelRejectsUnconfiguredProvider(t *testing.T) {
	oldCfg := cfg
	defer func() { cfg = oldCfg }()

	cfg = &Config{
		Model: string(models.Claude4Sonnet),
		Providers: map[models.ModelProvider]Provider{
			models.ProviderAnthropic: {APIKey: "test-key"},
		},
	}

	err := UpdateModel(models.NvidiaNemotronUltra)
	if err == nil {
		t.Fatal("expected an error for a provider without an API key")
	}
	if cfg.Model != string(models.Claude4Sonnet) {
		t.Fatalf("model = %q, want %q", cfg.Model, models.Claude4Sonnet)
	}
}

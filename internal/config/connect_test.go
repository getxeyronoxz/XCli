package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/getxeyronoxz/xcli/internal/llm/models"
)

func TestSetProviderAPIKeyPersistsTrimmed(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("USERPROFILE", dir)
	t.Setenv("HOME", dir)

	oldCfg := cfg
	defer func() { cfg = oldCfg }()
	cfg = &Config{Providers: make(map[models.ModelProvider]Provider)}

	if err := SetProviderAPIKey(models.ProviderAnthropic, "  sk-test-123  "); err != nil {
		t.Fatalf("SetProviderAPIKey: %v", err)
	}
	if got := cfg.Providers[models.ProviderAnthropic].APIKey; got != "sk-test-123" {
		t.Fatalf("in-memory key = %q, want trimmed %q", got, "sk-test-123")
	}
	if cfg.Providers[models.ProviderAnthropic].Disabled {
		t.Fatal("provider must be enabled after connecting")
	}

	data, err := os.ReadFile(filepath.Join(dir, ".xcli.json"))
	if err != nil {
		t.Fatalf("reading persisted config: %v", err)
	}
	var persisted Config
	if err := json.Unmarshal(data, &persisted); err != nil {
		t.Fatalf("unmarshalling persisted config: %v", err)
	}
	if got := persisted.Providers[models.ProviderAnthropic].APIKey; got != "sk-test-123" {
		t.Fatalf("persisted key = %q, want %q (file: %s)", got, "sk-test-123", data)
	}
}

func TestSetProviderAPIKeyRejectsEmpty(t *testing.T) {
	oldCfg := cfg
	defer func() { cfg = oldCfg }()
	cfg = &Config{Providers: make(map[models.ModelProvider]Provider)}

	if err := SetProviderAPIKey(models.ProviderAnthropic, "   "); err == nil {
		t.Fatal("whitespace-only key must be rejected")
	}
	if _, ok := cfg.Providers[models.ProviderAnthropic]; ok {
		t.Fatal("rejected key must not create a provider entry")
	}
}

func TestDefaultModelIDForProvider(t *testing.T) {
	oldCfg := cfg
	defer func() { cfg = oldCfg }()
	cfg = &Config{
		Providers: make(map[models.ModelProvider]Provider),
		CustomProviders: map[string]CustomProvider{
			"demo": {Name: "Demo", BaseURL: "http://127.0.0.1:1/v1", Models: []string{"model-one"}},
		},
	}
	registerCustomProviders()

	cases := []struct {
		provider models.ModelProvider
		want     models.ModelID
		ok       bool
	}{
		{models.ProviderAnthropic, models.Claude4Sonnet, true},
		{models.ProviderOpenAI, models.GPT41, true},
		{models.ProviderGemini, models.Gemini25, true},
		{"custom.demo", "custom.demo.model-one", true},
		{"nope", "", false},
	}
	for _, tc := range cases {
		got, ok := DefaultModelIDForProvider(tc.provider)
		if ok != tc.ok || got != tc.want {
			t.Errorf("DefaultModelIDForProvider(%q) = %q, %v; want %q, %v", tc.provider, got, ok, tc.want, tc.ok)
		}
	}
}

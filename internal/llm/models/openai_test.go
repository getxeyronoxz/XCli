package models

import "testing"

// Each selectable model must map to a distinct wire model. Two entries
// sharing an APIModel silently route one selection to the other model.
func TestOpenAIModelsHaveUniqueAPIModels(t *testing.T) {
	seen := make(map[string]ModelID)

	for id, model := range OpenAIModels {
		if model.APIModel == "" {
			t.Errorf("model %q has an empty APIModel", id)
			continue
		}
		if other, ok := seen[model.APIModel]; ok {
			t.Errorf("models %q and %q both use APIModel %q", other, id, model.APIModel)
			continue
		}
		seen[model.APIModel] = id
	}
}

// The wire model must match the model the user selected.
func TestOpenAIMiniModelsUseMatchingAPIModel(t *testing.T) {
	cases := map[ModelID]string{
		GPT41:      "gpt-4.1",
		GPT41Mini:  "gpt-4.1-mini",
		GPT41Nano:  "gpt-4.1-nano",
		GPT4o:      "gpt-4o",
		GPT4oMini:  "gpt-4o-mini",
		O1:         "o1",
		O1Mini:     "o1-mini",
		O3:         "o3",
		O3Mini:     "o3-mini",
		O4Mini:     "o4-mini",
	}

	for id, want := range cases {
		model, ok := OpenAIModels[id]
		if !ok {
			t.Errorf("model %q is not registered", id)
			continue
		}
		if model.APIModel != want {
			t.Errorf("model %q APIModel = %q, want %q", id, model.APIModel, want)
		}
	}
}

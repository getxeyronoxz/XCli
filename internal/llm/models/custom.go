package models

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// User-defined OpenAI-compatible providers are registered at config load time.
var (
	CustomBaseURL = map[ModelProvider]string{}
	CustomHeaders = map[ModelProvider]map[string]string{}
	CustomNames   = map[ModelProvider]string{}
)

// RegisterCustomProvider adds a user-defined provider and its models to the registry.
func RegisterCustomProvider(id ModelProvider, name, baseURL string, headers map[string]string, modelIDs []string) {
	if baseURL != "" {
		CustomBaseURL[id] = baseURL
	}
	if len(headers) > 0 {
		CustomHeaders[id] = headers
	}
	if name != "" {
		CustomNames[id] = name
	}

	displayName := name
	if displayName == "" {
		displayName = string(id)
	}
	for _, modelID := range modelIDs {
		if modelID == "" {
			continue
		}
		fullID := ModelID(string(id) + "." + modelID)
		SupportedModels[fullID] = Model{
			ID:                  fullID,
			Name:                displayName + ": " + modelID,
			Provider:            id,
			APIModel:            modelID,
			ContextWindow:       128000,
			DefaultMaxTokens:    4096,
			CanReason:           true,
			SupportsAttachments: false,
		}
	}
}

// FetchOpenAIModels lists model IDs from an OpenAI-compatible /models endpoint.
func FetchOpenAIModels(baseURL, apiKey string) []string {
	url := strings.TrimRight(baseURL, "/") + "/models"
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	client := &http.Client{Timeout: 5 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil
	}

	var list struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&list); err != nil {
		return nil
	}

	ids := make([]string, 0, len(list.Data))
	for _, m := range list.Data {
		if m.ID != "" {
			ids = append(ids, m.ID)
		}
	}
	return ids
}

package domain

import "strings"

const (
	LLMProviderRulebased        = "rulebased"
	LLMProviderOpenAICompatible = "openai_compatible"
)

type LLMSettings struct {
	Provider string
	BaseURL  string
	APIKey   string
	Model    string
}

type LLMSettingsInput struct {
	Provider           string `json:"provider"`
	BaseURL            string `json:"base_url"`
	APIKey             string `json:"api_key"`
	Model              string `json:"model"`
	KeepExistingAPIKey bool   `json:"keep_existing_api_key"`
	ClearAPIKey        bool   `json:"clear_api_key"`
}

type LLMSettingsView struct {
	Provider         string `json:"provider"`
	BaseURL          string `json:"base_url"`
	Model            string `json:"model"`
	APIKeyConfigured bool   `json:"api_key_configured"`
}

type LLMModelOption struct {
	ID string `json:"id"`
}

func NormalizeLLMProvider(value string) string {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "", LLMProviderRulebased:
		return LLMProviderRulebased
	case LLMProviderOpenAICompatible:
		return LLMProviderOpenAICompatible
	default:
		return strings.TrimSpace(strings.ToLower(value))
	}
}

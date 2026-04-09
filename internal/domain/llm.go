package domain

import (
	"errors"
	"strings"
)

const (
	LLMProviderRulebased        = "rulebased"
	LLMProviderOpenAICompatible = "openai_compatible"
	LLMProviderAnthropic        = "anthropic"
	LLMProviderGemini           = "gemini"
	LLMProviderXAI              = "xai"
)

type LLMProfile struct {
	Provider string
	BaseURL  string
	APIKey   string
	Model    string
}

type LLMProfileInput struct {
	Provider           string `json:"provider"`
	BaseURL            string `json:"base_url"`
	APIKey             string `json:"api_key"`
	Model              string `json:"model"`
	KeepExistingAPIKey bool   `json:"keep_existing_api_key"`
	ClearAPIKey        bool   `json:"clear_api_key"`
}

type LLMProfileView struct {
	Provider         string `json:"provider"`
	BaseURL          string `json:"base_url"`
	Model            string `json:"model"`
	APIKeyConfigured bool   `json:"api_key_configured"`
}

type LLMSettings struct {
	Provider           string
	BaseURL            string
	APIKey             string
	Model              string
	AgentProfiles      map[SpecialistAgent]LLMProfile
	ArbitrationProfile *LLMProfile
}

type LLMSettingsInput struct {
	Provider           string                              `json:"provider"`
	BaseURL            string                              `json:"base_url"`
	APIKey             string                              `json:"api_key"`
	Model              string                              `json:"model"`
	AgentProfiles      map[SpecialistAgent]LLMProfileInput `json:"agent_profiles,omitempty"`
	ArbitrationProfile *LLMProfileInput                    `json:"arbitration_profile,omitempty"`
	KeepExistingAPIKey bool                                `json:"keep_existing_api_key"`
	ClearAPIKey        bool                                `json:"clear_api_key"`
	TargetAgent        SpecialistAgent                     `json:"target_agent,omitempty"`
	TargetProfile      string                              `json:"target_profile,omitempty"`
}

type LLMSettingsView struct {
	Provider           string                             `json:"provider"`
	BaseURL            string                             `json:"base_url"`
	Model              string                             `json:"model"`
	AgentProfiles      map[SpecialistAgent]LLMProfileView `json:"agent_profiles,omitempty"`
	ArbitrationProfile *LLMProfileView                    `json:"arbitration_profile,omitempty"`
	APIKeyConfigured   bool                               `json:"api_key_configured"`
}

type LLMModelOption struct {
	ID string `json:"id"`
}

func NormalizeLLMProvider(value string) string {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "", LLMProviderRulebased:
		return LLMProviderRulebased
	case LLMProviderOpenAICompatible, LLMProviderAnthropic, LLMProviderGemini, LLMProviderXAI:
		return strings.TrimSpace(strings.ToLower(value))
	default:
		return strings.TrimSpace(strings.ToLower(value))
	}
}

func DefaultLLMBaseURLForProvider(provider string) string {
	switch NormalizeLLMProvider(provider) {
	case LLMProviderAnthropic:
		return "https://api.anthropic.com/v1"
	case LLMProviderGemini:
		return "https://generativelanguage.googleapis.com/v1beta"
	case LLMProviderXAI:
		return "https://api.x.ai/v1"
	case LLMProviderOpenAICompatible:
		return "https://api.openai.com/v1"
	default:
		return ""
	}
}

func ConfigurableLLMAgents() []SpecialistAgent {
	return []SpecialistAgent{
		SpecialistAgentLegal,
		SpecialistAgentFinance,
		SpecialistAgentBiz,
	}
}

func NormalizeLLMProfile(profile LLMProfile) LLMProfile {
	profile.Provider = NormalizeLLMProvider(profile.Provider)
	profile.BaseURL = strings.TrimRight(strings.TrimSpace(profile.BaseURL), "/")
	profile.APIKey = strings.TrimSpace(profile.APIKey)
	profile.Model = strings.TrimSpace(profile.Model)
	return profile
}

func NormalizeLLMAgentProfiles(profiles map[SpecialistAgent]LLMProfile) map[SpecialistAgent]LLMProfile {
	if len(profiles) == 0 {
		return nil
	}

	normalized := make(map[SpecialistAgent]LLMProfile, len(profiles))
	for agent, profile := range profiles {
		normalizedAgent := normalizeLLMProfileAgent(agent)
		normalizedProfile := NormalizeLLMProfile(profile)
		if isEmptyLLMProfile(normalizedProfile) {
			continue
		}
		normalized[normalizedAgent] = normalizedProfile
	}

	if len(normalized) == 0 {
		return nil
	}

	return normalized
}

func ValidateLLMAgentProfiles(profiles map[SpecialistAgent]LLMProfile) error {
	for agent := range profiles {
		if !isSupportedLLMProfileAgent(normalizeLLMProfileAgent(agent)) {
			return errors.New("存在不受支持的专家模型绑定，请仅保留法务、财务和商务专家。")
		}
	}

	return nil
}

func ResolveLLMProfile(defaultProfile LLMProfile, agentProfiles map[SpecialistAgent]LLMProfile, agent SpecialistAgent) LLMProfile {
	normalizedProfiles := NormalizeLLMAgentProfiles(agentProfiles)
	if profile, ok := normalizedProfiles[normalizeLLMProfileAgent(agent)]; ok {
		return profile
	}

	return NormalizeLLMProfile(defaultProfile)
}

func UsesExternalLLMProfile(profile LLMProfile) bool {
	return NormalizeLLMProvider(profile.Provider) != LLMProviderRulebased
}

func HasAnyExternalLLMProfile(defaultProfile LLMProfile, agentProfiles map[SpecialistAgent]LLMProfile) bool {
	if UsesExternalLLMProfile(defaultProfile) {
		return true
	}

	for _, profile := range NormalizeLLMAgentProfiles(agentProfiles) {
		if UsesExternalLLMProfile(profile) {
			return true
		}
	}

	return false
}

func ResolveArbitrationProfile(dedicated *LLMProfile, defaultProfile LLMProfile, agentProfiles map[SpecialistAgent]LLMProfile) (LLMProfile, bool) {
	if dedicated != nil {
		normalizedDedicated := NormalizeLLMProfile(*dedicated)
		if UsesExternalLLMProfile(normalizedDedicated) {
			return normalizedDedicated, true
		}
	}

	normalizedDefault := NormalizeLLMProfile(defaultProfile)
	if UsesExternalLLMProfile(normalizedDefault) {
		return normalizedDefault, true
	}

	normalizedProfiles := NormalizeLLMAgentProfiles(agentProfiles)
	for _, agent := range ConfigurableLLMAgents() {
		if profile, ok := normalizedProfiles[agent]; ok && UsesExternalLLMProfile(profile) {
			return profile, true
		}
	}

	return LLMProfile{}, false
}

func normalizeLLMProfileAgent(agent SpecialistAgent) SpecialistAgent {
	switch strings.TrimSpace(strings.ToLower(string(agent))) {
	case string(SpecialistAgentLegal):
		return SpecialistAgentLegal
	case string(SpecialistAgentFinance):
		return SpecialistAgentFinance
	case string(SpecialistAgentBiz), "biz":
		return SpecialistAgentBiz
	default:
		return SpecialistAgent(strings.TrimSpace(strings.ToLower(string(agent))))
	}
}

func isSupportedLLMProfileAgent(agent SpecialistAgent) bool {
	switch agent {
	case SpecialistAgentLegal, SpecialistAgentFinance, SpecialistAgentBiz:
		return true
	default:
		return false
	}
}

func isEmptyLLMProfile(profile LLMProfile) bool {
	normalized := NormalizeLLMProfile(profile)
	return normalized.Provider == LLMProviderRulebased &&
		normalized.BaseURL == "" &&
		normalized.APIKey == "" &&
		normalized.Model == ""
}

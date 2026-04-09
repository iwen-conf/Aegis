package domain

import (
	"strings"
	"time"
)

type PromptProfile struct {
	Agent                 SpecialistAgent `json:"agent"`
	Label                 string          `json:"label"`
	SystemPrompt          string          `json:"system_prompt"`
	ReviewInstructions    string          `json:"review_instructions"`
	ToolRequirements      string          `json:"tool_requirements"`
	MaxContextChars       int             `json:"max_context_chars"`
	MaxKnowledgeSnippets  int             `json:"max_knowledge_snippets"`
	MaxKnowledgeChars     int             `json:"max_knowledge_chars"`
	RequireExternalLookup bool            `json:"require_external_lookup"`
}

type PromptSettings struct {
	Profiles    []PromptProfile `json:"profiles"`
	Arbitration *PromptProfile  `json:"arbitration,omitempty"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type PromptSettingsInput struct {
	Profiles    []PromptProfile `json:"profiles"`
	Arbitration *PromptProfile  `json:"arbitration,omitempty"`
}

func (s PromptSettings) ProfileForAgent(agent SpecialistAgent) (PromptProfile, bool) {
	for _, profile := range s.Profiles {
		if profile.Agent == agent {
			return profile, true
		}
	}
	return PromptProfile{}, false
}

func (s PromptSettings) ArbitrationProfile() (PromptProfile, bool) {
	if s.Arbitration == nil {
		return PromptProfile{}, false
	}

	profile := NormalizePromptProfile(*s.Arbitration)
	profile.Agent = SpecialistAgentSystem
	if strings.TrimSpace(profile.Label) == "" {
		profile.Label = "仲裁专家"
	}
	return profile, true
}

func PromptLabel(agent SpecialistAgent) string {
	switch agent {
	case SpecialistAgentLegal:
		return "法务专家"
	case SpecialistAgentFinance:
		return "财务专家"
	case SpecialistAgentBiz:
		return "商务专家"
	case SpecialistAgentSystem:
		return "仲裁专家"
	default:
		return "审查专家"
	}
}

func NormalizePromptProfile(profile PromptProfile) PromptProfile {
	profile.Agent = normalizePromptAgent(profile.Agent)
	profile.Label = strings.TrimSpace(profile.Label)
	if profile.Label == "" {
		profile.Label = PromptLabel(profile.Agent)
	}
	profile.SystemPrompt = strings.TrimSpace(profile.SystemPrompt)
	profile.ReviewInstructions = strings.TrimSpace(profile.ReviewInstructions)
	profile.ToolRequirements = strings.TrimSpace(profile.ToolRequirements)
	if profile.MaxContextChars <= 0 {
		profile.MaxContextChars = 9000
	}
	if profile.MaxKnowledgeSnippets <= 0 {
		profile.MaxKnowledgeSnippets = 6
	}
	if profile.MaxKnowledgeChars <= 0 {
		profile.MaxKnowledgeChars = 2400
	}
	return profile
}

func NormalizePromptSettings(input PromptSettingsInput) PromptSettingsInput {
	normalized := PromptSettingsInput{
		Profiles: make([]PromptProfile, 0, len(input.Profiles)),
	}
	for _, profile := range input.Profiles {
		normalized.Profiles = append(normalized.Profiles, NormalizePromptProfile(profile))
	}
	if input.Arbitration != nil {
		profile := NormalizePromptProfile(*input.Arbitration)
		profile.Agent = SpecialistAgentSystem
		if strings.TrimSpace(profile.Label) == "" {
			profile.Label = "仲裁专家"
		}
		normalized.Arbitration = &profile
	}
	return normalized
}

func normalizePromptAgent(agent SpecialistAgent) SpecialistAgent {
	switch strings.TrimSpace(strings.ToLower(string(agent))) {
	case string(SpecialistAgentLegal):
		return SpecialistAgentLegal
	case string(SpecialistAgentFinance):
		return SpecialistAgentFinance
	case string(SpecialistAgentBiz), "biz":
		return SpecialistAgentBiz
	default:
		return agent
	}
}

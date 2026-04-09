package domain

import "testing"

func TestPromptSettingsHelpers(t *testing.T) {
	normalized := NormalizePromptProfile(PromptProfile{
		Agent:              "biz",
		SystemPrompt:       "  商务口径  ",
		ReviewInstructions: "  审查商务风险  ",
		ToolRequirements:   "  先查内部依据  ",
	})
	if normalized.Agent != SpecialistAgentBiz {
		t.Fatalf("expected business agent normalization, got %q", normalized.Agent)
	}
	if normalized.Label != PromptLabel(SpecialistAgentBiz) {
		t.Fatalf("expected business label, got %q", normalized.Label)
	}
	if normalized.MaxContextChars == 0 || normalized.MaxKnowledgeSnippets == 0 || normalized.MaxKnowledgeChars == 0 {
		t.Fatal("expected default prompt limits to be populated")
	}

	settings := PromptSettings{
		Profiles: []PromptProfile{normalized},
	}
	profile, ok := settings.ProfileForAgent(SpecialistAgentBiz)
	if !ok {
		t.Fatal("expected prompt profile lookup to succeed")
	}
	if profile.Agent != SpecialistAgentBiz {
		t.Fatalf("expected business profile, got %q", profile.Agent)
	}

	settings.Arbitration = &PromptProfile{
		Agent:              SpecialistAgentSystem,
		SystemPrompt:       "  仲裁口径  ",
		ReviewInstructions: "  审查跨域冲突  ",
		ToolRequirements:   "  只基于现有结论  ",
	}
	arbitrationProfile, ok := settings.ArbitrationProfile()
	if !ok {
		t.Fatal("expected arbitration profile lookup to succeed")
	}
	if arbitrationProfile.Agent != SpecialistAgentSystem {
		t.Fatalf("expected arbitration profile to normalize to system, got %q", arbitrationProfile.Agent)
	}
	if arbitrationProfile.Label != "仲裁专家" {
		t.Fatalf("expected arbitration label, got %q", arbitrationProfile.Label)
	}
}

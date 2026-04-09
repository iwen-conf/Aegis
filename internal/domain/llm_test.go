package domain

import "testing"

func TestNormalizeLLMProvider(t *testing.T) {
	if NormalizeLLMProvider("") != LLMProviderRulebased {
		t.Fatal("expected empty provider to default to rulebased")
	}
	if NormalizeLLMProvider("OPENAI_COMPATIBLE") != LLMProviderOpenAICompatible {
		t.Fatal("expected provider normalization to preserve openai_compatible")
	}
	if NormalizeLLMProvider("GEMINI") != LLMProviderGemini {
		t.Fatal("expected provider normalization to preserve gemini")
	}
	if got := DefaultLLMBaseURLForProvider(LLMProviderXAI); got != "https://api.x.ai/v1" {
		t.Fatalf("expected xAI default base URL, got %q", got)
	}
}

func TestNormalizeAndResolveLLMAgentProfiles(t *testing.T) {
	profiles := NormalizeLLMAgentProfiles(map[SpecialistAgent]LLMProfile{
		SpecialistAgent("LEGAL"): {
			Provider: " OPENAI_COMPATIBLE ",
			BaseURL:  "https://legal.example/v1/",
			Model:    " gpt-legal ",
		},
		SpecialistAgent("biz"): {
			Provider: LLMProviderOpenAICompatible,
			BaseURL:  "https://biz.example/v1",
			Model:    "claude-biz",
		},
		SpecialistAgent("finance"): {},
	})

	if got := profiles[SpecialistAgentLegal].Model; got != "gpt-legal" {
		t.Fatalf("expected legal profile to be normalized, got %q", got)
	}
	if got := profiles[SpecialistAgentBiz].Provider; got != LLMProviderOpenAICompatible {
		t.Fatalf("expected business provider to be normalized, got %q", got)
	}
	if _, ok := profiles[SpecialistAgentFinance]; ok {
		t.Fatal("expected empty profiles to be dropped")
	}

	fallback := ResolveLLMProfile(LLMProfile{
		Provider: LLMProviderOpenAICompatible,
		BaseURL:  "https://default.example/v1",
		Model:    "gpt-default",
	}, profiles, SpecialistAgentFinance)
	if fallback.Model != "gpt-default" {
		t.Fatalf("expected finance to fall back to the default profile, got %q", fallback.Model)
	}
}

func TestValidateAndDetectLLMAgentProfiles(t *testing.T) {
	if err := ValidateLLMAgentProfiles(map[SpecialistAgent]LLMProfile{
		SpecialistAgentSystem: {Model: "gpt-system"},
	}); err == nil {
		t.Fatal("expected unsupported agent profile to fail validation")
	}

	if HasAnyExternalLLMProfile(LLMProfile{Provider: LLMProviderRulebased}, nil) {
		t.Fatal("expected pure rulebased settings to report no external profile")
	}

	if !HasAnyExternalLLMProfile(LLMProfile{Provider: LLMProviderRulebased}, map[SpecialistAgent]LLMProfile{
		SpecialistAgentFinance: {Provider: LLMProviderOpenAICompatible, Model: "grok-finance"},
	}) {
		t.Fatal("expected agent-specific external profile to be detected")
	}

	profile, ok := ResolveArbitrationProfile(
		nil,
		LLMProfile{Provider: LLMProviderRulebased},
		map[SpecialistAgent]LLMProfile{
			SpecialistAgentBiz: {Provider: LLMProviderXAI, Model: "grok-biz"},
		},
	)
	if !ok || profile.Model != "grok-biz" {
		t.Fatalf("expected arbitration profile to fall back to the first external specialist profile, got %#v ok=%t", profile, ok)
	}
}

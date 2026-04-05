package domain

import "testing"

func TestNormalizeLLMProvider(t *testing.T) {
	if NormalizeLLMProvider("") != LLMProviderRulebased {
		t.Fatal("expected empty provider to default to rulebased")
	}
	if NormalizeLLMProvider("OPENAI_COMPATIBLE") != LLMProviderOpenAICompatible {
		t.Fatal("expected provider normalization to preserve openai_compatible")
	}
}

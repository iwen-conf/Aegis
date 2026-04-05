package domain

import "testing"

func TestNormalizeRetrieverProvider(t *testing.T) {
	if NormalizeRetrieverProvider("") != RetrieverProviderEmbedded {
		t.Fatal("expected empty provider to normalize to embedded")
	}
	if NormalizeRetrieverProvider("VECTORSTORE") != RetrieverProviderVectorstore {
		t.Fatal("expected vectorstore normalization")
	}
	if NormalizeRetrieverProvider("custom") != "custom" {
		t.Fatal("expected unknown provider to be preserved")
	}
}

package vectorstore

import (
	"context"
	"testing"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/retriever"
)

func TestDiagnoseWithLocalVectorstore(t *testing.T) {
	diagnostics, err := Diagnose(context.Background(), Config{
		Options:           retriever.Options{Strategy: retriever.StrategyHybrid},
		EmbeddingProvider: EmbeddingProviderHash,
		IndexBackend:      IndexBackendMemory,
	})
	if err != nil {
		t.Fatalf("Diagnose returned error: %v", err)
	}
	if diagnostics.OverallStatus != "ok" || len(diagnostics.Checks) != 2 {
		t.Fatalf("unexpected diagnostics payload: %#v", diagnostics)
	}
}

func TestBuildVectorIndexRejectsMissingQdrantURL(t *testing.T) {
	_, err := buildVectorIndex(normalizeConfig(Config{
		IndexBackend: IndexBackendQdrant,
	}), NewHashEmbedder(8))
	if err == nil {
		t.Fatal("expected qdrant backend without url to fail")
	}
}

func TestDiagnoseReturnsSuggestionsForBrokenVectorConfig(t *testing.T) {
	diagnostics, err := Diagnose(context.Background(), Config{
		Options:           retriever.Options{Strategy: retriever.StrategyHybrid},
		EmbeddingProvider: EmbeddingProviderOpenAICompatible,
		IndexBackend:      IndexBackendQdrant,
	})
	if err != nil {
		t.Fatalf("Diagnose returned error: %v", err)
	}
	if diagnostics.OverallStatus != "error" {
		t.Fatalf("expected error status, got %#v", diagnostics)
	}
	if len(diagnostics.Checks) < 2 || diagnostics.Checks[0].Suggestion == "" || diagnostics.Checks[1].Suggestion == "" {
		t.Fatalf("expected suggestions for broken config, got %#v", diagnostics.Checks)
	}
}

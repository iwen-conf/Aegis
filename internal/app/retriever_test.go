package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
)

func TestBuildKnowledgeStoreSupportsEmbeddedAndFile(t *testing.T) {
	logger := observability.NewLogger()

	store, closeFn, err := buildKnowledgeStore(context.Background(), Config{
		RetrieverProvider: "embedded",
	}, logger)
	if err != nil {
		t.Fatalf("buildKnowledgeStore embedded returned error: %v", err)
	}
	if closeFn != nil {
		_ = closeFn()
	}
	if store == nil {
		t.Fatal("expected embedded knowledge store")
	}

	path := filepath.Join(t.TempDir(), "knowledge.json")
	if err := os.WriteFile(path, []byte(`{"clauses":[],"precedents":[]}`), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	store, closeFn, err = buildKnowledgeStore(context.Background(), Config{
		RetrieverProvider: "file",
		KnowledgeFile:     path,
	}, logger)
	if err != nil {
		t.Fatalf("buildKnowledgeStore file returned error: %v", err)
	}
	if closeFn != nil {
		_ = closeFn()
	}
	if store == nil {
		t.Fatal("expected file knowledge store")
	}
}

func TestBuildKnowledgeStoreRejectsInvalidConfig(t *testing.T) {
	logger := observability.NewLogger()

	if _, _, err := buildKnowledgeStore(context.Background(), Config{
		RetrieverProvider: "postgres",
	}, logger); err == nil {
		t.Fatal("expected postgres backend without dsn to fail")
	}

	if _, _, err := buildKnowledgeStore(context.Background(), Config{
		RetrieverProvider: "unknown",
	}, logger); err == nil {
		t.Fatal("expected invalid backend to fail")
	}
}

func TestBuildKnowledgeStoreSupportsVectorstoreProvider(t *testing.T) {
	logger := observability.NewLogger()
	path := filepath.Join(t.TempDir(), "knowledge.json")
	if err := os.WriteFile(path, []byte(`{"clauses":[],"precedents":[]}`), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	store, closeFn, err := buildKnowledgeStore(context.Background(), Config{
		RetrieverProvider:       "vectorstore",
		KnowledgeFile:           path,
		RetrieverStrategy:       "hybrid",
		RetrieverResultLimit:    4,
		RetrieverCandidateLimit: 20,
	}, logger)
	if err != nil {
		t.Fatalf("buildKnowledgeStore vectorstore returned error: %v", err)
	}
	if closeFn != nil {
		_ = closeFn()
	}
	if store == nil {
		t.Fatal("expected vectorstore knowledge store")
	}
}

func TestBuildKnowledgeStoreRejectsInvalidVectorEmbeddingConfig(t *testing.T) {
	logger := observability.NewLogger()
	path := filepath.Join(t.TempDir(), "knowledge.json")
	if err := os.WriteFile(path, []byte(`{"clauses":[],"precedents":[]}`), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	if _, _, err := buildKnowledgeStore(context.Background(), Config{
		RetrieverProvider:       "vectorstore",
		KnowledgeFile:           path,
		VectorEmbeddingProvider: "openai_compatible",
	}, logger); err == nil {
		t.Fatal("expected openai-compatible vector embeddings without credentials to fail")
	}
}

func TestBuildKnowledgeStoreRejectsMissingQdrantURL(t *testing.T) {
	logger := observability.NewLogger()
	path := filepath.Join(t.TempDir(), "knowledge.json")
	if err := os.WriteFile(path, []byte(`{"clauses":[],"precedents":[]}`), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	if _, _, err := buildKnowledgeStore(context.Background(), Config{
		RetrieverProvider:  "vectorstore",
		KnowledgeFile:      path,
		VectorIndexBackend: "qdrant",
	}, logger); err == nil {
		t.Fatal("expected qdrant backend without base url to fail")
	}
}

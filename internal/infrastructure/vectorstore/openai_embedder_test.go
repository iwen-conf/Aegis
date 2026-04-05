package vectorstore

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestOpenAIEmbedderRequestsEmbeddings(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/embeddings" {
			http.NotFound(w, r)
			return
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("expected auth header, got %q", got)
		}

		var request embeddingsRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if request.Model != "text-embedding-test" {
			t.Fatalf("expected model text-embedding-test, got %q", request.Model)
		}

		_ = json.NewEncoder(w).Encode(embeddingsResponse{
			Data: []struct {
				Embedding []float64 `json:"embedding"`
				Index     int       `json:"index"`
			}{
				{Embedding: []float64{0.1, 0.2}, Index: 0},
				{Embedding: []float64{0.3, 0.4}, Index: 1},
			},
		})
	}))
	defer server.Close()

	embedder := NewOpenAIEmbedder(OpenAIEmbedderConfig{
		BaseURL:    server.URL,
		APIKey:     "test-key",
		Model:      "text-embedding-test",
		Dimensions: 2,
		Timeout:    5 * time.Second,
	})

	vectors, err := embedder.EmbedTexts(context.Background(), []string{"hello", "world"})
	if err != nil {
		t.Fatalf("EmbedTexts returned error: %v", err)
	}
	if len(vectors) != 2 || len(vectors[0]) != 2 || vectors[1][1] != 0.4 {
		t.Fatalf("unexpected embeddings response: %#v", vectors)
	}
	if embedder.Dimensions() != 2 {
		t.Fatalf("expected dimensions 2, got %d", embedder.Dimensions())
	}

	message, err := embedder.TestConnection(context.Background())
	if err != nil {
		t.Fatalf("TestConnection returned error: %v", err)
	}
	if message == "" {
		t.Fatal("expected connection message")
	}
}

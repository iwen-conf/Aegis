package openai

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestListModelsSortsResults(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("expected auth header, got %q", got)
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"model-z"},{"id":"model-a"}]}`))
	}))
	defer server.Close()

	items, err := ListModels(context.Background(), server.URL, "test-key", 5*time.Second)
	if err != nil {
		t.Fatalf("ListModels returned error: %v", err)
	}
	if len(items) != 2 || items[0].ID != "model-a" || items[1].ID != "model-z" {
		t.Fatalf("expected sorted model list, got %#v", items)
	}
}

package memory

import (
	"context"
	"testing"
)

func TestIdempotencyStoreKeepsFirstValuePerScopeAndKey(t *testing.T) {
	store := NewIdempotencyStore()

	if err := store.Save(context.Background(), "create_review", "key-1", "task-1"); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	if err := store.Save(context.Background(), "create_review", "key-1", "task-2"); err != nil {
		t.Fatalf("second Save returned error: %v", err)
	}

	value, ok, err := store.Get(context.Background(), "create_review", "key-1")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if !ok || value != "task-1" {
		t.Fatalf("expected first stored value task-1, got ok=%t value=%q", ok, value)
	}
}

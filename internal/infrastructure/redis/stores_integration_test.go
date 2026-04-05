package redis

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestCheckpointStoreRoundTripWithMiniredis(t *testing.T) {
	server := miniredis.RunT(t)
	store, err := NewCheckpointStore(context.Background(), "redis://"+server.Addr()+"/0", time.Hour)
	if err != nil {
		t.Fatalf("NewCheckpointStore returned error: %v", err)
	}
	defer store.Close()

	checkpoint := &domain.ReviewCheckpoint{
		CheckpointID: "checkpoint_001",
		ScopeID:      "north",
		TaskID:       "task_001",
		CreatedAt:    time.Now(),
	}
	if err := store.Save(context.Background(), checkpoint); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	if err := store.SetGraph(context.Background(), checkpoint.CheckpointID, []byte("graph-state")); err != nil {
		t.Fatalf("SetGraph returned error: %v", err)
	}

	got, err := store.Get(context.Background(), checkpoint.CheckpointID, checkpoint.ScopeID)
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if got.TaskID != checkpoint.TaskID {
		t.Fatalf("expected task id %s, got %s", checkpoint.TaskID, got.TaskID)
	}
	graph, ok, err := store.GetGraph(context.Background(), checkpoint.CheckpointID)
	if err != nil || !ok || string(graph) != "graph-state" {
		t.Fatalf("expected graph state round trip, got ok=%t err=%v graph=%q", ok, err, string(graph))
	}

	if metadataRedisKey(checkpoint.CheckpointID) == graphRedisKey(checkpoint.CheckpointID) {
		t.Fatal("expected metadata and graph keys to differ")
	}

	if err := store.Delete(context.Background(), checkpoint.CheckpointID); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}
	if _, err := store.Get(context.Background(), checkpoint.CheckpointID, checkpoint.ScopeID); err != domain.ErrCheckpointNotFound {
		t.Fatalf("expected ErrCheckpointNotFound after delete, got %v", err)
	}
}

func TestIdempotencyStoreRoundTripWithMiniredis(t *testing.T) {
	server := miniredis.RunT(t)
	store, err := NewIdempotencyStore(context.Background(), "redis://"+server.Addr()+"/0", time.Hour)
	if err != nil {
		t.Fatalf("NewIdempotencyStore returned error: %v", err)
	}
	defer store.Close()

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
	if idempotencyRedisKey("create_review", "key-1") == "" {
		t.Fatal("expected idempotency key helper to return value")
	}
}

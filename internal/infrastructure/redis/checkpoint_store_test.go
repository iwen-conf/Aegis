package redis

import (
	"testing"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestCheckpointJSONRoundTrip(t *testing.T) {
	checkpoint := &domain.ReviewCheckpoint{
		CheckpointID:     "checkpoint_001",
		ScopeID:          "north",
		TaskID:           "task_001",
		CurrentStage:     domain.StageHumanReview,
		PendingQuestions: []string{"请确认付款节点。"},
		CreatedAt:        time.Now(),
	}

	blob, err := marshalCheckpoint(checkpoint)
	if err != nil {
		t.Fatalf("marshalCheckpoint returned error: %v", err)
	}

	got, err := unmarshalCheckpoint(blob)
	if err != nil {
		t.Fatalf("unmarshalCheckpoint returned error: %v", err)
	}

	if got.CheckpointID != checkpoint.CheckpointID {
		t.Fatalf("expected checkpoint id %s, got %s", checkpoint.CheckpointID, got.CheckpointID)
	}
	if got.TaskID != checkpoint.TaskID {
		t.Fatalf("expected task id %s, got %s", checkpoint.TaskID, got.TaskID)
	}
}

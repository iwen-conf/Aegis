package resume

import (
	"errors"
	"testing"

	adkcheckpoint "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/adk/checkpoint"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestPrepareReviewResumeNormalizesDecision(t *testing.T) {
	task := &domain.ContractReviewTask{
		TaskID:       "review_abc123",
		ScopeID:      "north",
		Revision:     2,
		CheckpointID: adkcheckpoint.BuildReviewID("north", "review_abc123", 2, domain.StageHumanReview),
	}
	checkpoint := &domain.ReviewCheckpoint{
		CheckpointID: task.CheckpointID,
		ScopeID:      task.ScopeID,
		TaskID:       task.TaskID,
		CurrentStage: domain.StageHumanReview,
		InterruptIDs: []string{"interrupt-1"},
	}

	input, err := PrepareReviewResume(task, checkpoint, domain.HumanReviewDecision{
		Action:              "NEEDS_CHANGES",
		Reviewer:            " ",
		Notes:               "  请补充分期付款条款。 ",
		ArbitrationFeedback: domain.ArbitrationFeedbackWrong,
	})
	if err != nil {
		t.Fatalf("PrepareReviewResume() returned error: %v", err)
	}
	if input.Decision.Action != "needs_changes" {
		t.Fatalf("expected normalized action needs_changes, got %s", input.Decision.Action)
	}
	if input.Decision.Reviewer != "人工复核" {
		t.Fatalf("expected default reviewer 人工复核, got %s", input.Decision.Reviewer)
	}
	if input.Decision.Notes != "请补充分期付款条款。" {
		t.Fatalf("expected trimmed notes, got %q", input.Decision.Notes)
	}
	if input.Decision.ArbitrationFeedback != domain.ArbitrationFeedbackWrong {
		t.Fatalf("expected arbitration feedback to be preserved, got %q", input.Decision.ArbitrationFeedback)
	}
	if input.Checkpoint.TaskID != task.TaskID {
		t.Fatalf("expected checkpoint task id %s, got %s", task.TaskID, input.Checkpoint.TaskID)
	}
	if len(input.Interrupts) != 1 || input.Interrupts[0] != "interrupt-1" {
		t.Fatalf("expected interrupt ids to be preserved, got %#v", input.Interrupts)
	}
	targets := input.ResumeTargets()
	if len(targets) != 1 {
		t.Fatalf("expected one resume target, got %d", len(targets))
	}
	if _, ok := targets["interrupt-1"]; !ok {
		t.Fatalf("expected interrupt-1 to be a resume target, got %#v", targets)
	}
}

func TestPrepareReviewResumeRejectsInvalidCheckpoint(t *testing.T) {
	task := &domain.ContractReviewTask{
		TaskID:       "review_abc123",
		ScopeID:      "north",
		Revision:     1,
		CheckpointID: "invalid",
	}
	checkpoint := &domain.ReviewCheckpoint{
		CheckpointID: "invalid",
		ScopeID:      task.ScopeID,
		TaskID:       task.TaskID,
		CurrentStage: domain.StageHumanReview,
		InterruptIDs: []string{"interrupt-1"},
	}

	_, err := PrepareReviewResume(task, checkpoint, domain.HumanReviewDecision{})
	if !errors.Is(err, domain.ErrCheckpointInvalid) {
		t.Fatalf("expected ErrCheckpointInvalid, got %v", err)
	}
}

func TestPrepareReviewResumeRejectsCheckpointMismatch(t *testing.T) {
	task := &domain.ContractReviewTask{
		TaskID:       "review_abc123",
		ScopeID:      "north",
		Revision:     1,
		CheckpointID: adkcheckpoint.BuildReviewID("north", "review_abc123", 1, domain.StageHumanReview),
	}
	checkpoint := &domain.ReviewCheckpoint{
		CheckpointID: adkcheckpoint.BuildReviewID("south", "review_other", 1, domain.StageHumanReview),
		ScopeID:      "south",
		TaskID:       "review_other",
		CurrentStage: domain.StageHumanReview,
		InterruptIDs: []string{"interrupt-1"},
	}

	_, err := PrepareReviewResume(task, checkpoint, domain.HumanReviewDecision{})
	if !errors.Is(err, domain.ErrCheckpointMismatch) {
		t.Fatalf("expected ErrCheckpointMismatch, got %v", err)
	}
}

func TestNormalizeAction(t *testing.T) {
	if got := NormalizeAction("approved"); got != "approved" {
		t.Fatalf("NormalizeAction(approved) = %s", got)
	}
	if got := NormalizeAction(" unexpected "); got != "reviewed" {
		t.Fatalf("NormalizeAction(unexpected) = %s, want reviewed", got)
	}
}

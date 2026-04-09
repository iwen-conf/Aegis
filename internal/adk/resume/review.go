package resume

import (
	"strings"
	"time"

	adkcheckpoint "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/adk/checkpoint"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

type ReviewResumeInput struct {
	Checkpoint adkcheckpoint.ReviewCheckpointRef
	Interrupts []string
	Decision   domain.HumanReviewDecision
}

func PrepareReviewResume(task *domain.ContractReviewTask, checkpoint *domain.ReviewCheckpoint, decision domain.HumanReviewDecision) (ReviewResumeInput, error) {
	if task == nil {
		return ReviewResumeInput{}, domain.ErrReviewTaskNotFound
	}
	if checkpoint == nil || strings.TrimSpace(checkpoint.CheckpointID) == "" {
		return ReviewResumeInput{}, domain.ErrCheckpointNotFound
	}

	checkpointRef, err := adkcheckpoint.ParseReviewID(checkpoint.CheckpointID)
	if err != nil {
		return ReviewResumeInput{}, domain.ErrCheckpointInvalid
	}
	if strings.TrimSpace(task.CheckpointID) == "" {
		return ReviewResumeInput{}, domain.ErrCheckpointNotFound
	}
	if checkpoint.CheckpointID != task.CheckpointID {
		return ReviewResumeInput{}, domain.ErrCheckpointMismatch
	}
	if checkpointRef.ScopeID != strings.TrimSpace(task.ScopeID) || strings.TrimSpace(checkpoint.ScopeID) != strings.TrimSpace(task.ScopeID) {
		return ReviewResumeInput{}, domain.ErrCheckpointMismatch
	}
	if checkpointRef.TaskID != task.TaskID || checkpoint.TaskID != task.TaskID {
		return ReviewResumeInput{}, domain.ErrCheckpointMismatch
	}
	if checkpointRef.Revision != normalizedRevision(task.Revision) {
		return ReviewResumeInput{}, domain.ErrCheckpointMismatch
	}
	if checkpointRef.Stage != domain.StageHumanReview || checkpoint.CurrentStage != domain.StageHumanReview {
		return ReviewResumeInput{}, domain.ErrCheckpointMismatch
	}
	if len(checkpoint.InterruptIDs) == 0 {
		return ReviewResumeInput{}, domain.ErrCheckpointInvalid
	}

	normalized := decision
	normalized.Action = NormalizeAction(decision.Action)
	normalized.Reviewer = strings.TrimSpace(decision.Reviewer)
	normalized.Notes = strings.TrimSpace(decision.Notes)
	normalized.ArbitrationFeedback = domain.NormalizeArbitrationFeedback(string(decision.ArbitrationFeedback))
	if normalized.Reviewer == "" {
		normalized.Reviewer = "人工复核"
	}
	if normalized.DecidedAt.IsZero() {
		normalized.DecidedAt = time.Now()
	}

	return ReviewResumeInput{
		Checkpoint: checkpointRef,
		Interrupts: append([]string(nil), checkpoint.InterruptIDs...),
		Decision:   normalized,
	}, nil
}

func (i ReviewResumeInput) ResumeTargets() map[string]any {
	targets := make(map[string]any, len(i.Interrupts))
	for _, interruptID := range i.Interrupts {
		if strings.TrimSpace(interruptID) == "" {
			continue
		}
		targets[interruptID] = i.Decision
	}
	return targets
}

func NormalizeAction(action string) string {
	value := strings.TrimSpace(strings.ToLower(action))
	switch value {
	case "approved", "rejected", "needs_changes":
		return value
	default:
		return "reviewed"
	}
}

func normalizedRevision(revision int) int {
	if revision <= 0 {
		return 1
	}
	return revision
}

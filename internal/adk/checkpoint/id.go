package checkpoint

import (
	"fmt"
	"strconv"
	"strings"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

const (
	reviewCheckpointNamespace = "review"
	defaultWorkflowVersion    = "v1"
)

type ReviewCheckpointRef struct {
	Namespace string
	Version   string
	ScopeID   string
	TaskID    string
	Revision  int
	Stage     domain.ReviewStage
}

func ReviewID(task *domain.ContractReviewTask, stage domain.ReviewStage) string {
	if task == nil {
		return BuildReviewID("", "", 1, stage)
	}
	return BuildReviewID(task.ScopeID, task.TaskID, normalizedRevision(task.Revision), stage)
}

func BuildReviewID(scopeID, taskID string, revision int, stage domain.ReviewStage) string {
	return fmt.Sprintf(
		"%s:%s:%s:%s:r%d:%s",
		reviewCheckpointNamespace,
		defaultWorkflowVersion,
		scopeToken(scopeID),
		strings.TrimSpace(taskID),
		normalizedRevision(revision),
		strings.TrimSpace(string(stage)),
	)
}

func ParseReviewID(value string) (ReviewCheckpointRef, error) {
	parts := strings.Split(strings.TrimSpace(value), ":")
	if len(parts) != 5 && len(parts) != 6 {
		return ReviewCheckpointRef{}, fmt.Errorf("invalid checkpoint id format")
	}
	if parts[0] != reviewCheckpointNamespace {
		return ReviewCheckpointRef{}, fmt.Errorf("invalid checkpoint namespace %q", parts[0])
	}
	if strings.TrimSpace(parts[1]) == "" {
		return ReviewCheckpointRef{}, fmt.Errorf("invalid checkpoint version")
	}
	taskIndex := 2
	scopeID := ""
	if len(parts) == 6 {
		scopeID = scopeFromToken(parts[2])
		taskIndex = 3
	}
	if strings.TrimSpace(parts[taskIndex]) == "" {
		return ReviewCheckpointRef{}, fmt.Errorf("invalid checkpoint task id")
	}
	revisionIndex := taskIndex + 1
	stageIndex := taskIndex + 2
	if !strings.HasPrefix(parts[revisionIndex], "r") {
		return ReviewCheckpointRef{}, fmt.Errorf("invalid checkpoint revision %q", parts[revisionIndex])
	}
	revision, err := strconv.Atoi(strings.TrimPrefix(parts[revisionIndex], "r"))
	if err != nil || revision <= 0 {
		return ReviewCheckpointRef{}, fmt.Errorf("invalid checkpoint revision %q", parts[revisionIndex])
	}
	stage := domain.ReviewStage(strings.TrimSpace(parts[stageIndex]))
	if stage == "" {
		return ReviewCheckpointRef{}, fmt.Errorf("invalid checkpoint stage")
	}

	return ReviewCheckpointRef{
		Namespace: parts[0],
		Version:   parts[1],
		ScopeID:   scopeID,
		TaskID:    parts[taskIndex],
		Revision:  revision,
		Stage:     stage,
	}, nil
}

func normalizedRevision(revision int) int {
	if revision <= 0 {
		return 1
	}
	return revision
}

func scopeToken(scopeID string) string {
	trimmed := strings.TrimSpace(scopeID)
	if trimmed == "" {
		return "_global"
	}
	return trimmed
}

func scopeFromToken(value string) string {
	if strings.TrimSpace(value) == "" || strings.TrimSpace(value) == "_global" {
		return ""
	}
	return strings.TrimSpace(value)
}

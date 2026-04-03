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
	TaskID    string
	Revision  int
	Stage     domain.ReviewStage
}

func ReviewID(task *domain.ContractReviewTask, stage domain.ReviewStage) string {
	if task == nil {
		return BuildReviewID("", 1, stage)
	}
	return BuildReviewID(task.TaskID, normalizedRevision(task.Revision), stage)
}

func BuildReviewID(taskID string, revision int, stage domain.ReviewStage) string {
	return fmt.Sprintf(
		"%s:%s:%s:r%d:%s",
		reviewCheckpointNamespace,
		defaultWorkflowVersion,
		strings.TrimSpace(taskID),
		normalizedRevision(revision),
		strings.TrimSpace(string(stage)),
	)
}

func ParseReviewID(value string) (ReviewCheckpointRef, error) {
	parts := strings.Split(strings.TrimSpace(value), ":")
	if len(parts) != 5 {
		return ReviewCheckpointRef{}, fmt.Errorf("invalid checkpoint id format")
	}
	if parts[0] != reviewCheckpointNamespace {
		return ReviewCheckpointRef{}, fmt.Errorf("invalid checkpoint namespace %q", parts[0])
	}
	if strings.TrimSpace(parts[1]) == "" {
		return ReviewCheckpointRef{}, fmt.Errorf("invalid checkpoint version")
	}
	if strings.TrimSpace(parts[2]) == "" {
		return ReviewCheckpointRef{}, fmt.Errorf("invalid checkpoint task id")
	}
	if !strings.HasPrefix(parts[3], "r") {
		return ReviewCheckpointRef{}, fmt.Errorf("invalid checkpoint revision %q", parts[3])
	}
	revision, err := strconv.Atoi(strings.TrimPrefix(parts[3], "r"))
	if err != nil || revision <= 0 {
		return ReviewCheckpointRef{}, fmt.Errorf("invalid checkpoint revision %q", parts[3])
	}
	stage := domain.ReviewStage(strings.TrimSpace(parts[4]))
	if stage == "" {
		return ReviewCheckpointRef{}, fmt.Errorf("invalid checkpoint stage")
	}

	return ReviewCheckpointRef{
		Namespace: parts[0],
		Version:   parts[1],
		TaskID:    parts[2],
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

package branch

import (
	"context"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/workflow/mapping"
)

const (
	RouteNotify = "notify"
	RouteReport = "report"
)

func ReviewTargets() map[string]bool {
	return map[string]bool{
		RouteNotify: true,
		RouteReport: true,
	}
}

func SelectReviewRoute(task *domain.ContractReviewTask) string {
	if task != nil && task.NeedsHumanReview {
		return RouteNotify
	}
	return RouteReport
}

func SelectReviewRouteFromPayload(_ context.Context, payload map[string]any) (string, error) {
	task, err := mapping.Task(payload)
	if err != nil {
		return "", err
	}
	return SelectReviewRoute(task), nil
}

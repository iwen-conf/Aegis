package branch

import (
	"context"
	"testing"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/workflow/mapping"
)

func TestSelectReviewRoute(t *testing.T) {
	tests := []struct {
		name string
		task *domain.ContractReviewTask
		want string
	}{
		{
			name: "direct report when human review not needed",
			task: &domain.ContractReviewTask{NeedsHumanReview: false},
			want: RouteReport,
		},
		{
			name: "notify when human review required",
			task: &domain.ContractReviewTask{NeedsHumanReview: true},
			want: RouteNotify,
		},
		{
			name: "nil task defaults to report",
			task: nil,
			want: RouteReport,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := SelectReviewRoute(test.task); got != test.want {
				t.Fatalf("SelectReviewRoute() = %s, want %s", got, test.want)
			}
		})
	}
}

func TestSelectReviewRouteFromPayload(t *testing.T) {
	task := &domain.ContractReviewTask{
		TaskID:           "task_001",
		NeedsHumanReview: true,
	}

	got, err := SelectReviewRouteFromPayload(context.Background(), mapping.StartPayload(task, "sample.txt", []byte("contract")))
	if err != nil {
		t.Fatalf("SelectReviewRouteFromPayload() returned error: %v", err)
	}
	if got != RouteNotify {
		t.Fatalf("SelectReviewRouteFromPayload() = %s, want %s", got, RouteNotify)
	}
}

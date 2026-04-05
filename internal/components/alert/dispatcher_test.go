package alert

import (
	"context"
	"strings"
	"testing"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestDispatcherQueuesHumanReviewAlert(t *testing.T) {
	dispatcher := NewDispatcher()

	result, err := dispatcher.SendHumanReviewAlert(context.Background(), &domain.ContractReviewTask{
		TaskID: "task_001",
	})
	if err != nil {
		t.Fatalf("SendHumanReviewAlert returned error: %v", err)
	}
	if result.Status != "queued" {
		t.Fatalf("expected queued status, got %q", result.Status)
	}
	if !strings.Contains(result.Message, "task_001") {
		t.Fatalf("expected alert message to contain task id, got %q", result.Message)
	}
}

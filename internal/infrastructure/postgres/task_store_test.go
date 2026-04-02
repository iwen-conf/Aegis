package postgres

import (
	"testing"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestTaskJSONRoundTrip(t *testing.T) {
	task := &domain.ContractReviewTask{
		TaskID:           "task_001",
		ContractName:     "测试合同",
		ContractType:     domain.ContractTypeSoftwareDevelopment,
		Status:           domain.TaskStatusAwaitingHumanReview,
		CurrentStage:     domain.StageHumanReview,
		Blocks:           map[string]string{"clause_01": "付款方式为一次性全款。"},
		RuleHits:         []string{"ambiguous_terms"},
		NeedsHumanReview: true,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	blob, err := marshalTask(task)
	if err != nil {
		t.Fatalf("marshalTask returned error: %v", err)
	}

	got, err := unmarshalTask(blob)
	if err != nil {
		t.Fatalf("unmarshalTask returned error: %v", err)
	}

	if got.TaskID != task.TaskID {
		t.Fatalf("expected task id %s, got %s", task.TaskID, got.TaskID)
	}
	if got.ContractType != task.ContractType {
		t.Fatalf("expected contract type %s, got %s", task.ContractType, got.ContractType)
	}
}

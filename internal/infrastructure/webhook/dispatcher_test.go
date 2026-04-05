package webhook

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestDispatcherSendsOnceWithRedisIdempotency(t *testing.T) {
	redisServer := miniredis.RunT(t)

	var requests int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	dispatcher, err := NewDispatcher(context.Background(), server.URL, fmt.Sprintf("redis://%s/0", redisServer.Addr()), time.Hour)
	if err != nil {
		t.Fatalf("NewDispatcher returned error: %v", err)
	}
	defer dispatcher.Close()

	task := testTask()

	first, err := dispatcher.SendHumanReviewAlert(context.Background(), task)
	if err != nil {
		t.Fatalf("first SendHumanReviewAlert returned error: %v", err)
	}
	if first.Status != "sent" {
		t.Fatalf("expected first alert status sent, got %s", first.Status)
	}

	second, err := dispatcher.SendHumanReviewAlert(context.Background(), task)
	if err != nil {
		t.Fatalf("second SendHumanReviewAlert returned error: %v", err)
	}
	if second.Status != "already_sent" {
		t.Fatalf("expected second alert status already_sent, got %s", second.Status)
	}
	if got := atomic.LoadInt32(&requests); got != 1 {
		t.Fatalf("expected exactly one webhook request, got %d", got)
	}
}

func TestDispatcherReleasesLockOnFailure(t *testing.T) {
	redisServer := miniredis.RunT(t)

	var succeed atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !succeed.Load() {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	dispatcher, err := NewDispatcher(context.Background(), server.URL, fmt.Sprintf("redis://%s/0", redisServer.Addr()), time.Hour)
	if err != nil {
		t.Fatalf("NewDispatcher returned error: %v", err)
	}
	defer dispatcher.Close()

	task := testTask()
	if _, err := dispatcher.SendHumanReviewAlert(context.Background(), task); err == nil {
		t.Fatal("expected first dispatch to fail")
	}

	succeed.Store(true)
	result, err := dispatcher.SendHumanReviewAlert(context.Background(), task)
	if err != nil {
		t.Fatalf("second SendHumanReviewAlert returned error: %v", err)
	}
	if result.Status != "sent" {
		t.Fatalf("expected sent status after retry, got %s", result.Status)
	}
}

func TestBuildPayloadIncludesSummary(t *testing.T) {
	payload, err := buildPayload(testTask())
	if err != nil {
		t.Fatalf("buildPayload returned error: %v", err)
	}

	blob, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("json.Marshal returned error: %v", err)
	}

	if len(blob) == 0 || payload.Summary == "" {
		t.Fatal("expected serialized payload with summary")
	}
}

func TestNewDispatcherRejectsInsecureRemoteWebhookURL(t *testing.T) {
	redisServer := miniredis.RunT(t)

	if _, err := NewDispatcher(context.Background(), "http://example.com/hook", fmt.Sprintf("redis://%s/0", redisServer.Addr()), time.Hour); err == nil {
		t.Fatal("expected insecure remote webhook url to fail")
	}
}

func testTask() *domain.ContractReviewTask {
	report := &domain.ReviewReport{
		TaskID:              "review_test",
		Summary:             "系统已完成初步审查，当前任务正在等待人工复核。",
		RecommendedNextStep: "请由法务负责人确认高风险条款和待确认问题。",
		Counts: domain.ReviewCounts{
			High:   1,
			Medium: 1,
			Low:    0,
		},
		RiskItems: []domain.RiskItem{
			{
				ID:             "risk_1",
				RiskLevel:      domain.RiskLevelHigh,
				Title:          "源代码归属存在重大风险",
				Description:    "合同显示源代码归乙方所有。",
				Recommendation: "建议明确源代码归属。",
				SourceAgent:    domain.SpecialistAgentLegal,
				CreatedAt:      time.Now(),
			},
		},
		GeneratedAt: time.Now(),
	}

	return &domain.ContractReviewTask{
		TaskID:           "review_test",
		ContractName:     "测试合同",
		ContractType:     domain.ContractTypeSoftwareDevelopment,
		Status:           domain.TaskStatusAwaitingHumanReview,
		CurrentStage:     domain.StageHumanReview,
		NeedsHumanReview: true,
		PendingQuestions: []string{"请确认是否接受当前争议解决地安排。"},
		RiskItems:        append([]domain.RiskItem(nil), report.RiskItems...),
		Report:           report,
	}
}

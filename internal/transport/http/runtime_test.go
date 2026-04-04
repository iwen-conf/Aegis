package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	adkrunner "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/adk/runner"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/alert"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/parser"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/reporter"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/retriever"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/rules"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/memory"
	rulebasedmodel "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/model/rulebased"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/service"
	reviewworkflow "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/workflow/review"
)

func TestGetReviewRuntimeReturnsResumeAction(t *testing.T) {
	handler, reviewService := newTestHandler(t, AuthConfig{})

	task, err := reviewService.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "高风险合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		Content: `
甲方：某科技公司
乙方：某软件公司

争议由乙方所在地法院管辖。
付款方式为一次性全款。
按行业惯例处理验收事项。
源码归乙方所有。
`,
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/reviews/"+task.TaskID+"/runtime", nil)
	recorder := httptest.NewRecorder()
	handler.Routes().ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}

	var response struct {
		Message string                  `json:"message"`
		Data    adkrunner.ReviewRuntime `json:"data"`
		Runtime adkrunner.ReviewRuntime `json:"runtime"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.Runtime.TaskID != task.TaskID {
		t.Fatalf("expected task id %s, got %s", task.TaskID, response.Runtime.TaskID)
	}
	if response.Runtime.ResumeAction != adkrunner.ResumeActionSubmitHumanReview {
		t.Fatalf("expected resume action %s, got %s", adkrunner.ResumeActionSubmitHumanReview, response.Runtime.ResumeAction)
	}
	if !response.Runtime.NeedsHumanReview {
		t.Fatal("expected runtime to report needs_human_review=true")
	}
	if response.Runtime.CurrentStage != domain.StageHumanReview {
		t.Fatalf("expected runtime stage %s, got %s", domain.StageHumanReview, response.Runtime.CurrentStage)
	}
}

func TestGetReviewRuntimeReturnsNotFound(t *testing.T) {
	handler, _ := newTestHandler(t, AuthConfig{})

	req := httptest.NewRequest(http.MethodGet, "/v1/reviews/review_missing/runtime", nil)
	recorder := httptest.NewRecorder()
	handler.Routes().ServeHTTP(recorder, req)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", recorder.Code)
	}
}

func TestCreateReviewReturnsRuntimeEnvelope(t *testing.T) {
	handler, _ := newTestHandler(t, AuthConfig{})

	req := httptest.NewRequest(http.MethodPost, "/v1/reviews", strings.NewReader(`{
		"contract_name":"标准开发合同",
		"contract_type":"software_development_agreement",
		"content":"甲方：某科技公司\n乙方：某软件公司\n\n项目交付包括源码、文档和部署说明。\n验收期为10个工作日。\n付款安排为首付款、里程碑付款和尾款。\n开具增值税专用发票。"
	}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.Routes().ServeHTTP(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", recorder.Code)
	}

	var response struct {
		Message string                    `json:"message"`
		Data    domain.ContractReviewTask `json:"data"`
		Runtime adkrunner.ReviewRuntime   `json:"runtime"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.Data.TaskID == "" {
		t.Fatal("expected task data to be present")
	}
	if response.Runtime.TaskID != response.Data.TaskID {
		t.Fatalf("expected runtime task id %s, got %s", response.Data.TaskID, response.Runtime.TaskID)
	}
}

func TestResumeReviewReturnsRuntimeEnvelope(t *testing.T) {
	handler, reviewService := newTestHandler(t, AuthConfig{})

	task, err := reviewService.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "待复核合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		Content: `
甲方：某科技公司
乙方：某软件公司

付款方式为一次性全款。
按行业惯例处理交付验收。
`,
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/v1/reviews/"+task.TaskID+"/resume", strings.NewReader(`{
		"reviewer":"法务负责人",
		"action":"needs_changes",
		"notes":"请补充分期付款和明确验收标准。"
	}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.Routes().ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}

	var response struct {
		Message string                    `json:"message"`
		Data    domain.ContractReviewTask `json:"data"`
		Runtime adkrunner.ReviewRuntime   `json:"runtime"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.Runtime.TaskID != response.Data.TaskID {
		t.Fatalf("expected runtime task id %s, got %s", response.Data.TaskID, response.Runtime.TaskID)
	}
	if response.Runtime.ResumeAction != "" {
		t.Fatalf("expected empty resume action after completion, got %s", response.Runtime.ResumeAction)
	}
	if response.Runtime.CurrentStage != domain.StageReport {
		t.Fatalf("expected runtime stage %s, got %s", domain.StageReport, response.Runtime.CurrentStage)
	}
}

func TestReviewRoutesRejectMissingTokenWhenConfigured(t *testing.T) {
	handler, _ := newTestHandler(t, AuthConfig{BearerToken: "secret"})

	req := httptest.NewRequest(http.MethodGet, "/v1/reviews?limit=5", nil)
	recorder := httptest.NewRecorder()
	handler.Routes().ServeHTTP(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", recorder.Code)
	}
}

func TestCreateReviewAcceptsBearerTokenWhenConfigured(t *testing.T) {
	handler, _ := newTestHandler(t, AuthConfig{BearerToken: "secret"})

	req := httptest.NewRequest(http.MethodPost, "/v1/reviews", strings.NewReader(`{
		"contract_name":"标准开发合同",
		"contract_type":"software_development_agreement",
		"content":"甲方：某科技公司\n乙方：某软件公司\n\n项目交付包括源码、文档和部署说明。\n验收期为10个工作日。\n付款安排为首付款、里程碑付款和尾款。\n开具增值税专用发票。"
	}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer secret")
	recorder := httptest.NewRecorder()
	handler.Routes().ServeHTTP(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", recorder.Code)
	}
}

func newTestHandler(t *testing.T, authConfig AuthConfig) (*Handler, *service.ReviewService) {
	t.Helper()

	taskStore := memory.NewTaskStore()
	checkpointStore := memory.NewCheckpointStore()
	idempotencyStore := memory.NewIdempotencyStore()
	knowledgeLibrary := retriever.NewLibrary()
	specialistReviewer := rulebasedmodel.NewReviewer(knowledgeLibrary, knowledgeLibrary)

	engine, err := reviewworkflow.NewEngine(
		parser.NewTextParser(),
		rules.NewEvaluator(),
		specialistReviewer,
		alert.NewDispatcher(),
		reporter.NewBuilder(),
		taskStore,
		checkpointStore,
	)
	if err != nil {
		t.Fatalf("NewEngine returned error: %v", err)
	}

	reviewService := service.NewReviewService(engine, taskStore, idempotencyStore, reporter.NewBuilder())
	reviewRunner := adkrunner.NewReviewRunner(reviewService)
	handler := NewHandler(observability.NewLogger(), reviewService, reviewRunner, service.NewKnowledgeService(knowledgeLibrary), authConfig)
	return handler, reviewService
}

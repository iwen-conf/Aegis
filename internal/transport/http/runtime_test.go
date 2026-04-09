package http

import (
	"context"
	"encoding/json"
	stdhttp "net/http"
	"testing"

	"github.com/cloudwego/hertz/pkg/common/ut"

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

	resp := performRequest(t, handler.Routes(), stdhttp.MethodGet, "/v1/reviews/"+task.TaskID+"/runtime", "")

	if resp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode())
	}

	var response struct {
		Message string                  `json:"message"`
		Data    adkrunner.ReviewRuntime `json:"data"`
		Runtime adkrunner.ReviewRuntime `json:"runtime"`
	}
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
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

	resp := performRequest(t, handler.Routes(), stdhttp.MethodGet, "/v1/reviews/review_missing/runtime", "")
	if resp.StatusCode() != stdhttp.StatusNotFound {
		t.Fatalf("expected status 404, got %d", resp.StatusCode())
	}
}

func TestCreateReviewReturnsRuntimeEnvelope(t *testing.T) {
	handler, _ := newTestHandler(t, AuthConfig{})

	resp := performRequest(t, handler.Routes(), stdhttp.MethodPost, "/v1/reviews", `{
		"contract_name":"标准开发合同",
		"contract_type":"software_development_agreement",
		"content":"甲方：某科技公司\n乙方：某软件公司\n\n项目交付包括源码、文档和部署说明。\n验收期为10个工作日。\n付款安排为首付款、里程碑付款和尾款。\n开具增值税专用发票。"
	}`, ut.Header{Key: "Content-Type", Value: "application/json"})

	if resp.StatusCode() != stdhttp.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode())
	}

	var response struct {
		Message string                    `json:"message"`
		Data    domain.ContractReviewTask `json:"data"`
		Runtime adkrunner.ReviewRuntime   `json:"runtime"`
	}
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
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

	resp := performRequest(t, handler.Routes(), stdhttp.MethodPost, "/v1/reviews/"+task.TaskID+"/resume", `{
		"reviewer":"法务负责人",
		"action":"needs_changes",
		"notes":"请补充分期付款和明确验收标准。"
	}`, ut.Header{Key: "Content-Type", Value: "application/json"})

	if resp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode())
	}

	var response struct {
		Message string                    `json:"message"`
		Data    domain.ContractReviewTask `json:"data"`
		Runtime adkrunner.ReviewRuntime   `json:"runtime"`
	}
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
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

func TestResumeReviewRejectsMissingArbitrationFeedback(t *testing.T) {
	taskStore := memory.NewTaskStore()
	reviewService := service.NewReviewService(&stubReviewWorkflow{}, taskStore, memory.NewIdempotencyStore(), reporter.NewBuilder())
	handler := NewHandler(
		observability.NewLogger(),
		reviewService,
		adkrunner.NewReviewRunner(reviewService),
		service.NewKnowledgeService(retriever.NewLibrary()),
		nil,
		nil,
		nil,
		AuthConfig{},
	)

	task := &domain.ContractReviewTask{
		TaskID:       "review_http_arbitration_feedback",
		RootTaskID:   "review_http_arbitration_feedback",
		ContractID:   "contract_http_arbitration_feedback",
		Revision:     1,
		ContractName: "仲裁待确认合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		Status:       domain.TaskStatusAwaitingHumanReview,
		CurrentStage: domain.StageHumanReview,
		CheckpointID: "review:v1:review_http_arbitration_feedback:r1:human_review",
		Report: &domain.ReviewReport{
			ArbitrationApplied: true,
		},
	}
	if err := taskStore.Save(context.Background(), task); err != nil {
		t.Fatalf("tasks.Save returned error: %v", err)
	}

	resp := performRequest(t, handler.Routes(), stdhttp.MethodPost, "/v1/reviews/"+task.TaskID+"/resume", `{
		"reviewer":"法务负责人",
		"action":"needs_changes",
		"notes":"请重新确认付款与交付条款。"
	}`, ut.Header{Key: "Content-Type", Value: "application/json"})

	if resp.StatusCode() != stdhttp.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.StatusCode())
	}
}

func TestReviewRoutesRejectMissingTokenWhenConfigured(t *testing.T) {
	handler, _ := newTestHandler(t, testAuthConfig("secret", domain.AuthRoleSubmitter))

	resp := performRequest(t, handler.Routes(), stdhttp.MethodGet, "/v1/reviews?limit=5", "")
	if resp.StatusCode() != stdhttp.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", resp.StatusCode())
	}
}

func TestCreateReviewAcceptsBearerTokenWhenConfigured(t *testing.T) {
	handler, _ := newTestHandler(t, testAuthConfig("secret", domain.AuthRoleSubmitter))

	resp := performRequest(t, handler.Routes(), stdhttp.MethodPost, "/v1/reviews", `{
		"contract_name":"标准开发合同",
		"contract_type":"software_development_agreement",
		"content":"甲方：某科技公司\n乙方：某软件公司\n\n项目交付包括源码、文档和部署说明。\n验收期为10个工作日。\n付款安排为首付款、里程碑付款和尾款。\n开具增值税专用发票。"
	}`,
		ut.Header{Key: "Content-Type", Value: "application/json"},
		ut.Header{Key: "Authorization", Value: "Bearer secret"},
	)

	if resp.StatusCode() != stdhttp.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode())
	}
}

func TestCreateReviewRequiresScopeSelectionForMultiScopePrincipal(t *testing.T) {
	handler, _ := newTestHandler(t, testAuthConfig("secret", domain.AuthRoleSubmitter, "north", "south"))

	resp := performRequest(t, handler.Routes(), stdhttp.MethodPost, "/v1/reviews", `{
		"contract_name":"标准开发合同",
		"contract_type":"software_development_agreement",
		"content":"甲方：某科技公司\n乙方：某软件公司\n\n项目交付包括源码、文档和部署说明。"
	}`,
		ut.Header{Key: "Content-Type", Value: "application/json"},
		ut.Header{Key: "Authorization", Value: "Bearer secret"},
	)

	if resp.StatusCode() != stdhttp.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.StatusCode())
	}
}

func TestCreateReviewPersistsSelectedScope(t *testing.T) {
	handler, _ := newTestHandler(t, testAuthConfig("secret", domain.AuthRoleSubmitter, "north", "south"))

	resp := performRequest(t, handler.Routes(), stdhttp.MethodPost, "/v1/reviews", `{
		"contract_name":"标准开发合同",
		"contract_type":"software_development_agreement",
		"content":"甲方：某科技公司\n乙方：某软件公司\n\n项目交付包括源码、文档和部署说明。"
	}`,
		ut.Header{Key: "Content-Type", Value: "application/json"},
		ut.Header{Key: "Authorization", Value: "Bearer secret"},
		ut.Header{Key: scopeHeaderName, Value: "south"},
	)

	if resp.StatusCode() != stdhttp.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode())
	}

	var response struct {
		Data domain.ContractReviewTask `json:"data"`
	}
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.Data.ScopeID != "south" {
		t.Fatalf("expected scope south, got %q", response.Data.ScopeID)
	}
}

func TestGetReviewRejectsCrossScopeAccess(t *testing.T) {
	handler, reviewService := newTestHandler(t, testAuthConfig("secret", domain.AuthRoleSubmitter, "north"))

	task, err := reviewService.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "南区合同",
		ContractType: domain.ContractTypeNDA,
		ScopeID:      "south",
		Content:      "甲方：某科技公司\n乙方：某软件公司\n\n保密协议。",
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	resp := performRequest(t, handler.Routes(), stdhttp.MethodGet, "/v1/reviews/"+task.TaskID, "",
		ut.Header{Key: "Authorization", Value: "Bearer secret"},
	)

	if resp.StatusCode() != stdhttp.StatusForbidden {
		t.Fatalf("expected status 403, got %d", resp.StatusCode())
	}
}

func TestResumeReviewRequiresReviewerOrAdminRole(t *testing.T) {
	handler, reviewService := newTestHandler(t, testAuthConfig("secret", domain.AuthRoleSubmitter, "north"))

	task, err := reviewService.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "北区高风险合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		ScopeID:      "north",
		Content:      "甲方：某科技公司\n乙方：某软件公司\n\n付款方式为一次性全款。\n源码归乙方所有。",
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	resp := performRequest(t, handler.Routes(), stdhttp.MethodPost, "/v1/reviews/"+task.TaskID+"/resume", `{
		"action":"approved",
		"notes":"同意"
	}`,
		ut.Header{Key: "Content-Type", Value: "application/json"},
		ut.Header{Key: "Authorization", Value: "Bearer secret"},
	)

	if resp.StatusCode() != stdhttp.StatusForbidden {
		t.Fatalf("expected status 403, got %d", resp.StatusCode())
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
		nil,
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
	handler := NewHandler(observability.NewLogger(), reviewService, reviewRunner, service.NewKnowledgeService(knowledgeLibrary), nil, nil, nil, authConfig)
	return handler, reviewService
}

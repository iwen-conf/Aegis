package http

import (
	"context"
	"encoding/json"
	"fmt"
	stdhttp "net/http"
	"strings"
	"testing"

	"github.com/cloudwego/hertz/pkg/common/ut"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestHandleHealthAndAdminOverview(t *testing.T) {
	handler, reviewService := newTestHandler(t, AuthConfig{})

	if _, err := reviewService.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "高风险合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		Content:      "甲方：某科技公司\n乙方：某软件公司\n\n付款方式为一次性全款。\n源码归乙方所有。",
	}); err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	healthResp := performRequest(t, handler.Routes(), stdhttp.MethodGet, "/healthz", "")
	if healthResp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected health status 200, got %d", healthResp.StatusCode())
	}

	adminResp := performRequest(t, handler.Routes(), stdhttp.MethodGet, "/v1/admin/overview?limit=5", "")
	if adminResp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected admin overview status 200, got %d", adminResp.StatusCode())
	}

	var response struct {
		Data domain.ReviewAdminOverview `json:"data"`
	}
	if err := json.Unmarshal(adminResp.Body(), &response); err != nil {
		t.Fatalf("failed to decode admin overview response: %v", err)
	}
	if response.Data.StatusCounts.Total == 0 {
		t.Fatal("expected overview totals")
	}
	if response.Data.AutomationCounts.MeasuredTotal == 0 {
		t.Fatal("expected overview automation counts")
	}

	queueResp := performRequest(t, handler.Routes(), stdhttp.MethodGet, "/v1/admin/queues/human-review?limit=5", "")
	if queueResp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected queue status 200, got %d", queueResp.StatusCode())
	}
}

func TestHandleReviewListTimelineReportAndRerun(t *testing.T) {
	handler, reviewService := newTestHandler(t, AuthConfig{})

	task, err := reviewService.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "标准开发合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		Content:      "甲方：某科技公司\n乙方：某软件公司\n\n项目交付包括源码、文档和部署说明。\n验收期为10个工作日。\n付款安排为首付款、里程碑付款和尾款。\n开具增值税专用发票。",
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	listResp := performRequest(t, handler.Routes(), stdhttp.MethodGet, "/v1/reviews?limit=5", "")
	if listResp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected list status 200, got %d", listResp.StatusCode())
	}

	timelineResp := performRequest(t, handler.Routes(), stdhttp.MethodGet, "/v1/reviews/"+task.TaskID+"/timeline", "")
	if timelineResp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected timeline status 200, got %d", timelineResp.StatusCode())
	}

	reportResp := performRequest(t, handler.Routes(), stdhttp.MethodGet, "/v1/reviews/"+task.TaskID+"/report", "")
	if reportResp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected report status 200, got %d", reportResp.StatusCode())
	}

	exportResp := performRequest(t, handler.Routes(), stdhttp.MethodGet, "/v1/reviews/"+task.TaskID+"/report/export?format=markdown", "")
	if exportResp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected export status 200, got %d", exportResp.StatusCode())
	}
	if !strings.Contains(string(exportResp.Body()), "# 合同审查报告") {
		t.Fatalf("expected markdown export content, got %q", string(exportResp.Body()))
	}

	rerunResp := performRequest(t, handler.Routes(), stdhttp.MethodPost, "/v1/reviews/"+task.TaskID+"/rerun", "")
	if rerunResp.StatusCode() != stdhttp.StatusCreated {
		t.Fatalf("expected rerun status 201, got %d", rerunResp.StatusCode())
	}

	versionsResp := performRequest(t, handler.Routes(), stdhttp.MethodGet, "/v1/reviews/"+task.TaskID+"/versions", "")
	if versionsResp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected versions status 200, got %d", versionsResp.StatusCode())
	}
}

func TestHandleKnowledgeListImportAndDelete(t *testing.T) {
	handler, _ := newTestHandler(t, AuthConfig{})

	listResp := performRequest(t, handler.Routes(), stdhttp.MethodGet, "/v1/admin/knowledge?category=clause&limit=5", "")
	if listResp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected knowledge list status 200, got %d", listResp.StatusCode())
	}

	importResp := performRequest(t, handler.Routes(), stdhttp.MethodPost, "/v1/admin/knowledge/import", `{
		"clauses":[{"id":"custom_clause","title":"自定义条款","source":"运营后台","summary":"摘要","content":"内容","agent":"finance"}],
		"precedents":[]
	}`, ut.Header{Key: "Content-Type", Value: "application/json"})
	if importResp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected knowledge import status 200, got %d", importResp.StatusCode())
	}

	deleteResp := performRequest(t, handler.Routes(), stdhttp.MethodDelete, fmt.Sprintf("/v1/admin/knowledge/%s?category=clause", "custom_clause"), "")
	if deleteResp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected knowledge delete status 200, got %d", deleteResp.StatusCode())
	}
}

func TestHandleProjectContextEndpoints(t *testing.T) {
	handler, _ := newTestHandler(t, AuthConfig{})

	firstResp := performRequest(t, handler.Routes(), stdhttp.MethodPost, "/v1/reviews", `{
		"contract_name":"总包合同",
		"contract_type":"software_development_agreement",
		"project_name":"滨江改造工程",
		"content":"甲方：某科技公司\n乙方：某软件公司\n\n项目交付包括源码、文档和部署说明。"
	}`, ut.Header{Key: "Content-Type", Value: "application/json"})
	if firstResp.StatusCode() != stdhttp.StatusCreated {
		t.Fatalf("expected first create status 201, got %d", firstResp.StatusCode())
	}

	var firstBody struct {
		Data domain.ContractReviewTask `json:"data"`
	}
	if err := json.Unmarshal(firstResp.Body(), &firstBody); err != nil {
		t.Fatalf("failed to decode first project create response: %v", err)
	}
	if strings.TrimSpace(firstBody.Data.ProjectID) == "" {
		t.Fatal("expected project id in first create response")
	}

	secondResp := performRequest(t, handler.Routes(), stdhttp.MethodPost, "/v1/reviews", fmt.Sprintf(`{
		"contract_name":"保密补充协议",
		"contract_type":"nda",
		"project_id":"%s",
		"content":"甲方：某科技公司\n乙方：某软件公司\n\n双方应对项目资料承担保密义务。"
	}`, firstBody.Data.ProjectID), ut.Header{Key: "Content-Type", Value: "application/json"})
	if secondResp.StatusCode() != stdhttp.StatusCreated {
		t.Fatalf("expected second create status 201, got %d", secondResp.StatusCode())
	}

	projectResp := performRequest(t, handler.Routes(), stdhttp.MethodGet, "/v1/projects/"+firstBody.Data.ProjectID, "")
	if projectResp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected project context status 200, got %d", projectResp.StatusCode())
	}

	var projectBody struct {
		Data domain.ProjectContext `json:"data"`
	}
	if err := json.Unmarshal(projectResp.Body(), &projectBody); err != nil {
		t.Fatalf("failed to decode project context response: %v", err)
	}
	if len(projectBody.Data.Contracts) != 2 {
		t.Fatalf("expected two linked contracts, got %d", len(projectBody.Data.Contracts))
	}

	listResp := performRequest(t, handler.Routes(), stdhttp.MethodGet, "/v1/reviews?project_id="+firstBody.Data.ProjectID, "")
	if listResp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected filtered review list status 200, got %d", listResp.StatusCode())
	}
}

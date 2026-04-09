package http

import (
	"context"
	"encoding/json"
	"errors"
	stdhttp "net/http"
	"testing"

	"github.com/cloudwego/hertz/pkg/common/ut"

	adkrunner "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/adk/runner"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/memory"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/ports"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/service"
)

type stubReviewWorkflow struct {
	executeErr error
}

func (s *stubReviewWorkflow) Execute(context.Context, *domain.ContractReviewTask, string, []byte) error {
	return s.executeErr
}

func (s *stubReviewWorkflow) Resume(context.Context, *domain.ContractReviewTask, domain.HumanReviewDecision) error {
	return nil
}

type stubKnowledgeStore struct {
	upsertErr error
}

func (s *stubKnowledgeStore) RetrieveClauses(context.Context, *domain.ContractReviewTask, domain.SpecialistAgent) ([]domain.KnowledgeSnippet, error) {
	return nil, nil
}

func (s *stubKnowledgeStore) RetrievePrecedents(context.Context, *domain.ContractReviewTask, domain.SpecialistAgent) ([]domain.KnowledgeSnippet, error) {
	return nil, nil
}

func (s *stubKnowledgeStore) ListKnowledge(context.Context, domain.KnowledgeListFilter) ([]domain.KnowledgeSnippet, error) {
	return nil, nil
}

func (s *stubKnowledgeStore) UpsertKnowledge(context.Context, domain.KnowledgeCategory, domain.KnowledgeSnippet) error {
	return s.upsertErr
}

func (s *stubKnowledgeStore) DeleteKnowledge(context.Context, domain.KnowledgeCategory, string) error {
	return nil
}

func (s *stubKnowledgeStore) ReplaceKnowledge(context.Context, domain.KnowledgeCatalog) error {
	return nil
}

func (s *stubKnowledgeStore) SummarizeKnowledge(context.Context) (domain.KnowledgeSummary, error) {
	return domain.KnowledgeSummary{}, nil
}

func TestHandleCreateReviewPreservesValidationMessage(t *testing.T) {
	handler := newErrorCopyTestHandler(t, &stubReviewWorkflow{}, &stubKnowledgeStore{})

	resp := performRequest(t, handler.Routes(), stdhttp.MethodPost, "/v1/reviews", `{
		"contract_name":"",
		"contract_type":"software_development_agreement",
		"content":"付款方式为一次性全款。"
	}`, ut.Header{Key: "Content-Type", Value: "application/json"})

	if resp.StatusCode() != stdhttp.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.StatusCode())
	}

	var response responseEnvelope
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.Message != "请提供合同名称" {
		t.Fatalf("expected validation message to be preserved, got %q", response.Message)
	}
}

func TestHandleCreateReviewMasksUnexpectedWorkflowError(t *testing.T) {
	handler := newErrorCopyTestHandler(t, &stubReviewWorkflow{
		executeErr: errors.New("dial tcp 127.0.0.1:5432: connect: connection refused"),
	}, &stubKnowledgeStore{})

	resp := performRequest(t, handler.Routes(), stdhttp.MethodPost, "/v1/reviews", `{
		"contract_name":"示例合同",
		"contract_type":"software_development_agreement",
		"content":"付款方式为一次性全款。"
	}`, ut.Header{Key: "Content-Type", Value: "application/json"})

	if resp.StatusCode() != stdhttp.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.StatusCode())
	}

	var response responseEnvelope
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.Message != "当前合同暂时无法提交，请检查内容后重试。" {
		t.Fatalf("expected internal error to be masked, got %q", response.Message)
	}
}

func TestHandleUpsertKnowledgePreservesValidationMessage(t *testing.T) {
	handler := newErrorCopyTestHandler(t, &stubReviewWorkflow{}, &stubKnowledgeStore{})

	resp := performRequest(t, handler.Routes(), stdhttp.MethodPost, "/v1/admin/knowledge", `{
		"category": "",
		"snippet": {
			"id": "snippet_1",
			"title": "付款条款",
			"source": "法务整理",
			"content": "内容"
		}
	}`, ut.Header{Key: "Content-Type", Value: "application/json"})

	if resp.StatusCode() != stdhttp.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.StatusCode())
	}

	var response responseEnvelope
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.Message != "知识片段分类不能为空" {
		t.Fatalf("expected validation message to be preserved, got %q", response.Message)
	}
}

func TestHandleUpsertKnowledgeMasksUnexpectedStoreError(t *testing.T) {
	handler := newErrorCopyTestHandler(t, &stubReviewWorkflow{}, &stubKnowledgeStore{
		upsertErr: errors.New("pq: duplicate key value violates unique constraint"),
	})

	resp := performRequest(t, handler.Routes(), stdhttp.MethodPost, "/v1/admin/knowledge", `{
		"category": "clause",
		"snippet": {
			"id": "snippet_1",
			"title": "付款条款",
			"source": "法务整理",
			"content": "内容"
		}
	}`, ut.Header{Key: "Content-Type", Value: "application/json"})

	if resp.StatusCode() != stdhttp.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.StatusCode())
	}

	var response responseEnvelope
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.Message != "知识片段暂时无法保存，请检查内容后重试。" {
		t.Fatalf("expected internal error to be masked, got %q", response.Message)
	}
}

func TestClientErrorMessagePreservesProviderSpecificServiceErrors(t *testing.T) {
	message := clientErrorMessage(errors.New("Gemini 服务返回错误：API key not valid."), "fallback")
	if message != "Gemini 服务返回错误：API key not valid." {
		t.Fatalf("expected provider-specific error to be preserved, got %q", message)
	}

	message = clientErrorMessage(errors.New("xAI 服务暂时无法连接，请检查服务地址和网络后重试。"), "fallback")
	if message != "xAI 服务暂时无法连接，请检查服务地址和网络后重试。" {
		t.Fatalf("expected provider connectivity error to be preserved, got %q", message)
	}
}

func newErrorCopyTestHandler(t *testing.T, workflow service.ReviewWorkflow, knowledgeStore ports.KnowledgeStore) *Handler {
	t.Helper()

	taskStore := memory.NewTaskStore()
	idempotencyStore := memory.NewIdempotencyStore()
	reviewService := service.NewReviewService(workflow, taskStore, idempotencyStore, nil)
	reviewRunner := adkrunner.NewReviewRunner(reviewService)
	knowledgeService := service.NewKnowledgeService(knowledgeStore)

	return NewHandler(
		observability.NewLogger(),
		reviewService,
		reviewRunner,
		knowledgeService,
		nil,
		nil,
		nil,
		AuthConfig{},
	)
}

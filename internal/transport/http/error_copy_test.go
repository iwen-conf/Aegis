package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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

	req := httptest.NewRequest(http.MethodPost, "/v1/reviews", strings.NewReader(`{
		"contract_name":"",
		"contract_type":"software_development_agreement",
		"content":"付款方式为一次性全款。"
	}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	handler.Routes().ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", recorder.Code)
	}

	var response responseEnvelope
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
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

	req := httptest.NewRequest(http.MethodPost, "/v1/reviews", strings.NewReader(`{
		"contract_name":"示例合同",
		"contract_type":"software_development_agreement",
		"content":"付款方式为一次性全款。"
	}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	handler.Routes().ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", recorder.Code)
	}

	var response responseEnvelope
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.Message != "当前合同暂时无法提交，请检查内容后重试。" {
		t.Fatalf("expected internal error to be masked, got %q", response.Message)
	}
}

func TestHandleUpsertKnowledgePreservesValidationMessage(t *testing.T) {
	handler := newErrorCopyTestHandler(t, &stubReviewWorkflow{}, &stubKnowledgeStore{})

	req := httptest.NewRequest(http.MethodPost, "/v1/admin/knowledge", strings.NewReader(`{
		"category": "",
		"snippet": {
			"id": "snippet_1",
			"title": "付款条款",
			"source": "法务整理",
			"content": "内容"
		}
	}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	handler.Routes().ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", recorder.Code)
	}

	var response responseEnvelope
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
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

	req := httptest.NewRequest(http.MethodPost, "/v1/admin/knowledge", strings.NewReader(`{
		"category": "clause",
		"snippet": {
			"id": "snippet_1",
			"title": "付款条款",
			"source": "法务整理",
			"content": "内容"
		}
	}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	handler.Routes().ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", recorder.Code)
	}

	var response responseEnvelope
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.Message != "知识片段暂时无法保存，请检查内容后重试。" {
		t.Fatalf("expected internal error to be masked, got %q", response.Message)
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
		AuthConfig{},
	)
}

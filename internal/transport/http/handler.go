package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/service"
)

type Handler struct {
	logger        *observability.Logger
	reviewService *service.ReviewService
}

type responseEnvelope struct {
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

type createReviewRequest struct {
	ContractName string `json:"contract_name"`
	ContractType string `json:"contract_type"`
	Content      string `json:"content"`
}

type resumeReviewRequest struct {
	Reviewer string `json:"reviewer"`
	Action   string `json:"action"`
	Notes    string `json:"notes"`
}

func NewHandler(logger *observability.Logger, reviewService *service.ReviewService) *Handler {
	return &Handler{
		logger:        logger,
		reviewService: reviewService,
	}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.handleHealth)
	mux.HandleFunc("POST /v1/reviews", h.handleCreateReview)
	mux.HandleFunc("GET /v1/reviews/{taskID}", h.handleGetReview)
	mux.HandleFunc("POST /v1/reviews/{taskID}/resume", h.handleResumeReview)
	return mux
}

func (h *Handler) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, responseEnvelope{
		Message: "服务运行正常。",
		Data: map[string]string{
			"status": "ok",
		},
	})
}

func (h *Handler) handleCreateReview(w http.ResponseWriter, r *http.Request) {
	var request createReviewRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "请求内容无法识别，请检查字段格式后重试。")
		return
	}

	task, err := h.reviewService.CreateReview(r.Context(), domain.CreateReviewRequest{
		ContractName: request.ContractName,
		ContractType: domain.NormalizeContractType(request.ContractType),
		Content:      request.Content,
	})
	if err != nil {
		h.logger.Error("review.create_failed", "error", err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, responseEnvelope{
		Message: "审查任务已创建。",
		Data:    task,
	})
}

func (h *Handler) handleGetReview(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("taskID")
	task, err := h.reviewService.GetReview(r.Context(), taskID)
	if err != nil {
		h.writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, responseEnvelope{
		Message: "已返回当前审查结果。",
		Data:    task,
	})
}

func (h *Handler) handleResumeReview(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("taskID")

	var request resumeReviewRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "请求内容无法识别，请检查字段格式后重试。")
		return
	}

	task, err := h.reviewService.ResumeReview(r.Context(), taskID, domain.ResumeReviewRequest{
		Reviewer: request.Reviewer,
		Action:   request.Action,
		Notes:    request.Notes,
	})
	if err != nil {
		h.writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, responseEnvelope{
		Message: "人工复核结果已记录。",
		Data:    task,
	})
}

func (h *Handler) writeDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrReviewTaskNotFound):
		writeError(w, http.StatusNotFound, "未找到对应的审查任务。")
	case errors.Is(err, domain.ErrHumanReviewNotReady):
		writeError(w, http.StatusConflict, "当前任务暂不需要人工复核。")
	case errors.Is(err, domain.ErrCheckpointNotFound):
		writeError(w, http.StatusConflict, "当前任务缺少可恢复的复核记录。")
	default:
		h.logger.Error("review.request_failed", "error", err)
		writeError(w, http.StatusBadRequest, err.Error())
	}
}

func decodeJSON(r *http.Request, target any) error {
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

func writeJSON(w http.ResponseWriter, status int, payload responseEnvelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, responseEnvelope{
		Message: message,
	})
}

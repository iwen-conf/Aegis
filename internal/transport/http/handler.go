package http

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"

	adkrunner "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/adk/runner"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/service"
)

type Handler struct {
	logger           *observability.Logger
	reviewService    *service.ReviewService
	reviewRunner     *adkrunner.ReviewRunner
	knowledgeService *service.KnowledgeService
	authConfig       AuthConfig
}

type responseEnvelope struct {
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Runtime any    `json:"runtime,omitempty"`
}

type createReviewRequest struct {
	ContractName string `json:"contract_name"`
	ContractType string `json:"contract_type"`
	Content      string `json:"content"`
}

type listReviewsQuery struct {
	Status       string
	ContractType string
	Query        string
	Limit        int
}

type listKnowledgeQuery struct {
	Category string
	Agent    string
	Query    string
	Limit    int
}

type upsertKnowledgeRequest struct {
	Category string                  `json:"category"`
	Snippet  domain.KnowledgeSnippet `json:"snippet"`
}

type resumeReviewRequest struct {
	Reviewer string `json:"reviewer"`
	Action   string `json:"action"`
	Notes    string `json:"notes"`
}

var trustedClientMessages = map[string]struct{}{
	"请提供合同名称":        {},
	"请提供合同正文或上传合同文件": {},
	"当前文件中没有识别到可审查的文本内容，请确认文件不是扫描件或空白文件。":        {},
	"当前文件类型暂不支持，请上传 .txt、.docx 或可复制文本的 .pdf 文件。": {},
	"无法读取当前 Word 文件，请确认文件完整后再重试。":                {},
	"无法读取当前 Word 文件的正文内容，请稍后重试。":                 {},
	"当前 Word 文件的正文内容无法解析，请确认文件未损坏。":              {},
	"当前 Word 文件没有识别到正文内容。":                       {},
	"无法读取当前 PDF 文件，请确认文件完整且未损坏。":                 {},
	"当前 PDF 文件中的文本无法提取，请确认它不是扫描图片版。":             {},
	"当前 PDF 文件中的文本无法完整读取，请稍后重试。":                 {},
	"当前提交方式无法识别，请检查后重试。":                         {},
	"提交内容无法识别，请检查后重试。":                           {},
	"上传内容无法读取，请确认文件大小和格式后重试。":                    {},
	"请上传合同文件后再提交。":                               {},
	"合同文件读取失败，请重新上传。":                            {},
	"当前只支持粘贴合同正文或上传合同文件。":                        {},
	"知识片段分类不能为空":                                 {},
	"知识片段编号不能为空":                                 {},
	"知识片段标题不能为空":                                 {},
	"知识片段来源不能为空":                                 {},
	"知识库内容无法识别，请检查内容格式后重试。":                      {},
	"知识库文件无法读取，请检查文件大小和格式后重试。":                   {},
	"请上传知识库文件后再提交。":                              {},
	"知识库文件内容无法识别，请检查后重试。":                        {},
	"当前只支持直接提交知识库内容或上传知识库文件。":                    {},
	"当前报告导出格式暂不支持":                               {},
}

func NewHandler(logger *observability.Logger, reviewService *service.ReviewService, reviewRunner *adkrunner.ReviewRunner, knowledgeService *service.KnowledgeService, authConfig AuthConfig) *Handler {
	return &Handler{
		logger:           logger,
		reviewService:    reviewService,
		reviewRunner:     reviewRunner,
		knowledgeService: knowledgeService,
		authConfig:       authConfig,
	}
}

func (h *Handler) Routes() http.Handler {
	root := http.NewServeMux()
	root.HandleFunc("GET /healthz", h.handleHealth)
	root.Handle("/openapi/", http.StripPrefix("/openapi/", openAPIHandler()))
	root.Handle("/openapi.yaml", http.RedirectHandler("/openapi/openapi.yaml", http.StatusTemporaryRedirect))

	adminMux := http.NewServeMux()
	adminMux.HandleFunc("GET /v1/admin/overview", h.handleAdminOverview)
	adminMux.HandleFunc("GET /v1/admin/queues/human-review", h.handleHumanReviewQueue)
	adminMux.HandleFunc("GET /v1/admin/knowledge", h.handleListKnowledge)
	adminMux.HandleFunc("POST /v1/admin/knowledge", h.handleUpsertKnowledge)
	adminMux.HandleFunc("DELETE /v1/admin/knowledge/{snippetID}", h.handleDeleteKnowledge)
	adminMux.HandleFunc("POST /v1/admin/knowledge/import", h.handleImportKnowledge)

	reviewMux := http.NewServeMux()
	reviewMux.HandleFunc("GET /v1/reviews", h.handleListReviews)
	reviewMux.HandleFunc("POST /v1/reviews", h.handleCreateReview)
	reviewMux.HandleFunc("GET /v1/reviews/{taskID}/runtime", h.handleGetReviewRuntime)
	reviewMux.HandleFunc("GET /v1/reviews/{taskID}", h.handleGetReview)
	reviewMux.HandleFunc("GET /v1/reviews/{taskID}/timeline", h.handleGetTimeline)
	reviewMux.HandleFunc("GET /v1/reviews/{taskID}/versions", h.handleListReviewVersions)
	reviewMux.HandleFunc("GET /v1/reviews/{taskID}/report", h.handleGetReport)
	reviewMux.HandleFunc("GET /v1/reviews/{taskID}/report/export", h.handleExportReport)
	reviewMux.HandleFunc("POST /v1/reviews/{taskID}/rerun", h.handleRerunReview)
	reviewMux.HandleFunc("POST /v1/reviews/{taskID}/resume", h.handleResumeReview)

	root.Handle("/v1/admin/", adminAuthMiddleware(h.authConfig, adminMux))
	root.Handle("/v1/reviews", reviewAuthMiddleware(h.authConfig, reviewMux))
	root.Handle("/v1/reviews/", reviewAuthMiddleware(h.authConfig, reviewMux))

	return root
}

func (h *Handler) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, responseEnvelope{
		Message: "服务运行正常。",
		Data: map[string]string{
			"status": "ok",
		},
	})
}

func (h *Handler) handleAdminOverview(w http.ResponseWriter, r *http.Request) {
	limit := 10
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}

	overview, err := h.reviewService.GetAdminOverview(r.Context(), limit)
	if err != nil {
		h.logger.Error("admin.overview_failed", "error", err)
		writeError(w, http.StatusBadRequest, "后台总览暂时无法读取，请稍后重试。")
		return
	}

	writeJSON(w, http.StatusOK, responseEnvelope{
		Message: "已返回后台总览。",
		Data:    overview,
	})
}

func (h *Handler) handleHumanReviewQueue(w http.ResponseWriter, r *http.Request) {
	limit := 20
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}

	items, err := h.reviewService.ListHumanReviewQueue(r.Context(), limit)
	if err != nil {
		h.logger.Error("admin.human_review_queue_failed", "error", err)
		writeError(w, http.StatusBadRequest, "人工复核队列暂时无法读取，请稍后重试。")
		return
	}

	writeJSON(w, http.StatusOK, responseEnvelope{
		Message: "已返回人工复核队列。",
		Data: map[string]any{
			"items": items,
			"count": len(items),
		},
	})
}

func (h *Handler) handleListKnowledge(w http.ResponseWriter, r *http.Request) {
	query := listKnowledgeQuery{
		Category: strings.TrimSpace(r.URL.Query().Get("category")),
		Agent:    strings.TrimSpace(r.URL.Query().Get("agent")),
		Query:    strings.TrimSpace(r.URL.Query().Get("q")),
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			query.Limit = parsed
		}
	}

	items, err := h.knowledgeService.ListKnowledge(r.Context(), domain.KnowledgeListFilter{
		Category: domain.NormalizeKnowledgeCategory(query.Category),
		Agent:    domain.SpecialistAgent(strings.TrimSpace(query.Agent)),
		Query:    query.Query,
		Limit:    query.Limit,
	})
	if err != nil {
		h.logger.Error("knowledge.list_failed", "error", err)
		writeError(w, http.StatusBadRequest, "知识库列表暂时无法读取，请稍后重试。")
		return
	}

	summary, err := h.knowledgeService.GetKnowledgeSummary(r.Context())
	if err != nil {
		h.logger.Error("knowledge.summary_failed", "error", err)
		writeError(w, http.StatusBadRequest, "知识库摘要暂时无法读取，请稍后重试。")
		return
	}

	writeJSON(w, http.StatusOK, responseEnvelope{
		Message: "已返回知识库列表。",
		Data: map[string]any{
			"items":   items,
			"count":   len(items),
			"summary": summary,
		},
	})
}

func (h *Handler) handleUpsertKnowledge(w http.ResponseWriter, r *http.Request) {
	var request upsertKnowledgeRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "知识片段请求内容无法识别，请检查字段格式后重试。")
		return
	}

	category := domain.NormalizeKnowledgeCategory(request.Category)
	if err := h.knowledgeService.UpsertKnowledge(r.Context(), category, request.Snippet); err != nil {
		h.logger.Error("knowledge.upsert_failed", "error", err)
		writeRequestError(w, http.StatusBadRequest, err, "知识片段暂时无法保存，请检查内容后重试。")
		return
	}

	writeJSON(w, http.StatusOK, responseEnvelope{
		Message: "知识片段已保存。",
	})
}

func (h *Handler) handleDeleteKnowledge(w http.ResponseWriter, r *http.Request) {
	category := domain.NormalizeKnowledgeCategory(r.URL.Query().Get("category"))
	snippetID := r.PathValue("snippetID")

	if err := h.knowledgeService.DeleteKnowledge(r.Context(), category, snippetID); err != nil {
		h.logger.Error("knowledge.delete_failed", "error", err)
		writeRequestError(w, http.StatusBadRequest, err, "知识片段暂时无法删除，请稍后重试。")
		return
	}

	writeJSON(w, http.StatusOK, responseEnvelope{
		Message: "知识片段已删除。",
	})
}

func (h *Handler) handleImportKnowledge(w http.ResponseWriter, r *http.Request) {
	catalog, err := parseKnowledgeImportRequest(r)
	if err != nil {
		writeRequestError(w, http.StatusBadRequest, err, "知识库内容暂时无法读取，请检查后重试。")
		return
	}

	summary, err := h.knowledgeService.ImportKnowledge(r.Context(), catalog)
	if err != nil {
		h.logger.Error("knowledge.import_failed", "error", err)
		writeError(w, http.StatusBadRequest, "知识库导入失败，请检查内容后重试。")
		return
	}

	writeJSON(w, http.StatusOK, responseEnvelope{
		Message: "知识库已更新。",
		Data:    summary,
	})
}

func (h *Handler) handleCreateReview(w http.ResponseWriter, r *http.Request) {
	request, err := parseCreateReviewRequest(r)
	if err != nil {
		writeRequestError(w, http.StatusBadRequest, err, "当前合同暂时无法提交，请检查内容后重试。")
		return
	}

	task, runtime, err := h.reviewRunner.Start(r.Context(), request)
	if err != nil {
		h.logger.Error("review.create_failed", "error", err)
		writeRequestError(w, http.StatusBadRequest, err, "当前合同暂时无法提交，请检查内容后重试。")
		return
	}

	writeJSON(w, http.StatusCreated, taskResponseEnvelope("审查任务已创建。", task, runtime))
}

func parseCreateReviewRequest(r *http.Request) (domain.CreateReviewRequest, error) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil && r.Header.Get("Content-Type") != "" {
		return domain.CreateReviewRequest{}, errors.New("当前提交方式无法识别，请检查后重试。")
	}

	switch {
	case mediaType == "", mediaType == "application/json":
		var request createReviewRequest
		if err := decodeJSON(r, &request); err != nil {
			return domain.CreateReviewRequest{}, errors.New("提交内容无法识别，请检查后重试。")
		}
		return domain.CreateReviewRequest{
			ContractName:   request.ContractName,
			ContractType:   domain.NormalizeContractType(request.ContractType),
			Content:        request.Content,
			IdempotencyKey: strings.TrimSpace(r.Header.Get("Idempotency-Key")),
		}, nil
	case strings.HasPrefix(mediaType, "multipart/form-data"):
		if err := r.ParseMultipartForm(16 << 20); err != nil {
			return domain.CreateReviewRequest{}, errors.New("上传内容无法读取，请确认文件大小和格式后重试。")
		}

		file, header, err := r.FormFile("file")
		if err != nil {
			return domain.CreateReviewRequest{}, errors.New("请上传合同文件后再提交。")
		}
		defer file.Close()

		data, err := io.ReadAll(file)
		if err != nil {
			return domain.CreateReviewRequest{}, errors.New("合同文件读取失败，请重新上传。")
		}

		return domain.CreateReviewRequest{
			ContractName:   r.FormValue("contract_name"),
			ContractType:   domain.NormalizeContractType(r.FormValue("contract_type")),
			FileName:       header.Filename,
			FileData:       data,
			IdempotencyKey: strings.TrimSpace(r.Header.Get("Idempotency-Key")),
		}, nil
	default:
		return domain.CreateReviewRequest{}, errors.New("当前只支持粘贴合同正文或上传合同文件。")
	}
}

func (h *Handler) handleListReviews(w http.ResponseWriter, r *http.Request) {
	query := listReviewsQuery{
		Status:       strings.TrimSpace(r.URL.Query().Get("status")),
		ContractType: strings.TrimSpace(r.URL.Query().Get("contract_type")),
		Query:        strings.TrimSpace(r.URL.Query().Get("q")),
	}

	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			query.Limit = parsed
		}
	}

	items, err := h.reviewService.ListReviews(r.Context(), domain.ReviewListFilter{
		Status:       domain.TaskStatus(query.Status),
		ContractType: domain.NormalizeContractType(query.ContractType),
		Query:        query.Query,
		Limit:        query.Limit,
	})
	if err != nil {
		h.logger.Error("review.list_failed", "error", err)
		writeError(w, http.StatusBadRequest, "审查任务列表暂时无法读取，请稍后重试。")
		return
	}

	writeJSON(w, http.StatusOK, responseEnvelope{
		Message: "已返回审查任务列表。",
		Data: map[string]any{
			"items": items,
			"count": len(items),
		},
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
		Runtime: adkrunner.RuntimeFromTask(task),
	})
}

func (h *Handler) handleGetReviewRuntime(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("taskID")
	runtime, err := h.reviewRunner.Runtime(r.Context(), taskID)
	if err != nil {
		h.writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, runtimeResponseEnvelope("已返回当前任务运行状态。", runtime))
}

func (h *Handler) handleGetTimeline(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("taskID")
	events, err := h.reviewService.GetTimeline(r.Context(), taskID)
	if err != nil {
		h.writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, responseEnvelope{
		Message: "已返回任务时间线。",
		Data: map[string]any{
			"items": events,
			"count": len(events),
		},
	})
}

func (h *Handler) handleListReviewVersions(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("taskID")
	items, err := h.reviewService.ListReviewVersions(r.Context(), taskID)
	if err != nil {
		h.writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, responseEnvelope{
		Message: "已返回任务版本列表。",
		Data: map[string]any{
			"items": items,
			"count": len(items),
		},
	})
}

func (h *Handler) handleGetReport(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("taskID")
	report, err := h.reviewService.GetReport(r.Context(), taskID)
	if err != nil {
		h.writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, responseEnvelope{
		Message: "已返回当前审查报告。",
		Data:    report,
	})
}

func (h *Handler) handleExportReport(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("taskID")
	format := domain.NormalizeReportFormat(r.URL.Query().Get("format"))
	exported, err := h.reviewService.ExportReport(r.Context(), taskID, format)
	if err != nil {
		h.writeDomainError(w, err)
		return
	}

	w.Header().Set("Content-Type", exported.ContentType)
	w.Header().Set("Content-Disposition", "attachment; filename=\""+exported.FileName+"\"")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(exported.Content))
}

func (h *Handler) handleResumeReview(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("taskID")

	var request resumeReviewRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "请求内容无法识别，请检查字段格式后重试。")
		return
	}

	task, runtime, err := h.reviewRunner.Resume(r.Context(), taskID, domain.ResumeReviewRequest{
		Reviewer:       request.Reviewer,
		Action:         request.Action,
		Notes:          request.Notes,
		IdempotencyKey: strings.TrimSpace(r.Header.Get("Idempotency-Key")),
	})
	if err != nil {
		h.writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, taskResponseEnvelope("人工复核结果已记录。", task, runtime))
}

func (h *Handler) handleRerunReview(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("taskID")
	task, err := h.reviewService.RerunReview(r.Context(), taskID, strings.TrimSpace(r.Header.Get("Idempotency-Key")))
	if err != nil {
		h.writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, responseEnvelope{
		Message: "已创建新的审查版本。",
		Data:    task,
		Runtime: adkrunner.RuntimeFromTask(task),
	})
}

func (h *Handler) writeDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrReviewTaskNotFound):
		writeError(w, http.StatusNotFound, "未找到对应的审查任务。")
	case errors.Is(err, domain.ErrTaskAlreadyFinalized):
		writeError(w, http.StatusConflict, "当前任务已经结束，不能再次提交相同处理。")
	case errors.Is(err, domain.ErrRerunBlocked):
		writeError(w, http.StatusConflict, "当前任务仍在处理中或等待人工复核，暂时不能创建新版本。")
	case errors.Is(err, domain.ErrTaskVersionConflict):
		writeError(w, http.StatusConflict, "当前任务已被其他操作更新，请刷新后重试。")
	case errors.Is(err, domain.ErrReportNotFound):
		writeError(w, http.StatusNotFound, "当前任务的审查报告尚未生成。")
	case errors.Is(err, domain.ErrHumanReviewNotReady):
		writeError(w, http.StatusConflict, "当前任务暂不需要人工复核。")
	case errors.Is(err, domain.ErrCheckpointNotFound):
		writeError(w, http.StatusConflict, "当前任务缺少可恢复的复核记录。")
	case errors.Is(err, domain.ErrCheckpointInvalid):
		writeError(w, http.StatusConflict, "当前复核记录已无法继续处理，请重新发起审查。")
	case errors.Is(err, domain.ErrCheckpointMismatch):
		writeError(w, http.StatusConflict, "当前复核记录已失效，请刷新任务后重试。")
	default:
		h.logger.Error("review.request_failed", "error", err)
		writeRequestError(w, http.StatusBadRequest, err, "当前请求暂时无法处理，请检查内容后重试。")
	}
}

func decodeJSON(r *http.Request, target any) error {
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

func parseKnowledgeImportRequest(r *http.Request) (domain.KnowledgeCatalog, error) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil && r.Header.Get("Content-Type") != "" {
		return domain.KnowledgeCatalog{}, errors.New("当前提交方式无法识别，请检查后重试。")
	}

	switch {
	case mediaType == "", mediaType == "application/json":
		var catalog domain.KnowledgeCatalog
		if err := decodeJSON(r, &catalog); err != nil {
			return domain.KnowledgeCatalog{}, errors.New("知识库内容无法识别，请检查内容格式后重试。")
		}
		return catalog, nil
	case strings.HasPrefix(mediaType, "multipart/form-data"):
		if err := r.ParseMultipartForm(8 << 20); err != nil {
			return domain.KnowledgeCatalog{}, errors.New("知识库文件无法读取，请检查文件大小和格式后重试。")
		}

		file, _, err := r.FormFile("file")
		if err != nil {
			return domain.KnowledgeCatalog{}, errors.New("请上传知识库 JSON 文件后再提交。")
		}
		defer file.Close()

		var catalog domain.KnowledgeCatalog
		if err := json.NewDecoder(file).Decode(&catalog); err != nil {
			return domain.KnowledgeCatalog{}, errors.New("知识库文件内容无法识别，请检查后重试。")
		}
		return catalog, nil
	default:
		return domain.KnowledgeCatalog{}, errors.New("当前只支持直接提交知识库内容或上传知识库文件。")
	}
}

func writeJSON(w http.ResponseWriter, status int, payload responseEnvelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func taskResponseEnvelope(message string, task *domain.ContractReviewTask, runtime adkrunner.ReviewRuntime) responseEnvelope {
	return responseEnvelope{
		Message: message,
		Data:    task,
		Runtime: runtime,
	}
}

func runtimeResponseEnvelope(message string, runtime adkrunner.ReviewRuntime) responseEnvelope {
	return responseEnvelope{
		Message: message,
		Data:    runtime,
		Runtime: runtime,
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, responseEnvelope{
		Message: message,
	})
}

func writeRequestError(w http.ResponseWriter, status int, err error, fallback string) {
	writeError(w, status, clientErrorMessage(err, fallback))
}

func clientErrorMessage(err error, fallback string) string {
	if err == nil {
		return fallback
	}

	message := strings.TrimSpace(err.Error())
	if message == "" {
		return fallback
	}

	if _, ok := trustedClientMessages[message]; ok {
		return message
	}

	return fallback
}

package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"strconv"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/config"
	"github.com/cloudwego/hertz/pkg/protocol/consts"

	adkrunner "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/adk/runner"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/service"
)

type Handler struct {
	logger            *observability.Logger
	reviewService     *service.ReviewService
	reviewRunner      *adkrunner.ReviewRunner
	knowledgeService  *service.KnowledgeService
	llmSettings       llmSettingsService
	promptSettings    promptSettingsService
	retrieverSettings retrieverSettingsService
	authConfig        AuthConfig
}

type llmSettingsService interface {
	Current(ctx context.Context) (domain.LLMSettingsView, error)
	Save(ctx context.Context, input domain.LLMSettingsInput) (domain.LLMSettingsView, error)
	ListModels(ctx context.Context, input domain.LLMSettingsInput) ([]domain.LLMModelOption, error)
}

type promptSettingsService interface {
	Current(ctx context.Context) (domain.PromptSettings, error)
	Save(ctx context.Context, input domain.PromptSettingsInput) (domain.PromptSettings, error)
}

type retrieverSettingsService interface {
	Current(ctx context.Context) (domain.RetrieverSettingsView, error)
	Save(ctx context.Context, input domain.RetrieverSettingsInput) (domain.RetrieverSettingsView, error)
	TestConnection(ctx context.Context, input domain.RetrieverSettingsInput) (domain.RetrieverDiagnosticsView, error)
	SuggestDefaults(ctx context.Context, input domain.RetrieverSettingsInput) (domain.RetrieverProbeView, error)
	ListEmbeddingModels(ctx context.Context, input domain.RetrieverSettingsInput) ([]domain.RetrieverOption, error)
	ListQdrantCollections(ctx context.Context, input domain.RetrieverSettingsInput) ([]domain.RetrieverOption, error)
}

type responseEnvelope struct {
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Runtime any    `json:"runtime,omitempty"`
}

type createReviewRequest struct {
	ContractName string `json:"contract_name"`
	ContractType string `json:"contract_type"`
	ProjectID    string `json:"project_id"`
	ProjectName  string `json:"project_name"`
	Content      string `json:"content"`
}

type listReviewsQuery struct {
	Status              string
	ContractType        string
	ArbitrationApplied  *bool
	ArbitrationFeedback string
	ContractID          string
	ProjectID           string
	Query               string
	Limit               int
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
	Reviewer            string `json:"reviewer"`
	Action              string `json:"action"`
	Notes               string `json:"notes"`
	ArbitrationFeedback string `json:"arbitration_feedback"`
}

var trustedClientMessages = map[string]struct{}{
	"请提供合同名称":                      {},
	"请提供合同正文或上传合同文件":               {},
	"单个合同文件不能超过 15 MB，请压缩或拆分后再提交。": {},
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
	"启用外部模型前，请先填写访问密钥。":                          {},
	"启用外部模型前，请先选择模型。":                            {},
	"启用外部模型前，请先设置默认模型，或为每位专家分别选择模型。":             {},
	"存在不受支持的专家模型绑定，请仅保留法务、财务和商务专家。":              {},
	"当前专家尚未绑定模型，请先完善模型设置。":                       {},
	"请先补全模型服务地址，再读取模型列表。":                        {},
	"请先启用该专家的独立模型配置，再读取模型列表。":                    {},
	"当前模型接入方式不受支持。":                              {},
	"当前内置审查模式不需要读取外部模型列表。":                       {},
	"请先填写访问密钥，再读取模型列表。":                          {},
	"当前模型能力暂时不可用，请稍后重试。":                         {},
	"存在不受支持的专家类型，请仅保留法务、财务和商务专家配置。":              {},
	"专家提示词配置存在重复，请确保每位专家只保留一份配置。":                {},
	"每位专家都必须填写系统提示词。":                            {},
	"每位专家都必须填写审查要求。":                             {},
	"当前检索设置暂时不可用，请稍后重试。":                         {},
}

func NewHandler(logger *observability.Logger, reviewService *service.ReviewService, reviewRunner *adkrunner.ReviewRunner, knowledgeService *service.KnowledgeService, llmSettings llmSettingsService, promptSettings promptSettingsService, retrieverSettings retrieverSettingsService, authConfig AuthConfig) *Handler {
	return &Handler{
		logger:            logger,
		reviewService:     reviewService,
		reviewRunner:      reviewRunner,
		knowledgeService:  knowledgeService,
		llmSettings:       llmSettings,
		promptSettings:    promptSettings,
		retrieverSettings: retrieverSettings,
		authConfig:        authConfig,
	}
}

func (h *Handler) Routes(opts ...config.Option) *server.Hertz {
	options := append([]config.Option{
		server.WithDisablePrintRoute(true),
		server.WithRedirectTrailingSlash(false),
	}, opts...)

	root := server.New(options...)
	root.GET("/healthz", h.handleHealth)

	adminGroup := root.Group("/v1/admin", adminAuthMiddleware(h.authConfig))
	adminGroup.GET("/overview", h.handleAdminOverview)
	adminGroup.GET("/queues/human-review", h.handleHumanReviewQueue)
	adminGroup.GET("/knowledge", h.handleListKnowledge)
	adminGroup.POST("/knowledge", h.handleUpsertKnowledge)
	adminGroup.DELETE("/knowledge/:snippetID", h.handleDeleteKnowledge)
	adminGroup.POST("/knowledge/import", h.handleImportKnowledge)
	adminGroup.GET("/settings/llm", h.handleGetLLMSettings)
	adminGroup.PUT("/settings/llm", h.handleSaveLLMSettings)
	adminGroup.POST("/settings/llm/models", h.handleListLLMModels)
	adminGroup.GET("/settings/prompts", h.handleGetPromptSettings)
	adminGroup.PUT("/settings/prompts", h.handleSavePromptSettings)
	adminGroup.GET("/settings/retriever", h.handleGetRetrieverSettings)
	adminGroup.PUT("/settings/retriever", h.handleSaveRetrieverSettings)
	adminGroup.POST("/settings/retriever/test", h.handleTestRetrieverSettings)
	adminGroup.POST("/settings/retriever/probe", h.handleProbeRetrieverSettings)
	adminGroup.POST("/settings/retriever/models", h.handleListRetrieverEmbeddingModels)
	adminGroup.POST("/settings/retriever/collections", h.handleListRetrieverCollections)

	reviewGroup := root.Group("/v1/reviews", reviewAuthMiddleware(h.authConfig))
	reviewGroup.GET("", h.handleListReviews)
	reviewGroup.POST("", h.handleCreateReview)
	reviewGroup.GET("/:taskID/runtime", h.handleGetReviewRuntime)
	reviewGroup.GET("/:taskID", h.handleGetReview)
	reviewGroup.GET("/:taskID/timeline", h.handleGetTimeline)
	reviewGroup.GET("/:taskID/versions", h.handleListReviewVersions)
	reviewGroup.GET("/:taskID/report", h.handleGetReport)
	reviewGroup.GET("/:taskID/report/export", h.handleExportReport)
	reviewGroup.POST("/:taskID/rerun", h.handleRerunReview)
	reviewGroup.POST("/:taskID/resume", h.handleResumeReview)

	projectGroup := root.Group("/v1/projects", reviewAuthMiddleware(h.authConfig))
	projectGroup.GET("/:projectID", h.handleGetProjectContext)

	return root
}

func (h *Handler) handleHealth(_ context.Context, c *app.RequestContext) {
	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "服务运行正常。",
		Data: map[string]string{
			"status": "ok",
		},
	})
}

func (h *Handler) handleAdminOverview(ctx context.Context, c *app.RequestContext) {
	principal := currentAccessPrincipal(ctx)
	limit := 10
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}

	overview, err := h.reviewService.GetAdminOverview(ctx, limit, principal.AllowedScopeIDs())
	if err != nil {
		h.logger.Error("admin.overview_failed", "error", err)
		writeError(c, consts.StatusBadRequest, "后台总览暂时无法读取，请稍后重试。")
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "已返回后台总览。",
		Data:    overview,
	})
}

func (h *Handler) handleHumanReviewQueue(ctx context.Context, c *app.RequestContext) {
	principal := currentAccessPrincipal(ctx)
	limit := 20
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}

	items, err := h.reviewService.ListHumanReviewQueue(ctx, limit, principal.AllowedScopeIDs())
	if err != nil {
		h.logger.Error("admin.human_review_queue_failed", "error", err)
		writeError(c, consts.StatusBadRequest, "人工复核队列暂时无法读取，请稍后重试。")
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "已返回人工复核队列。",
		Data: map[string]any{
			"items": items,
			"count": len(items),
		},
	})
}

func (h *Handler) handleGetLLMSettings(ctx context.Context, c *app.RequestContext) {
	if h.llmSettings == nil {
		writeError(c, consts.StatusServiceUnavailable, "当前模型设置暂时不可用，请稍后重试。")
		return
	}

	settings, err := h.llmSettings.Current(ctx)
	if err != nil {
		h.logger.Error("settings.llm_current_failed", "error", err)
		writeError(c, consts.StatusBadRequest, "当前模型设置暂时无法读取，请稍后重试。")
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "已返回当前模型设置。",
		Data:    settings,
	})
}

func (h *Handler) handleSaveLLMSettings(ctx context.Context, c *app.RequestContext) {
	if h.llmSettings == nil {
		writeError(c, consts.StatusServiceUnavailable, "当前模型设置暂时不可用，请稍后重试。")
		return
	}

	var request domain.LLMSettingsInput
	if err := decodeJSON(c, &request); err != nil {
		writeError(c, consts.StatusBadRequest, "模型设置内容无法识别，请检查字段格式后重试。")
		return
	}

	settings, err := h.llmSettings.Save(ctx, request)
	if err != nil {
		h.logger.Error("settings.llm_save_failed", "error", err)
		writeRequestError(c, consts.StatusBadRequest, err, "模型设置暂时无法保存，请检查内容后重试。")
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "模型设置已保存并立即生效。",
		Data:    settings,
	})
}

func (h *Handler) handleListLLMModels(ctx context.Context, c *app.RequestContext) {
	if h.llmSettings == nil {
		writeError(c, consts.StatusServiceUnavailable, "当前模型设置暂时不可用，请稍后重试。")
		return
	}

	var request domain.LLMSettingsInput
	if err := decodeJSON(c, &request); err != nil {
		writeError(c, consts.StatusBadRequest, "模型列表请求内容无法识别，请检查字段格式后重试。")
		return
	}

	items, err := h.llmSettings.ListModels(ctx, request)
	if err != nil {
		h.logger.Error("settings.llm_models_failed", "error", err)
		writeRequestError(c, consts.StatusBadRequest, err, "模型列表暂时无法读取，请检查服务地址和访问权限后重试。")
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "已返回可用模型列表。",
		Data: map[string]any{
			"items": items,
			"count": len(items),
		},
	})
}

func (h *Handler) handleGetPromptSettings(ctx context.Context, c *app.RequestContext) {
	if h.promptSettings == nil {
		writeError(c, consts.StatusServiceUnavailable, "当前提示词设置暂时不可用，请稍后重试。")
		return
	}

	settings, err := h.promptSettings.Current(ctx)
	if err != nil {
		h.logger.Error("settings.prompts_current_failed", "error", err)
		writeError(c, consts.StatusBadRequest, "当前提示词设置暂时无法读取，请稍后重试。")
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "已返回当前提示词设置。",
		Data:    settings,
	})
}

func (h *Handler) handleSavePromptSettings(ctx context.Context, c *app.RequestContext) {
	if h.promptSettings == nil {
		writeError(c, consts.StatusServiceUnavailable, "当前提示词设置暂时不可用，请稍后重试。")
		return
	}

	var request domain.PromptSettingsInput
	if err := decodeJSON(c, &request); err != nil {
		writeError(c, consts.StatusBadRequest, "提示词设置内容无法识别，请检查字段格式后重试。")
		return
	}

	settings, err := h.promptSettings.Save(ctx, request)
	if err != nil {
		h.logger.Error("settings.prompts_save_failed", "error", err)
		writeRequestError(c, consts.StatusBadRequest, err, "提示词设置暂时无法保存，请检查内容后重试。")
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "提示词设置已保存并立即生效。",
		Data:    settings,
	})
}

func (h *Handler) handleGetRetrieverSettings(ctx context.Context, c *app.RequestContext) {
	if h.retrieverSettings == nil {
		writeError(c, consts.StatusServiceUnavailable, "当前检索设置暂时不可用，请稍后重试。")
		return
	}

	settings, err := h.retrieverSettings.Current(ctx)
	if err != nil {
		h.logger.Error("settings.retriever_current_failed", "error", err)
		writeError(c, consts.StatusBadRequest, "当前检索设置暂时无法读取，请稍后重试。")
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "已返回当前检索设置。",
		Data:    settings,
	})
}

func (h *Handler) handleSaveRetrieverSettings(ctx context.Context, c *app.RequestContext) {
	if h.retrieverSettings == nil {
		writeError(c, consts.StatusServiceUnavailable, "当前检索设置暂时不可用，请稍后重试。")
		return
	}

	var request domain.RetrieverSettingsInput
	if err := decodeJSON(c, &request); err != nil {
		writeError(c, consts.StatusBadRequest, "检索设置内容无法识别，请检查字段格式后重试。")
		return
	}

	settings, err := h.retrieverSettings.Save(ctx, request)
	if err != nil {
		h.logger.Error("settings.retriever_save_failed", "error", err)
		writeRequestError(c, consts.StatusBadRequest, err, "检索设置暂时无法保存，请检查内容后重试。")
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "检索设置已保存并立即生效。",
		Data:    settings,
	})
}

func (h *Handler) handleTestRetrieverSettings(ctx context.Context, c *app.RequestContext) {
	if h.retrieverSettings == nil {
		writeError(c, consts.StatusServiceUnavailable, "当前检索设置暂时不可用，请稍后重试。")
		return
	}

	var request domain.RetrieverSettingsInput
	if err := decodeJSON(c, &request); err != nil {
		writeError(c, consts.StatusBadRequest, "检索设置测试内容无法识别，请检查字段格式后重试。")
		return
	}

	diagnostics, err := h.retrieverSettings.TestConnection(ctx, request)
	if err != nil {
		h.logger.Error("settings.retriever_test_failed", "error", err)
		writeRequestError(c, consts.StatusBadRequest, err, "检索连接测试暂时无法完成，请检查配置后重试。")
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "已返回检索连接测试结果。",
		Data:    diagnostics,
	})
}

func (h *Handler) handleProbeRetrieverSettings(ctx context.Context, c *app.RequestContext) {
	if h.retrieverSettings == nil {
		writeError(c, consts.StatusServiceUnavailable, "当前检索设置暂时不可用，请稍后重试。")
		return
	}

	var request domain.RetrieverSettingsInput
	if len(c.Request.Body()) > 0 {
		if err := decodeJSON(c, &request); err != nil {
			writeError(c, consts.StatusBadRequest, "检索建议内容无法识别，请检查字段格式后重试。")
			return
		}
	}

	probe, err := h.retrieverSettings.SuggestDefaults(ctx, request)
	if err != nil {
		h.logger.Error("settings.retriever_probe_failed", "error", err)
		writeRequestError(c, consts.StatusBadRequest, err, "当前无法生成检索建议，请检查配置后重试。")
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "已返回检索建议。",
		Data:    probe,
	})
}

func (h *Handler) handleListRetrieverEmbeddingModels(ctx context.Context, c *app.RequestContext) {
	if h.retrieverSettings == nil {
		writeError(c, consts.StatusServiceUnavailable, "当前检索设置暂时不可用，请稍后重试。")
		return
	}

	var request domain.RetrieverSettingsInput
	if err := decodeJSON(c, &request); err != nil {
		writeError(c, consts.StatusBadRequest, "Embedding 模型列表请求内容无法识别，请检查字段格式后重试。")
		return
	}

	items, err := h.retrieverSettings.ListEmbeddingModels(ctx, request)
	if err != nil {
		h.logger.Error("settings.retriever_models_failed", "error", err)
		writeRequestError(c, consts.StatusBadRequest, err, "Embedding 模型列表暂时无法读取，请检查服务地址和访问权限后重试。")
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "已返回可用 Embedding 模型列表。",
		Data: map[string]any{
			"items": items,
			"count": len(items),
		},
	})
}

func (h *Handler) handleListRetrieverCollections(ctx context.Context, c *app.RequestContext) {
	if h.retrieverSettings == nil {
		writeError(c, consts.StatusServiceUnavailable, "当前检索设置暂时不可用，请稍后重试。")
		return
	}

	var request domain.RetrieverSettingsInput
	if err := decodeJSON(c, &request); err != nil {
		writeError(c, consts.StatusBadRequest, "集合列表请求内容无法识别，请检查字段格式后重试。")
		return
	}

	items, err := h.retrieverSettings.ListQdrantCollections(ctx, request)
	if err != nil {
		h.logger.Error("settings.retriever_collections_failed", "error", err)
		writeRequestError(c, consts.StatusBadRequest, err, "集合列表暂时无法读取，请检查 Qdrant 地址和访问权限后重试。")
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "已返回可用集合列表。",
		Data: map[string]any{
			"items": items,
			"count": len(items),
		},
	})
}

func (h *Handler) handleListKnowledge(ctx context.Context, c *app.RequestContext) {
	query := listKnowledgeQuery{
		Category: strings.TrimSpace(c.Query("category")),
		Agent:    strings.TrimSpace(c.Query("agent")),
		Query:    strings.TrimSpace(c.Query("q")),
	}
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			query.Limit = parsed
		}
	}

	items, err := h.knowledgeService.ListKnowledge(ctx, domain.KnowledgeListFilter{
		Category: domain.NormalizeKnowledgeCategory(query.Category),
		Agent:    domain.SpecialistAgent(strings.TrimSpace(query.Agent)),
		Query:    query.Query,
		Limit:    query.Limit,
	})
	if err != nil {
		h.logger.Error("knowledge.list_failed", "error", err)
		writeError(c, consts.StatusBadRequest, "知识库列表暂时无法读取，请稍后重试。")
		return
	}

	summary, err := h.knowledgeService.GetKnowledgeSummary(ctx)
	if err != nil {
		h.logger.Error("knowledge.summary_failed", "error", err)
		writeError(c, consts.StatusBadRequest, "知识库摘要暂时无法读取，请稍后重试。")
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "已返回知识库列表。",
		Data: map[string]any{
			"items":   items,
			"count":   len(items),
			"summary": summary,
		},
	})
}

func (h *Handler) handleUpsertKnowledge(ctx context.Context, c *app.RequestContext) {
	var request upsertKnowledgeRequest
	if err := decodeJSON(c, &request); err != nil {
		writeError(c, consts.StatusBadRequest, "知识片段请求内容无法识别，请检查字段格式后重试。")
		return
	}

	category := domain.NormalizeKnowledgeCategory(request.Category)
	if err := h.knowledgeService.UpsertKnowledge(ctx, category, request.Snippet); err != nil {
		h.logger.Error("knowledge.upsert_failed", "error", err)
		writeRequestError(c, consts.StatusBadRequest, err, "知识片段暂时无法保存，请检查内容后重试。")
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "知识片段已保存。",
	})
}

func (h *Handler) handleDeleteKnowledge(ctx context.Context, c *app.RequestContext) {
	category := domain.NormalizeKnowledgeCategory(c.Query("category"))
	snippetID := c.Param("snippetID")

	if err := h.knowledgeService.DeleteKnowledge(ctx, category, snippetID); err != nil {
		h.logger.Error("knowledge.delete_failed", "error", err)
		writeRequestError(c, consts.StatusBadRequest, err, "知识片段暂时无法删除，请稍后重试。")
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "知识片段已删除。",
	})
}

func (h *Handler) handleImportKnowledge(ctx context.Context, c *app.RequestContext) {
	catalog, err := parseKnowledgeImportRequest(c)
	if err != nil {
		writeRequestError(c, consts.StatusBadRequest, err, "知识库内容暂时无法读取，请检查后重试。")
		return
	}

	summary, err := h.knowledgeService.ImportKnowledge(ctx, catalog)
	if err != nil {
		h.logger.Error("knowledge.import_failed", "error", err)
		writeError(c, consts.StatusBadRequest, "知识库导入失败，请检查内容后重试。")
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "知识库已更新。",
		Data:    summary,
	})
}

func (h *Handler) handleCreateReview(ctx context.Context, c *app.RequestContext) {
	principal := currentAccessPrincipal(ctx)
	request, err := parseCreateReviewRequest(c)
	if err != nil {
		writeRequestError(c, consts.StatusBadRequest, err, "当前合同暂时无法提交，请检查内容后重试。")
		return
	}
	scopeID, err := resolveRequestedScope(principal)
	if err != nil {
		h.writeDomainError(c, err)
		return
	}
	request.ScopeID = scopeID
	request.CreatedBy = principal.DisplayName

	task, runtime, err := h.reviewRunner.Start(ctx, request)
	if err != nil {
		h.logger.Error("review.create_failed", "error", err)
		writeRequestError(c, consts.StatusBadRequest, err, "当前合同暂时无法提交，请检查内容后重试。")
		return
	}

	writeJSON(c, consts.StatusCreated, taskResponseEnvelope("审查任务已创建。", task, runtime))
}

func parseCreateReviewRequest(c *app.RequestContext) (domain.CreateReviewRequest, error) {
	contentType := string(c.GetHeader("Content-Type"))
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil && contentType != "" {
		return domain.CreateReviewRequest{}, errors.New("当前提交方式无法识别，请检查后重试。")
	}

	switch {
	case mediaType == "", mediaType == "application/json":
		var request createReviewRequest
		if err := decodeJSON(c, &request); err != nil {
			return domain.CreateReviewRequest{}, errors.New("提交内容无法识别，请检查后重试。")
		}
		return domain.CreateReviewRequest{
			ContractName:   request.ContractName,
			ContractType:   domain.NormalizeContractType(request.ContractType),
			ProjectID:      request.ProjectID,
			ProjectName:    request.ProjectName,
			Content:        request.Content,
			IdempotencyKey: strings.TrimSpace(string(c.GetHeader("Idempotency-Key"))),
		}, nil
	case strings.HasPrefix(mediaType, "multipart/form-data"):
		if _, err := c.MultipartForm(); err != nil {
			return domain.CreateReviewRequest{}, errors.New("上传内容无法读取，请确认文件大小和格式后重试。")
		}

		header, err := c.FormFile("file")
		if err != nil {
			return domain.CreateReviewRequest{}, errors.New("请上传合同文件后再提交。")
		}
		if header.Size > domain.MaxReviewUploadFileBytes {
			return domain.CreateReviewRequest{}, domain.ErrReviewUploadTooLarge
		}

		file, err := header.Open()
		if err != nil {
			return domain.CreateReviewRequest{}, errors.New("合同文件读取失败，请重新上传。")
		}
		defer file.Close()
		data, err := io.ReadAll(io.LimitReader(file, int64(domain.MaxReviewUploadFileBytes)+1))
		if err != nil {
			return domain.CreateReviewRequest{}, errors.New("合同文件读取失败，请重新上传。")
		}
		if len(data) > domain.MaxReviewUploadFileBytes {
			return domain.CreateReviewRequest{}, domain.ErrReviewUploadTooLarge
		}

		return domain.CreateReviewRequest{
			ContractName:   c.PostForm("contract_name"),
			ContractType:   domain.NormalizeContractType(c.PostForm("contract_type")),
			ProjectID:      c.PostForm("project_id"),
			ProjectName:    c.PostForm("project_name"),
			FileName:       header.Filename,
			FileData:       data,
			IdempotencyKey: strings.TrimSpace(string(c.GetHeader("Idempotency-Key"))),
		}, nil
	default:
		return domain.CreateReviewRequest{}, errors.New("当前只支持粘贴合同正文或上传合同文件。")
	}
}

func (h *Handler) handleListReviews(ctx context.Context, c *app.RequestContext) {
	principal := currentAccessPrincipal(ctx)
	query := listReviewsQuery{
		Status:              strings.TrimSpace(c.Query("status")),
		ContractType:        strings.TrimSpace(c.Query("contract_type")),
		ArbitrationFeedback: strings.TrimSpace(c.Query("arbitration_feedback")),
		ContractID:          strings.TrimSpace(c.Query("contract_id")),
		ProjectID:           strings.TrimSpace(c.Query("project_id")),
		Query:               strings.TrimSpace(c.Query("q")),
	}
	if raw := strings.TrimSpace(c.Query("arbitration_applied")); raw != "" {
		if parsed, err := strconv.ParseBool(raw); err == nil {
			query.ArbitrationApplied = &parsed
		}
	}

	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			query.Limit = parsed
		}
	}

	items, err := h.reviewService.ListReviews(ctx, domain.ReviewListFilter{
		Status:              domain.TaskStatus(query.Status),
		ContractType:        domain.NormalizeContractType(query.ContractType),
		ArbitrationApplied:  query.ArbitrationApplied,
		ArbitrationFeedback: domain.NormalizeArbitrationFeedback(query.ArbitrationFeedback),
		ContractID:          query.ContractID,
		ProjectID:           query.ProjectID,
		ScopeIDs:            principal.AllowedScopeIDs(),
		Query:               query.Query,
		Limit:               query.Limit,
	})
	if err != nil {
		h.logger.Error("review.list_failed", "error", err)
		writeError(c, consts.StatusBadRequest, "审查任务列表暂时无法读取，请稍后重试。")
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "已返回审查任务列表。",
		Data: map[string]any{
			"items": items,
			"count": len(items),
		},
	})
}

func (h *Handler) handleGetReview(ctx context.Context, c *app.RequestContext) {
	principal := currentAccessPrincipal(ctx)
	taskID := c.Param("taskID")
	task, err := h.reviewService.GetReview(ctx, taskID)
	if err != nil {
		h.writeDomainError(c, err)
		return
	}
	if err := ensureTaskAccess(principal, task); err != nil {
		h.writeDomainError(c, err)
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "已返回当前审查结果。",
		Data:    task,
		Runtime: adkrunner.RuntimeFromTask(task),
	})
}

func (h *Handler) handleGetProjectContext(ctx context.Context, c *app.RequestContext) {
	principal := currentAccessPrincipal(ctx)
	projectID := strings.TrimSpace(c.Param("projectID"))

	projectContext, err := h.reviewService.GetProjectContext(ctx, projectID, principal.AllowedScopeIDs())
	if err != nil {
		h.writeDomainError(c, err)
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "已返回项目关联上下文。",
		Data:    projectContext,
	})
}

func (h *Handler) handleGetReviewRuntime(ctx context.Context, c *app.RequestContext) {
	principal := currentAccessPrincipal(ctx)
	taskID := c.Param("taskID")
	task, err := h.reviewService.GetReview(ctx, taskID)
	if err != nil {
		h.writeDomainError(c, err)
		return
	}
	if err := ensureTaskAccess(principal, task); err != nil {
		h.writeDomainError(c, err)
		return
	}
	runtime := adkrunner.RuntimeFromTask(task)

	writeJSON(c, consts.StatusOK, runtimeResponseEnvelope("已返回当前任务运行状态。", runtime))
}

func (h *Handler) handleGetTimeline(ctx context.Context, c *app.RequestContext) {
	principal := currentAccessPrincipal(ctx)
	taskID := c.Param("taskID")
	task, err := h.reviewService.GetReview(ctx, taskID)
	if err != nil {
		h.writeDomainError(c, err)
		return
	}
	if err := ensureTaskAccess(principal, task); err != nil {
		h.writeDomainError(c, err)
		return
	}

	events, err := h.reviewService.GetTimeline(ctx, taskID)
	if err != nil {
		h.writeDomainError(c, err)
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "已返回任务时间线。",
		Data: map[string]any{
			"items": events,
			"count": len(events),
		},
	})
}

func (h *Handler) handleListReviewVersions(ctx context.Context, c *app.RequestContext) {
	principal := currentAccessPrincipal(ctx)
	taskID := c.Param("taskID")
	task, err := h.reviewService.GetReview(ctx, taskID)
	if err != nil {
		h.writeDomainError(c, err)
		return
	}
	if err := ensureTaskAccess(principal, task); err != nil {
		h.writeDomainError(c, err)
		return
	}

	items, err := h.reviewService.ListReviewVersions(ctx, taskID)
	if err != nil {
		h.writeDomainError(c, err)
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "已返回任务版本列表。",
		Data: map[string]any{
			"items": items,
			"count": len(items),
		},
	})
}

func (h *Handler) handleGetReport(ctx context.Context, c *app.RequestContext) {
	principal := currentAccessPrincipal(ctx)
	taskID := c.Param("taskID")
	task, err := h.reviewService.GetReview(ctx, taskID)
	if err != nil {
		h.writeDomainError(c, err)
		return
	}
	if err := ensureTaskAccess(principal, task); err != nil {
		h.writeDomainError(c, err)
		return
	}

	report, err := h.reviewService.GetReport(ctx, taskID)
	if err != nil {
		h.writeDomainError(c, err)
		return
	}

	writeJSON(c, consts.StatusOK, responseEnvelope{
		Message: "已返回当前审查报告。",
		Data:    report,
	})
}

func (h *Handler) handleExportReport(ctx context.Context, c *app.RequestContext) {
	principal := currentAccessPrincipal(ctx)
	taskID := c.Param("taskID")
	task, err := h.reviewService.GetReview(ctx, taskID)
	if err != nil {
		h.writeDomainError(c, err)
		return
	}
	if err := ensureTaskAccess(principal, task); err != nil {
		h.writeDomainError(c, err)
		return
	}

	format := domain.NormalizeReportFormat(c.Query("format"))
	exported, err := h.reviewService.ExportReport(ctx, taskID, format)
	if err != nil {
		h.writeDomainError(c, err)
		return
	}

	c.Header("Content-Disposition", "attachment; filename=\""+exported.FileName+"\"")
	c.Data(consts.StatusOK, exported.ContentType, []byte(exported.Content))
}

func (h *Handler) handleResumeReview(ctx context.Context, c *app.RequestContext) {
	principal := currentAccessPrincipal(ctx)
	if !principal.CanResumeReview() {
		h.writeDomainError(c, domain.ErrAccessDenied)
		return
	}

	taskID := c.Param("taskID")
	task, err := h.reviewService.GetReview(ctx, taskID)
	if err != nil {
		h.writeDomainError(c, err)
		return
	}
	if err := ensureTaskAccess(principal, task); err != nil {
		h.writeDomainError(c, err)
		return
	}

	var request resumeReviewRequest
	if err := decodeJSON(c, &request); err != nil {
		writeError(c, consts.StatusBadRequest, "请求内容无法识别，请检查字段格式后重试。")
		return
	}

	task, runtime, err := h.reviewRunner.Resume(ctx, taskID, domain.ResumeReviewRequest{
		Reviewer:            resolvedReviewerName(principal, request.Reviewer),
		Action:              request.Action,
		Notes:               request.Notes,
		ArbitrationFeedback: request.ArbitrationFeedback,
		IdempotencyKey:      strings.TrimSpace(string(c.GetHeader("Idempotency-Key"))),
	})
	if err != nil {
		h.writeDomainError(c, err)
		return
	}

	writeJSON(c, consts.StatusOK, taskResponseEnvelope("人工复核结果已记录。", task, runtime))
}

func (h *Handler) handleRerunReview(ctx context.Context, c *app.RequestContext) {
	principal := currentAccessPrincipal(ctx)
	taskID := c.Param("taskID")
	original, err := h.reviewService.GetReview(ctx, taskID)
	if err != nil {
		h.writeDomainError(c, err)
		return
	}
	if err := ensureTaskAccess(principal, original); err != nil {
		h.writeDomainError(c, err)
		return
	}
	task, err := h.reviewService.RerunReview(ctx, taskID, strings.TrimSpace(string(c.GetHeader("Idempotency-Key"))))
	if err != nil {
		h.writeDomainError(c, err)
		return
	}

	writeJSON(c, consts.StatusCreated, responseEnvelope{
		Message: "已创建新的审查版本。",
		Data:    task,
		Runtime: adkrunner.RuntimeFromTask(task),
	})
}

func (h *Handler) writeDomainError(c *app.RequestContext, err error) {
	switch {
	case errors.Is(err, domain.ErrReviewTaskNotFound):
		writeError(c, consts.StatusNotFound, "未找到对应的审查任务。")
	case errors.Is(err, domain.ErrProjectContextNotFound):
		writeError(c, consts.StatusNotFound, "未找到对应的项目关联上下文。")
	case errors.Is(err, domain.ErrTaskAlreadyFinalized):
		writeError(c, consts.StatusConflict, "当前任务已经结束，不能再次提交相同处理。")
	case errors.Is(err, domain.ErrRerunBlocked):
		writeError(c, consts.StatusConflict, "当前任务仍在处理中或等待人工复核，暂时不能创建新版本。")
	case errors.Is(err, domain.ErrTaskVersionConflict):
		writeError(c, consts.StatusConflict, "当前任务已被其他操作更新，请刷新后重试。")
	case errors.Is(err, domain.ErrReportNotFound):
		writeError(c, consts.StatusNotFound, "当前任务的审查报告尚未生成。")
	case errors.Is(err, domain.ErrHumanReviewNotReady):
		writeError(c, consts.StatusConflict, "当前任务暂不需要人工复核。")
	case errors.Is(err, domain.ErrArbitrationFeedbackRequired):
		writeError(c, consts.StatusBadRequest, "这份合同已经过仲裁，请补充你对仲裁判断的反馈。")
	case errors.Is(err, domain.ErrArbitrationFeedbackInvalid):
		writeError(c, consts.StatusBadRequest, "仲裁判断反馈无法识别，请重新选择后再提交。")
	case errors.Is(err, domain.ErrCheckpointNotFound):
		writeError(c, consts.StatusConflict, "当前任务缺少可恢复的复核记录。")
	case errors.Is(err, domain.ErrCheckpointInvalid):
		writeError(c, consts.StatusConflict, "当前复核记录已无法继续处理，请重新发起审查。")
	case errors.Is(err, domain.ErrCheckpointMismatch):
		writeError(c, consts.StatusConflict, "当前复核记录已失效，请刷新任务后重试。")
	case errors.Is(err, domain.ErrAccessDenied):
		writeError(c, consts.StatusForbidden, "当前账号没有访问这份合同的权限。")
	case errors.Is(err, domain.ErrScopeSelectionNeeded):
		writeError(c, consts.StatusBadRequest, "当前账号可处理多个业务范围，请先选择本次操作对应的业务范围。")
	case errors.Is(err, domain.ErrScopeNotAllowed):
		writeError(c, consts.StatusForbidden, "当前账号不能访问你选择的业务范围。")
	default:
		h.logger.Error("review.request_failed", "error", err)
		writeRequestError(c, consts.StatusBadRequest, err, "当前请求暂时无法处理，请检查内容后重试。")
	}
}

func ensureTaskAccess(principal domain.AccessPrincipal, task *domain.ContractReviewTask) error {
	if task == nil {
		return domain.ErrReviewTaskNotFound
	}
	if principal.IsGlobal() {
		return nil
	}
	if strings.TrimSpace(task.ScopeID) == "" {
		return domain.ErrAccessDenied
	}
	if !principal.CanAccessScope(task.ScopeID) {
		return domain.ErrAccessDenied
	}
	return nil
}

func resolveRequestedScope(principal domain.AccessPrincipal) (string, error) {
	if principal.IsGlobal() {
		return principal.DefaultScopeID(), nil
	}

	if selected := strings.TrimSpace(principal.SelectedScopeID); selected != "" {
		if !principal.CanAccessScope(selected) {
			return "", domain.ErrScopeNotAllowed
		}
		return selected, nil
	}

	allowed := principal.AllowedScopeIDs()
	if len(allowed) == 1 {
		return allowed[0], nil
	}
	if len(allowed) == 0 {
		return "", nil
	}
	return "", domain.ErrScopeSelectionNeeded
}

func resolvedReviewerName(principal domain.AccessPrincipal, input string) string {
	if name := strings.TrimSpace(input); name != "" {
		return name
	}
	if name := strings.TrimSpace(principal.DisplayName); name != "" {
		return name
	}
	return "人工复核"
}

func decodeJSON(c *app.RequestContext, target any) error {
	body, err := c.Body()
	if err != nil {
		return err
	}

	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

func parseKnowledgeImportRequest(c *app.RequestContext) (domain.KnowledgeCatalog, error) {
	contentType := string(c.GetHeader("Content-Type"))
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil && contentType != "" {
		return domain.KnowledgeCatalog{}, errors.New("当前提交方式无法识别，请检查后重试。")
	}

	switch {
	case mediaType == "", mediaType == "application/json":
		var catalog domain.KnowledgeCatalog
		if err := decodeJSON(c, &catalog); err != nil {
			return domain.KnowledgeCatalog{}, errors.New("知识库内容无法识别，请检查内容格式后重试。")
		}
		return catalog, nil
	case strings.HasPrefix(mediaType, "multipart/form-data"):
		if _, err := c.MultipartForm(); err != nil {
			return domain.KnowledgeCatalog{}, errors.New("知识库文件无法读取，请检查文件大小和格式后重试。")
		}

		header, err := c.FormFile("file")
		if err != nil {
			return domain.KnowledgeCatalog{}, errors.New("请上传知识库 JSON 文件后再提交。")
		}
		file, err := header.Open()
		if err != nil {
			return domain.KnowledgeCatalog{}, errors.New("知识库文件无法读取，请检查文件大小和格式后重试。")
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

func writeJSON(c *app.RequestContext, status int, payload responseEnvelope) {
	c.JSON(status, payload)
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

func writeError(c *app.RequestContext, status int, message string) {
	writeJSON(c, status, responseEnvelope{
		Message: message,
	})
}

func writeRequestError(c *app.RequestContext, status int, err error, fallback string) {
	writeError(c, status, clientErrorMessage(err, fallback))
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
	if strings.HasPrefix(message, "提示词配置缺少 ") {
		return message
	}
	if strings.HasPrefix(message, "请先补全") {
		return message
	}
	if strings.Contains(message, "服务返回错误：") {
		return message
	}
	if strings.Contains(message, "服务暂时无法连接，请检查服务地址和网络后重试。") {
		return message
	}
	if strings.Contains(message, "服务返回了 ") && strings.Contains(message, " 状态，请检查访问权限和请求配置后重试。") {
		return message
	}

	return fallback
}

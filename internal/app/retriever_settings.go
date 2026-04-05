package app

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/retriever"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	openaireviewer "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/model/openai"
	vectorstore "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/vectorstore"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/ports"
)

type RetrieverSettingsManager struct {
	mu         sync.RWMutex
	logger     *observability.Logger
	config     Config
	configFile string
	settings   domain.RetrieverSettings
	store      ports.KnowledgeStore
	closer     closeFunc
}

func NewRetrieverSettingsManager(ctx context.Context, cfg Config, logger *observability.Logger) (*RetrieverSettingsManager, error) {
	initial := normalizeRetrieverSettings(domain.RetrieverSettings{
		Provider:                      cfg.RetrieverProvider,
		Strategy:                      cfg.RetrieverStrategy,
		ResultLimit:                   cfg.RetrieverResultLimit,
		CandidateLimit:                cfg.RetrieverCandidateLimit,
		VectorEmbeddingProvider:       cfg.VectorEmbeddingProvider,
		VectorEmbeddingBaseURL:        cfg.VectorEmbeddingBaseURL,
		VectorEmbeddingAPIKey:         cfg.VectorEmbeddingAPIKey,
		VectorEmbeddingModel:          cfg.VectorEmbeddingModel,
		VectorEmbeddingDimensions:     cfg.VectorEmbeddingDimensions,
		VectorEmbeddingTimeoutSeconds: int(cfg.VectorEmbeddingTimeout.Seconds()),
		VectorIndexBackend:            cfg.VectorIndexBackend,
		VectorQdrantBaseURL:           cfg.VectorQdrantBaseURL,
		VectorQdrantAPIKey:            cfg.VectorQdrantAPIKey,
		VectorQdrantCollection:        cfg.VectorQdrantCollection,
		VectorQdrantTimeoutSeconds:    int(cfg.VectorQdrantTimeout.Seconds()),
	})

	if persisted, ok, err := readRetrieverSettingsFile(cfg.RetrieverConfigFile); err != nil {
		return nil, err
	} else if ok {
		initial = normalizeRetrieverSettings(persisted)
	}

	store, closer, err := buildKnowledgeStore(ctx, configWithRetrieverSettings(cfg, initial), logger)
	if err != nil {
		return nil, err
	}

	return &RetrieverSettingsManager{
		logger:     logger,
		config:     cfg,
		configFile: cfg.RetrieverConfigFile,
		settings:   initial,
		store:      store,
		closer:     closer,
	}, nil
}

func (m *RetrieverSettingsManager) Current(_ context.Context) (domain.RetrieverSettingsView, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return retrieverSettingsView(m.settings), nil
}

func (m *RetrieverSettingsManager) Save(ctx context.Context, input domain.RetrieverSettingsInput) (domain.RetrieverSettingsView, error) {
	m.mu.RLock()
	current := m.settings
	currentStore := m.store
	currentCloser := m.closer
	baseConfig := m.config
	m.mu.RUnlock()

	next := resolveRetrieverSettings(current, input)
	nextConfig := configWithRetrieverSettings(baseConfig, next)
	store, closer, err := buildKnowledgeStore(ctx, nextConfig, m.logger)
	if err != nil {
		return domain.RetrieverSettingsView{}, err
	}

	catalog, err := exportKnowledgeCatalog(ctx, currentStore)
	if err != nil {
		if closer != nil {
			_ = closer()
		}
		return domain.RetrieverSettingsView{}, err
	}
	if err := store.ReplaceKnowledge(ctx, catalog); err != nil {
		if closer != nil {
			_ = closer()
		}
		return domain.RetrieverSettingsView{}, err
	}
	if err := writeRetrieverSettingsFile(m.configFile, next); err != nil {
		if closer != nil {
			_ = closer()
		}
		return domain.RetrieverSettingsView{}, err
	}

	m.mu.Lock()
	m.settings = next
	m.store = store
	m.closer = closer
	m.mu.Unlock()

	if currentCloser != nil {
		_ = currentCloser()
	}

	m.logger.Info("settings.retriever_updated", "provider", next.Provider, "strategy", next.Strategy, "vector_backend", next.VectorIndexBackend)
	return retrieverSettingsView(next), nil
}

func (m *RetrieverSettingsManager) TestConnection(ctx context.Context, input domain.RetrieverSettingsInput) (domain.RetrieverDiagnosticsView, error) {
	m.mu.RLock()
	current := m.settings
	baseConfig := m.config
	m.mu.RUnlock()

	next := resolveRetrieverSettings(current, input)
	if next.Provider != domain.RetrieverProviderVectorstore {
		return domain.RetrieverDiagnosticsView{
			Provider:      next.Provider,
			OverallStatus: "ok",
			Checks: []domain.RetrieverDiagnosticCheck{
				{
					Name:    "retriever_backend",
					Status:  "ok",
					Message: "当前检索后端不依赖外部向量服务，可直接使用。",
				},
			},
			CheckedAt: time.Now(),
		}, nil
	}

	vectorConfig := vectorstore.Config{
		Options:             retrieverOptionsFromConfig(configWithRetrieverSettings(baseConfig, next)),
		KnowledgeFile:       baseConfig.KnowledgeFile,
		EmbeddingProvider:   next.VectorEmbeddingProvider,
		EmbeddingBaseURL:    next.VectorEmbeddingBaseURL,
		EmbeddingAPIKey:     next.VectorEmbeddingAPIKey,
		EmbeddingModel:      next.VectorEmbeddingModel,
		EmbeddingDimensions: next.VectorEmbeddingDimensions,
		EmbeddingTimeout:    durationFromSeconds(next.VectorEmbeddingTimeoutSeconds),
		IndexBackend:        next.VectorIndexBackend,
		QdrantBaseURL:       next.VectorQdrantBaseURL,
		QdrantAPIKey:        next.VectorQdrantAPIKey,
		QdrantCollection:    next.VectorQdrantCollection,
		QdrantTimeout:       durationFromSeconds(next.VectorQdrantTimeoutSeconds),
	}
	return vectorstore.Diagnose(ctx, vectorConfig)
}

func (m *RetrieverSettingsManager) ListEmbeddingModels(ctx context.Context, input domain.RetrieverSettingsInput) ([]domain.RetrieverOption, error) {
	m.mu.RLock()
	current := m.settings
	m.mu.RUnlock()

	next := resolveRetrieverSettings(current, input)
	if next.Provider != domain.RetrieverProviderVectorstore {
		return nil, errors.New("当前检索后端不需要读取外部 Embedding 模型列表。")
	}
	if next.VectorEmbeddingProvider != vectorstore.EmbeddingProviderOpenAICompatible {
		return nil, errors.New("当前向量生成方式不需要读取外部 Embedding 模型列表。")
	}
	if strings.TrimSpace(next.VectorEmbeddingAPIKey) == "" {
		return nil, errors.New("请先填写 Embedding 服务访问密钥，再读取模型列表。")
	}

	items, err := openaireviewer.ListModels(ctx, next.VectorEmbeddingBaseURL, next.VectorEmbeddingAPIKey, durationFromSeconds(next.VectorEmbeddingTimeoutSeconds))
	if err != nil {
		return nil, err
	}

	options := make([]domain.RetrieverOption, 0, len(items))
	for _, item := range items {
		if strings.TrimSpace(item.ID) == "" {
			continue
		}
		options = append(options, domain.RetrieverOption{ID: item.ID})
	}

	sort.SliceStable(options, func(i, j int) bool {
		leftEmbedding := strings.Contains(strings.ToLower(options[i].ID), "embedding")
		rightEmbedding := strings.Contains(strings.ToLower(options[j].ID), "embedding")
		if leftEmbedding != rightEmbedding {
			return leftEmbedding
		}
		return options[i].ID < options[j].ID
	})

	return options, nil
}

func (m *RetrieverSettingsManager) ListQdrantCollections(ctx context.Context, input domain.RetrieverSettingsInput) ([]domain.RetrieverOption, error) {
	m.mu.RLock()
	current := m.settings
	m.mu.RUnlock()

	next := resolveRetrieverSettings(current, input)
	if next.Provider != domain.RetrieverProviderVectorstore {
		return nil, errors.New("当前检索后端不需要读取向量索引集合列表。")
	}
	if next.VectorIndexBackend != vectorstore.IndexBackendQdrant {
		return nil, errors.New("当前向量索引后端不需要读取 Qdrant 集合列表。")
	}
	if strings.TrimSpace(next.VectorQdrantBaseURL) == "" {
		return nil, errors.New("请先填写 Qdrant 地址，再读取集合列表。")
	}

	client := &http.Client{Timeout: durationFromSeconds(next.VectorQdrantTimeoutSeconds)}
	items, err := vectorstore.ListQdrantCollections(ctx, client, next.VectorQdrantBaseURL, next.VectorQdrantAPIKey)
	if err != nil {
		return nil, err
	}

	options := make([]domain.RetrieverOption, 0, len(items))
	for _, item := range items {
		options = append(options, domain.RetrieverOption{ID: item})
	}
	return options, nil
}

func (m *RetrieverSettingsManager) SuggestDefaults(ctx context.Context, input domain.RetrieverSettingsInput) (domain.RetrieverProbeView, error) {
	m.mu.RLock()
	current := m.settings
	baseConfig := m.config
	m.mu.RUnlock()

	next := resolveRetrieverSettings(current, input)
	checks := make([]domain.RetrieverDiagnosticCheck, 0, 4)
	recommended := normalizeRetrieverSettings(next)

	if recommended.VectorEmbeddingProvider == vectorstore.EmbeddingProviderOpenAICompatible &&
		(strings.TrimSpace(recommended.VectorEmbeddingAPIKey) == "" || strings.TrimSpace(recommended.VectorEmbeddingModel) == "") {
		recommended.VectorEmbeddingProvider = vectorstore.EmbeddingProviderHash
		checks = append(checks, domain.RetrieverDiagnosticCheck{
			Name:       "vector_embedding_defaults",
			Status:     "warning",
			Message:    "当前草稿没有补齐外部 Embedding 所需信息，已回退为本地 Hash 向量。",
			Suggestion: "如果你要使用外部 Embedding，请补充模型名和访问密钥后再切回。 ",
		})
	}

	qdrantURLs := uniqueStrings(
		recommended.VectorQdrantBaseURL,
		baseConfig.VectorQdrantBaseURL,
		"http://qdrant:6333",
		"http://127.0.0.1:6333",
		"http://localhost:6333",
	)
	reachableQdrantURL, qdrantChecks := probeQdrantSuggestions(ctx, qdrantURLs, recommended.VectorQdrantAPIKey, durationFromSeconds(recommended.VectorQdrantTimeoutSeconds))
	checks = append(checks, qdrantChecks...)

	if reachableQdrantURL != "" {
		recommended.Provider = domain.RetrieverProviderVectorstore
		recommended.VectorIndexBackend = vectorstore.IndexBackendQdrant
		recommended.VectorQdrantBaseURL = reachableQdrantURL
		if strings.TrimSpace(recommended.VectorQdrantCollection) == "" {
			recommended.VectorQdrantCollection = defaultVectorQdrantCollection
		}
	} else if recommended.Provider == domain.RetrieverProviderVectorstore && recommended.VectorIndexBackend == vectorstore.IndexBackendQdrant {
		recommended.VectorIndexBackend = vectorstore.IndexBackendMemory
		checks = append(checks, domain.RetrieverDiagnosticCheck{
			Name:       "vector_index_defaults",
			Status:     "warning",
			Message:    "没有发现可用的 Qdrant 服务，已建议切回内存索引。",
			Suggestion: "如果你确实要使用 Qdrant，请启动服务后再点击自动填充建议。",
		})
	}

	return domain.RetrieverProbeView{
		RecommendedSettings: retrieverSettingsView(recommended),
		Checks:              checks,
		CheckedAt:           time.Now(),
	}, nil
}

func (m *RetrieverSettingsManager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closer == nil {
		return nil
	}
	return m.closer()
}

func (m *RetrieverSettingsManager) RetrieveClauses(ctx context.Context, task *domain.ContractReviewTask, agent domain.SpecialistAgent) ([]domain.KnowledgeSnippet, error) {
	m.mu.RLock()
	store := m.store
	m.mu.RUnlock()
	return store.RetrieveClauses(ctx, task, agent)
}

func (m *RetrieverSettingsManager) RetrievePrecedents(ctx context.Context, task *domain.ContractReviewTask, agent domain.SpecialistAgent) ([]domain.KnowledgeSnippet, error) {
	m.mu.RLock()
	store := m.store
	m.mu.RUnlock()
	return store.RetrievePrecedents(ctx, task, agent)
}

func (m *RetrieverSettingsManager) ListKnowledge(ctx context.Context, filter domain.KnowledgeListFilter) ([]domain.KnowledgeSnippet, error) {
	m.mu.RLock()
	store := m.store
	m.mu.RUnlock()
	return store.ListKnowledge(ctx, filter)
}

func (m *RetrieverSettingsManager) UpsertKnowledge(ctx context.Context, category domain.KnowledgeCategory, snippet domain.KnowledgeSnippet) error {
	m.mu.RLock()
	store := m.store
	m.mu.RUnlock()
	return store.UpsertKnowledge(ctx, category, snippet)
}

func (m *RetrieverSettingsManager) DeleteKnowledge(ctx context.Context, category domain.KnowledgeCategory, snippetID string) error {
	m.mu.RLock()
	store := m.store
	m.mu.RUnlock()
	return store.DeleteKnowledge(ctx, category, snippetID)
}

func (m *RetrieverSettingsManager) ReplaceKnowledge(ctx context.Context, catalog domain.KnowledgeCatalog) error {
	m.mu.RLock()
	store := m.store
	m.mu.RUnlock()
	return store.ReplaceKnowledge(ctx, catalog)
}

func (m *RetrieverSettingsManager) SummarizeKnowledge(ctx context.Context) (domain.KnowledgeSummary, error) {
	m.mu.RLock()
	store := m.store
	m.mu.RUnlock()
	return store.SummarizeKnowledge(ctx)
}

func configWithRetrieverSettings(cfg Config, settings domain.RetrieverSettings) Config {
	next := cfg
	next.RetrieverProvider = settings.Provider
	next.RetrieverStrategy = settings.Strategy
	next.RetrieverResultLimit = settings.ResultLimit
	next.RetrieverCandidateLimit = settings.CandidateLimit
	next.VectorEmbeddingProvider = settings.VectorEmbeddingProvider
	next.VectorEmbeddingBaseURL = settings.VectorEmbeddingBaseURL
	next.VectorEmbeddingAPIKey = settings.VectorEmbeddingAPIKey
	next.VectorEmbeddingModel = settings.VectorEmbeddingModel
	next.VectorEmbeddingDimensions = settings.VectorEmbeddingDimensions
	next.VectorEmbeddingTimeout = durationFromSeconds(settings.VectorEmbeddingTimeoutSeconds)
	next.VectorIndexBackend = settings.VectorIndexBackend
	next.VectorQdrantBaseURL = settings.VectorQdrantBaseURL
	next.VectorQdrantAPIKey = settings.VectorQdrantAPIKey
	next.VectorQdrantCollection = settings.VectorQdrantCollection
	next.VectorQdrantTimeout = durationFromSeconds(settings.VectorQdrantTimeoutSeconds)
	return next
}

func retrieverOptionsFromConfig(cfg Config) retriever.Options {
	return retriever.Options{
		ResultLimit:    cfg.RetrieverResultLimit,
		CandidateLimit: cfg.RetrieverCandidateLimit,
		Strategy:       cfg.RetrieverStrategy,
	}
}

func resolveRetrieverSettings(current domain.RetrieverSettings, input domain.RetrieverSettingsInput) domain.RetrieverSettings {
	next := domain.RetrieverSettings{
		Provider:                      input.Provider,
		Strategy:                      input.Strategy,
		ResultLimit:                   input.ResultLimit,
		CandidateLimit:                input.CandidateLimit,
		VectorEmbeddingProvider:       input.VectorEmbeddingProvider,
		VectorEmbeddingBaseURL:        input.VectorEmbeddingBaseURL,
		VectorEmbeddingModel:          input.VectorEmbeddingModel,
		VectorEmbeddingDimensions:     input.VectorEmbeddingDimensions,
		VectorEmbeddingTimeoutSeconds: input.VectorEmbeddingTimeoutSeconds,
		VectorIndexBackend:            input.VectorIndexBackend,
		VectorQdrantBaseURL:           input.VectorQdrantBaseURL,
		VectorQdrantCollection:        input.VectorQdrantCollection,
		VectorQdrantTimeoutSeconds:    input.VectorQdrantTimeoutSeconds,
	}

	switch {
	case input.ClearVectorEmbeddingAPIKey:
		next.VectorEmbeddingAPIKey = ""
	case strings.TrimSpace(input.VectorEmbeddingAPIKey) != "":
		next.VectorEmbeddingAPIKey = strings.TrimSpace(input.VectorEmbeddingAPIKey)
	case input.KeepExistingVectorEmbeddingAPIKey:
		next.VectorEmbeddingAPIKey = current.VectorEmbeddingAPIKey
	default:
		next.VectorEmbeddingAPIKey = ""
	}

	switch {
	case input.ClearVectorQdrantAPIKey:
		next.VectorQdrantAPIKey = ""
	case strings.TrimSpace(input.VectorQdrantAPIKey) != "":
		next.VectorQdrantAPIKey = strings.TrimSpace(input.VectorQdrantAPIKey)
	case input.KeepExistingVectorQdrantAPIKey:
		next.VectorQdrantAPIKey = current.VectorQdrantAPIKey
	default:
		next.VectorQdrantAPIKey = ""
	}

	return normalizeRetrieverSettings(next)
}

func normalizeRetrieverSettings(settings domain.RetrieverSettings) domain.RetrieverSettings {
	settings.Provider = domain.NormalizeRetrieverProvider(settings.Provider)
	settings.Strategy = strings.TrimSpace(strings.ToLower(settings.Strategy))
	if settings.Strategy == "" {
		settings.Strategy = defaultRetrieverStrategy
	}
	if settings.ResultLimit <= 0 {
		settings.ResultLimit = defaultRetrieverResultLimit
	}
	if settings.CandidateLimit <= 0 {
		settings.CandidateLimit = defaultRetrieverCandidateLimit
	}
	settings.VectorEmbeddingProvider = strings.TrimSpace(strings.ToLower(settings.VectorEmbeddingProvider))
	if settings.VectorEmbeddingProvider == "" {
		settings.VectorEmbeddingProvider = defaultVectorEmbeddingProvider
	}
	settings.VectorEmbeddingBaseURL = strings.TrimRight(strings.TrimSpace(settings.VectorEmbeddingBaseURL), "/")
	if settings.VectorEmbeddingBaseURL == "" {
		settings.VectorEmbeddingBaseURL = defaultVectorEmbeddingBaseURL
	}
	settings.VectorEmbeddingAPIKey = strings.TrimSpace(settings.VectorEmbeddingAPIKey)
	settings.VectorEmbeddingModel = strings.TrimSpace(settings.VectorEmbeddingModel)
	if settings.VectorEmbeddingDimensions <= 0 {
		settings.VectorEmbeddingDimensions = defaultVectorEmbeddingDimensions
	}
	if settings.VectorEmbeddingTimeoutSeconds <= 0 {
		settings.VectorEmbeddingTimeoutSeconds = int(defaultVectorEmbeddingTimeout.Seconds())
	}
	settings.VectorIndexBackend = strings.TrimSpace(strings.ToLower(settings.VectorIndexBackend))
	if settings.VectorIndexBackend == "" {
		settings.VectorIndexBackend = defaultVectorIndexBackend
	}
	settings.VectorQdrantBaseURL = strings.TrimRight(strings.TrimSpace(settings.VectorQdrantBaseURL), "/")
	settings.VectorQdrantAPIKey = strings.TrimSpace(settings.VectorQdrantAPIKey)
	settings.VectorQdrantCollection = strings.TrimSpace(settings.VectorQdrantCollection)
	if settings.VectorQdrantCollection == "" {
		settings.VectorQdrantCollection = defaultVectorQdrantCollection
	}
	if settings.VectorQdrantTimeoutSeconds <= 0 {
		settings.VectorQdrantTimeoutSeconds = int(defaultVectorQdrantTimeout.Seconds())
	}
	return settings
}

func retrieverSettingsView(settings domain.RetrieverSettings) domain.RetrieverSettingsView {
	return domain.RetrieverSettingsView{
		Provider:                        settings.Provider,
		Strategy:                        settings.Strategy,
		ResultLimit:                     settings.ResultLimit,
		CandidateLimit:                  settings.CandidateLimit,
		VectorEmbeddingProvider:         settings.VectorEmbeddingProvider,
		VectorEmbeddingBaseURL:          settings.VectorEmbeddingBaseURL,
		VectorEmbeddingModel:            settings.VectorEmbeddingModel,
		VectorEmbeddingDimensions:       settings.VectorEmbeddingDimensions,
		VectorEmbeddingTimeoutSeconds:   settings.VectorEmbeddingTimeoutSeconds,
		VectorEmbeddingAPIKeyConfigured: strings.TrimSpace(settings.VectorEmbeddingAPIKey) != "",
		VectorIndexBackend:              settings.VectorIndexBackend,
		VectorQdrantBaseURL:             settings.VectorQdrantBaseURL,
		VectorQdrantCollection:          settings.VectorQdrantCollection,
		VectorQdrantTimeoutSeconds:      settings.VectorQdrantTimeoutSeconds,
		VectorQdrantAPIKeyConfigured:    strings.TrimSpace(settings.VectorQdrantAPIKey) != "",
	}
}

func readRetrieverSettingsFile(path string) (domain.RetrieverSettings, bool, error) {
	if strings.TrimSpace(path) == "" {
		return domain.RetrieverSettings{}, false, nil
	}

	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return domain.RetrieverSettings{}, false, nil
		}
		return domain.RetrieverSettings{}, false, err
	}

	var stored domain.RetrieverSettings
	if err := json.Unmarshal(content, &stored); err != nil {
		return domain.RetrieverSettings{}, false, err
	}
	return normalizeRetrieverSettings(stored), true, nil
}

func writeRetrieverSettingsFile(path string, settings domain.RetrieverSettings) error {
	if strings.TrimSpace(path) == "" {
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	content, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}

	tempFile, err := os.CreateTemp(filepath.Dir(path), "retriever-settings-*.json")
	if err != nil {
		return err
	}
	tempPath := tempFile.Name()
	if _, err := tempFile.Write(content); err != nil {
		_ = tempFile.Close()
		_ = os.Remove(tempPath)
		return err
	}
	if err := tempFile.Close(); err != nil {
		_ = os.Remove(tempPath)
		return err
	}
	if err := os.Chmod(tempPath, 0o600); err != nil {
		_ = os.Remove(tempPath)
		return err
	}
	if err := os.Rename(tempPath, path); err != nil {
		_ = os.Remove(tempPath)
		return err
	}
	return nil
}

func exportKnowledgeCatalog(ctx context.Context, store ports.KnowledgeStore) (domain.KnowledgeCatalog, error) {
	if store == nil {
		return domain.KnowledgeCatalog{}, errors.New("knowledge store is not configured")
	}

	clauses, err := store.ListKnowledge(ctx, domain.KnowledgeListFilter{
		Category: domain.KnowledgeCategoryClause,
		Limit:    100000,
	})
	if err != nil {
		return domain.KnowledgeCatalog{}, err
	}
	precedents, err := store.ListKnowledge(ctx, domain.KnowledgeListFilter{
		Category: domain.KnowledgeCategoryPrecedent,
		Limit:    100000,
	})
	if err != nil {
		return domain.KnowledgeCatalog{}, err
	}
	return domain.KnowledgeCatalog{
		Clauses:    append([]domain.KnowledgeSnippet(nil), clauses...),
		Precedents: append([]domain.KnowledgeSnippet(nil), precedents...),
	}, nil
}

func durationFromSeconds(seconds int) time.Duration {
	if seconds <= 0 {
		return 0
	}
	return time.Duration(seconds) * time.Second
}

func uniqueStrings(values ...string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		result = append(result, trimmed)
	}
	return result
}

func probeQdrantSuggestions(ctx context.Context, urls []string, apiKey string, timeout time.Duration) (string, []domain.RetrieverDiagnosticCheck) {
	checks := make([]domain.RetrieverDiagnosticCheck, 0, len(urls))
	client := &http.Client{Timeout: timeout}
	for _, baseURL := range urls {
		message, err := vectorstore.ProbeQdrantEndpoint(ctx, client, baseURL, apiKey)
		if err != nil {
			checks = append(checks, domain.RetrieverDiagnosticCheck{
				Name:       "qdrant_probe",
				Status:     "warning",
				Message:    err.Error(),
				Suggestion: "如果这是目标 Qdrant 地址，请检查服务是否启动、端口是否暴露以及访问凭据是否正确。",
			})
			continue
		}
		checks = append(checks, domain.RetrieverDiagnosticCheck{
			Name:    "qdrant_probe",
			Status:  "ok",
			Message: baseURL + " 可用：" + message,
		})
		return baseURL, checks
	}
	return "", checks
}

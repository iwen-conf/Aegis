package app

import (
	"os"
	"strconv"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

const defaultHTTPAddr = ":8080"
const defaultCheckpointTTL = 24 * time.Hour
const defaultIdempotencyTTL = 24 * time.Hour
const defaultAlertLockTTL = 12 * time.Hour
const defaultLLMProvider = "rulebased"
const defaultLLMBaseURL = "https://api.openai.com/v1"
const defaultLLMTimeout = 30 * time.Second
const defaultLLMConfigFile = "runtime/llm-settings.json"
const defaultPromptDefaultsFile = "config/prompts/default.json"
const defaultPromptConfigFile = "runtime/prompt-settings.json"
const defaultRetrieverConfigFile = "runtime/retriever-settings.json"
const defaultAuthConfigFile = "config/auth/default.json"
const defaultRetrieverProvider = "embedded"
const defaultKnowledgeFile = "config/knowledge/default.json"
const defaultRetrieverResultLimit = 6
const defaultRetrieverCandidateLimit = 80
const defaultRetrieverStrategy = "hybrid"
const defaultVectorEmbeddingProvider = "hash"
const defaultVectorEmbeddingBaseURL = "https://api.openai.com/v1"
const defaultVectorIndexBackend = "memory"
const defaultVectorEmbeddingDimensions = 128
const defaultVectorEmbeddingTimeout = 15 * time.Second
const defaultVectorQdrantCollection = "aegis_knowledge"
const defaultVectorQdrantTimeout = 10 * time.Second
const defaultLLMRetryMaxAttempts = 3
const defaultLLMRetryBaseDelay = 750 * time.Millisecond
const defaultLLMRetryMaxDelay = 6 * time.Second
const defaultLLMRequestsPerSecond = 1.5
const defaultExternalReferenceTimeout = 10 * time.Second

type Config struct {
	HTTPAddr                  string
	PostgresDSN               string
	PostgresAutoMigrate       bool
	RedisURL                  string
	RedisCheckpointTTL        time.Duration
	IdempotencyTTL            time.Duration
	AlertWebhookURL           string
	AlertLockTTL              time.Duration
	LLMProvider               string
	LLMBaseURL                string
	LLMAPIKey                 string
	LLMModel                  string
	LLMAgentProfiles          map[domain.SpecialistAgent]domain.LLMProfile
	ArbitrationProfile        *domain.LLMProfile
	LLMTimeout                time.Duration
	LLMConfigFile             string
	PromptDefaultsFile        string
	PromptConfigFile          string
	RetrieverConfigFile       string
	AuthConfigFile            string
	AuthDisabled              bool
	RetrieverProvider         string
	KnowledgeFile             string
	RetrieverResultLimit      int
	RetrieverCandidateLimit   int
	RetrieverStrategy         string
	VectorEmbeddingProvider   string
	VectorEmbeddingBaseURL    string
	VectorEmbeddingAPIKey     string
	VectorEmbeddingModel      string
	VectorEmbeddingDimensions int
	VectorEmbeddingTimeout    time.Duration
	VectorIndexBackend        string
	VectorQdrantBaseURL       string
	VectorQdrantAPIKey        string
	VectorQdrantCollection    string
	VectorQdrantTimeout       time.Duration
	BearerToken               string
	LLMRetryMaxAttempts       int
	LLMRetryBaseDelay         time.Duration
	LLMRetryMaxDelay          time.Duration
	LLMRequestsPerSecond      float64
	ExternalReferenceBaseURL  string
	ExternalReferenceTimeout  time.Duration
}

func LoadConfig() Config {
	addr := os.Getenv("AEGIS_HTTP_ADDR")
	if addr == "" {
		addr = defaultHTTPAddr
	}

	autoMigrate := true
	if raw := os.Getenv("AEGIS_POSTGRES_AUTO_MIGRATE"); raw != "" {
		if parsed, err := strconv.ParseBool(raw); err == nil {
			autoMigrate = parsed
		}
	}

	checkpointTTL := defaultCheckpointTTL
	if raw := os.Getenv("AEGIS_REDIS_CHECKPOINT_TTL"); raw != "" {
		if parsed, err := time.ParseDuration(raw); err == nil && parsed > 0 {
			checkpointTTL = parsed
		}
	}

	idempotencyTTL := defaultIdempotencyTTL
	if raw := os.Getenv("AEGIS_IDEMPOTENCY_TTL"); raw != "" {
		if parsed, err := time.ParseDuration(raw); err == nil && parsed > 0 {
			idempotencyTTL = parsed
		}
	}

	alertLockTTL := defaultAlertLockTTL
	if raw := os.Getenv("AEGIS_ALERT_LOCK_TTL"); raw != "" {
		if parsed, err := time.ParseDuration(raw); err == nil && parsed > 0 {
			alertLockTTL = parsed
		}
	}

	llmTimeout := defaultLLMTimeout
	if raw := os.Getenv("AEGIS_LLM_TIMEOUT"); raw != "" {
		if parsed, err := time.ParseDuration(raw); err == nil && parsed > 0 {
			llmTimeout = parsed
		}
	}

	llmProvider := os.Getenv("AEGIS_LLM_PROVIDER")
	if llmProvider == "" {
		llmProvider = defaultLLMProvider
	}

	llmBaseURL := os.Getenv("AEGIS_LLM_BASE_URL")
	if llmBaseURL == "" {
		if defaultBaseURL := domain.DefaultLLMBaseURLForProvider(llmProvider); defaultBaseURL != "" {
			llmBaseURL = defaultBaseURL
		} else {
			llmBaseURL = defaultLLMBaseURL
		}
	}

	llmConfigFile := os.Getenv("AEGIS_LLM_CONFIG_FILE")
	if llmConfigFile == "" {
		llmConfigFile = defaultLLMConfigFile
	}

	promptDefaultsFile := os.Getenv("AEGIS_PROMPT_DEFAULTS_FILE")
	if promptDefaultsFile == "" {
		promptDefaultsFile = defaultPromptDefaultsFile
	}

	promptConfigFile := os.Getenv("AEGIS_PROMPT_CONFIG_FILE")
	if promptConfigFile == "" {
		promptConfigFile = defaultPromptConfigFile
	}

	retrieverConfigFile := os.Getenv("AEGIS_RETRIEVER_CONFIG_FILE")
	if retrieverConfigFile == "" {
		retrieverConfigFile = defaultRetrieverConfigFile
	}

	authConfigFile := os.Getenv("AEGIS_AUTH_CONFIG_FILE")
	if authConfigFile == "" {
		authConfigFile = defaultAuthConfigFile
	}

	authDisabled := false
	if raw := os.Getenv("AEGIS_AUTH_DISABLED"); raw != "" {
		if parsed, err := strconv.ParseBool(raw); err == nil {
			authDisabled = parsed
		}
	}

	retrieverProvider := os.Getenv("AEGIS_RETRIEVER_PROVIDER")
	if retrieverProvider == "" {
		retrieverProvider = defaultRetrieverProvider
	}

	knowledgeFile := os.Getenv("AEGIS_KNOWLEDGE_FILE")
	if knowledgeFile == "" {
		knowledgeFile = defaultKnowledgeFile
	}

	retrieverResultLimit := defaultRetrieverResultLimit
	if raw := os.Getenv("AEGIS_RETRIEVER_RESULT_LIMIT"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			retrieverResultLimit = parsed
		}
	}

	retrieverCandidateLimit := defaultRetrieverCandidateLimit
	if raw := os.Getenv("AEGIS_RETRIEVER_CANDIDATE_LIMIT"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			retrieverCandidateLimit = parsed
		}
	}

	retrieverStrategy := os.Getenv("AEGIS_RETRIEVER_STRATEGY")
	if retrieverStrategy == "" {
		retrieverStrategy = defaultRetrieverStrategy
	}

	vectorEmbeddingProvider := os.Getenv("AEGIS_VECTOR_EMBEDDING_PROVIDER")
	if vectorEmbeddingProvider == "" {
		vectorEmbeddingProvider = defaultVectorEmbeddingProvider
	}

	vectorEmbeddingBaseURL := os.Getenv("AEGIS_VECTOR_EMBEDDING_BASE_URL")
	if vectorEmbeddingBaseURL == "" {
		vectorEmbeddingBaseURL = defaultVectorEmbeddingBaseURL
	}

	vectorEmbeddingDimensions := defaultVectorEmbeddingDimensions
	if raw := os.Getenv("AEGIS_VECTOR_EMBEDDING_DIMENSIONS"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			vectorEmbeddingDimensions = parsed
		}
	}

	vectorEmbeddingTimeout := defaultVectorEmbeddingTimeout
	if raw := os.Getenv("AEGIS_VECTOR_EMBEDDING_TIMEOUT"); raw != "" {
		if parsed, err := time.ParseDuration(raw); err == nil && parsed > 0 {
			vectorEmbeddingTimeout = parsed
		}
	}

	vectorIndexBackend := os.Getenv("AEGIS_VECTOR_INDEX_BACKEND")
	if vectorIndexBackend == "" {
		vectorIndexBackend = defaultVectorIndexBackend
	}

	vectorQdrantCollection := os.Getenv("AEGIS_VECTOR_QDRANT_COLLECTION")
	if vectorQdrantCollection == "" {
		vectorQdrantCollection = defaultVectorQdrantCollection
	}

	vectorQdrantTimeout := defaultVectorQdrantTimeout
	if raw := os.Getenv("AEGIS_VECTOR_QDRANT_TIMEOUT"); raw != "" {
		if parsed, err := time.ParseDuration(raw); err == nil && parsed > 0 {
			vectorQdrantTimeout = parsed
		}
	}

	bearerToken := os.Getenv("AEGIS_BEARER_TOKEN")
	if bearerToken == "" {
		bearerToken = os.Getenv("AEGIS_ADMIN_BEARER_TOKEN")
	}

	llmRetryMaxAttempts := defaultLLMRetryMaxAttempts
	if raw := os.Getenv("AEGIS_LLM_RETRY_MAX_ATTEMPTS"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			llmRetryMaxAttempts = parsed
		}
	}

	llmRetryBaseDelay := defaultLLMRetryBaseDelay
	if raw := os.Getenv("AEGIS_LLM_RETRY_BASE_DELAY"); raw != "" {
		if parsed, err := time.ParseDuration(raw); err == nil && parsed > 0 {
			llmRetryBaseDelay = parsed
		}
	}

	llmRetryMaxDelay := defaultLLMRetryMaxDelay
	if raw := os.Getenv("AEGIS_LLM_RETRY_MAX_DELAY"); raw != "" {
		if parsed, err := time.ParseDuration(raw); err == nil && parsed > 0 {
			llmRetryMaxDelay = parsed
		}
	}

	llmRequestsPerSecond := defaultLLMRequestsPerSecond
	if raw := os.Getenv("AEGIS_LLM_REQUESTS_PER_SECOND"); raw != "" {
		if parsed, err := strconv.ParseFloat(raw, 64); err == nil && parsed > 0 {
			llmRequestsPerSecond = parsed
		}
	}

	externalReferenceTimeout := defaultExternalReferenceTimeout
	if raw := os.Getenv("AEGIS_AGENT_REFERENCE_TIMEOUT"); raw != "" {
		if parsed, err := time.ParseDuration(raw); err == nil && parsed > 0 {
			externalReferenceTimeout = parsed
		}
	}

	return Config{
		HTTPAddr:                  addr,
		PostgresDSN:               os.Getenv("AEGIS_POSTGRES_DSN"),
		PostgresAutoMigrate:       autoMigrate,
		RedisURL:                  os.Getenv("AEGIS_REDIS_URL"),
		RedisCheckpointTTL:        checkpointTTL,
		IdempotencyTTL:            idempotencyTTL,
		AlertWebhookURL:           os.Getenv("AEGIS_ALERT_WEBHOOK_URL"),
		AlertLockTTL:              alertLockTTL,
		LLMProvider:               llmProvider,
		LLMBaseURL:                llmBaseURL,
		LLMAPIKey:                 os.Getenv("AEGIS_LLM_API_KEY"),
		LLMModel:                  os.Getenv("AEGIS_LLM_MODEL"),
		LLMAgentProfiles:          loadLLMAgentProfilesFromEnv(llmProvider, llmBaseURL, os.Getenv("AEGIS_LLM_API_KEY")),
		ArbitrationProfile:        loadLLMArbitrationProfileFromEnv(llmProvider, llmBaseURL, os.Getenv("AEGIS_LLM_API_KEY")),
		LLMTimeout:                llmTimeout,
		LLMConfigFile:             llmConfigFile,
		PromptDefaultsFile:        promptDefaultsFile,
		PromptConfigFile:          promptConfigFile,
		RetrieverConfigFile:       retrieverConfigFile,
		AuthConfigFile:            authConfigFile,
		AuthDisabled:              authDisabled,
		RetrieverProvider:         retrieverProvider,
		KnowledgeFile:             knowledgeFile,
		RetrieverResultLimit:      retrieverResultLimit,
		RetrieverCandidateLimit:   retrieverCandidateLimit,
		RetrieverStrategy:         retrieverStrategy,
		VectorEmbeddingProvider:   vectorEmbeddingProvider,
		VectorEmbeddingBaseURL:    vectorEmbeddingBaseURL,
		VectorEmbeddingAPIKey:     os.Getenv("AEGIS_VECTOR_EMBEDDING_API_KEY"),
		VectorEmbeddingModel:      os.Getenv("AEGIS_VECTOR_EMBEDDING_MODEL"),
		VectorEmbeddingDimensions: vectorEmbeddingDimensions,
		VectorEmbeddingTimeout:    vectorEmbeddingTimeout,
		VectorIndexBackend:        vectorIndexBackend,
		VectorQdrantBaseURL:       os.Getenv("AEGIS_VECTOR_QDRANT_BASE_URL"),
		VectorQdrantAPIKey:        os.Getenv("AEGIS_VECTOR_QDRANT_API_KEY"),
		VectorQdrantCollection:    vectorQdrantCollection,
		VectorQdrantTimeout:       vectorQdrantTimeout,
		BearerToken:               bearerToken,
		LLMRetryMaxAttempts:       llmRetryMaxAttempts,
		LLMRetryBaseDelay:         llmRetryBaseDelay,
		LLMRetryMaxDelay:          llmRetryMaxDelay,
		LLMRequestsPerSecond:      llmRequestsPerSecond,
		ExternalReferenceBaseURL:  os.Getenv("AEGIS_AGENT_REFERENCE_BASE_URL"),
		ExternalReferenceTimeout:  externalReferenceTimeout,
	}
}

func loadLLMAgentProfilesFromEnv(defaultProvider string, defaultBaseURL string, defaultAPIKey string) map[domain.SpecialistAgent]domain.LLMProfile {
	profiles := domain.NormalizeLLMAgentProfiles(map[domain.SpecialistAgent]domain.LLMProfile{
		domain.SpecialistAgentLegal: buildLLMAgentProfileFromEnv(
			defaultProvider,
			defaultBaseURL,
			defaultAPIKey,
			"LEGAL",
		),
		domain.SpecialistAgentFinance: buildLLMAgentProfileFromEnv(
			defaultProvider,
			defaultBaseURL,
			defaultAPIKey,
			"FINANCE",
		),
		domain.SpecialistAgentBiz: buildLLMAgentProfileFromEnv(
			defaultProvider,
			defaultBaseURL,
			defaultAPIKey,
			"BUSINESS",
		),
	})

	if len(profiles) == 0 {
		return nil
	}

	return profiles
}

func buildLLMAgentProfileFromEnv(defaultProvider string, defaultBaseURL string, defaultAPIKey string, suffix string) domain.LLMProfile {
	provider := os.Getenv("AEGIS_LLM_PROVIDER_" + suffix)
	baseURL := os.Getenv("AEGIS_LLM_BASE_URL_" + suffix)
	apiKey := os.Getenv("AEGIS_LLM_API_KEY_" + suffix)
	model := os.Getenv("AEGIS_LLM_MODEL_" + suffix)

	if provider == "" && baseURL == "" && apiKey == "" && model == "" {
		return domain.LLMProfile{}
	}

	if provider == "" {
		provider = defaultProvider
	}
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	if apiKey == "" {
		apiKey = defaultAPIKey
	}

	return domain.LLMProfile{
		Provider: provider,
		BaseURL:  baseURL,
		APIKey:   apiKey,
		Model:    model,
	}
}

func loadLLMArbitrationProfileFromEnv(defaultProvider string, defaultBaseURL string, defaultAPIKey string) *domain.LLMProfile {
	profile := buildLLMAgentProfileFromEnv(defaultProvider, defaultBaseURL, defaultAPIKey, "ARBITRATION")
	if !domain.UsesExternalLLMProfile(profile) || profile.Model == "" {
		return nil
	}
	return &profile
}

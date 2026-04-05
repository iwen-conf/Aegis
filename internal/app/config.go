package app

import (
	"os"
	"strconv"
	"time"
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
const defaultAuthConfigFile = "config/auth/default.json"
const defaultRetrieverProvider = "embedded"
const defaultKnowledgeFile = "config/knowledge/default.json"
const defaultLLMRetryMaxAttempts = 3
const defaultLLMRetryBaseDelay = 750 * time.Millisecond
const defaultLLMRetryMaxDelay = 6 * time.Second
const defaultLLMRequestsPerSecond = 1.5
const defaultExternalReferenceTimeout = 10 * time.Second

type Config struct {
	HTTPAddr                 string
	PostgresDSN              string
	PostgresAutoMigrate      bool
	RedisURL                 string
	RedisCheckpointTTL       time.Duration
	IdempotencyTTL           time.Duration
	AlertWebhookURL          string
	AlertLockTTL             time.Duration
	LLMProvider              string
	LLMBaseURL               string
	LLMAPIKey                string
	LLMModel                 string
	LLMTimeout               time.Duration
	LLMConfigFile            string
	PromptDefaultsFile       string
	PromptConfigFile         string
	AuthConfigFile           string
	RetrieverProvider        string
	KnowledgeFile            string
	BearerToken              string
	LLMRetryMaxAttempts      int
	LLMRetryBaseDelay        time.Duration
	LLMRetryMaxDelay         time.Duration
	LLMRequestsPerSecond     float64
	ExternalReferenceBaseURL string
	ExternalReferenceTimeout time.Duration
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
		llmBaseURL = defaultLLMBaseURL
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

	authConfigFile := os.Getenv("AEGIS_AUTH_CONFIG_FILE")
	if authConfigFile == "" {
		authConfigFile = defaultAuthConfigFile
	}

	retrieverProvider := os.Getenv("AEGIS_RETRIEVER_PROVIDER")
	if retrieverProvider == "" {
		retrieverProvider = defaultRetrieverProvider
	}

	knowledgeFile := os.Getenv("AEGIS_KNOWLEDGE_FILE")
	if knowledgeFile == "" {
		knowledgeFile = defaultKnowledgeFile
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
		HTTPAddr:                 addr,
		PostgresDSN:              os.Getenv("AEGIS_POSTGRES_DSN"),
		PostgresAutoMigrate:      autoMigrate,
		RedisURL:                 os.Getenv("AEGIS_REDIS_URL"),
		RedisCheckpointTTL:       checkpointTTL,
		IdempotencyTTL:           idempotencyTTL,
		AlertWebhookURL:          os.Getenv("AEGIS_ALERT_WEBHOOK_URL"),
		AlertLockTTL:             alertLockTTL,
		LLMProvider:              llmProvider,
		LLMBaseURL:               llmBaseURL,
		LLMAPIKey:                os.Getenv("AEGIS_LLM_API_KEY"),
		LLMModel:                 os.Getenv("AEGIS_LLM_MODEL"),
		LLMTimeout:               llmTimeout,
		LLMConfigFile:            llmConfigFile,
		PromptDefaultsFile:       promptDefaultsFile,
		PromptConfigFile:         promptConfigFile,
		AuthConfigFile:           authConfigFile,
		RetrieverProvider:        retrieverProvider,
		KnowledgeFile:            knowledgeFile,
		BearerToken:              bearerToken,
		LLMRetryMaxAttempts:      llmRetryMaxAttempts,
		LLMRetryBaseDelay:        llmRetryBaseDelay,
		LLMRetryMaxDelay:         llmRetryMaxDelay,
		LLMRequestsPerSecond:     llmRequestsPerSecond,
		ExternalReferenceBaseURL: os.Getenv("AEGIS_AGENT_REFERENCE_BASE_URL"),
		ExternalReferenceTimeout: externalReferenceTimeout,
	}
}

package vectorstore

import (
	"context"
	"errors"
	"strings"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

type EmbeddingProvider interface {
	EmbedTexts(ctx context.Context, inputs []string) ([][]float64, error)
	Dimensions() int
}

type embeddingConnectionTester interface {
	TestConnection(ctx context.Context) (string, error)
}

func buildEmbeddingProvider(cfg Config) (EmbeddingProvider, error) {
	if cfg.Provider != nil {
		return cfg.Provider, nil
	}

	switch cfg.EmbeddingProvider {
	case EmbeddingProviderHash:
		return NewHashEmbedder(cfg.EmbeddingDimensions), nil
	case EmbeddingProviderOpenAICompatible:
		if strings.TrimSpace(cfg.EmbeddingAPIKey) == "" {
			return nil, errors.New("vector embedding api key is required when using openai-compatible embeddings")
		}
		if strings.TrimSpace(cfg.EmbeddingModel) == "" {
			return nil, errors.New("vector embedding model is required when using openai-compatible embeddings")
		}
		return NewOpenAIEmbedder(OpenAIEmbedderConfig{
			BaseURL:    cfg.EmbeddingBaseURL,
			APIKey:     cfg.EmbeddingAPIKey,
			Model:      cfg.EmbeddingModel,
			Dimensions: cfg.EmbeddingDimensions,
			Timeout:    cfg.EmbeddingTimeout,
		}), nil
	default:
		return NewHashEmbedder(cfg.EmbeddingDimensions), nil
	}
}

func prepareEmbeddingText(text string, agent domain.SpecialistAgent) string {
	base := strings.TrimSpace(text)
	if base == "" {
		base = "empty"
	}
	if agent == "" {
		return base
	}
	return string(agent) + "\n" + base
}

func testEmbeddingProvider(ctx context.Context, provider EmbeddingProvider) domain.RetrieverDiagnosticCheck {
	check := domain.RetrieverDiagnosticCheck{
		Name:   "vector_embedding",
		Status: "ok",
	}

	if tester, ok := provider.(embeddingConnectionTester); ok {
		message, err := tester.TestConnection(ctx)
		if err != nil {
			check.Status = "error"
			check.Message = err.Error()
			check.Suggestion = retrieverSuggestionForEmbeddingError(err)
			return check
		}
		check.Message = message
		return check
	}

	check.Message = "当前向量生成器未提供独立的连通性检测。"
	return check
}

func retrieverSuggestionForEmbeddingError(err error) string {
	message := strings.ToLower(err.Error())
	switch {
	case strings.Contains(message, "api key"):
		return "请补充 Embedding 服务访问密钥，或改回本地 Hash 向量。"
	case strings.Contains(message, "model"):
		return "请填写 Embedding 模型名称，例如 `text-embedding-3-small`。"
	case strings.Contains(message, "timeout"):
		return "请检查 Embedding 服务地址和网络连通性，必要时提高超时秒数。"
	default:
		return "请检查 Embedding 服务地址、模型和访问密钥是否正确。"
	}
}

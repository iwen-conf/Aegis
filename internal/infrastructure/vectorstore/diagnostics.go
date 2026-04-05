package vectorstore

import (
	"context"
	"strings"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func Diagnose(ctx context.Context, cfg Config) (domain.RetrieverDiagnosticsView, error) {
	cfg = normalizeConfig(cfg)

	provider, err := buildEmbeddingProvider(cfg)
	checks := make([]domain.RetrieverDiagnosticCheck, 0, 2)
	if err != nil {
		checks = append(checks, domain.RetrieverDiagnosticCheck{
			Name:       "vector_embedding",
			Status:     "error",
			Message:    err.Error(),
			Suggestion: retrieverSuggestionForEmbeddingError(err),
		})
		checks = append(checks, domain.RetrieverDiagnosticCheck{
			Name:       "vector_index",
			Status:     "warning",
			Message:    "由于向量生成配置未通过，已跳过向量索引连接检查。",
			Suggestion: "先修正向量生成配置，再重新测试索引连接。",
		})
	} else {
		checks = append(checks, testEmbeddingProvider(ctx, provider))
		index, err := buildVectorIndex(cfg, provider)
		if err != nil {
			checks = append(checks, domain.RetrieverDiagnosticCheck{
				Name:       "vector_index",
				Status:     "error",
				Message:    err.Error(),
				Suggestion: retrieverSuggestionForIndexError(err),
			})
		} else {
			checks = append(checks, testVectorIndex(ctx, index))
		}
	}

	overallStatus := "ok"
	for _, check := range checks {
		if check.Status == "error" {
			overallStatus = "error"
			break
		}
		if check.Status == "warning" {
			overallStatus = "warning"
		}
	}

	return domain.RetrieverDiagnosticsView{
		Provider:      domain.RetrieverProviderVectorstore,
		OverallStatus: overallStatus,
		Checks:        checks,
		CheckedAt:     time.Now(),
	}, nil
}

func testVectorIndex(ctx context.Context, index VectorIndex) domain.RetrieverDiagnosticCheck {
	check := domain.RetrieverDiagnosticCheck{
		Name:   "vector_index",
		Status: "ok",
	}

	if tester, ok := index.(indexConnectionTester); ok {
		message, err := tester.TestConnection(ctx)
		if err != nil {
			check.Status = "error"
			check.Message = err.Error()
			check.Suggestion = retrieverSuggestionForIndexError(err)
			return check
		}
		check.Message = message
		return check
	}

	check.Message = "当前向量索引未提供独立的连通性检测。"
	return check
}

func retrieverSuggestionForIndexError(err error) string {
	message := strings.ToLower(err.Error())
	switch {
	case strings.Contains(message, "qdrant base url"):
		return "请填写 Qdrant 地址，例如 `http://127.0.0.1:6333`，或先切回内存索引。"
	case strings.Contains(message, "timeout"):
		return "请检查向量索引地址、网络连通性和超时设置。"
	case strings.Contains(message, "api key"):
		return "请检查 Qdrant API Key 是否正确，或清空后重试。"
	default:
		return "请检查向量索引地址、Collection 名称和访问凭据是否正确。"
	}
}

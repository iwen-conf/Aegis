package vectorstore

import (
	"strings"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/retriever"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func lexicalScore(snippet domain.KnowledgeSnippet, text string, keywords []string) float64 {
	score := 0.0
	haystack := strings.ToLower(snippet.ID + " " + snippet.Title + " " + snippet.Summary + " " + snippet.Content + " " + strings.Join(snippet.Tags, " "))
	for _, keyword := range keywords {
		trimmed := strings.TrimSpace(strings.ToLower(keyword))
		if trimmed == "" {
			continue
		}
		if strings.Contains(haystack, trimmed) {
			score += 1.5
		}
	}
	if matchesSnippet(text, snippet.Tags) {
		score += 3
	}
	return score
}

func matchesSnippet(text string, tags []string) bool {
	lowered := strings.ToLower(text)
	for _, tag := range tags {
		switch tag {
		case "jurisdiction":
			if strings.Contains(lowered, "法院") || strings.Contains(lowered, "jurisdiction") {
				return true
			}
		case "ip", "source_code":
			if strings.Contains(lowered, "源码") || strings.Contains(lowered, "源代码") {
				return true
			}
		case "payment":
			if strings.Contains(lowered, "付款") || strings.Contains(lowered, "全款") {
				return true
			}
		case "invoice", "tax":
			if strings.Contains(lowered, "发票") || strings.Contains(lowered, "税") {
				return true
			}
		case "delivery":
			if strings.Contains(lowered, "交付") || strings.Contains(lowered, "文档") {
				return true
			}
		case "acceptance":
			if strings.Contains(lowered, "验收") {
				return true
			}
		}
	}
	return false
}

func combineScore(strategy string, lexicalScore, vectorScore float64) float64 {
	switch strategy {
	case retriever.StrategyLexical:
		return lexicalScore
	case retriever.StrategyVector:
		return vectorScore
	default:
		return lexicalScore + (vectorScore * 4)
	}
}

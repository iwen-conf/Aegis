package retriever

import (
	"sort"
	"strconv"
	"strings"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

const defaultKnowledgeChunkSize = 600
const defaultResultLimit = 6
const defaultCandidateLimit = 80
const (
	StrategyLexical = "lexical"
	StrategyVector  = "vector"
	StrategyHybrid  = "hybrid"
)

type Options struct {
	ResultLimit    int
	CandidateLimit int
	ChunkSize      int
	Strategy       string
}

func NormalizeOptions(options Options) Options {
	if options.ResultLimit <= 0 {
		options.ResultLimit = defaultResultLimit
	}
	if options.CandidateLimit <= 0 {
		options.CandidateLimit = defaultCandidateLimit
	}
	if options.ChunkSize <= 0 {
		options.ChunkSize = defaultKnowledgeChunkSize
	}
	switch strings.TrimSpace(strings.ToLower(options.Strategy)) {
	case "", StrategyHybrid:
		options.Strategy = StrategyHybrid
	case StrategyLexical:
		options.Strategy = StrategyLexical
	case StrategyVector:
		options.Strategy = StrategyVector
	default:
		options.Strategy = StrategyHybrid
	}
	return options
}

type scoredSnippet struct {
	Snippet domain.KnowledgeSnippet
	Score   int
	Order   int
}

func SelectRelevantSnippets(text string, agent domain.SpecialistAgent, source []domain.KnowledgeSnippet, limit int) []domain.KnowledgeSnippet {
	if limit <= 0 {
		limit = len(source)
	}
	if len(source) == 0 || limit == 0 {
		return nil
	}

	keywords := KnowledgeTerms(text, agent)
	scored := make([]scoredSnippet, 0, len(source))
	fallback := make([]domain.KnowledgeSnippet, 0, min(limit, len(source)))
	for index, snippet := range source {
		if snippet.Agent != agent {
			continue
		}
		score := scoreKnowledgeSnippet(snippet, text, keywords)
		if score > 0 {
			scored = append(scored, scoredSnippet{
				Snippet: snippet,
				Score:   score,
				Order:   index,
			})
			continue
		}
		if len(fallback) < limit {
			fallback = append(fallback, snippet)
		}
	}

	if len(scored) == 0 {
		return fallback
	}

	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].Score == scored[j].Score {
			return scored[i].Order < scored[j].Order
		}
		return scored[i].Score > scored[j].Score
	})

	result := make([]domain.KnowledgeSnippet, 0, min(limit, len(scored)))
	for _, item := range scored {
		result = append(result, item.Snippet)
		if len(result) == limit {
			break
		}
	}
	return result
}

func BuildKnowledgeContext(query string, agent domain.SpecialistAgent, snippets []domain.KnowledgeSnippet, maxSnippets, maxChars int) []domain.KnowledgeSnippet {
	if len(snippets) == 0 || maxSnippets == 0 || maxChars == 0 {
		return nil
	}

	chunkSize := defaultKnowledgeChunkSize
	if maxChars > 0 && maxSnippets > 0 {
		chunkSize = max(200, min(defaultKnowledgeChunkSize, maxChars/maxSnippets))
	}

	keywords := KnowledgeTerms(query, agent)
	scored := make([]scoredSnippet, 0, len(snippets)*2)
	for index, snippet := range snippets {
		for chunkIndex, chunk := range chunkKnowledgeSnippet(snippet, chunkSize) {
			score := scoreKnowledgeSnippet(chunk, query, keywords)
			if score == 0 {
				score = 1
			}
			scored = append(scored, scoredSnippet{
				Snippet: chunk,
				Score:   score,
				Order:   index*10 + chunkIndex,
			})
		}
	}

	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].Score == scored[j].Score {
			return scored[i].Order < scored[j].Order
		}
		return scored[i].Score > scored[j].Score
	})

	result := make([]domain.KnowledgeSnippet, 0, min(maxSnippets, len(scored)))
	used := 0
	for _, item := range scored {
		size := len(item.Snippet.Title) + len(item.Snippet.Summary) + len(item.Snippet.Content)
		if len(result) > 0 && used+size > maxChars {
			break
		}
		result = append(result, item.Snippet)
		used += size
		if len(result) == maxSnippets {
			break
		}
	}
	return result
}

func chunkKnowledgeSnippet(snippet domain.KnowledgeSnippet, maxChars int) []domain.KnowledgeSnippet {
	if maxChars <= 0 {
		maxChars = defaultKnowledgeChunkSize
	}

	content := strings.TrimSpace(snippet.Content)
	if len([]rune(content)) <= maxChars {
		return []domain.KnowledgeSnippet{snippet}
	}

	runes := []rune(content)
	chunks := make([]domain.KnowledgeSnippet, 0, (len(runes)+maxChars-1)/maxChars)
	for start, index := 0, 1; start < len(runes); start, index = start+maxChars, index+1 {
		end := min(start+maxChars, len(runes))
		chunk := snippet
		chunk.Title = snippet.Title + "（片段 " + strconv.Itoa(index) + "）"
		chunk.Content = string(runes[start:end])
		chunk.Summary = truncateRunes(chunk.Content, min(120, maxChars))
		chunks = append(chunks, chunk)
	}
	return chunks
}

func KnowledgeTerms(text string, agent domain.SpecialistAgent) []string {
	keywords := append([]string(nil), agentSeedKeywords(agent)...)
	fields := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return r == '\n' || r == '\r' || r == '\t' || r == ' ' || r == '，' || r == '。' || r == '；' || r == '：' || r == '、' || r == ',' || r == '.'
	})

	for _, field := range fields {
		trimmed := strings.TrimSpace(field)
		if len([]rune(trimmed)) < 2 {
			continue
		}
		keywords = append(keywords, trimmed)
		if len(keywords) >= 14 {
			break
		}
	}

	return keywords
}

func agentSeedKeywords(agent domain.SpecialistAgent) []string {
	switch agent {
	case domain.SpecialistAgentLegal:
		return []string{"法院", "仲裁", "争议", "违约", "知识产权", "源码", "保密", "侵权"}
	case domain.SpecialistAgentFinance:
		return []string{"付款", "全款", "尾款", "预付款", "发票", "税", "账期", "结算"}
	case domain.SpecialistAgentBiz:
		return []string{"交付", "验收", "上线", "文档", "里程碑", "整改", "排期", "服务"}
	default:
		return nil
	}
}

func scoreKnowledgeSnippet(snippet domain.KnowledgeSnippet, text string, keywords []string) int {
	score := 0
	haystack := strings.ToLower(snippet.ID + " " + snippet.Title + " " + snippet.Summary + " " + snippet.Content + " " + strings.Join(snippet.Tags, " "))
	for _, keyword := range keywords {
		trimmed := strings.TrimSpace(strings.ToLower(keyword))
		if trimmed == "" {
			continue
		}
		if strings.Contains(haystack, trimmed) {
			score += 2
		}
	}
	if matchesSnippet(text, snippet.Tags) {
		score += 4
	}
	return score
}

func truncateRunes(value string, maxChars int) string {
	if maxChars <= 0 {
		return value
	}
	runes := []rune(value)
	if len(runes) <= maxChars {
		return value
	}
	return string(runes[:maxChars])
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

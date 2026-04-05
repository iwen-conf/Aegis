package openai

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

type PromptSettingsReader interface {
	Current(ctx context.Context) (domain.PromptSettings, error)
}

type contractBlock struct {
	Key   string
	Value string
	Score int
}

func loadPromptProfile(ctx context.Context, reader PromptSettingsReader, agent domain.SpecialistAgent) (domain.PromptProfile, error) {
	if reader == nil {
		return domain.PromptProfile{}, fmt.Errorf("prompt settings reader is not configured")
	}

	settings, err := reader.Current(ctx)
	if err != nil {
		return domain.PromptProfile{}, err
	}

	profile, ok := settings.ProfileForAgent(agent)
	if !ok {
		return domain.PromptProfile{}, fmt.Errorf("prompt settings for agent %s not found", agent)
	}

	return domain.NormalizePromptProfile(profile), nil
}

func buildAgentInstructions(profile domain.PromptProfile) string {
	var builder strings.Builder
	builder.WriteString(profile.SystemPrompt)
	builder.WriteString("\n\n审查要求：\n")
	builder.WriteString(profile.ReviewInstructions)
	builder.WriteString("\n\n工具要求：\n")
	builder.WriteString(profile.ToolRequirements)
	builder.WriteString("\n\n最终输出要求：\n")
	builder.WriteString("1. 先使用工具补充依据，再输出结论。\n")
	builder.WriteString("2. 最终只能输出严格 JSON，不要附加解释。\n")
	builder.WriteString("3. 输出格式必须为：")
	builder.WriteString(`{"summary":"...","risk_items":[{"title":"...","risk_level":"high|medium|low","description":"...","recommendation":"...","evidence_refs":["source:id"]}]}`)
	builder.WriteString("\n4. 如果没有明显问题，risk_items 返回空数组。\n")
	builder.WriteString("5. 对无法确认的问题不要脑补，应明确指出需要人工确认的原因。\n")
	return builder.String()
}

func buildReviewRequest(task *domain.ContractReviewTask, agent domain.SpecialistAgent, profile domain.PromptProfile) string {
	var builder strings.Builder
	builder.WriteString("请根据以下合同信息完成本轮专业审查。\n\n")
	builder.WriteString(fmt.Sprintf("任务编号：%s\n", task.TaskID))
	builder.WriteString(fmt.Sprintf("合同名称：%s\n", task.ContractName))
	builder.WriteString(fmt.Sprintf("合同类型：%s\n", task.ContractType))
	builder.WriteString(fmt.Sprintf("审查角色：%s\n\n", domain.PromptLabel(agent)))
	builder.WriteString("合同重点上下文：\n")
	builder.WriteString(buildContractContext(task, agent, profile.MaxContextChars))
	return builder.String()
}

func buildContractContext(task *domain.ContractReviewTask, agent domain.SpecialistAgent, maxChars int) string {
	trimmedText := strings.TrimSpace(task.OriginalText)
	if len(task.Blocks) == 0 {
		return truncateRunes(trimmedText, maxChars)
	}

	blocks := make([]contractBlock, 0, len(task.Blocks))
	keywords := append(agentKeywords(agent), extractKeywords(trimmedText)...)
	for key, value := range task.Blocks {
		blockText := strings.TrimSpace(value)
		if blockText == "" {
			continue
		}
		score := scoreText(blockText, keywords)
		if score == 0 {
			score = 1
		}
		blocks = append(blocks, contractBlock{
			Key:   key,
			Value: blockText,
			Score: score,
		})
	}

	sort.SliceStable(blocks, func(i, j int) bool {
		if blocks[i].Score == blocks[j].Score {
			return blocks[i].Key < blocks[j].Key
		}
		return blocks[i].Score > blocks[j].Score
	})

	var builder strings.Builder
	used := 0
	for _, block := range blocks {
		entry := fmt.Sprintf("- [%s] %s\n", block.Key, block.Value)
		if used > 0 && used+len(entry) > maxChars {
			break
		}
		builder.WriteString(entry)
		used += len(entry)
	}

	if builder.Len() == 0 {
		return truncateRunes(trimmedText, maxChars)
	}

	return strings.TrimSpace(builder.String())
}

func agentKeywords(agent domain.SpecialistAgent) []string {
	switch agent {
	case domain.SpecialistAgentLegal:
		return []string{"争议", "法院", "仲裁", "违约", "知识产权", "源码", "保密", "侵权"}
	case domain.SpecialistAgentFinance:
		return []string{"付款", "尾款", "首付款", "发票", "税", "账期", "结算", "汇率"}
	case domain.SpecialistAgentBiz:
		return []string{"交付", "验收", "排期", "服务", "里程碑", "整改", "上线", "文档"}
	default:
		return nil
	}
}

func extractKeywords(text string) []string {
	fields := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return r == '\n' || r == '\r' || r == '\t' || r == ' ' || r == '，' || r == '。' || r == '；' || r == '：'
	})

	keywords := make([]string, 0, min(8, len(fields)))
	for _, field := range fields {
		if len([]rune(field)) < 2 {
			continue
		}
		keywords = append(keywords, field)
		if len(keywords) == 8 {
			break
		}
	}
	return keywords
}

func scoreText(text string, keywords []string) int {
	lowered := strings.ToLower(text)
	score := 0
	for _, keyword := range keywords {
		trimmed := strings.TrimSpace(strings.ToLower(keyword))
		if trimmed == "" {
			continue
		}
		if strings.Contains(lowered, trimmed) {
			score++
		}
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
	return string(runes[:maxChars]) + "\n...\n"
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

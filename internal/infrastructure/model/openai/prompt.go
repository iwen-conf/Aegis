package openai

import (
	"fmt"
	"strings"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func systemPrompt(agent domain.SpecialistAgent) string {
	switch agent {
	case domain.SpecialistAgentLegal:
		return "你是合同法务审查专家。请聚焦争议解决、违约责任、知识产权归属，并返回结构化 JSON。"
	case domain.SpecialistAgentFinance:
		return "你是合同财务审查专家。请聚焦付款节点、发票与税费安排，并返回结构化 JSON。"
	case domain.SpecialistAgentBiz:
		return "你是合同商务审查专家。请聚焦交付范围、验收规则、时间节点，并返回结构化 JSON。"
	default:
		return "你是合同审查专家。请返回结构化 JSON。"
	}
}

func userPrompt(task *domain.ContractReviewTask, agent domain.SpecialistAgent, clauses, precedents []domain.KnowledgeSnippet) string {
	var builder strings.Builder
	builder.WriteString("请根据以下合同内容完成审查，并严格输出 JSON。\n\n")
	builder.WriteString("输出格式要求：\n")
	builder.WriteString("{\"summary\":\"...\",\"risk_items\":[{\"title\":\"...\",\"risk_level\":\"high|medium|low\",\"description\":\"...\",\"recommendation\":\"...\",\"evidence_refs\":[\"source:id\"]}]}\n\n")
	builder.WriteString(fmt.Sprintf("任务编号：%s\n", task.TaskID))
	builder.WriteString(fmt.Sprintf("合同名称：%s\n", task.ContractName))
	builder.WriteString(fmt.Sprintf("合同类型：%s\n", task.ContractType))
	builder.WriteString(fmt.Sprintf("审查角色：%s\n\n", agent))

	builder.WriteString("合同正文：\n")
	builder.WriteString(task.OriginalText)
	builder.WriteString("\n\n")

	if len(clauses) > 0 {
		builder.WriteString("标准条款参考：\n")
		for _, snippet := range clauses {
			builder.WriteString(fmt.Sprintf("- [%s:%s] %s：%s\n", snippet.Source, snippet.ID, snippet.Title, snippet.Summary))
		}
		builder.WriteString("\n")
	}

	if len(precedents) > 0 {
		builder.WriteString("判例参考：\n")
		for _, snippet := range precedents {
			builder.WriteString(fmt.Sprintf("- [%s:%s] %s：%s\n", snippet.Source, snippet.ID, snippet.Title, snippet.Summary))
		}
		builder.WriteString("\n")
	}

	builder.WriteString("要求：\n")
	builder.WriteString("1. 只输出 JSON，不要追加解释。\n")
	builder.WriteString("2. 只有在合同里确实存在风险时才输出 risk_items。\n")
	builder.WriteString("3. evidence_refs 必须优先引用上面的标准条款或判例编号。\n")
	builder.WriteString("4. 如果没有明显问题，risk_items 返回空数组。\n")

	return builder.String()
}

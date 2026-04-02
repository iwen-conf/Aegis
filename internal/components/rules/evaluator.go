package rules

import (
	"context"
	"strings"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

const maxContractSizeBytes = 15 * 1024 * 1024

type Evaluator struct{}

func NewEvaluator() *Evaluator {
	return &Evaluator{}
}

func (e *Evaluator) Evaluate(_ context.Context, task *domain.ContractReviewTask) (domain.RuleEvaluationResult, error) {
	result := domain.RuleEvaluationResult{}
	text := task.OriginalText

	if len(text) > maxContractSizeBytes {
		result.ValidationErrors = append(result.ValidationErrors, "合同内容超过当前支持范围，请先缩减后再提交。")
		result.RuleHits = append(result.RuleHits, "size_limit_exceeded")
		result.RiskItems = append(result.RiskItems, buildRiskItem(
			domain.RiskLevelHigh,
			"合同内容超出支持范围",
			"当前合同内容超过系统支持的体量限制，无法确保结果完整可靠。",
			"请先拆分合同或移除与本次审查无关的附件内容，再重新提交。",
			domain.SpecialistAgentSystem,
		))
		result.NeedsHumanReview = true
	}

	if task.ContractType == domain.ContractTypeUnknown {
		result.ValidationErrors = append(result.ValidationErrors, "当前只支持软件外包合同和保密协议，请确认合同类型后再提交。")
		result.RuleHits = append(result.RuleHits, "unsupported_contract_type")
		result.RiskItems = append(result.RiskItems, buildRiskItem(
			domain.RiskLevelHigh,
			"合同类型暂不支持",
			"系统暂时无法识别或支持当前合同类型。",
			"请先确认合同属于软件外包合同或保密协议，再继续审查。",
			domain.SpecialistAgentSystem,
		))
		result.NeedsHumanReview = true
	}

	if !strings.Contains(text, "甲方") || !strings.Contains(text, "乙方") {
		result.ValidationErrors = append(result.ValidationErrors, "合同主体信息不完整，建议先补齐双方主体名称。")
		result.RuleHits = append(result.RuleHits, "missing_parties")
	}

	if containsAny(text, "按行业惯例", "另行协商") {
		result.RuleHits = append(result.RuleHits, "ambiguous_terms")
		result.PendingQuestions = append(result.PendingQuestions, "合同中存在无法量化的表述，需要人工确认执行标准。")
		result.RiskItems = append(result.RiskItems, buildRiskItem(
			domain.RiskLevelHigh,
			"存在模糊条款",
			"合同中包含“按行业惯例”或“另行协商”等表述，系统无法直接判断执行标准。",
			"请明确验收标准、责任边界和交付口径后，再确认是否继续签署。",
			domain.SpecialistAgentSystem,
		))
		result.NeedsHumanReview = true
	}

	return result, nil
}

func buildRiskItem(level domain.RiskLevel, title, description, recommendation string, source domain.SpecialistAgent) domain.RiskItem {
	return domain.RiskItem{
		ID:             strings.ReplaceAll(strings.ToLower(title), " ", "_") + "_" + time.Now().Format("150405.000000"),
		RiskLevel:      level,
		Title:          title,
		Description:    description,
		Recommendation: recommendation,
		SourceAgent:    source,
		CreatedAt:      time.Now(),
	}
}

func containsAny(text string, values ...string) bool {
	for _, value := range values {
		if strings.Contains(text, value) {
			return true
		}
	}
	return false
}

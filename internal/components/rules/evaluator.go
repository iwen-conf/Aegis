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

type SpecialistReviewer struct{}

func NewSpecialistReviewer() *SpecialistReviewer {
	return &SpecialistReviewer{}
}

func (r *SpecialistReviewer) Review(_ context.Context, task *domain.ContractReviewTask, agent domain.SpecialistAgent) (domain.SpecialistFinding, error) {
	finding := domain.SpecialistFinding{
		Agent: agent,
	}

	switch agent {
	case domain.SpecialistAgentLegal:
		finding.Summary = "已完成法务条款初审。"
		if containsAny(task.OriginalText, "乙方所在地法院") {
			finding.RiskItems = append(finding.RiskItems, buildRiskItem(
				domain.RiskLevelHigh,
				"争议解决地点对甲方不利",
				"合同将争议解决地点约定为乙方所在地法院，可能增加维权成本。",
				"建议调整为甲方所在地法院或双方认可的中立争议解决地。",
				domain.SpecialistAgentLegal,
			))
		}
		if containsAny(task.OriginalText, "源码归乙方", "源代码归乙方") {
			finding.RiskItems = append(finding.RiskItems, buildRiskItem(
				domain.RiskLevelHigh,
				"源代码归属存在重大风险",
				"合同显示源代码归乙方所有，可能影响后续系统维护和商业使用。",
				"建议明确开发成果、源代码和相关知识产权归甲方或按项目成果约定归属。",
				domain.SpecialistAgentLegal,
			))
		}
		if containsAny(task.OriginalText, "无违约金上限") {
			finding.RiskItems = append(finding.RiskItems, buildRiskItem(
				domain.RiskLevelMedium,
				"违约责任边界不清晰",
				"违约责任没有设置合理上限，可能造成不可预期的赔付风险。",
				"建议约定违约责任上限，并明确赔付范围。",
				domain.SpecialistAgentLegal,
			))
		}
	case domain.SpecialistAgentFinance:
		finding.Summary = "已完成财务条款初审。"
		if containsAny(task.OriginalText, "一次性全款", "一次付清") {
			finding.RiskItems = append(finding.RiskItems, buildRiskItem(
				domain.RiskLevelHigh,
				"付款安排过于前置",
				"合同要求一次性全额付款，缺少与交付进度匹配的付款节点。",
				"建议拆分为首付款、里程碑付款和尾款，以降低履约风险。",
				domain.SpecialistAgentFinance,
			))
		}
		if !strings.Contains(task.OriginalText, "发票") {
			finding.RiskItems = append(finding.RiskItems, buildRiskItem(
				domain.RiskLevelMedium,
				"未明确发票安排",
				"合同中没有看到发票类型、开具时间或税率约定。",
				"建议补充发票类型、开票时间和税费承担规则。",
				domain.SpecialistAgentFinance,
			))
		}
	case domain.SpecialistAgentBiz:
		finding.Summary = "已完成商务条款初审。"
		if containsAny(task.OriginalText, "单方面交付即视为验收", "交付即视为验收") {
			finding.RiskItems = append(finding.RiskItems, buildRiskItem(
				domain.RiskLevelMedium,
				"验收规则偏向单方",
				"合同将交付直接视为验收完成，可能削弱甲方的验收权利。",
				"建议增加验收周期、验收标准和整改流程。",
				domain.SpecialistAgentBiz,
			))
		}
		if !containsAny(task.OriginalText, "源码", "文档", "交付物") {
			finding.RiskItems = append(finding.RiskItems, buildRiskItem(
				domain.RiskLevelMedium,
				"交付范围不够完整",
				"合同未清晰列出源码、文档或明确交付物清单。",
				"建议补充交付清单、交付格式和交付时间表。",
				domain.SpecialistAgentBiz,
			))
		}
	default:
		finding.Summary = "已完成系统初审。"
	}

	if len(finding.RiskItems) == 0 {
		finding.Summary = "当前没有发现需要立即升级处理的明显问题。"
	}

	return finding, nil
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

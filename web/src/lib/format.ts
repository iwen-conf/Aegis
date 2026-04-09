import type {
  ArbitrationFeedback,
  ContractType,
  HumanReviewAction,
  KnowledgeCategory,
  ReviewStage,
  ReviewRuntimeState,
  RiskLevel,
  SpecialistAgent,
  TaskStatus,
} from "@/types/aegis";

interface TaskProgressLike {
  status?: TaskStatus;
  current_stage?: ReviewStage;
  needs_human_review?: boolean;
  resume_action?: ReviewRuntimeState["resume_action"];
}

export function formatDateTime(value?: string | number | null): string {
  if (!value) {
    return "尚未生成";
  }

  const date =
    typeof value === "number"
      ? new Date(value > 10_000_000_000 ? value : value * 1000)
      : new Date(value);

  if (Number.isNaN(date.getTime())) {
    return "时间格式不可用";
  }

  return new Intl.DateTimeFormat("zh-CN", {
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  }).format(date);
}

export function formatFullDateTime(value?: string | number | null): string {
  if (!value) {
    return "尚未生成";
  }

  const date =
    typeof value === "number"
      ? new Date(value > 10_000_000_000 ? value : value * 1000)
      : new Date(value);

  if (Number.isNaN(date.getTime())) {
    return "时间格式不可用";
  }

  return new Intl.DateTimeFormat("zh-CN", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  }).format(date);
}

export function formatContractTypeLabel(value?: ContractType): string {
  const map: Record<ContractType, string> = {
    unknown: "未分类合同",
    software_development_agreement: "软件开发合同",
    nda: "保密协议",
  };

  return value ? map[value] : "未分类合同";
}

export function formatStatusLabel(value?: TaskStatus): string {
  const map: Record<TaskStatus, string> = {
    pending: "处理中",
    awaiting_human_review: "待处理",
    completed: "已完成",
    failed: "未完成",
  };

  return value ? map[value] : "状态待更新";
}

export function formatStageLabel(value?: ReviewStage): string {
  const map: Record<ReviewStage, string> = {
    ingest: "接收",
    parse: "解析",
    rules: "核验",
    specialist_review: "审查",
    aggregate: "汇总",
    human_review: "人工处理",
    report: "结果",
  };

  return value ? map[value] : "待更新";
}

export function formatRiskLevelLabel(value?: RiskLevel): string {
  const map: Record<RiskLevel, string> = {
    low: "提示",
    medium: "关注",
    high: "优先",
  };

  return value ? map[value] : "风险等级";
}

export function formatAgentLabel(value?: SpecialistAgent): string {
  const map: Record<SpecialistAgent, string> = {
    legal: "法务",
    finance: "财务",
    business: "商务",
    system: "系统",
    human_reviewer: "人工复核",
  };

  return value ? map[value] : "审查角色";
}

export function formatKnowledgeCategoryLabel(
  value?: KnowledgeCategory,
): string {
  const map: Record<KnowledgeCategory, string> = {
    clause: "条款",
    precedent: "案例",
  };

  return value ? map[value] : "条目";
}

export function formatHumanActionLabel(value?: HumanReviewAction): string {
  const map: Record<HumanReviewAction, string> = {
    approved: "通过",
    needs_changes: "需调整",
    rejected: "不通过",
  };

  return value ? map[value] : "待定";
}

export function formatArbitrationFeedbackLabel(
  value?: ArbitrationFeedback,
): string {
  const map: Record<ArbitrationFeedback, string> = {
    correct: "基本准确",
    insufficient: "信息不足",
    wrong: "判断有误",
  };

  return value ? map[value] : "待补充";
}

export function formatTaskNextStep(value?: TaskProgressLike): string {
  if (!value) {
    return "等待更新。";
  }

  if (
    value.resume_action === "submit_human_review" ||
    value.status === "awaiting_human_review"
  ) {
    return "提交处理结论。";
  }

  if (value.status === "completed") {
    return "查看结果。";
  }

  if (value.status === "failed") {
    return "查看原因后重试。";
  }

  switch (value.current_stage) {
    case "parse":
      return "读取合同内容。";
    case "rules":
      return "检查基础条款。";
    case "specialist_review":
      return "整理审查意见。";
    case "aggregate":
      return "汇总结论。";
    case "human_review":
      return "等待处理结论。";
    case "report":
      return "生成结果。";
    case "ingest":
    default:
      return "接收合同。";
  }
}

export function isTaskActive(value?: TaskProgressLike): boolean {
  return (
    value?.status === "pending" || value?.status === "awaiting_human_review"
  );
}

export function trimText(value?: string, fallback = "暂无说明"): string {
  const next = value?.trim();
  return next && next.length > 0 ? next : fallback;
}

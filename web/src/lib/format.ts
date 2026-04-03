import type {
  ContractType,
  HumanReviewAction,
  KnowledgeCategory,
  ReviewStage,
  RiskLevel,
  SpecialistAgent,
  TaskStatus,
} from '@/types/aegis'

export function formatDateTime(value?: string | number | null): string {
  if (!value) {
    return '尚未生成'
  }

  const date =
    typeof value === 'number'
      ? new Date(value > 10_000_000_000 ? value : value * 1000)
      : new Date(value)

  if (Number.isNaN(date.getTime())) {
    return '时间格式不可用'
  }

  return new Intl.DateTimeFormat('zh-CN', {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  }).format(date)
}

export function formatFullDateTime(value?: string | number | null): string {
  if (!value) {
    return '尚未生成'
  }

  const date =
    typeof value === 'number'
      ? new Date(value > 10_000_000_000 ? value : value * 1000)
      : new Date(value)

  if (Number.isNaN(date.getTime())) {
    return '时间格式不可用'
  }

  return new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  }).format(date)
}

export function formatContractTypeLabel(value?: ContractType): string {
  const map: Record<ContractType, string> = {
    unknown: '未分类合同',
    software_development_agreement: '软件开发合同',
    nda: '保密协议',
  }

  return value ? map[value] : '未分类合同'
}

export function formatStatusLabel(value?: TaskStatus): string {
  const map: Record<TaskStatus, string> = {
    pending: '审查中',
    awaiting_human_review: '等待人工确认',
    completed: '已完成',
    failed: '处理未完成',
  }

  return value ? map[value] : '状态未更新'
}

export function formatStageLabel(value?: ReviewStage): string {
  const map: Record<ReviewStage, string> = {
    ingest: '接收合同',
    parse: '解析内容',
    rules: '基础核验',
    specialist_review: '专家审查',
    aggregate: '整理结论',
    human_review: '人工确认',
    report: '生成报告',
  }

  return value ? map[value] : '等待下一步'
}

export function formatRiskLevelLabel(value?: RiskLevel): string {
  const map: Record<RiskLevel, string> = {
    low: '提示事项',
    medium: '需要关注',
    high: '优先处理',
  }

  return value ? map[value] : '风险等级'
}

export function formatAgentLabel(value?: SpecialistAgent): string {
  const map: Record<SpecialistAgent, string> = {
    legal: '法务',
    finance: '财务',
    business: '商务',
    system: '系统',
    human_reviewer: '人工复核',
  }

  return value ? map[value] : '审查角色'
}

export function formatKnowledgeCategoryLabel(value?: KnowledgeCategory): string {
  const map: Record<KnowledgeCategory, string> = {
    clause: '条款参考',
    precedent: '案例参考',
  }

  return value ? map[value] : '知识条目'
}

export function formatHumanActionLabel(value?: HumanReviewAction): string {
  const map: Record<HumanReviewAction, string> = {
    approved: '可以继续',
    needs_changes: '需调整后继续',
    rejected: '暂不通过',
  }

  return value ? map[value] : '待确认'
}

export function trimText(value?: string, fallback = '暂无说明'): string {
  const next = value?.trim()
  return next && next.length > 0 ? next : fallback
}

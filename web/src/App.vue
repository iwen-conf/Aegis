<script setup lang="ts">
import {
  Clock,
  Connection,
  DataLine,
  Finished,
  Histogram,
  Reading,
  Refresh,
  Search,
  Tickets,
  WarnTriangleFilled,
} from '@element-plus/icons-vue'
import { computed, onMounted, ref } from 'vue'

import MetricCard from '@/components/MetricCard.vue'
import ReviewComposer from '@/components/ReviewComposer.vue'
import SectionPanel from '@/components/SectionPanel.vue'
import StatusBadge from '@/components/StatusBadge.vue'
import TaskTable from '@/components/TaskTable.vue'
import { useAegisWorkspace } from '@/composables/useAegisWorkspace'
import {
  formatAgentLabel,
  formatContractTypeLabel,
  formatDateTime,
  formatFullDateTime,
  formatHumanActionLabel,
  formatKnowledgeCategoryLabel,
  formatRiskLevelLabel,
  formatStageLabel,
  trimText,
} from '@/lib/format'
import type { CreateReviewSubmission, RiskItem } from '@/types/aegis'

const workspace = useAegisWorkspace()
const composerRef = ref<InstanceType<typeof ReviewComposer> | null>(null)
const connectionPanels = ref<string[]>([])
const detailTab = ref<'summary' | 'risks' | 'timeline'>('summary')

const queueItems = computed(
  () =>
    workspace.overview?.value?.human_review_queue ??
    workspace.recentTasks.value.filter((item) => item.status === 'awaiting_human_review'),
)

const pendingCount = computed(
  () =>
    workspace.overview.value?.status_counts?.pending ??
    workspace.recentTasks.value.filter((item) => item.status === 'pending').length,
)

const completedCount = computed(
  () =>
    workspace.overview.value?.status_counts?.completed ??
    workspace.recentTasks.value.filter((item) => item.status === 'completed').length,
)

const priorityCount = computed(() =>
  workspace.recentTasks.value.reduce((sum, item) => sum + (item.high_risk_count ?? 0), 0),
)

const knowledgeCount = computed(() => {
  const clauseCount = workspace.knowledgeSummary.value?.clause_count ?? 0
  const precedentCount = workspace.knowledgeSummary.value?.precedent_count ?? 0
  return clauseCount + precedentCount
})

const selectedRiskItems = computed<RiskItem[]>(
  () =>
    workspace.selectedTask.value?.report?.risk_items ??
    workspace.selectedTask.value?.risk_items ??
    [],
)

const selectedTimeline = computed(() => workspace.selectedTask.value?.timeline ?? [])

const selectedSummaries = computed(() => workspace.selectedTask.value?.findings ?? [])

const humanDecisionReady = computed(
  () => workspace.selectedTask.value?.status === 'awaiting_human_review',
)

const versionCount = computed(() =>
  workspace.taskVersions.value.length > 0
    ? workspace.taskVersions.value.length
    : workspace.selectedTask.value
      ? 1
      : 0,
)

const currentVersionNumber = computed(
  () => workspace.selectedTask.value?.revision ?? workspace.selectedTask.value?.version ?? 1,
)

const deliverySummary = computed(() => {
  if (workspace.loading.report) {
    return '正在同步这份合同的结果，请稍后查看下载入口和后续动作。'
  }

  if (workspace.reportReady.value && humanDecisionReady.value) {
    return '当前已有初步结果，可先查看和下载；完成处理结论后，这里会自动更新为最终结果。'
  }

  if (workspace.reportReady.value) {
    return '最终结果已经整理完成，可以直接下载并继续后续沟通。'
  }

  if (humanDecisionReady.value) {
    return '完成本次处理结论后，这里会提供可下载的最终结果和后续版本入口。'
  }

  return '系统正在整理这份合同的结果，完成后这里会提供下载和历史版本查看入口。'
})

const downloadStatusLabel = computed(() => {
  if (workspace.loading.report) {
    return '同步中'
  }

  if (workspace.reportReady.value && humanDecisionReady.value) {
    return '初步结果'
  }

  if (workspace.reportReady.value) {
    return '最终结果'
  }

  return '整理中'
})

const reportGeneratedLabel = computed(() => {
  if (workspace.loading.report) {
    return '正在同步'
  }

  if (!workspace.reportReady.value) {
    return '等待生成'
  }

  return formatDateTime(workspace.selectedTask.value?.report?.generated_at)
})

const structuredDownloadLabel = computed(() =>
  humanDecisionReady.value ? '下载当前结构化结果' : '下载结构化结果',
)

const readableDownloadLabel = computed(() =>
  humanDecisionReady.value ? '下载当前可读报告' : '下载可读报告',
)

const nextVersionHint = computed(() => {
  if (workspace.canStartNewVersion.value) {
    return '如果需要再次审查，可以基于当前版本生成新版本，同时保留历史记录。'
  }

  if (workspace.selectedTask.value?.status === 'pending') {
    return '当前版本仍在审查中，完成后才可生成新版本。'
  }

  if (humanDecisionReady.value) {
    return '当前版本仍在等待处理结论，完成后才可生成新版本。'
  }

  return '当前版本暂时不能生成新版本。'
})

async function handleComposerSubmit(payload: CreateReviewSubmission) {
  await workspace.submitReview(payload)
  composerRef.value?.reset()
}

async function handleOpenTask(taskID: string) {
  detailTab.value = 'summary'
  await workspace.openTaskDetail(taskID)
}

async function handleResumeTask(taskID: string) {
  detailTab.value = 'summary'
  await workspace.openTaskDetail(taskID)
}

onMounted(() => {
  void workspace.refreshWorkspace()
})
</script>

<template>
  <div class="min-h-[100dvh] bg-[var(--app-bg)] text-[var(--app-ink)]">
    <div class="pointer-events-none absolute inset-0 overflow-hidden">
      <div class="hero-orb hero-orb-primary" />
      <div class="hero-orb hero-orb-secondary" />
      <div class="hero-grid" />
    </div>

    <main class="relative mx-auto max-w-[1480px] px-4 py-5 md:px-7 lg:px-9 lg:py-8">
      <header class="surface-card relative overflow-hidden px-5 py-6 md:px-7 md:py-7">
        <div class="grid gap-8 xl:grid-cols-[minmax(0,1.25fr)_minmax(360px,0.75fr)]">
          <div class="space-y-5">
            <div class="inline-flex items-center gap-2 rounded-full bg-white/70 px-3 py-1 text-xs font-semibold tracking-[0.22em] text-[var(--app-primary-strong)]">
              <span class="h-2 w-2 rounded-full bg-[var(--app-primary)]" />
              AEGIS WORKSPACE
            </div>

            <div class="max-w-3xl space-y-4">
              <div class="flex flex-wrap items-center gap-3">
                <h1 class="text-4xl font-semibold tracking-[-0.05em] text-[var(--app-ink)] md:text-6xl">
                  合同审查工作台
                </h1>
                <span
                  class="risk-pill"
                  :class="
                    workspace.health.value?.status === 'ok'
                      ? 'risk-pill-warning'
                      : 'risk-pill-neutral'
                  "
                >
                  {{ workspace.health.value?.status === 'ok' ? '已连接' : '等待连接' }}
                </span>
              </div>
              <p class="max-w-[68ch] text-base leading-8 text-[var(--app-muted-strong)]">
                在一个页面里查看合同进度、重点事项、待人工确认的合同以及常用知识条目。
                页面默认对接当前仓库的 Aegis 服务，并保留手动切换地址的能力。
              </p>
            </div>

            <div class="flex flex-wrap gap-3">
              <div class="overview-pill">
                <el-icon><Connection /></el-icon>
                <span>
                  {{ workspace.health.value?.status === 'ok' ? '服务已连接' : '等待服务响应' }}
                </span>
              </div>
              <div class="overview-pill">
                <el-icon><Clock /></el-icon>
                <span>
                  {{
                    workspace.lastRefreshAt.value
                      ? `最近刷新 ${formatDateTime(workspace.lastRefreshAt.value.toISOString())}`
                      : '尚未刷新数据'
                  }}
                </span>
              </div>
              <div class="overview-pill">
                <el-icon><Tickets /></el-icon>
                <span>
                  {{ workspace.hasAdminToken.value ? '已启用后台视图' : '当前显示公开视图' }}
                </span>
              </div>
            </div>
          </div>

          <div class="rounded-[30px] border border-white/70 bg-white/72 p-4 shadow-[0_20px_60px_rgba(24,32,36,0.08)] backdrop-blur-xl">
            <div class="mb-4 space-y-2">
              <h2 class="text-lg font-semibold tracking-[-0.03em] text-[var(--app-ink)]">
                本页重点
              </h2>
              <p class="text-sm leading-6 text-[var(--app-muted)]">
                先提交合同，再查看重点风险。如果合同需要人工确认，页面会在右侧工作区和详情抽屉里给出下一步动作。
              </p>
            </div>

            <div class="grid gap-3">
              <div class="mini-feature-card">
                <span class="mini-feature-index">01</span>
                <div>
                  <h3 class="mini-feature-title">统一查看进度</h3>
                  <p class="mini-feature-copy">最近合同、当前阶段和处理状态都会集中展示。</p>
                </div>
              </div>
              <div class="mini-feature-card">
                <span class="mini-feature-index">02</span>
                <div>
                  <h3 class="mini-feature-title">直接处理重点合同</h3>
                  <p class="mini-feature-copy">待人工确认的合同会保留清晰入口，不需要切换页面。</p>
                </div>
              </div>
              <div class="mini-feature-card">
                <span class="mini-feature-index">03</span>
                <div>
                  <h3 class="mini-feature-title">保留可解释依据</h3>
                  <p class="mini-feature-copy">条款建议、角色结论和处理历程都可以在详情中查看。</p>
                </div>
              </div>
            </div>
          </div>
        </div>

        <el-collapse v-model="connectionPanels" class="connection-collapse mt-6">
          <el-collapse-item name="settings">
            <template #title>
              <div class="flex items-center gap-2 text-sm font-semibold text-[var(--app-ink)]">
                <el-icon><Connection /></el-icon>
                <span>连接与权限</span>
              </div>
            </template>

            <div class="grid gap-4 md:grid-cols-2">
              <label class="space-y-2">
                <span class="field-label">服务地址</span>
                <el-input
                  v-model="workspace.baseUrl.value"
                  placeholder="留空时默认通过本地代理访问 http://127.0.0.1:8080"
                />
              </label>

              <label class="space-y-2">
                <span class="field-label">后台访问口令</span>
                <el-input
                  v-model="workspace.adminToken.value"
                  type="password"
                  show-password
                  placeholder="填写后可查看待处理合同与知识库"
                />
              </label>
            </div>

            <div class="mt-4 flex flex-wrap items-center justify-between gap-3">
              <p class="text-sm leading-6 text-[var(--app-muted)]">
                若未填写后台访问口令，页面仍可使用提交合同和最近合同列表。
              </p>
              <div class="flex gap-2">
                <el-button @click="workspace.refreshWorkspace">
                  <el-icon class="mr-1"><Refresh /></el-icon>
                  重新加载
                </el-button>
                <el-button type="primary" @click="workspace.saveConnection">
                  保存并刷新
                </el-button>
              </div>
            </div>
          </el-collapse-item>
        </el-collapse>

        <el-alert
          v-if="workspace.workspaceError.value"
          class="mt-5"
          type="error"
          :closable="false"
          :title="workspace.workspaceError.value"
        />
      </header>

      <section class="mt-6 grid gap-4 md:grid-cols-2 xl:grid-cols-4">
        <MetricCard
          eyebrow="Workspace"
          title="进行中的合同"
          :value="pendingCount"
          description="仍在整理重点或等待下一阶段的合同数量。"
          :icon="DataLine"
          tone="ink"
        />
        <MetricCard
          eyebrow="Priority"
          title="待人工确认"
          :value="queueItems.length"
          description="需要尽快查看并确认处理意见的合同数量。"
          :icon="WarnTriangleFilled"
          tone="danger"
        />
        <MetricCard
          eyebrow="Delivery"
          title="已完成"
          :value="completedCount"
          description="已经生成可交付结论的合同数量。"
          :icon="Finished"
          tone="forest"
        />
        <MetricCard
          eyebrow="Reference"
          title="知识条目"
          :value="workspace.hasAdminToken.value ? knowledgeCount : '--'"
          description="启用后台视图后，可查看当前知识库的条款和案例条目。"
          :icon="Reading"
          tone="warm"
        />
      </section>

      <section class="mt-6 grid gap-6 xl:grid-cols-[minmax(0,1.18fr)_minmax(360px,0.82fr)]">
        <div class="space-y-6">
          <SectionPanel
            title="提交合同"
            description="支持粘贴正文或上传文件。提交后，合同会进入统一工作台并展示下一步建议。"
          >
            <ReviewComposer
              ref="composerRef"
              :loading="workspace.loading.create"
              @submit="handleComposerSubmit"
            />
          </SectionPanel>

          <SectionPanel
            title="最近合同"
            description="面向公开视图的合同列表，可直接查看当前状态、重点程度和最新更新时间。"
          >
            <template #actions>
              <el-input
                v-model="workspace.reviewFilters.q"
                placeholder="搜索合同名称"
                clearable
                class="!w-full md:!w-[220px]"
                @keyup.enter="workspace.loadHealthAndRecentTasks"
              >
                <template #prefix>
                  <el-icon><Search /></el-icon>
                </template>
              </el-input>
              <el-select
                v-model="workspace.reviewFilters.status"
                clearable
                placeholder="全部状态"
                class="!w-full md:!w-[170px]"
              >
                <el-option label="审查中" value="pending" />
                <el-option label="等待人工确认" value="awaiting_human_review" />
                <el-option label="已完成" value="completed" />
                <el-option label="处理未完成" value="failed" />
              </el-select>
              <el-button @click="workspace.loadHealthAndRecentTasks">
                <el-icon class="mr-1"><Refresh /></el-icon>
                刷新列表
              </el-button>
            </template>

            <TaskTable
              :items="workspace.recentTasks.value"
              :loading="workspace.loading.recent || workspace.loading.workspace"
              empty-description="合同提交后会出现在这里。"
              @select="handleOpenTask"
            />
          </SectionPanel>
        </div>

        <div class="space-y-6">
          <SectionPanel
            title="待处理合同"
            description="这里聚合需要人工确认的合同，方便快速进入处理动作。"
          >
            <template #actions>
              <el-badge :value="queueItems.length" :hidden="queueItems.length === 0">
                <span class="text-xs font-medium uppercase tracking-[0.24em] text-[var(--app-muted)]">
                  REVIEW QUEUE
                </span>
              </el-badge>
            </template>

            <el-alert
              v-if="!workspace.hasAdminToken.value"
              class="mb-4"
              type="info"
              :closable="false"
              title="当前显示公开列表里可见的待处理项。填写后台访问口令后，可获得完整待处理队列。"
            />

            <el-alert
              v-else-if="workspace.adminError.value"
              class="mb-4"
              type="warning"
              :closable="false"
              :title="workspace.adminError.value"
            />

            <TaskTable
              :items="queueItems"
              :loading="workspace.loading.admin || workspace.loading.workspace"
              empty-description="当前没有需要人工确认的合同。"
              :show-resume-action="true"
              @select="handleOpenTask"
              @resume="handleResumeTask"
            />
          </SectionPanel>

          <SectionPanel
            title="知识库"
            description="查看常用条款和案例参考，便于理解系统给出的建议来自哪些依据。"
          >
            <template #actions>
              <el-select
                v-model="workspace.knowledgeFilters.category"
                class="!w-full md:!w-[160px]"
              >
                <el-option label="条款参考" value="clause" />
                <el-option label="案例参考" value="precedent" />
              </el-select>
              <el-input
                v-model="workspace.knowledgeFilters.q"
                placeholder="搜索标题或摘要"
                clearable
                class="!w-full md:!w-[190px]"
                @keyup.enter="workspace.loadKnowledgeOnly"
              >
                <template #prefix>
                  <el-icon><Search /></el-icon>
                </template>
              </el-input>
              <el-button @click="workspace.loadKnowledgeOnly">
                <el-icon class="mr-1"><Refresh /></el-icon>
                刷新知识
              </el-button>
            </template>

            <el-alert
              v-if="!workspace.hasAdminToken.value"
              class="mb-4"
              type="info"
              :closable="false"
              title="填写后台访问口令后，这里会展示知识条目列表。"
            />

            <el-alert
              v-else-if="workspace.adminError.value"
              class="mb-4"
              type="warning"
              :closable="false"
              :title="workspace.adminError.value"
            />

            <div
              v-if="workspace.hasAdminToken.value"
              class="mb-4 grid gap-3 rounded-[26px] bg-[var(--app-subtle)] p-4 sm:grid-cols-3"
            >
              <div>
                <p class="text-xs uppercase tracking-[0.22em] text-[var(--app-muted)]">当前分类</p>
                <p class="mt-2 text-sm font-semibold text-[var(--app-ink)]">
                  {{ formatKnowledgeCategoryLabel(workspace.knowledgeFilters.category) }}
                </p>
              </div>
              <div>
                <p class="text-xs uppercase tracking-[0.22em] text-[var(--app-muted)]">条款参考</p>
                <p class="mt-2 text-sm font-semibold text-[var(--app-ink)]">
                  {{ workspace.knowledgeSummary.value?.clause_count ?? 0 }}
                </p>
              </div>
              <div>
                <p class="text-xs uppercase tracking-[0.22em] text-[var(--app-muted)]">案例参考</p>
                <p class="mt-2 text-sm font-semibold text-[var(--app-ink)]">
                  {{ workspace.knowledgeSummary.value?.precedent_count ?? 0 }}
                </p>
              </div>
            </div>

            <div v-if="workspace.loading.knowledge" class="space-y-3">
              <el-skeleton v-for="row in 3" :key="row" animated>
                <template #template>
                  <div class="rounded-[24px] border border-[var(--app-line)] p-4">
                    <el-skeleton-item variant="h3" style="width: 42%" />
                    <el-skeleton-item variant="text" class="mt-3" style="width: 80%" />
                    <el-skeleton-item variant="text" class="mt-2" style="width: 62%" />
                  </div>
                </template>
              </el-skeleton>
            </div>

            <div
              v-else-if="workspace.hasAdminToken.value && workspace.knowledgeSnippets.value.length === 0"
              class="rounded-[28px] border border-dashed border-[var(--app-line)] py-8"
            >
              <el-empty description="当前筛选条件下暂无知识条目。" />
            </div>

            <div v-else class="space-y-3">
              <article
                v-for="item in workspace.knowledgeSnippets.value"
                :key="item.id ?? item.title"
                class="knowledge-card"
              >
                <div class="flex flex-wrap items-start justify-between gap-3">
                  <div class="space-y-2">
                    <div class="flex flex-wrap gap-2">
                      <span class="risk-pill risk-pill-neutral">
                        {{ formatAgentLabel(item.agent) }}
                      </span>
                      <span class="risk-pill risk-pill-warning">
                        {{ formatKnowledgeCategoryLabel(workspace.knowledgeFilters.category) }}
                      </span>
                    </div>
                    <h3 class="text-base font-semibold tracking-[-0.02em] text-[var(--app-ink)]">
                      {{ trimText(item.title, '未命名知识条目') }}
                    </h3>
                  </div>
                  <span class="text-xs text-[var(--app-muted)]">
                    {{ trimText(item.source, '来源待补充') }}
                  </span>
                </div>
                <p class="mt-3 text-sm leading-7 text-[var(--app-muted-strong)]">
                  {{ trimText(item.summary, trimText(item.content)) }}
                </p>
                <div v-if="item.tags?.length" class="mt-4 flex flex-wrap gap-2">
                  <span v-for="tag in item.tags" :key="tag" class="risk-pill risk-pill-neutral">
                    {{ tag }}
                  </span>
                </div>
              </article>
            </div>
          </SectionPanel>

          <SectionPanel
            title="工作提示"
            description="这部分会根据当前数据状态给出清晰下一步，避免在页面里寻找入口。"
          >
            <div class="space-y-3">
              <div class="tip-card">
                <div class="tip-card-icon">
                  <el-icon><WarnTriangleFilled /></el-icon>
                </div>
                <div>
                  <h3 class="tip-card-title">优先查看待人工确认的合同</h3>
                  <p class="tip-card-copy">
                    当前共有 {{ queueItems.length }} 份合同等待人工确认，建议先打开详情抽屉查看建议动作与条款说明。
                  </p>
                </div>
              </div>
              <div class="tip-card">
                <div class="tip-card-icon">
                  <el-icon><Histogram /></el-icon>
                </div>
                <div>
                  <h3 class="tip-card-title">关注高优先级事项</h3>
                  <p class="tip-card-copy">
                    最近合同里累计有 {{ priorityCount }} 个高优先级事项，处理这部分可以最快提升合同通过效率。
                  </p>
                </div>
              </div>
            </div>
          </SectionPanel>
        </div>
      </section>
    </main>

    <el-drawer
      v-model="workspace.detailOpen.value"
      :size="760"
      :with-header="false"
      class="detail-drawer"
    >
      <div class="space-y-6">
        <header class="rounded-[30px] bg-[var(--app-subtle)] p-5">
          <div class="flex flex-wrap items-start justify-between gap-4">
            <div class="space-y-3">
              <div class="flex flex-wrap items-center gap-3">
                <h2 class="text-2xl font-semibold tracking-[-0.04em] text-[var(--app-ink)]">
                  {{ trimText(workspace.selectedTask.value?.contract_name, '合同详情') }}
                </h2>
                <StatusBadge :status="workspace.selectedTask.value?.status" />
              </div>
              <div class="flex flex-wrap gap-2">
                <span class="risk-pill risk-pill-neutral">
                  {{ formatContractTypeLabel(workspace.selectedTask.value?.contract_type) }}
                </span>
                <span class="risk-pill risk-pill-neutral">
                  {{ formatStageLabel(workspace.selectedTask.value?.current_stage) }}
                </span>
                <span class="risk-pill risk-pill-neutral">
                  版本 {{ workspace.selectedTask.value?.version ?? 1 }}
                </span>
              </div>
            </div>

            <el-button @click="workspace.selectedTask.value?.task_id && workspace.openTaskDetail(workspace.selectedTask.value.task_id)">
              <el-icon class="mr-1"><Refresh /></el-icon>
              刷新详情
            </el-button>
          </div>
        </header>

        <el-alert
          v-if="workspace.detailError.value"
          type="error"
          :closable="false"
          :title="workspace.detailError.value"
        />

        <div v-if="workspace.loading.detail" class="space-y-4">
          <el-skeleton animated>
            <template #template>
              <div class="rounded-[28px] border border-[var(--app-line)] p-5">
                <el-skeleton-item variant="h3" style="width: 48%" />
                <el-skeleton-item variant="text" class="mt-4" style="width: 78%" />
                <el-skeleton-item variant="text" class="mt-2" style="width: 64%" />
              </div>
            </template>
          </el-skeleton>
        </div>

        <template v-else-if="workspace.selectedTask.value">
          <div class="grid gap-4 sm:grid-cols-3">
            <div class="mini-metric-card">
              <p class="mini-metric-label">最近更新</p>
              <p class="mini-metric-value">
                {{ formatDateTime(workspace.selectedTask.value.updated_at) }}
              </p>
            </div>
            <div class="mini-metric-card">
              <p class="mini-metric-label">高优先级事项</p>
              <p class="mini-metric-value">
                {{ workspace.selectedTask.value.report?.counts?.high ?? selectedRiskItems.filter((item) => item.risk_level === 'high').length }}
              </p>
            </div>
            <div class="mini-metric-card">
              <p class="mini-metric-label">人工确认</p>
              <p class="mini-metric-value">
                {{ humanDecisionReady ? '需要处理' : '已完成或暂不需要' }}
              </p>
            </div>
          </div>

          <el-alert
            v-if="workspace.selectedTask.value.last_error"
            type="warning"
            :closable="false"
            :title="workspace.selectedTask.value.last_error"
          />

          <el-alert
            v-if="workspace.selectedTask.value.human_decision"
            type="success"
            :closable="false"
            :title="`最新处理结论：${formatHumanActionLabel(workspace.selectedTask.value.human_decision.action)}`"
            :description="trimText(workspace.selectedTask.value.human_decision.notes)"
          />

          <section class="drawer-panel">
            <div class="drawer-panel-header">
              <h3 class="drawer-panel-title">交付与版本</h3>
              <span class="drawer-panel-meta">当前版本 {{ currentVersionNumber }}</span>
            </div>
            <p class="drawer-panel-copy">
              {{ deliverySummary }}
            </p>

            <div class="mt-4 grid gap-3 sm:grid-cols-3">
              <div class="delivery-meta-card">
                <p class="delivery-meta-label">结果状态</p>
                <p class="delivery-meta-value">
                  {{ downloadStatusLabel }}
                </p>
              </div>
              <div class="delivery-meta-card">
                <p class="delivery-meta-label">结果更新时间</p>
                <p class="delivery-meta-value">
                  {{ reportGeneratedLabel }}
                </p>
              </div>
              <div class="delivery-meta-card">
                <p class="delivery-meta-label">历史版本</p>
                <p class="delivery-meta-value">{{ versionCount }}</p>
              </div>
            </div>

            <div class="mt-4 flex flex-wrap gap-2">
              <el-button
                :disabled="!workspace.reportReady.value"
                :loading="workspace.loading.exportJson"
                @click="workspace.downloadSelectedReport('json')"
              >
                {{ structuredDownloadLabel }}
              </el-button>
              <el-button
                :disabled="!workspace.reportReady.value"
                :loading="workspace.loading.exportMarkdown"
                @click="workspace.downloadSelectedReport('markdown')"
              >
                {{ readableDownloadLabel }}
              </el-button>
              <el-button
                plain
                type="primary"
                :disabled="!workspace.canStartNewVersion.value"
                :loading="workspace.loading.rerun"
                @click="workspace.startNewVersion"
              >
                生成新版本
              </el-button>
            </div>

            <p class="mt-3 text-sm leading-6 text-[var(--app-muted)]">
              {{ nextVersionHint }}
            </p>

            <div class="mt-5">
              <div class="flex flex-wrap items-center justify-between gap-3">
                <h4 class="text-sm font-semibold text-[var(--app-ink)]">版本记录</h4>
                <span class="text-xs uppercase tracking-[0.2em] text-[var(--app-muted)]">
                  {{ versionCount }} 个版本
                </span>
              </div>

              <el-alert
                v-if="workspace.versionsError.value"
                class="mt-3"
                type="warning"
                :closable="false"
                :title="workspace.versionsError.value"
              />

              <div v-else-if="workspace.loading.versions" class="mt-3 space-y-3">
                <el-skeleton v-for="row in 2" :key="row" animated>
                  <template #template>
                    <div class="rounded-[24px] border border-[var(--app-line)] p-4">
                      <el-skeleton-item variant="text" style="width: 24%" />
                      <el-skeleton-item variant="h3" class="mt-3" style="width: 52%" />
                      <el-skeleton-item variant="text" class="mt-3" style="width: 86%" />
                    </div>
                  </template>
                </el-skeleton>
              </div>

              <div
                v-else-if="workspace.taskVersions.value.length === 0"
                class="mt-3 rounded-[24px] border border-dashed border-[var(--app-line)] py-8"
              >
                <el-empty description="当前还没有可展示的版本记录。" />
              </div>

              <div v-else class="mt-3 space-y-3">
                <button
                  v-for="item in workspace.taskVersions.value"
                  :key="item.task_id"
                  type="button"
                  class="version-item"
                  :class="{
                    'version-item-active': item.task_id === workspace.selectedTask.value?.task_id,
                  }"
                  @click="handleOpenTask(item.task_id)"
                >
                  <div class="flex flex-wrap items-start justify-between gap-3">
                    <div class="space-y-2">
                      <div class="flex flex-wrap gap-2">
                        <span class="risk-pill risk-pill-neutral">
                          版本 {{ item.revision ?? item.version ?? 1 }}
                        </span>
                        <span
                          v-if="item.task_id === workspace.selectedTask.value?.task_id"
                          class="risk-pill risk-pill-warning"
                        >
                          当前查看
                        </span>
                      </div>
                      <h4 class="version-item-title">
                        {{ trimText(item.contract_name, '未命名合同') }}
                      </h4>
                    </div>
                    <StatusBadge :status="item.status" />
                  </div>

                  <p class="version-item-copy">
                    {{
                      trimText(item.report_summary, '可在详情中查看这一版的完整结论和重点事项。')
                    }}
                  </p>

                  <div class="mt-3 flex flex-wrap gap-3 text-xs text-[var(--app-muted)]">
                    <span>
                      {{ formatStageLabel(item.runtime?.current_stage ?? item.current_stage) }}
                    </span>
                    <span>
                      最近更新
                      {{ formatDateTime(item.updated_at ?? item.runtime?.updated_at_unix) }}
                    </span>
                  </div>
                </button>
              </div>
            </div>
          </section>

          <el-tabs v-model="detailTab" class="detail-tabs">
            <el-tab-pane label="审查结论" name="summary">
              <div class="space-y-5">
                <section class="drawer-panel">
                  <div class="drawer-panel-header">
                    <h3 class="drawer-panel-title">结论摘要</h3>
                    <span class="drawer-panel-meta">
                      {{ formatFullDateTime(workspace.selectedTask.value.report?.generated_at) }}
                    </span>
                  </div>
                  <p class="drawer-panel-copy">
                    {{ trimText(workspace.selectedTask.value.report?.summary, '系统正在整理这份合同的结论，请稍后刷新查看。') }}
                  </p>
                </section>

                <section class="drawer-panel">
                  <div class="drawer-panel-header">
                    <h3 class="drawer-panel-title">建议下一步</h3>
                  </div>
                  <p class="drawer-panel-copy">
                    {{
                      trimText(
                        workspace.selectedTask.value.report?.recommended_next_step,
                        humanDecisionReady
                          ? '请先确认处理结论，系统会据此更新最终状态。'
                          : '当前没有额外动作，建议保留结论用于后续沟通。',
                      )
                    }}
                  </p>
                </section>

                <section class="drawer-panel">
                  <div class="drawer-panel-header">
                    <h3 class="drawer-panel-title">角色结论</h3>
                  </div>

                  <div v-if="selectedSummaries.length === 0" class="rounded-[24px] border border-dashed border-[var(--app-line)] py-8">
                    <el-empty description="这份合同暂时没有可展示的角色结论。" />
                  </div>

                  <div v-else class="space-y-3">
                    <article
                      v-for="finding in selectedSummaries"
                      :key="`${finding.agent}-${finding.summary}`"
                      class="summary-card"
                    >
                      <div class="flex items-center justify-between gap-3">
                        <h4 class="text-sm font-semibold text-[var(--app-ink)]">
                          {{ formatAgentLabel(finding.agent) }}
                        </h4>
                        <span class="risk-pill risk-pill-neutral">
                          {{ finding.risk_items?.length ?? 0 }} 条提示
                        </span>
                      </div>
                      <p class="mt-3 text-sm leading-7 text-[var(--app-muted-strong)]">
                        {{ trimText(finding.summary) }}
                      </p>
                    </article>
                  </div>
                </section>
              </div>
            </el-tab-pane>

            <el-tab-pane label="风险项" name="risks">
              <div v-if="selectedRiskItems.length === 0" class="rounded-[28px] border border-dashed border-[var(--app-line)] py-10">
                <el-empty description="这份合同暂时没有需要重点处理的事项。" />
              </div>

              <div v-else class="space-y-3">
                <article
                  v-for="item in selectedRiskItems"
                  :key="item.id ?? `${item.title}-${item.clause_ref}`"
                  class="risk-card"
                >
                  <div class="flex flex-wrap items-start justify-between gap-3">
                    <div class="space-y-2">
                      <div class="flex flex-wrap gap-2">
                        <span
                          class="risk-pill"
                          :class="
                            item.risk_level === 'high'
                              ? 'risk-pill-danger'
                              : item.risk_level === 'medium'
                                ? 'risk-pill-warning'
                                : 'risk-pill-neutral'
                          "
                        >
                          {{ formatRiskLevelLabel(item.risk_level) }}
                        </span>
                        <span class="risk-pill risk-pill-neutral">
                          {{ formatAgentLabel(item.source_agent) }}
                        </span>
                        <span v-if="item.clause_ref" class="risk-pill risk-pill-neutral">
                          {{ item.clause_ref }}
                        </span>
                      </div>
                      <h3 class="text-base font-semibold tracking-[-0.02em] text-[var(--app-ink)]">
                        {{ trimText(item.title, '待处理事项') }}
                      </h3>
                    </div>
                  </div>
                  <p class="mt-3 text-sm leading-7 text-[var(--app-muted-strong)]">
                    {{ trimText(item.description) }}
                  </p>
                  <div class="mt-4 rounded-[22px] bg-[var(--app-subtle)] px-4 py-3">
                    <p class="text-xs uppercase tracking-[0.22em] text-[var(--app-muted)]">
                      建议动作
                    </p>
                    <p class="mt-2 text-sm leading-7 text-[var(--app-ink)]">
                      {{ trimText(item.recommendation) }}
                    </p>
                  </div>
                  <div v-if="item.evidence_refs?.length" class="mt-4 flex flex-wrap gap-2">
                    <span v-for="ref in item.evidence_refs" :key="ref" class="risk-pill risk-pill-neutral">
                      {{ ref }}
                    </span>
                  </div>
                </article>
              </div>
            </el-tab-pane>

            <el-tab-pane label="处理历程" name="timeline">
              <div v-if="selectedTimeline.length === 0" class="rounded-[28px] border border-dashed border-[var(--app-line)] py-10">
                <el-empty description="这份合同暂时没有可展示的处理历程。" />
              </div>

              <el-timeline v-else>
                <el-timeline-item
                  v-for="event in selectedTimeline"
                  :key="`${event.created_at}-${event.message}`"
                  :timestamp="formatFullDateTime(event.created_at)"
                  placement="top"
                >
                  <div class="timeline-card">
                    <p class="text-sm font-semibold text-[var(--app-ink)]">
                      {{ trimText(event.message, '已记录一条处理动作。') }}
                    </p>
                    <div class="mt-2 flex flex-wrap gap-2">
                      <span class="risk-pill risk-pill-neutral">
                        {{ trimText(event.type, '状态更新') }}
                      </span>
                      <span class="risk-pill risk-pill-neutral">
                        {{ formatStageLabel(event.stage) }}
                      </span>
                    </div>
                  </div>
                </el-timeline-item>
              </el-timeline>
            </el-tab-pane>
          </el-tabs>

          <section v-if="humanDecisionReady" class="surface-card p-5">
            <div class="mb-5 space-y-2">
              <h3 class="text-xl font-semibold tracking-[-0.03em] text-[var(--app-ink)]">
                提交人工处理结论
              </h3>
              <p class="text-sm leading-6 text-[var(--app-muted)]">
                请给出清晰处理结论，系统会据此更新合同状态并保留本次说明。
              </p>
            </div>

            <div class="grid gap-4 md:grid-cols-2">
              <label class="space-y-2">
                <span class="field-label">处理人</span>
                <el-input v-model="workspace.humanReviewForm.reviewer" placeholder="例如：法务负责人" />
              </label>

              <label class="space-y-2">
                <span class="field-label">处理结论</span>
                <el-select v-model="workspace.humanReviewForm.action">
                  <el-option label="可以继续" value="approved" />
                  <el-option label="需调整后继续" value="needs_changes" />
                  <el-option label="暂不通过" value="rejected" />
                </el-select>
              </label>
            </div>

            <label class="mt-4 block space-y-2">
              <span class="field-label">处理说明</span>
              <el-input
                v-model="workspace.humanReviewForm.notes"
                type="textarea"
                :rows="5"
                resize="none"
                placeholder="请说明需要调整的重点，便于后续跟进。"
              />
            </label>

            <div class="mt-5 flex justify-end">
              <el-button type="primary" :loading="workspace.loading.human" @click="workspace.submitDecision">
                提交处理结论
              </el-button>
            </div>
          </section>
        </template>
      </div>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import {
  ElAlert,
  ElButton,
  ElCard,
  ElDescriptions,
  ElDescriptionsItem,
  ElDrawer,
  ElEmpty,
  ElInput,
  ElOption,
  ElSelect,
  ElTabPane,
  ElTabs,
  ElTag,
  ElTimeline,
  ElTimelineItem,
} from 'element-plus'

import type { useAegisWorkspace } from '@/composables/useAegisWorkspace'
import {
  formatAgentLabel,
  formatContractTypeLabel,
  formatDateTime,
  formatFullDateTime,
  formatHumanActionLabel,
  formatRiskLevelLabel,
  formatStageLabel,
  formatTaskNextStep,
  trimText,
} from '@/lib/format'
import { notifyError, notifySuccess } from '@/lib/notify'
import type { RiskItem } from '@/types/aegis'

import AppIcon from './AppIcon.vue'
import StatusBadge from './StatusBadge.vue'

type WorkspaceState = ReturnType<typeof useAegisWorkspace>

const props = defineProps<{
  workspace: WorkspaceState
}>()

const drawerOpen = computed({
  get: () => props.workspace.detailOpen.value || props.workspace.loading.detail,
  set: (value: boolean) => {
    if (!value) {
      closeDrawer()
    }
  },
})

const detailTab = ref<'summary' | 'risks' | 'timeline'>('summary')
const tabItems = [
  { label: '审查结论', value: 'summary' },
  { label: '风险项', value: 'risks' },
  { label: '处理历程', value: 'timeline' },
] as const

const selectedRiskItems = computed<RiskItem[]>(
  () =>
    props.workspace.selectedTask.value?.report?.risk_items ??
    props.workspace.selectedTask.value?.risk_items ??
    [],
)

const currentTaskProgress = computed(
  () => props.workspace.selectedRuntime.value ?? props.workspace.selectedTask.value ?? undefined,
)

const selectedTimeline = computed(() => props.workspace.selectedTask.value?.timeline ?? [])
const selectedSummaries = computed(() => props.workspace.selectedTask.value?.findings ?? [])

const humanDecisionReady = computed(
  () => currentTaskProgress.value?.status === 'awaiting_human_review',
)

const versionCount = computed(() =>
  props.workspace.taskVersions.value.length > 0
    ? props.workspace.taskVersions.value.length
    : props.workspace.selectedTask.value
      ? 1
      : 0,
)

const currentVersionNumber = computed(
  () => props.workspace.selectedTask.value?.revision ?? props.workspace.selectedTask.value?.version ?? 1,
)

const nextActionLabel = computed(() => formatTaskNextStep(currentTaskProgress.value))

const deliverySummary = computed(() => {
  if (props.workspace.loading.report) {
    return '正在同步这份合同的结果，请稍后查看下载入口和后续动作。'
  }

  if (props.workspace.reportReady.value && humanDecisionReady.value) {
    return '当前已有初步结果，可先查看和下载；完成处理结论后，这里会自动更新为最终结果。'
  }

  if (props.workspace.reportReady.value) {
    return '最终结果已经整理完成，可以直接下载并继续后续沟通。'
  }

  if (humanDecisionReady.value) {
    return '完成本次处理结论后，这里会提供可下载的最终结果和后续版本入口。'
  }

  return '系统正在整理这份合同的结果，完成后这里会提供下载和历史版本查看入口。'
})

const downloadStatusLabel = computed(() => {
  if (props.workspace.loading.report) {
    return '同步中'
  }

  if (props.workspace.reportReady.value && humanDecisionReady.value) {
    return '初步结果'
  }

  if (props.workspace.reportReady.value) {
    return '最终结果'
  }

  return '整理中'
})

const reportGeneratedLabel = computed(() => {
  if (props.workspace.loading.report) {
    return '正在同步'
  }

  if (!props.workspace.reportReady.value) {
    return '等待生成'
  }

  return formatDateTime(props.workspace.selectedTask.value?.report?.generated_at)
})

const structuredDownloadLabel = computed(() =>
  humanDecisionReady.value ? '下载当前结构化结果' : '下载结构化结果',
)

const readableDownloadLabel = computed(() =>
  humanDecisionReady.value ? '下载当前可读报告' : '下载可读报告',
)

const nextVersionHint = computed(() => {
  if (props.workspace.canStartNewVersion.value) {
    return '如果需要再次审查，可以基于当前版本生成新版本，同时保留历史记录。'
  }

  if (props.workspace.selectedTask.value?.status === 'pending') {
    return '当前版本仍在审查中，完成后才可生成新版本。'
  }

  if (humanDecisionReady.value) {
    return '当前版本仍在等待处理结论，完成后才可生成新版本。'
  }

  return '当前版本暂时不能生成新版本。'
})

const humanActionOptions = [
  { label: '可以继续', value: 'approved' },
  { label: '需调整后继续', value: 'needs_changes' },
  { label: '暂不通过', value: 'rejected' },
]

watch(
  () => props.workspace.detailOpen.value,
  (open) => {
    if (typeof document !== 'undefined') {
      document.body.style.overflow = open ? 'hidden' : ''
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  if (typeof document !== 'undefined') {
    document.body.style.overflow = ''
  }
})

function closeDrawer() {
  props.workspace.closeTaskDetail()
}

async function handleOpenTask(taskID: string) {
  detailTab.value = 'summary'
  await props.workspace.openTaskDetail(taskID)
}

async function handleCopyLink() {
  const taskID = props.workspace.selectedTask.value?.task_id
  if (!taskID || typeof window === 'undefined' || !navigator.clipboard) {
    notifyError('当前无法复制详情链接。')
    return
  }

  try {
    const url = new URL(window.location.href)
    url.searchParams.set('task', taskID)
    url.hash = ''
    const next = `${url.origin}${url.pathname}${url.search}`
    await navigator.clipboard.writeText(next)
    notifySuccess('详情链接已复制。')
  } catch {
    notifyError('当前无法复制详情链接。')
  }
}
</script>

<template>
  <ElDrawer
    v-model="drawerOpen"
    size="min(1080px, 92vw)"
    :with-header="false"
    append-to-body
    class="app-drawer-shell"
  >
    <div class="space-y-6">
        <header class="rounded-[18px] bg-[var(--app-subtle)] p-5">
          <div class="flex flex-wrap items-start justify-between gap-4">
            <div class="space-y-3">
              <div class="flex flex-wrap items-center gap-3">
                <h2 class="text-2xl font-semibold tracking-[-0.04em] text-[var(--app-ink)]">
                  {{ trimText(props.workspace.selectedTask.value?.contract_name, '合同详情') }}
                </h2>
                <StatusBadge :status="currentTaskProgress?.status" />
              </div>
              <div class="flex flex-wrap gap-2">
                <ElTag effect="plain">
                  {{ formatContractTypeLabel(props.workspace.selectedTask.value?.contract_type) }}
                </ElTag>
                <ElTag effect="plain">
                  {{ formatStageLabel(currentTaskProgress?.current_stage) }}
                </ElTag>
                <ElTag effect="plain">
                  版本 {{ currentVersionNumber }}
                </ElTag>
              </div>
            </div>

            <div class="flex gap-2">
              <ElButton
                @click="
                  props.workspace.selectedTask.value?.task_id &&
                    props.workspace.openTaskDetail(props.workspace.selectedTask.value.task_id)
                "
              >
                <AppIcon name="refresh" class="mr-1 h-4 w-4" />
                刷新详情
              </ElButton>
              <ElButton @click="handleCopyLink">复制链接</ElButton>
              <ElButton @click="closeDrawer">关闭</ElButton>
            </div>
          </div>
        </header>

        <ElAlert
          v-if="props.workspace.detailError.value"
          type="error"
          :title="props.workspace.detailError.value"
          :closable="false"
          show-icon
        />

        <div v-if="props.workspace.loading.detail" class="space-y-4">
          <div class="rounded-[16px] border border-[var(--app-line)] p-5">
            <div class="skeleton-block h-6 w-[48%]" />
            <div class="skeleton-block mt-4 h-4 w-[78%]" />
            <div class="skeleton-block mt-2 h-4 w-[64%]" />
          </div>
        </div>

        <template v-else-if="props.workspace.selectedTask.value">
          <ElDescriptions :column="2" border class="rounded-[14px] bg-white/55">
            <ElDescriptionsItem label="最近更新">
              {{ formatDateTime(props.workspace.selectedTask.value.updated_at) }}
            </ElDescriptionsItem>
            <ElDescriptionsItem label="高优先级事项">
              {{
                props.workspace.selectedTask.value.report?.counts?.high ??
                  selectedRiskItems.filter((item) => item.risk_level === 'high').length
              }}
            </ElDescriptionsItem>
            <ElDescriptionsItem label="人工确认">
              {{ humanDecisionReady ? '需要处理' : '已完成或暂不需要' }}
            </ElDescriptionsItem>
            <ElDescriptionsItem label="当前下一步">
              {{ nextActionLabel }}
            </ElDescriptionsItem>
          </ElDescriptions>

          <ElAlert
            v-if="props.workspace.selectedTask.value.last_error"
            type="warning"
            :title="props.workspace.selectedTask.value.last_error"
            :closable="false"
            show-icon
          />

          <ElAlert
            v-if="props.workspace.selectedTask.value.human_decision"
            type="success"
            :title="`最新处理结论：${formatHumanActionLabel(props.workspace.selectedTask.value.human_decision.action)}`"
            :description="trimText(props.workspace.selectedTask.value.human_decision.notes)"
            :closable="false"
            show-icon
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
                <p class="delivery-meta-value">{{ downloadStatusLabel }}</p>
              </div>
              <div class="delivery-meta-card">
                <p class="delivery-meta-label">结果更新时间</p>
                <p class="delivery-meta-value">{{ reportGeneratedLabel }}</p>
              </div>
              <div class="delivery-meta-card">
                <p class="delivery-meta-label">历史版本</p>
                <p class="delivery-meta-value">{{ versionCount }}</p>
              </div>
            </div>

            <div class="mt-4 flex flex-wrap gap-2">
              <ElButton
                :disabled="!props.workspace.reportReady.value"
                :loading="props.workspace.loading.exportJson"
                @click="props.workspace.downloadSelectedReport('json')"
              >
                {{ structuredDownloadLabel }}
              </ElButton>
              <ElButton
                :disabled="!props.workspace.reportReady.value"
                :loading="props.workspace.loading.exportMarkdown"
                @click="props.workspace.downloadSelectedReport('markdown')"
              >
                {{ readableDownloadLabel }}
              </ElButton>
              <ElButton
                type="primary"
                :disabled="!props.workspace.canStartNewVersion.value"
                :loading="props.workspace.loading.rerun"
                @click="props.workspace.startNewVersion"
              >
                生成新版本
              </ElButton>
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

              <ElAlert
                v-if="props.workspace.versionsError.value"
                class="mt-3"
                type="warning"
                :title="props.workspace.versionsError.value"
                :closable="false"
                show-icon
              />

              <div v-else-if="props.workspace.loading.versions" class="mt-3 space-y-3">
                <div
                  v-for="row in 2"
                  :key="row"
                  class="rounded-[14px] border border-[var(--app-line)] p-4"
                >
                  <div class="skeleton-block h-4 w-[24%]" />
                  <div class="skeleton-block mt-3 h-5 w-[52%]" />
                  <div class="skeleton-block mt-3 h-4 w-[86%]" />
                </div>
              </div>

              <div
                v-else-if="props.workspace.taskVersions.value.length === 0"
                class="mt-3 rounded-[14px] border border-dashed border-[var(--app-line)] py-8"
              >
                <ElEmpty description="当前还没有可展示的版本记录。" :image-size="96" />
              </div>

              <div v-else class="mt-3 space-y-3">
                <button
                  v-for="item in props.workspace.taskVersions.value"
                  :key="item.task_id"
                  type="button"
                  class="version-item"
                  :class="{
                    'version-item-active': item.task_id === props.workspace.selectedTask.value?.task_id,
                  }"
                  @click="handleOpenTask(item.task_id)"
                >
                  <div class="flex flex-wrap items-start justify-between gap-3">
                    <div class="space-y-2">
                      <div class="flex flex-wrap gap-2">
                        <ElTag effect="plain">
                          版本 {{ item.revision ?? item.version ?? 1 }}
                        </ElTag>
                        <ElTag
                          v-if="item.task_id === props.workspace.selectedTask.value?.task_id"
                          type="warning"
                          effect="light"
                        >
                          当前查看
                        </ElTag>
                      </div>
                      <h4 class="version-item-title">
                        {{ trimText(item.contract_name, '未命名合同') }}
                      </h4>
                    </div>
                    <StatusBadge :status="item.status" />
                  </div>

                  <p class="version-item-copy">
                    {{ trimText(item.report_summary, '可在详情中查看这一版的完整结论和重点事项。') }}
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

          <section class="drawer-panel">
            <ElTabs v-model="detailTab" class="mt-1">
              <ElTabPane
                v-for="item in tabItems"
                :key="item.value"
                :label="item.label"
                :name="item.value"
              />
            </ElTabs>

            <div v-if="detailTab === 'summary'" class="mt-2 space-y-5">
              <section class="drawer-panel">
                <div class="drawer-panel-header">
                  <h3 class="drawer-panel-title">结论摘要</h3>
                  <span class="drawer-panel-meta">
                    {{ formatFullDateTime(props.workspace.selectedTask.value.report?.generated_at) }}
                  </span>
                </div>
                <p class="drawer-panel-copy">
                  {{
                    trimText(
                      props.workspace.selectedTask.value.report?.summary,
                      '系统正在整理这份合同的结论，请稍后刷新查看。',
                    )
                  }}
                </p>
              </section>

              <section class="drawer-panel">
                <div class="drawer-panel-header">
                  <h3 class="drawer-panel-title">建议下一步</h3>
                </div>
                <p class="drawer-panel-copy">
                  {{
                    trimText(
                      props.workspace.selectedTask.value.report?.recommended_next_step,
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

                <div
                  v-if="selectedSummaries.length === 0"
                  class="rounded-[14px] border border-dashed border-[var(--app-line)] py-8"
                >
                  <ElEmpty description="这份合同暂时没有可展示的角色结论。" :image-size="96" />
                </div>

                <div v-else class="space-y-3">
                  <ElCard
                    v-for="finding in selectedSummaries"
                    :key="`${finding.agent}-${finding.summary}`"
                    class="summary-card !border-none"
                    shadow="never"
                  >
                    <div class="flex items-center justify-between gap-3">
                      <h4 class="text-sm font-semibold text-[var(--app-ink)]">
                        {{ formatAgentLabel(finding.agent) }}
                      </h4>
                      <ElTag effect="plain">
                        {{ finding.risk_items?.length ?? 0 }} 条提示
                      </ElTag>
                    </div>
                    <p class="mt-3 text-sm leading-7 text-[var(--app-muted-strong)]">
                      {{ trimText(finding.summary) }}
                    </p>
                  </ElCard>
                </div>
              </section>
            </div>

            <div v-else-if="detailTab === 'risks'" class="mt-5">
              <div
                v-if="selectedRiskItems.length === 0"
                class="rounded-[16px] border border-dashed border-[var(--app-line)] py-10"
              >
                <ElEmpty description="这份合同暂时没有需要重点处理的事项。" :image-size="96" />
              </div>

              <div v-else class="space-y-3">
                <ElCard
                  v-for="item in selectedRiskItems"
                  :key="item.id ?? `${item.title}-${item.clause_ref}`"
                  class="risk-card !border-none"
                  shadow="never"
                >
                  <div class="flex flex-wrap items-start justify-between gap-3">
                    <div class="space-y-2">
                      <div class="flex flex-wrap gap-2">
                        <ElTag
                          :type="
                            item.risk_level === 'high'
                              ? 'danger'
                              : item.risk_level === 'medium'
                                ? 'warning'
                                : 'info'
                          "
                          effect="light"
                        >
                          {{ formatRiskLevelLabel(item.risk_level) }}
                        </ElTag>
                        <ElTag effect="plain">
                          {{ formatAgentLabel(item.source_agent) }}
                        </ElTag>
                        <ElTag v-if="item.clause_ref" effect="plain">
                          {{ item.clause_ref }}
                        </ElTag>
                      </div>
                      <h3 class="text-base font-semibold tracking-[-0.02em] text-[var(--app-ink)]">
                        {{ trimText(item.title, '待处理事项') }}
                      </h3>
                    </div>
                  </div>
                  <p class="mt-3 text-sm leading-7 text-[var(--app-muted-strong)]">
                    {{ trimText(item.description) }}
                  </p>
                  <div class="mt-4 rounded-[12px] bg-[var(--app-subtle)] px-4 py-3">
                    <p class="text-xs uppercase tracking-[0.22em] text-[var(--app-muted)]">
                      建议动作
                    </p>
                    <p class="mt-2 text-sm leading-7 text-[var(--app-ink)]">
                      {{ trimText(item.recommendation) }}
                    </p>
                  </div>
                  <div v-if="item.evidence_refs?.length" class="mt-4 flex flex-wrap gap-2">
                    <ElTag
                      v-for="evidenceRef in item.evidence_refs"
                      :key="evidenceRef"
                      effect="plain"
                    >
                      {{ evidenceRef }}
                    </ElTag>
                  </div>
                </ElCard>
              </div>
            </div>

            <div v-else class="mt-5">
              <div
                v-if="selectedTimeline.length === 0"
                class="rounded-[16px] border border-dashed border-[var(--app-line)] py-10"
              >
                <ElEmpty description="这份合同暂时没有可展示的处理历程。" :image-size="96" />
              </div>

              <ElTimeline v-else class="app-timeline">
                <ElTimelineItem
                  v-for="event in selectedTimeline"
                  :key="`${event.created_at}-${event.message}`"
                  :timestamp="formatFullDateTime(event.created_at)"
                  placement="top"
                  class="app-timeline-item"
                >
                  <ElCard class="timeline-card !border-none" shadow="never">
                    <p class="text-sm font-semibold text-[var(--app-ink)]">
                      {{ trimText(event.message, '已记录一条处理动作。') }}
                    </p>
                    <div class="mt-2 flex flex-wrap gap-2">
                      <ElTag effect="plain">
                        {{ trimText(event.type, '状态更新') }}
                      </ElTag>
                      <ElTag effect="plain">
                        {{ formatStageLabel(event.stage) }}
                      </ElTag>
                    </div>
                  </ElCard>
                </ElTimelineItem>
              </ElTimeline>
            </div>
          </section>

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
                <ElInput
                  v-model="props.workspace.humanReviewForm.reviewer"
                  placeholder="例如：法务负责人"
                />
              </label>

              <label class="space-y-2">
                <span class="field-label">处理结论</span>
                <ElSelect v-model="props.workspace.humanReviewForm.action">
                  <ElOption
                    v-for="option in humanActionOptions"
                    :key="option.value"
                    :label="option.label"
                    :value="option.value"
                  />
                </ElSelect>
              </label>
            </div>

            <label class="mt-4 block space-y-2">
              <span class="field-label">处理说明</span>
              <ElInput
                v-model="props.workspace.humanReviewForm.notes"
                type="textarea"
                :rows="5"
                resize="vertical"
                placeholder="请说明需要调整的重点，便于后续跟进。"
              />
            </label>

            <div class="mt-5 flex justify-end">
              <ElButton
                type="primary"
                :loading="props.workspace.loading.human"
                @click="props.workspace.submitDecision"
              >
                提交处理结论
              </ElButton>
            </div>
          </section>
        </template>
    </div>
  </ElDrawer>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import {
  ElAlert,
  ElButton,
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
  { label: '结论', value: 'summary' },
  { label: '风险', value: 'risks' },
  { label: '历程', value: 'timeline' },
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
    return '正在同步结果。'
  }

  if (props.workspace.reportReady.value && humanDecisionReady.value) {
    return '当前可先查看结果，处理完成后会自动更新。'
  }

  if (props.workspace.reportReady.value) {
    return '结果已准备好，可以直接下载。'
  }

  if (humanDecisionReady.value) {
    return '提交处理结论后，这里会提供最终结果。'
  }

  return '系统正在整理结果。'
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
  humanDecisionReady.value ? '下载当前可读结果' : '下载可读结果',
)

const nextVersionHint = computed(() => {
  if (props.workspace.canStartNewVersion.value) {
    return '如需再次审查，可基于当前版本生成新版本。'
  }

  if (props.workspace.selectedTask.value?.status === 'pending') {
    return '当前版本仍在处理中。'
  }

  if (humanDecisionReady.value) {
    return '当前版本仍在等待处理结论。'
  }

  return '当前版本暂时不能生成新版本。'
})

const humanActionOptions = [
  { label: '通过', value: 'approved' },
  { label: '需调整', value: 'needs_changes' },
  { label: '不通过', value: 'rejected' },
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
    <div class="space-y-5 animate-slide-up">
      <!-- Header -->
      <header class="rounded-[var(--radius-xl)] border border-[var(--app-line)] bg-[var(--app-surface)] p-5">
        <div class="flex flex-wrap items-start justify-between gap-4">
          <div class="space-y-3">
            <div class="flex flex-wrap items-center gap-3">
              <h2 class="app-page-title">
                {{ trimText(props.workspace.selectedTask.value?.contract_name, '合同') }}
              </h2>
              <StatusBadge :status="currentTaskProgress?.status" />
            </div>
            <div class="flex flex-wrap gap-2">
              <ElTag effect="plain" size="small">
                {{ formatContractTypeLabel(props.workspace.selectedTask.value?.contract_type) }}
              </ElTag>
              <ElTag effect="plain" size="small">
                {{ formatStageLabel(currentTaskProgress?.current_stage) }}
              </ElTag>
              <ElTag effect="plain" size="small">
                版本 {{ currentVersionNumber }}
              </ElTag>
            </div>
          </div>

          <div class="flex gap-2">
            <ElButton
              size="small"
              @click="
                props.workspace.selectedTask.value?.task_id &&
                  props.workspace.openTaskDetail(props.workspace.selectedTask.value.task_id)
              "
            >
              <AppIcon name="refresh" class="mr-1 h-3.5 w-3.5" />
              刷新
            </ElButton>
            <ElButton size="small" @click="handleCopyLink">复制</ElButton>
            <ElButton size="small" @click="closeDrawer">关闭</ElButton>
          </div>
        </div>
      </header>


      <!-- Loading skeleton -->
      <div v-if="props.workspace.loading.detail" class="space-y-4">
        <div class="rounded-[var(--radius-lg)] border border-[var(--app-line)] p-5">
          <div class="skeleton-block h-6 w-[48%]" />
          <div class="skeleton-block mt-4 h-4 w-[78%]" />
          <div class="skeleton-block mt-2 h-4 w-[64%]" />
        </div>
      </div>

      <!-- Detail content -->
      <template v-else-if="props.workspace.selectedTask.value">
        <!-- Overview descriptions -->
        <ElDescriptions :column="2" border class="rounded-[var(--radius-lg)]">
          <ElDescriptionsItem label="更新">
            {{ formatDateTime(props.workspace.selectedTask.value.updated_at) }}
          </ElDescriptionsItem>
          <ElDescriptionsItem label="优先">
            {{
              props.workspace.selectedTask.value.report?.counts?.high ??
                selectedRiskItems.filter((item) => item.risk_level === 'high').length
            }}
          </ElDescriptionsItem>
          <ElDescriptionsItem label="处理">
            {{ humanDecisionReady ? '待处理' : '已处理' }}
          </ElDescriptionsItem>
          <ElDescriptionsItem label="下一步">
            {{ nextActionLabel }}
          </ElDescriptionsItem>
          <ElDescriptionsItem label="项目">
            <div class="space-y-1">
              <div>{{ props.workspace.selectedTask.value.project_name || '独立合同' }}</div>
              <div
                v-if="props.workspace.selectedTask.value.project_id"
                class="text-xs break-all text-[var(--app-muted)]"
              >
                {{ props.workspace.selectedTask.value.project_id }}
              </div>
            </div>
          </ElDescriptionsItem>
          <ElDescriptionsItem label="合同编号">
            <span class="text-xs break-all text-[var(--app-muted)]">
              {{ props.workspace.selectedTask.value.contract_id || '--' }}
            </span>
          </ElDescriptionsItem>
        </ElDescriptions>

        <!-- Existing alerts -->
        <ElAlert
          v-if="props.workspace.selectedTask.value.last_error"
          type="warning"
          title="处理未完成"
          :description="props.workspace.selectedTask.value.last_error"
          :closable="false"
          show-icon
        />

        <ElAlert
          v-if="props.workspace.selectedTask.value.human_decision"
          type="success"
          title="最新处理"
          :description="`${formatHumanActionLabel(props.workspace.selectedTask.value.human_decision.action)}：${trimText(props.workspace.selectedTask.value.human_decision.notes)}`"
          :closable="false"
          show-icon
        />

        <!-- Delivery & Versions -->
        <section class="drawer-panel">
          <div class="drawer-panel-header">
            <h3 class="drawer-panel-title">结果</h3>
            <span class="drawer-panel-meta">版本 {{ currentVersionNumber }}</span>
          </div>
          <p class="drawer-panel-copy">
            {{ deliverySummary }}
          </p>

          <div class="mt-4 grid gap-3 sm:grid-cols-3">
            <div class="delivery-meta-card">
              <p class="delivery-meta-label">状态</p>
              <p class="delivery-meta-value">{{ downloadStatusLabel }}</p>
            </div>
            <div class="delivery-meta-card">
              <p class="delivery-meta-label">更新</p>
              <p class="delivery-meta-value">{{ reportGeneratedLabel }}</p>
            </div>
            <div class="delivery-meta-card">
              <p class="delivery-meta-label">版本</p>
              <p class="delivery-meta-value">{{ versionCount }}</p>
            </div>
          </div>

          <div class="mt-4 flex flex-wrap gap-2">
            <ElButton
              size="small"
              :disabled="!props.workspace.reportReady.value"
              :loading="props.workspace.loading.exportJson"
              @click="props.workspace.downloadSelectedReport('json')"
            >
              {{ structuredDownloadLabel }}
            </ElButton>
            <ElButton
              size="small"
              :disabled="!props.workspace.reportReady.value"
              :loading="props.workspace.loading.exportMarkdown"
              @click="props.workspace.downloadSelectedReport('markdown')"
            >
              {{ readableDownloadLabel }}
            </ElButton>
            <ElButton
              type="primary"
              size="small"
              :disabled="!props.workspace.canStartNewVersion.value"
              :loading="props.workspace.loading.rerun"
              @click="props.workspace.startNewVersion"
            >
              新建版本
            </ElButton>
          </div>

          <p class="mt-3 text-xs leading-5 text-[var(--app-muted)]">
            {{ nextVersionHint }}
          </p>

          <!-- Version history -->
          <div class="mt-5">
            <div class="flex flex-wrap items-center justify-between gap-3">
              <h4 class="app-block-title">版本</h4>
              <span class="drawer-panel-meta">
                {{ versionCount }} 个版本
              </span>
            </div>


            <div v-if="props.workspace.loading.versions" class="mt-3 space-y-3">
              <div
                v-for="row in 2"
                :key="row"
                class="rounded-[var(--radius-lg)] border border-[var(--app-line)] p-4"
              >
                <div class="skeleton-block h-4 w-[24%]" />
                <div class="skeleton-block mt-3 h-5 w-[52%]" />
                <div class="skeleton-block mt-3 h-4 w-[86%]" />
              </div>
            </div>

            <div
              v-else-if="props.workspace.taskVersions.value.length === 0"
              class="mt-3 rounded-[var(--radius-lg)] border border-dashed border-[var(--app-line)] py-8"
            >
              <ElEmpty description="当前没有版本记录。" :image-size="80" />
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
                      <ElTag effect="plain" size="small">
                        版本 {{ item.revision ?? item.version ?? 1 }}
                      </ElTag>
                      <ElTag
                        v-if="item.task_id === props.workspace.selectedTask.value?.task_id"
                        type="warning"
                        effect="light"
                        size="small"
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
                  {{ trimText(item.report_summary, '可在详情中查看这一版结果。') }}
                </p>

                <div class="mt-2 flex flex-wrap gap-3 text-xs text-[var(--app-muted)]">
                  <span>
                    {{ formatStageLabel(item.runtime?.current_stage ?? item.current_stage) }}
                  </span>
                  <span>
                    更新
                    {{ formatDateTime(item.updated_at ?? item.runtime?.updated_at_unix) }}
                  </span>
                </div>
              </button>
            </div>
          </div>
        </section>

        <!-- Tabs Section -->
        <section class="drawer-panel">
          <ElTabs v-model="detailTab" class="mt-1">
            <ElTabPane
              v-for="item in tabItems"
              :key="item.value"
              :label="item.label"
              :name="item.value"
            />
          </ElTabs>

          <!-- Summary Tab -->
          <div v-if="detailTab === 'summary'" class="mt-4 space-y-4">
            <section class="drawer-panel">
              <div class="drawer-panel-header">
                <h3 class="drawer-panel-title">结论</h3>
                <span class="drawer-panel-meta">
                  {{ formatFullDateTime(props.workspace.selectedTask.value.report?.generated_at) }}
                </span>
              </div>
              <p class="drawer-panel-copy">
                {{
                  trimText(
                    props.workspace.selectedTask.value.report?.summary,
                    '系统正在整理结果。',
                  )
                }}
              </p>
            </section>

            <section class="drawer-panel">
              <div class="drawer-panel-header">
                <h3 class="drawer-panel-title">下一步</h3>
              </div>
              <p class="drawer-panel-copy">
                {{
                  trimText(
                    props.workspace.selectedTask.value.report?.recommended_next_step,
                    humanDecisionReady
                      ? '先提交处理结论。'
                      : '当前没有额外动作。',
                  )
                }}
              </p>
            </section>

            <section class="drawer-panel">
              <div class="drawer-panel-header">
                <h3 class="drawer-panel-title">角色</h3>
              </div>

              <div
                v-if="selectedSummaries.length === 0"
                class="mt-3 rounded-[var(--radius-lg)] border border-dashed border-[var(--app-line)] py-8"
              >
                <ElEmpty description="当前没有角色结论。" :image-size="80" />
              </div>

              <div v-else class="mt-3 space-y-3">
                <div
                  v-for="finding in selectedSummaries"
                  :key="`${finding.agent}-${finding.summary}`"
                  class="summary-card"
                >
                  <div class="flex items-center justify-between gap-3">
                    <h4 class="app-block-title">
                      {{ formatAgentLabel(finding.agent) }}
                    </h4>
                    <ElTag effect="plain" size="small">
                      {{ finding.risk_items?.length ?? 0 }} 项
                    </ElTag>
                  </div>
                  <p class="mt-2 text-sm leading-7 text-[var(--app-muted-strong)]">
                    {{ trimText(finding.summary) }}
                  </p>
                </div>
              </div>
            </section>
          </div>

          <!-- Risks Tab -->
          <div v-else-if="detailTab === 'risks'" class="mt-4">
            <div
              v-if="selectedRiskItems.length === 0"
              class="rounded-[var(--radius-xl)] border border-dashed border-[var(--app-line)] py-10"
            >
              <ElEmpty description="当前没有重点事项。" :image-size="80" />
            </div>

            <div v-else class="space-y-3">
              <div
                v-for="item in selectedRiskItems"
                :key="item.id ?? `${item.title}-${item.clause_ref}`"
                class="risk-card"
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
                        size="small"
                      >
                        {{ formatRiskLevelLabel(item.risk_level) }}
                      </ElTag>
                      <ElTag effect="plain" size="small">
                        {{ formatAgentLabel(item.source_agent) }}
                      </ElTag>
                      <ElTag v-if="item.clause_ref" effect="plain" size="small">
                        {{ item.clause_ref }}
                      </ElTag>
                    </div>
                    <h3 class="app-block-title">
                      {{ trimText(item.title, '待处理事项') }}
                    </h3>
                  </div>
                </div>
                <p class="mt-3 text-sm leading-7 text-[var(--app-muted-strong)]">
                  {{ trimText(item.description) }}
                </p>
                <div class="mt-3 rounded-[var(--radius-md)] bg-[var(--app-surface)] border border-[var(--app-line)] px-4 py-3">
                  <p class="text-xs font-medium uppercase tracking-[0.2em] text-[var(--app-muted)]" style="font-family: 'Inter', sans-serif;">
                    建议
                  </p>
                  <p class="mt-2 text-sm leading-7 text-[var(--app-ink)]">
                    {{ trimText(item.recommendation) }}
                  </p>
                </div>
                <div v-if="item.evidence_refs?.length" class="mt-3 flex flex-wrap gap-2">
                  <ElTag
                    v-for="evidenceRef in item.evidence_refs"
                    :key="evidenceRef"
                    effect="plain"
                    size="small"
                  >
                    {{ evidenceRef }}
                  </ElTag>
                </div>
              </div>
            </div>
          </div>

          <!-- Timeline Tab -->
          <div v-else class="mt-4">
            <div
              v-if="selectedTimeline.length === 0"
              class="rounded-[var(--radius-xl)] border border-dashed border-[var(--app-line)] py-10"
            >
              <ElEmpty description="当前没有处理记录。" :image-size="80" />
            </div>

            <ElTimeline v-else>
              <ElTimelineItem
                v-for="event in selectedTimeline"
                :key="`${event.created_at}-${event.message}`"
                :timestamp="formatFullDateTime(event.created_at)"
                placement="top"
              >
                <div class="timeline-card">
                  <p class="app-block-title">
                    {{ trimText(event.message, '已记录一条处理。') }}
                  </p>
                  <div class="mt-2 flex flex-wrap gap-2">
                    <ElTag effect="plain" size="small">
                      {{ trimText(event.type, '状态更新') }}
                    </ElTag>
                    <ElTag effect="plain" size="small">
                      {{ formatStageLabel(event.stage) }}
                    </ElTag>
                  </div>
                </div>
              </ElTimelineItem>
            </ElTimeline>
          </div>
        </section>

        <!-- Human Decision Form -->
        <section v-if="humanDecisionReady" class="glass-card glass-card-glow p-5">
          <div class="mb-5 space-y-2">
            <h3 class="app-card-title">
              提交结论
            </h3>
            <p class="text-sm text-[var(--app-muted)]">
              提交后会更新状态并保留说明。
            </p>
          </div>

          <div class="grid gap-4 md:grid-cols-2">
            <label class="space-y-2">
              <span class="field-label">处理人</span>
              <ElInput
                v-model="props.workspace.humanReviewForm.reviewer"
                placeholder="填写处理人"
              />
            </label>

            <label class="space-y-2">
              <span class="field-label">处理结论</span>
              <ElSelect v-model="props.workspace.humanReviewForm.action" class="w-full">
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
              :rows="4"
              resize="vertical"
              placeholder="填写处理说明"
            />
          </label>

          <div class="mt-5 flex justify-end">
            <ElButton
              type="primary"
              :loading="props.workspace.loading.human"
              @click="props.workspace.submitDecision"
            >
              提交结论
            </ElButton>
          </div>
        </section>
      </template>
    </div>
  </ElDrawer>
</template>

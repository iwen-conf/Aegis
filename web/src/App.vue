<script setup lang="ts">
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted, ref } from 'vue'
import {
  ElAlert,
  ElButton,
  ElCard,
  ElCollapse,
  ElCollapseItem,
  ElDescriptions,
  ElDescriptionsItem,
  ElEmpty,
  ElInput,
  ElOption,
  ElSelect,
  ElTag,
} from 'element-plus'

import MetricCard from '@/components/MetricCard.vue'
import ReviewComposer from '@/components/ReviewComposer.vue'
import SectionPanel from '@/components/SectionPanel.vue'
import AppIcon from '@/components/AppIcon.vue'
import TaskTable from '@/components/TaskTable.vue'
import { useAegisWorkspace } from '@/composables/useAegisWorkspace'
import {
  formatAgentLabel,
  formatDateTime,
  formatKnowledgeCategoryLabel,
  formatTaskNextStep,
  trimText,
} from '@/lib/format'
import type { CreateReviewSubmission } from '@/types/aegis'

const workspace = useAegisWorkspace()
const TaskDetailDrawer = defineAsyncComponent({
  loader: () => import('@/components/TaskDetailDrawer.vue'),
  suspensible: false,
})
const composerRef = ref<InstanceType<typeof ReviewComposer> | null>(null)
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

const reviewStatusOptions = [
  { label: '审查中', value: 'pending' },
  { label: '等待人工确认', value: 'awaiting_human_review' },
  { label: '已完成', value: 'completed' },
  { label: '处理未完成', value: 'failed' },
] as const

const knowledgeCategoryOptions = [
  { label: '条款参考', value: 'clause' },
  { label: '案例参考', value: 'precedent' },
] as const

let liveRefreshTimer: number | null = null

async function handleComposerSubmit(payload: CreateReviewSubmission) {
  await workspace.submitReview(payload)
  composerRef.value?.reset()
}

async function handleResumeTask(taskID: string) {
  await workspace.openTaskDetail(taskID)
}

function parseTaskHash(hash: string): string | null {
  const normalized = hash.startsWith('#') ? hash.slice(1) : hash
  if (!normalized.startsWith('task/')) {
    return null
  }

  const taskID = normalized.slice('task/'.length).trim()
  return taskID || null
}

function parseTaskLocation(): string | null {
  if (typeof window === 'undefined') {
    return null
  }

  const url = new URL(window.location.href)
  const taskID = url.searchParams.get('task')?.trim()
  if (taskID) {
    return taskID
  }

  return parseTaskHash(url.hash)
}

async function syncDrawerWithLocation() {
  if (typeof window === 'undefined') {
    return
  }

  const taskID = parseTaskLocation()
  if (!taskID) {
    workspace.closeTaskDetail()
    return
  }

  if (workspace.selectedTask.value?.task_id === taskID && workspace.detailOpen.value) {
    return
  }

  await workspace.openTaskDetail(taskID, { syncHash: false })
}

function handleVisibilityChange() {
  if (typeof document === 'undefined' || document.visibilityState !== 'visible') {
    return
  }

  void workspace.refreshLiveWorkspace()
}

onMounted(() => {
  void workspace.refreshWorkspace()
  void syncDrawerWithLocation()

  if (typeof window !== 'undefined') {
    liveRefreshTimer = window.setInterval(() => {
      if (document.visibilityState === 'visible') {
        void workspace.refreshLiveWorkspace()
      }
    }, 8000)
  }

  window.addEventListener('hashchange', syncDrawerWithLocation)
  window.addEventListener('popstate', syncDrawerWithLocation)
  document.addEventListener('visibilitychange', handleVisibilityChange)
})

onBeforeUnmount(() => {
  if (liveRefreshTimer !== null && typeof window !== 'undefined') {
    window.clearInterval(liveRefreshTimer)
    liveRefreshTimer = null
  }

  window.removeEventListener('hashchange', syncDrawerWithLocation)
  window.removeEventListener('popstate', syncDrawerWithLocation)
  document.removeEventListener('visibilitychange', handleVisibilityChange)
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
      <ElCard class="surface-card relative overflow-hidden !border-none" shadow="never">
        <div class="grid gap-8 xl:grid-cols-[minmax(0,1.25fr)_minmax(360px,0.75fr)]">
          <div class="space-y-5">
            <div class="inline-flex items-center gap-2 rounded-[10px] bg-white/70 px-3 py-1 text-xs font-semibold tracking-[0.22em] text-[var(--app-primary-strong)]">
              <span class="h-2 w-2 rounded-[4px] bg-[var(--app-primary)]" />
              AEGIS WORKSPACE
            </div>

            <div class="max-w-3xl space-y-4">
              <div class="flex flex-wrap items-center gap-3">
                <h1 class="text-4xl font-semibold tracking-[-0.05em] text-[var(--app-ink)] md:text-6xl">
                  合同审查工作台
                </h1>
                <ElTag :type="workspace.health.value?.status === 'ok' ? 'success' : 'info'" effect="light">
                  {{ workspace.health.value?.status === 'ok' ? '已连接' : '等待连接' }}
                </ElTag>
              </div>
              <p class="max-w-[68ch] text-base leading-8 text-[var(--app-muted-strong)]">
                在一个页面里查看合同进度、重点事项、待人工确认的合同以及常用知识条目。
                页面默认对接当前仓库的 Aegis 服务，并保留手动切换地址的能力。
              </p>
            </div>

            <ElDescriptions :column="2" border class="rounded-[14px] bg-white/55">
              <ElDescriptionsItem label="服务状态">
                {{ workspace.health.value?.status === 'ok' ? '服务已连接' : '等待服务响应' }}
              </ElDescriptionsItem>
              <ElDescriptionsItem label="最近刷新">
                {{
                  workspace.lastRefreshAt.value
                    ? formatDateTime(workspace.lastRefreshAt.value.toISOString())
                    : '尚未刷新数据'
                }}
              </ElDescriptionsItem>
              <ElDescriptionsItem label="访问模式">
                {{ workspace.hasAdminToken.value ? '已启用受保护视图' : '当前显示本地演示视图' }}
              </ElDescriptionsItem>
              <ElDescriptionsItem label="活动合同">
                {{
                  workspace.liveTaskCount.value > 0
                    ? `正在自动同步 ${workspace.liveTaskCount.value} 份活动合同`
                    : '当前没有需要持续跟进的合同'
                }}
              </ElDescriptionsItem>
            </ElDescriptions>
          </div>

          <ElCard class="rounded-[18px] !border-white/70 bg-white/72 shadow-[0_20px_60px_rgba(24,32,36,0.08)] backdrop-blur-xl" shadow="never">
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
          </ElCard>
        </div>

        <ElCollapse class="mt-6 rounded-[14px] overflow-hidden">
          <ElCollapseItem name="connection">
            <template #title>
              <span class="flex items-center gap-2">
                <AppIcon name="connection" class="h-4 w-4" />
                <span>连接与权限</span>
              </span>
            </template>

            <div class="grid gap-4 md:grid-cols-2">
              <label class="space-y-2">
                <span class="field-label">服务地址</span>
                <AppInput
                  v-model="workspace.baseUrl.value"
                  placeholder="留空时默认通过本地代理访问 http://127.0.0.1:8080"
                />
              </label>

              <label class="space-y-2">
                <span class="field-label">访问口令</span>
                <AppInput
                  v-model="workspace.adminToken.value"
                  type="password"
                  placeholder="填写后会同时访问受保护的主接口与后台接口"
                />
              </label>
            </div>

            <div class="mt-4 flex flex-wrap items-center justify-between gap-3">
              <p class="text-sm leading-6 text-[var(--app-muted)]">
                若未填写访问口令，页面会继续使用本地演示模式；填写后会自动携带口令访问受保护接口。
              </p>
              <div class="flex gap-2">
                <ElButton @click="workspace.refreshWorkspace">
                  <AppIcon name="refresh" class="mr-1 h-4 w-4" />
                  重新加载
                </ElButton>
                <ElButton type="primary" @click="workspace.saveConnection">
                  保存并刷新
                </ElButton>
              </div>
            </div>
          </ElCollapseItem>
        </ElCollapse>

        <ElAlert
          v-if="workspace.workspaceError.value"
          class="mt-5"
          tone="error"
          type="error"
          :title="workspace.workspaceError.value"
          :closable="false"
          show-icon
        />
      </ElCard>

      <section class="mt-6 grid gap-4 md:grid-cols-2 xl:grid-cols-4">
        <MetricCard
          eyebrow="Workspace"
          title="进行中的合同"
          :value="pendingCount"
          description="仍在整理重点或等待下一阶段的合同数量。"
          icon-name="data-line"
          tone="ink"
        />
        <MetricCard
          eyebrow="Priority"
          title="待人工确认"
          :value="queueItems.length"
          description="需要尽快查看并确认处理意见的合同数量。"
          icon-name="warn-triangle"
          tone="danger"
        />
        <MetricCard
          eyebrow="Delivery"
          title="已完成"
          :value="completedCount"
          description="已经生成可交付结论的合同数量。"
          icon-name="finished"
          tone="forest"
        />
        <MetricCard
          eyebrow="Reference"
          title="知识条目"
          :value="workspace.hasAdminToken.value ? knowledgeCount : '--'"
          description="启用后台视图后，可查看当前知识库的条款和案例条目。"
          icon-name="reading"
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
            description="集中查看最近合同的当前状态、重点程度和最近更新时间。"
          >
            <template #actions>
              <ElInput
                v-model="workspace.reviewFilters.q"
                placeholder="搜索合同名称"
                :clearable="true"
                class="!w-full md:!w-[220px]"
                @keyup.enter="workspace.loadHealthAndRecentTasks"
              >
                <template #prefix>
                  <AppIcon name="search" class="h-4 w-4" />
                </template>
              </ElInput>
              <ElSelect
                v-model="workspace.reviewFilters.status"
                :clearable="true"
                placeholder="全部状态"
                class="!w-full md:!w-[170px]"
              >
                <ElOption
                  v-for="option in reviewStatusOptions"
                  :key="option.value"
                  :label="option.label"
                  :value="option.value"
                />
              </ElSelect>
              <ElButton @click="workspace.loadHealthAndRecentTasks">
                <AppIcon name="refresh" class="mr-1 h-4 w-4" />
                刷新列表
              </ElButton>
            </template>

            <TaskTable
              :items="workspace.recentTasks.value"
              :loading="workspace.loading.recent || workspace.loading.workspace"
              empty-description="合同提交后会出现在这里。"
              :on-open-task="workspace.openTaskDetail"
            />
          </SectionPanel>
        </div>

        <div class="space-y-6">
          <SectionPanel
            title="当前下一步"
            description="根据活动合同的最新状态，优先给出最值得立即处理的动作。"
          >
            <ElAlert
              type="warning"
              :closable="false"
              show-icon
              :title="
                queueItems.length > 0
                  ? '先处理待人工确认的合同'
                  : workspace.liveTaskCount.value > 0
                    ? '等待系统完成当前整理'
                    : '可以继续提交新合同'
              "
              :description="
                queueItems.length > 0
                  ? `当前有 ${queueItems.length} 份合同等待处理结论，建议先打开详情并提交处理说明。`
                  : workspace.selectedRuntime.value
                    ? formatTaskNextStep(workspace.selectedRuntime.value)
                    : workspace.liveTaskCount.value > 0
                      ? '页面会自动同步活动合同，你也可以手动刷新查看最新进度。'
                      : '当前工作台没有待跟进合同，可以直接提交新的合同审查。'
              "
            />
          </SectionPanel>

          <SectionPanel
            title="待处理合同"
            description="这里聚合需要人工确认的合同，方便快速进入处理动作。"
          >
            <template #actions>
              <span class="queue-label">
                <span class="text-xs font-medium uppercase tracking-[0.24em] text-[var(--app-muted)]">
                  REVIEW QUEUE
                </span>
                <span v-if="queueItems.length > 0" class="queue-label-count">{{ queueItems.length }}</span>
              </span>
            </template>

            <ElAlert
              v-if="!workspace.hasAdminToken.value"
              class="mb-4"
              type="info"
              title="当前显示演示模式下可见的待处理项。填写访问口令后，可获得完整待处理队列。"
              :closable="false"
              show-icon
            />

            <ElAlert
              v-else-if="workspace.adminError.value"
              class="mb-4"
              type="warning"
              :title="workspace.adminError.value"
              :closable="false"
              show-icon
            />

            <TaskTable
              :items="queueItems"
              :loading="workspace.loading.admin || workspace.loading.workspace"
              empty-description="当前没有需要人工确认的合同。"
              :show-resume-action="true"
              :on-open-task="workspace.openTaskDetail"
              :on-resume-task="handleResumeTask"
            />
          </SectionPanel>

          <SectionPanel
            title="知识库"
            description="查看常用条款和案例参考，便于理解系统给出的建议来自哪些依据。"
          >
            <template #actions>
              <ElSelect
                v-model="workspace.knowledgeFilters.category"
                class="!w-full md:!w-[160px]"
              >
                <ElOption
                  v-for="option in knowledgeCategoryOptions"
                  :key="option.value"
                  :label="option.label"
                  :value="option.value"
                />
              </ElSelect>
              <ElInput
                v-model="workspace.knowledgeFilters.q"
                placeholder="搜索标题或摘要"
                :clearable="true"
                class="!w-full md:!w-[190px]"
                @keyup.enter="workspace.loadKnowledgeOnly"
              >
                <template #prefix>
                  <AppIcon name="search" class="h-4 w-4" />
                </template>
              </ElInput>
              <ElButton @click="workspace.loadKnowledgeOnly">
                <AppIcon name="refresh" class="mr-1 h-4 w-4" />
                刷新知识
              </ElButton>
            </template>

            <ElAlert
              v-if="!workspace.hasAdminToken.value"
              class="mb-4"
              type="info"
              title="填写访问口令后，这里会展示知识条目列表。"
              :closable="false"
              show-icon
            />

            <ElAlert
              v-else-if="workspace.adminError.value"
              class="mb-4"
              type="warning"
              :title="workspace.adminError.value"
              :closable="false"
              show-icon
            />

            <div
              v-if="workspace.hasAdminToken.value"
              class="mb-4 grid gap-3 rounded-[14px] bg-[var(--app-subtle)] p-4 sm:grid-cols-3"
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
              <div
                v-for="row in 3"
                :key="row"
                class="rounded-[14px] border border-[var(--app-line)] p-4"
              >
                <div class="skeleton-block h-5 w-[42%]" />
                <div class="skeleton-block mt-3 h-4 w-[80%]" />
                <div class="skeleton-block mt-2 h-4 w-[62%]" />
              </div>
            </div>

            <div
              v-else-if="workspace.hasAdminToken.value && workspace.knowledgeSnippets.value.length === 0"
              class="rounded-[16px] border border-dashed border-[var(--app-line)] py-8"
            >
              <ElEmpty description="当前筛选条件下暂无知识条目。" :image-size="96" />
            </div>

            <div v-else class="space-y-3">
              <ElCard
                v-for="item in workspace.knowledgeSnippets.value"
                :key="item.id ?? item.title"
                class="knowledge-card !border-none"
                shadow="never"
              >
                <div class="flex flex-wrap items-start justify-between gap-3">
                  <div class="space-y-2">
                    <div class="flex flex-wrap gap-2">
                      <ElTag effect="plain">
                        {{ formatAgentLabel(item.agent) }}
                      </ElTag>
                      <ElTag type="warning" effect="light">
                        {{ formatKnowledgeCategoryLabel(workspace.knowledgeFilters.category) }}
                      </ElTag>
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
                  <ElTag v-for="tag in item.tags" :key="tag" effect="plain">
                    {{ tag }}
                  </ElTag>
                </div>
              </ElCard>
            </div>
          </SectionPanel>

          <SectionPanel
            title="工作提示"
            description="这部分会根据当前数据状态给出清晰下一步，避免在页面里寻找入口。"
          >
            <div class="space-y-3">
              <ElAlert
                type="warning"
                :closable="false"
                show-icon
                title="优先查看待人工确认的合同"
                :description="`当前共有 ${queueItems.length} 份合同等待人工确认，建议先打开详情抽屉查看建议动作与条款说明。`"
              />
              <ElAlert
                type="info"
                :closable="false"
                show-icon
                title="关注高优先级事项"
                :description="`最近合同里累计有 ${priorityCount} 个高优先级事项，处理这部分可以最快提升合同通过效率。`"
              />
            </div>
          </SectionPanel>
        </div>
      </section>
    </main>
    <TaskDetailDrawer
      v-if="workspace.detailOpen.value || workspace.loading.detail"
      :workspace="workspace"
    />
  </div>
</template>

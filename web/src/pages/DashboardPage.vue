<script setup lang="ts">
import { computed } from 'vue'
import { ElAlert, ElButton, ElEmpty } from 'element-plus'

import MetricCard from '@/components/MetricCard.vue'
import AppIcon from '@/components/AppIcon.vue'
import TaskTable from '@/components/TaskTable.vue'
import SectionPanel from '@/components/SectionPanel.vue'
import StatusBadge from '@/components/StatusBadge.vue'
import { useAegisWorkspace } from '@/composables/useAegisWorkspace'
import {
  formatContractTypeLabel,
  formatDateTime,
  formatStageLabel,
  formatTaskNextStep,
  trimText,
} from '@/lib/format'

const workspace = useAegisWorkspace()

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

const knowledgeCount = computed(() => {
  const clauseCount = workspace.knowledgeSummary.value?.clause_count ?? 0
  const precedentCount = workspace.knowledgeSummary.value?.precedent_count ?? 0
  return clauseCount + precedentCount
})

async function handleResumeTask(taskID: string) {
  await workspace.openTaskDetail(taskID)
}
</script>

<template>
  <div class="space-y-6 animate-fade-in">
    <!-- Page header -->
    <div>
      <h2 class="text-xl font-bold tracking-[-0.03em] text-[var(--app-ink)]">工作总览</h2>
      <p class="mt-1 text-sm text-[var(--app-muted)]">实时查看系统关键指标和活跃状况。</p>
    </div>

    <!-- Metric Cards -->
    <section class="grid gap-4 md:grid-cols-2 xl:grid-cols-4 stagger-children">
      <MetricCard
        eyebrow="WORKSPACE"
        title="进行中的合同"
        :value="pendingCount"
        description="仍在整理重点或等待下一阶段的合同数量。"
        icon-name="data-line"
        tone="primary"
      />
      <MetricCard
        eyebrow="PRIORITY"
        title="待人工确认"
        :value="queueItems.length"
        description="需要尽快查看并确认处理意见的合同数量。"
        icon-name="warn-triangle"
        tone="danger"
      />
      <MetricCard
        eyebrow="DELIVERY"
        title="已完成"
        :value="completedCount"
        description="已经生成可交付结论的合同数量。"
        icon-name="finished"
        tone="success"
      />
      <MetricCard
        eyebrow="REFERENCE"
        title="知识条目"
        :value="workspace.hasAdminToken.value ? knowledgeCount : '--'"
        description="启用后台视图后，可查看当前知识库的条款和案例条目。"
        icon-name="reading"
        tone="warning"
      />
    </section>

    <div class="glass-card glass-card-glow p-5">
      <div class="flex items-center gap-3 mb-3">
        <div class="section-panel-accent" />
        <h3 class="text-sm font-semibold text-[var(--app-ink)]">当前下一步</h3>
      </div>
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
            ? `当前有 ${queueItems.length} 份合同等待处理结论。`
            : workspace.selectedRuntime.value
              ? formatTaskNextStep(workspace.selectedRuntime.value)
              : workspace.liveTaskCount.value > 0
                ? '页面会自动同步活动合同。'
                : '当前没有待跟进合同，可以提交新合同审查。'
        "
      />
    </div>

    <SectionPanel
      title="待处理队列"
      description="需要人工确认的合同一览。"
    >
      <template #actions>
        <span class="queue-label">
          <span class="text-[10px] font-semibold uppercase tracking-[0.2em] text-[var(--app-muted)]" style="font-family: 'Inter', sans-serif;">
            QUEUE
          </span>
          <span v-if="queueItems.length > 0" class="queue-label-count">{{ queueItems.length }}</span>
        </span>
      </template>

      <div
        v-if="workspace.loading.admin || workspace.loading.workspace"
        class="queue-preview-list queue-preview-grid"
      >
        <div
          v-for="row in 4"
          :key="row"
          class="queue-preview-item"
        >
          <div class="skeleton-block h-5 w-[46%]" />
          <div class="skeleton-block mt-3 h-4 w-[68%]" />
          <div class="skeleton-block mt-2 h-4 w-[54%]" />
        </div>
      </div>

      <div
        v-else-if="queueItems.length === 0"
        class="rounded-[var(--radius-lg)] border border-dashed border-[var(--app-line)] py-10"
      >
        <ElEmpty description="当前没有需要人工确认的合同。" :image-size="96" />
      </div>

      <div v-else class="queue-preview-list queue-preview-grid">
        <article
          v-for="item in queueItems.slice(0, 4)"
          :key="item.task_id"
          class="queue-preview-item"
        >
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div class="space-y-1">
              <button
                type="button"
                class="queue-preview-title"
                @click="workspace.openTaskDetail(item.task_id)"
              >
                {{ trimText(item.contract_name, '未命名合同') }}
              </button>
              <p class="text-xs text-[var(--app-muted)]">
                {{ formatContractTypeLabel(item.contract_type) }}
              </p>
            </div>
            <StatusBadge :status="item.status" />
          </div>

          <div class="queue-preview-meta">
            <span>当前阶段：{{ formatStageLabel(item.runtime?.current_stage ?? item.current_stage) }}</span>
            <span>最近更新：{{ formatDateTime(item.updated_at ?? item.runtime?.updated_at_unix) }}</span>
          </div>

          <p class="queue-preview-summary">
            {{ formatTaskNextStep(item.runtime ?? item) }}
          </p>

          <div class="flex flex-wrap items-center justify-between gap-3">
            <router-link
              :to="`/queue?task=${item.task_id}`"
              class="text-xs font-medium text-[var(--app-primary)] hover:text-[var(--app-primary-strong)] transition-colors"
              @click.prevent="workspace.openTaskDetail(item.task_id)"
            >
              查看详情
            </router-link>

            <ElButton
              type="warning"
              size="small"
              @click="handleResumeTask(item.task_id)"
            >
              继续处理
            </ElButton>
          </div>
        </article>
      </div>

      <div v-if="queueItems.length > 5" class="mt-4 flex justify-center">
        <router-link
          to="/queue"
          class="text-xs font-medium text-[var(--app-primary)] hover:text-[var(--app-primary-strong)] transition-colors"
        >
          <AppIcon name="warn-triangle" class="mr-1 h-3 w-3 inline" />
          查看全部 {{ queueItems.length }} 个待处理项
        </router-link>
      </div>
    </SectionPanel>

    <!-- Recent activity preview -->
    <SectionPanel
      title="最近动态"
      description="最近提交和更新的合同。"
    >
      <template #actions>
        <router-link
          to="/contracts"
          class="text-xs font-medium text-[var(--app-primary)] hover:text-[var(--app-primary-strong)] transition-colors"
        >
          查看全部 →
        </router-link>
      </template>

      <TaskTable
        :items="workspace.recentTasks.value.slice(0, 5)"
        :loading="workspace.loading.recent || workspace.loading.workspace"
        empty-description="暂无合同动态。"
        :on-open-task="workspace.openTaskDetail"
      />
    </SectionPanel>
  </div>
</template>

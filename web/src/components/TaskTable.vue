<script setup lang="ts">
import { ElButton, ElEmpty, ElTable, ElTableColumn, ElTag } from 'element-plus'
import {
  formatContractTypeLabel,
  formatDateTime,
  formatStageLabel,
  formatTaskNextStep,
  trimText,
} from '@/lib/format'
import type { ReviewTaskSummary } from '@/types/aegis'

const props = withDefaults(
  defineProps<{
    items: ReviewTaskSummary[]
    loading?: boolean
    emptyDescription?: string
    showResumeAction?: boolean
    onOpenTask?: (taskID: string) => void | Promise<void>
    onResumeTask?: (taskID: string) => void | Promise<void>
  }>(),
  {
    loading: false,
    emptyDescription: '暂时还没有可展示的合同记录。',
    showResumeAction: false,
    onOpenTask: undefined,
    onResumeTask: undefined,
  },
)

function statusTagType(status?: ReviewTaskSummary['status']) {
  switch (status) {
    case 'completed':
      return 'success'
    case 'awaiting_human_review':
      return 'warning'
    case 'failed':
      return 'danger'
    default:
      return 'info'
  }
}

function statusTagLabel(status?: ReviewTaskSummary['status']) {
  switch (status) {
    case 'completed':
      return '已完成'
    case 'awaiting_human_review':
      return '等待人工确认'
    case 'failed':
      return '处理未完成'
    default:
      return '审查中'
  }
}
</script>

<template>
  <div v-if="props.loading" class="space-y-3">
    <div v-for="row in 4" :key="row" class="rounded-[14px] border border-[var(--app-line)] p-4">
      <div class="skeleton-block h-5 w-[48%]" />
      <div class="mt-3 flex gap-3">
        <div class="skeleton-block h-4 w-[22%]" />
        <div class="skeleton-block h-4 w-[18%]" />
        <div class="skeleton-block h-4 w-[28%]" />
      </div>
    </div>
  </div>

  <div v-else-if="props.items.length === 0" class="rounded-[16px] border border-dashed border-[var(--app-line)] py-10">
    <ElEmpty :description="props.emptyDescription" :image-size="96" />
  </div>

  <ElTable
    v-else
    :data="props.items"
    border
    class="overflow-hidden rounded-[16px]"
    table-layout="auto"
  >
    <ElTableColumn label="合同" min-width="220">
      <template #default="{ row }">
        <a
          :href="`?task=${row.task_id}`"
          class="group flex w-full flex-col items-start gap-1 text-left"
          @click.prevent="props.onOpenTask?.(row.task_id)"
        >
          <span
            class="text-sm font-semibold text-[var(--app-ink)] transition group-hover:text-[var(--app-primary-strong)]"
          >
            {{ trimText(row.contract_name, '未命名合同') }}
          </span>
          <span class="text-xs text-[var(--app-muted)]">
            {{ formatContractTypeLabel(row.contract_type) }}
          </span>
        </a>
      </template>
    </ElTableColumn>

    <ElTableColumn label="状态" min-width="180">
      <template #default="{ row }">
        <div class="space-y-2">
          <ElTag :type="statusTagType(row.status)" :effect="row.status === 'pending' ? 'plain' : 'light'">
            {{ statusTagLabel(row.status) }}
          </ElTag>
          <p class="text-xs text-[var(--app-muted)]">
            {{ formatStageLabel(row.runtime?.current_stage ?? row.current_stage) }}
          </p>
          <p class="text-xs text-[var(--app-muted)]">
            {{ formatTaskNextStep(row.runtime ?? row) }}
          </p>
        </div>
      </template>
    </ElTableColumn>

    <ElTableColumn label="重点程度" min-width="180">
      <template #default="{ row }">
        <div class="flex flex-wrap gap-2 text-xs">
          <ElTag type="danger" effect="light">优先 {{ row.high_risk_count ?? 0 }}</ElTag>
          <ElTag type="warning" effect="light">关注 {{ row.medium_risk_count ?? 0 }}</ElTag>
          <ElTag effect="plain">提示 {{ row.low_risk_count ?? 0 }}</ElTag>
        </div>
      </template>
    </ElTableColumn>

    <ElTableColumn label="最近更新" min-width="140">
      <template #default="{ row }">
        <span class="text-sm text-[var(--app-muted-strong)]">
          {{ formatDateTime(row.updated_at ?? row.runtime?.updated_at_unix) }}
        </span>
      </template>
    </ElTableColumn>

    <ElTableColumn label="操作" min-width="180" align="right">
      <template #default="{ row }">
        <div class="flex flex-wrap justify-end gap-2">
          <ElButton link type="primary" @click.stop="props.onOpenTask?.(row.task_id)">
            查看详情
          </ElButton>
          <ElButton
            v-if="props.showResumeAction && row.status === 'awaiting_human_review'"
            type="warning"
            @click.stop="props.onResumeTask?.(row.task_id)"
          >
            继续处理
          </ElButton>
        </div>
      </template>
    </ElTableColumn>
  </ElTable>
</template>

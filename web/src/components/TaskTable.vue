<script setup lang="ts">
import { ArrowRight, EditPen } from '@element-plus/icons-vue'

import {
  formatContractTypeLabel,
  formatDateTime,
  formatStageLabel,
  trimText,
} from '@/lib/format'
import type { ReviewTaskSummary } from '@/types/aegis'

import StatusBadge from './StatusBadge.vue'

const props = withDefaults(
  defineProps<{
    items: ReviewTaskSummary[]
    loading?: boolean
    emptyDescription?: string
    showResumeAction?: boolean
  }>(),
  {
    loading: false,
    emptyDescription: '暂时还没有可展示的合同记录。',
    showResumeAction: false,
  },
)

const emit = defineEmits<{
  select: [taskID: string]
  resume: [taskID: string]
}>()

function handleRowClick(row: ReviewTaskSummary) {
  emit('select', row.task_id)
}
</script>

<template>
  <div v-if="props.loading" class="space-y-3">
    <el-skeleton v-for="row in 4" :key="row" animated>
      <template #template>
        <div class="rounded-3xl border border-[var(--app-line)] p-4">
          <el-skeleton-item variant="h3" style="width: 48%" />
          <div class="mt-3 flex gap-3">
            <el-skeleton-item variant="text" style="width: 22%" />
            <el-skeleton-item variant="text" style="width: 18%" />
            <el-skeleton-item variant="text" style="width: 28%" />
          </div>
        </div>
      </template>
    </el-skeleton>
  </div>

  <div v-else-if="props.items.length === 0" class="rounded-[28px] border border-dashed border-[var(--app-line)] py-10">
    <el-empty :description="props.emptyDescription" />
  </div>

  <div v-else class="overflow-hidden rounded-[28px] border border-[var(--app-line)]">
    <el-table
      :data="props.items"
      row-key="task_id"
      empty-text="暂无合同"
      @row-click="handleRowClick"
    >
      <el-table-column label="合同" min-width="280">
        <template #default="{ row }">
          <button
            class="group flex w-full flex-col items-start gap-1 text-left"
            type="button"
            @click.stop="emit('select', row.task_id)"
          >
            <span
              class="text-sm font-semibold text-[var(--app-ink)] transition group-hover:text-[var(--app-primary-strong)]"
            >
              {{ trimText(row.contract_name, '未命名合同') }}
            </span>
            <span class="text-xs text-[var(--app-muted)]">
              {{ formatContractTypeLabel(row.contract_type) }}
            </span>
          </button>
        </template>
      </el-table-column>

      <el-table-column label="状态" width="170">
        <template #default="{ row }">
          <div class="space-y-2">
            <StatusBadge :status="row.status" />
            <p class="text-xs text-[var(--app-muted)]">
              {{ formatStageLabel(row.runtime?.current_stage ?? row.current_stage) }}
            </p>
          </div>
        </template>
      </el-table-column>

      <el-table-column label="重点程度" width="190">
        <template #default="{ row }">
          <div class="flex flex-wrap gap-2 text-xs">
            <span class="risk-pill risk-pill-danger">优先 {{ row.high_risk_count ?? 0 }}</span>
            <span class="risk-pill risk-pill-warning">关注 {{ row.medium_risk_count ?? 0 }}</span>
            <span class="risk-pill risk-pill-neutral">提示 {{ row.low_risk_count ?? 0 }}</span>
          </div>
        </template>
      </el-table-column>

      <el-table-column label="最近更新" width="150">
        <template #default="{ row }">
          <span class="text-sm text-[var(--app-muted-strong)]">
            {{ formatDateTime(row.updated_at ?? row.runtime?.updated_at_unix) }}
          </span>
        </template>
      </el-table-column>

      <el-table-column label="操作" width="190" align="right">
        <template #default="{ row }">
          <div class="flex justify-end gap-2">
            <el-button link type="primary" @click.stop="emit('select', row.task_id)">
              <el-icon class="mr-1"><ArrowRight /></el-icon>
              查看详情
            </el-button>
            <el-button
              v-if="props.showResumeAction && row.status === 'awaiting_human_review'"
              plain
              type="warning"
              @click.stop="emit('resume', row.task_id)"
            >
              <el-icon class="mr-1"><EditPen /></el-icon>
              继续处理
            </el-button>
          </div>
        </template>
      </el-table-column>
    </el-table>
  </div>
</template>

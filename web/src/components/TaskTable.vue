<script setup lang="ts">
import { ElButton, ElEmpty, ElTable, ElTableColumn, ElTag } from "element-plus";
import {
  formatArbitrationFeedbackLabel,
  formatContractTypeLabel,
  formatDateTime,
  formatStageLabel,
  trimText,
} from "@/lib/format";
import type { ReviewTaskSummary } from "@/types/aegis";

import StatusBadge from "./StatusBadge.vue";

const props = withDefaults(
  defineProps<{
    items: ReviewTaskSummary[];
    loading?: boolean;
    emptyDescription?: string;
    showResumeAction?: boolean;
    onOpenTask?: (taskID: string) => void | Promise<void>;
    onResumeTask?: (taskID: string) => void | Promise<void>;
  }>(),
  {
    loading: false,
    emptyDescription: "当前没有合同记录。",
    showResumeAction: false,
    onOpenTask: undefined,
    onResumeTask: undefined,
  },
);
</script>

<template>
  <div v-if="props.loading" class="space-y-3">
    <div
      v-for="row in 4"
      :key="row"
      class="rounded-[var(--radius-lg)] border border-[var(--app-line)] p-4"
    >
      <div class="skeleton-block h-5 w-[48%]" />
      <div class="mt-3 flex gap-3">
        <div class="skeleton-block h-4 w-[22%]" />
        <div class="skeleton-block h-4 w-[18%]" />
        <div class="skeleton-block h-4 w-[28%]" />
      </div>
    </div>
  </div>

  <div
    v-else-if="props.items.length === 0"
    class="rounded-[var(--radius-xl)] border border-dashed border-[var(--app-line)] py-10"
  >
    <ElEmpty :description="props.emptyDescription" :image-size="96" />
  </div>

  <ElTable
    v-else
    :data="props.items"
    class="task-table overflow-hidden rounded-[var(--radius-lg)]"
    :border="false"
    table-layout="fixed"
    row-class-name="dark-table-row"
  >
    <ElTableColumn label="合同" min-width="200">
      <template #default="{ row }">
        <a
          :href="`?task=${row.task_id}`"
          class="group flex w-full flex-col items-start gap-1.5 text-left"
          @click.prevent="props.onOpenTask?.(row.task_id)"
        >
          <span
            class="text-sm font-semibold text-[var(--app-ink)] transition group-hover:text-[var(--app-primary-strong)]"
          >
            {{ trimText(row.contract_name, "未命名合同") }}
          </span>
          <span class="text-xs text-[var(--app-muted)]">
            {{ formatContractTypeLabel(row.contract_type) }}
          </span>
          <span v-if="row.project_name" class="text-xs text-[var(--app-muted)]">
            {{ row.project_name }}
          </span>
          <span
            v-if="row.arbitration_summary"
            class="text-xs text-[var(--app-primary-strong)]"
          >
            仲裁：{{ trimText(row.arbitration_summary) }}
          </span>
        </a>
      </template>
    </ElTableColumn>

    <ElTableColumn label="状态" min-width="160">
      <template #default="{ row }">
        <div class="space-y-1.5">
          <div class="flex flex-wrap items-center gap-2">
            <StatusBadge :status="row.status" />
            <ElTag
              v-if="row.arbitration_applied"
              type="success"
              effect="light"
              size="small"
            >
              仲裁
            </ElTag>
            <ElTag
              v-if="row.arbitration_feedback"
              :type="
                row.arbitration_feedback === 'wrong'
                  ? 'danger'
                  : row.arbitration_feedback === 'insufficient'
                    ? 'warning'
                    : 'info'
              "
              effect="light"
              size="small"
            >
              {{ formatArbitrationFeedbackLabel(row.arbitration_feedback) }}
            </ElTag>
          </div>
          <p class="text-xs text-[var(--app-muted)]">
            {{
              formatStageLabel(row.runtime?.current_stage ?? row.current_stage)
            }}
          </p>
        </div>
      </template>
    </ElTableColumn>

    <ElTableColumn label="重点" min-width="160">
      <template #default="{ row }">
        <div class="flex flex-wrap gap-1 text-xs">
          <ElTag type="danger" effect="light" size="small"
            >优先 {{ row.high_risk_count ?? 0 }}</ElTag
          >
          <ElTag type="warning" effect="light" size="small"
            >关注 {{ row.medium_risk_count ?? 0 }}</ElTag
          >
        </div>
      </template>
    </ElTableColumn>

    <ElTableColumn label="更新" min-width="120">
      <template #default="{ row }">
        <span class="text-sm text-[var(--app-muted-strong)]">
          {{ formatDateTime(row.updated_at ?? row.runtime?.updated_at_unix) }}
        </span>
      </template>
    </ElTableColumn>

    <ElTableColumn label="操作" min-width="160" align="right">
      <template #default="{ row }">
        <div class="flex flex-wrap justify-end gap-2">
          <ElButton
            link
            type="primary"
            size="small"
            @click.stop="props.onOpenTask?.(row.task_id)"
          >
            查看
          </ElButton>
          <ElButton
            v-if="
              props.showResumeAction && row.status === 'awaiting_human_review'
            "
            type="warning"
            size="small"
            @click.stop="props.onResumeTask?.(row.task_id)"
          >
            处理
          </ElButton>
        </div>
      </template>
    </ElTableColumn>
  </ElTable>
</template>

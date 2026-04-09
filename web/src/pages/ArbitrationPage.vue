<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { ElButton, ElEmpty, ElOption, ElSelect, ElTag } from "element-plus";

import SectionPanel from "@/components/SectionPanel.vue";
import TaskTable from "@/components/TaskTable.vue";
import { useAegisWorkspace } from "@/composables/useAegisWorkspace";
import { formatArbitrationFeedbackLabel, trimText } from "@/lib/format";
import {
  prioritizeReviewAttention,
  reviewAttentionLabel,
} from "@/lib/reviewPriority";
import type { ArbitrationFeedback, TaskStatus } from "@/types/aegis";

const workspace = useAegisWorkspace();
const statusFilter = ref<TaskStatus | undefined>(
  workspace.arbitrationFilters.status,
);
const feedbackFilter = ref<ArbitrationFeedback | undefined>(
  workspace.arbitrationFilters.feedback,
);

const arbitrationStatusOptions = [
  { label: "待处理", value: "awaiting_human_review" },
  { label: "处理中", value: "pending" },
  { label: "已完成", value: "completed" },
  { label: "未完成", value: "failed" },
] as const;

const arbitrationFeedbackOptions = [
  { label: "基本准确", value: "correct" },
  { label: "信息不足", value: "insufficient" },
  { label: "判断有误", value: "wrong" },
] as const;

const arbitrationMetrics = computed(
  () => workspace.overview.value?.automation_counts,
);
const prioritizedArbitrationItems = computed(() =>
  prioritizeReviewAttention(workspace.arbitrationItems.value),
);
const primaryArbitrationItem = computed(
  () => prioritizedArbitrationItems.value[0] ?? null,
);
const pendingArbitrationCount = computed(
  () =>
    workspace.arbitrationItems.value.filter(
      (item) => item.status === "awaiting_human_review",
    ).length,
);
const attentionArbitrationCount = computed(
  () =>
    workspace.arbitrationItems.value.filter(
      (item) =>
        item.arbitration_feedback === "wrong" ||
        item.arbitration_feedback === "insufficient",
    ).length,
);
const reasonGroups = computed(() => {
  const groups = new Map<string, typeof workspace.arbitrationItems.value>();
  for (const item of prioritizedArbitrationItems.value) {
    const reason = item.arbitration_reasons?.[0] || "其他仲裁问题";
    if (!groups.has(reason)) {
      groups.set(reason, []);
    }
    groups.get(reason)?.push(item);
  }

  return Array.from(groups.entries()).map(([reason, items]) => ({
    reason,
    items,
    primaryItem: items[0] ?? null,
    pendingItem:
      items.find((item) => item.status === "awaiting_human_review") ?? null,
  }));
});

watch(
  [statusFilter, feedbackFilter],
  ([nextStatus, nextFeedback], previous) => {
    const [previousStatus, previousFeedback] = previous;
    if (nextStatus !== previousStatus || nextFeedback !== previousFeedback) {
      void workspace.loadArbitrationList({
        status: nextStatus,
        feedback: nextFeedback,
      });
    }
  },
);

onMounted(() => {
  void workspace.loadArbitrationList({
    status: statusFilter.value,
    feedback: feedbackFilter.value,
  });
});

async function openArbitrationTask(taskID?: string) {
  if (!taskID) {
    return;
  }
  await workspace.openTaskDetail(taskID);
}
</script>

<template>
  <div class="app-page">
    <div class="app-page-header-row">
      <div class="app-page-header">
        <h2 class="app-page-title">仲裁工作台</h2>
        <p class="app-page-copy">集中查看触发过二次仲裁的合同和仲裁结果。</p>
      </div>
    </div>

    <SectionPanel title="概况" description="查看仲裁覆盖与后续去向。">
      <div class="grid gap-3 md:grid-cols-3 xl:grid-cols-6">
        <div class="delivery-meta-card">
          <p class="delivery-meta-label">仲裁命中</p>
          <p class="delivery-meta-value">
            {{ arbitrationMetrics?.arbitration_applied ?? 0 }}
          </p>
        </div>
        <div class="delivery-meta-card">
          <p class="delivery-meta-label">仲裁命中率</p>
          <p class="delivery-meta-value">
            {{ Math.round((arbitrationMetrics?.arbitration_rate ?? 0) * 100) }}%
          </p>
        </div>
        <div class="delivery-meta-card">
          <p class="delivery-meta-label">仲裁后升级率</p>
          <p class="delivery-meta-value">
            {{
              Math.round(
                (arbitrationMetrics?.arbitrated_escalation_rate ?? 0) * 100,
              )
            }}%
          </p>
        </div>
        <div class="delivery-meta-card">
          <p class="delivery-meta-label">基本准确</p>
          <p class="delivery-meta-value">
            {{ arbitrationMetrics?.arbitration_correct ?? 0 }}
          </p>
        </div>
        <div class="delivery-meta-card">
          <p class="delivery-meta-label">信息不足</p>
          <p class="delivery-meta-value">
            {{ arbitrationMetrics?.arbitration_insufficient ?? 0 }}
          </p>
        </div>
        <div class="delivery-meta-card">
          <p class="delivery-meta-label">判断有误</p>
          <p class="delivery-meta-value">
            {{ arbitrationMetrics?.arbitration_wrong ?? 0 }}
          </p>
        </div>
      </div>

      <div
        v-if="primaryArbitrationItem"
        class="mt-4 rounded-[var(--radius-lg)] border border-[var(--app-line)] bg-[var(--app-panel)] px-4 py-4"
      >
        <div class="flex flex-wrap items-center gap-2">
          <ElTag
            :type="
              primaryArbitrationItem.arbitration_feedback === 'wrong'
                ? 'danger'
                : primaryArbitrationItem.arbitration_feedback === 'insufficient'
                  ? 'warning'
                  : 'success'
            "
            effect="light"
            size="small"
          >
            {{ reviewAttentionLabel(primaryArbitrationItem) }}
          </ElTag>
          <ElTag
            v-if="primaryArbitrationItem.status === 'awaiting_human_review'"
            type="warning"
            effect="light"
            size="small"
          >
            待处理
          </ElTag>
          <ElTag
            v-if="primaryArbitrationItem.arbitration_feedback"
            :type="
              primaryArbitrationItem.arbitration_feedback === 'wrong'
                ? 'danger'
                : primaryArbitrationItem.arbitration_feedback === 'insufficient'
                  ? 'warning'
                  : 'info'
            "
            effect="light"
            size="small"
          >
            {{
              formatArbitrationFeedbackLabel(
                primaryArbitrationItem.arbitration_feedback,
              )
            }}
          </ElTag>
        </div>
        <h3 class="app-block-title mt-3">
          {{ trimText(primaryArbitrationItem.contract_name, "未命名合同") }}
        </h3>
        <p class="mt-2 text-sm leading-7 text-[var(--app-primary-strong)]">
          {{
            trimText(
              primaryArbitrationItem.arbitration_summary,
              "当前没有仲裁摘要。",
            )
          }}
        </p>
        <p class="mt-2 text-xs text-[var(--app-muted)]">
          当前待处理仲裁任务 {{ pendingArbitrationCount }} 项，优先复核
          {{ attentionArbitrationCount }} 项。
        </p>
      </div>
    </SectionPanel>

    <SectionPanel
      title="仲裁任务"
      description="按仲裁原因分组查看已触发仲裁的合同，默认优先展示需要纠偏或补充的任务。"
    >
      <template #actions>
        <div class="flex w-full flex-col gap-2 md:w-auto md:flex-row">
          <ElSelect
            v-model="statusFilter"
            clearable
            placeholder="全部状态"
            size="small"
            class="!w-full md:!w-[150px]"
            data-testid="arbitration-status-filter"
          >
            <ElOption
              v-for="option in arbitrationStatusOptions"
              :key="option.value"
              :label="option.label"
              :value="option.value"
            />
          </ElSelect>
          <ElSelect
            v-model="feedbackFilter"
            clearable
            placeholder="全部反馈"
            size="small"
            class="!w-full md:!w-[150px]"
            data-testid="arbitration-feedback-filter"
          >
            <ElOption
              v-for="option in arbitrationFeedbackOptions"
              :key="option.value"
              :label="option.label"
              :value="option.value"
            />
          </ElSelect>
        </div>
      </template>

      <div
        v-if="workspace.arbitrationItems.value.length === 0"
        class="rounded-[var(--radius-xl)] border border-dashed border-[var(--app-line)] py-10"
      >
        <ElEmpty description="当前没有触发仲裁的合同。" :image-size="80" />
      </div>

      <div v-else class="space-y-5">
        <section
          v-for="group in reasonGroups"
          :key="group.reason"
          class="space-y-3"
        >
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div class="flex flex-wrap items-center gap-2">
              <ElTag type="success" effect="light" size="small">
                {{ group.reason }}
              </ElTag>
              <span class="text-sm text-[var(--app-muted)]">
                {{ group.items.length }} 份合同
              </span>
            </div>
            <div class="flex flex-wrap gap-2">
              <ElButton
                v-if="group.pendingItem"
                type="warning"
                size="small"
                @click="openArbitrationTask(group.pendingItem.task_id)"
              >
                处理本组待处理
              </ElButton>
              <ElButton
                v-if="group.primaryItem"
                size="small"
                @click="openArbitrationTask(group.primaryItem.task_id)"
              >
                打开本组优先项
              </ElButton>
            </div>
          </div>

          <TaskTable
            :items="group.items"
            :loading="
              workspace.loading.arbitrationList || workspace.loading.workspace
            "
            empty-description="当前没有触发仲裁的合同。"
            :on-open-task="workspace.openTaskDetail"
          />
        </section>
      </div>
    </SectionPanel>
  </div>
</template>

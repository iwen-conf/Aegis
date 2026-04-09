<script setup lang="ts">
import { computed, ref } from "vue";
import { ElAlert } from "element-plus";

import SectionPanel from "@/components/SectionPanel.vue";
import TaskTable from "@/components/TaskTable.vue";
import { useAegisWorkspace } from "@/composables/useAegisWorkspace";
import { prioritizeReviewAttention } from "@/lib/reviewPriority";

const workspace = useAegisWorkspace();
const arbitrationOnly = ref(false);

const queueItems = computed(() => {
  const items =
    workspace.overview?.value?.human_review_queue ??
    workspace.recentTasks.value.filter(
      (item) => item.status === "awaiting_human_review",
    );

  const filteredItems = arbitrationOnly.value
    ? items.filter((item) => item.arbitration_applied)
    : items;

  return prioritizeReviewAttention(filteredItems);
});

const queueDescription = computed(() => {
  const primaryItem = queueItems.value[0];
  if (!primaryItem) {
    return "这里集中处理待处理合同。";
  }

  if (primaryItem.arbitration_feedback === "wrong") {
    return "优先处理需要纠正仲裁判断的合同。";
  }

  if (primaryItem.arbitration_feedback === "insufficient") {
    return "优先补充仲裁信息不足的合同。";
  }

  return "这里集中处理待处理合同。";
});

async function handleResumeTask(taskID: string) {
  await workspace.openTaskDetail(taskID);
}
</script>

<template>
  <div class="app-page">
    <div class="app-page-header">
      <h2 class="app-page-title">待处理合同</h2>
      <p class="app-page-copy">
        {{ queueDescription }}
      </p>
    </div>

    <SectionPanel title="队列" description="按顺序处理当前队列。">
      <template #actions>
        <ElAlert
          v-if="arbitrationOnly && queueItems.length === 0"
          type="info"
          title="当前没有触发仲裁的待处理合同。"
          :closable="false"
          show-icon
        />
        <button
          type="button"
          class="provider-picker-option"
          :class="{ 'provider-picker-option-active': arbitrationOnly }"
          data-testid="queue-arbitration-filter"
          @click="arbitrationOnly = !arbitrationOnly"
        >
          仅看仲裁
        </button>
        <span class="queue-label">
          <span
            class="text-[10px] font-semibold uppercase tracking-[0.2em] text-[var(--app-muted)]"
            style="font-family: &quot;Inter&quot;, sans-serif"
          >
            QUEUE
          </span>
          <span
            v-if="queueItems.length > 0"
            data-testid="queue-page-count"
            class="queue-label-count"
          >
            {{ queueItems.length }}
          </span>
        </span>
      </template>

      <ElAlert
        v-if="!workspace.hasAdminToken.value"
        class="mb-4"
        type="info"
        title="填写访问口令后可查看完整队列。"
        :closable="false"
        show-icon
      />

      <TaskTable
        :items="queueItems"
        :loading="workspace.loading.admin || workspace.loading.workspace"
        empty-description="当前没有待处理合同。"
        :show-resume-action="true"
        :on-open-task="workspace.openTaskDetail"
        :on-resume-task="handleResumeTask"
      />
    </SectionPanel>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { ElAlert } from 'element-plus'

import SectionPanel from '@/components/SectionPanel.vue'
import TaskTable from '@/components/TaskTable.vue'
import { useAegisWorkspace } from '@/composables/useAegisWorkspace'

const workspace = useAegisWorkspace()

const queueItems = computed(
  () =>
    workspace.overview?.value?.human_review_queue ??
    workspace.recentTasks.value.filter((item) => item.status === 'awaiting_human_review'),
)

async function handleResumeTask(taskID: string) {
  await workspace.openTaskDetail(taskID)
}
</script>

<template>
  <div class="app-page">
    <div class="app-page-header">
      <h2 class="app-page-title">待处理合同</h2>
      <p class="app-page-copy">
        这里集中处理待处理合同。
      </p>
    </div>

    <SectionPanel
      title="队列"
      description="按顺序处理当前队列。"
    >
      <template #actions>
        <span class="queue-label">
          <span class="text-[10px] font-semibold uppercase tracking-[0.2em] text-[var(--app-muted)]" style="font-family: 'Inter', sans-serif;">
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

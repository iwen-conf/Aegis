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
  <div class="space-y-6 animate-fade-in">
    <!-- Page header -->
    <div>
      <h2 class="text-xl font-bold tracking-[-0.03em] text-[var(--app-ink)]">待处理合同</h2>
      <p class="mt-1 text-sm text-[var(--app-muted)]">
        需要人工确认的合同，方便快速进入处理动作。
      </p>
    </div>

    <SectionPanel
      title="审查队列"
      description="系统已完成初步分析，等待您的最终确认。"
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
        title="当前仅显示你现有访问权限可见的待处理项。填写访问口令后，可查看完整待处理队列。"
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
  </div>
</template>

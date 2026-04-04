<script setup lang="ts">
import {
  ElButton,
  ElInput,
  ElOption,
  ElSelect,
} from 'element-plus'

import AppIcon from '@/components/AppIcon.vue'
import SectionPanel from '@/components/SectionPanel.vue'
import TaskTable from '@/components/TaskTable.vue'
import { useAegisWorkspace } from '@/composables/useAegisWorkspace'

const workspace = useAegisWorkspace()

const reviewStatusOptions = [
  { label: '审查中', value: 'pending' },
  { label: '等待人工确认', value: 'awaiting_human_review' },
  { label: '已完成', value: 'completed' },
  { label: '处理未完成', value: 'failed' },
] as const
</script>

<template>
  <div class="space-y-6 animate-fade-in">
    <!-- Page header -->
    <div class="flex flex-wrap items-end justify-between gap-4">
      <div>
        <h2 class="text-xl font-bold tracking-[-0.03em] text-[var(--app-ink)]">合同列表</h2>
        <p class="mt-1 text-sm text-[var(--app-muted)]">
          集中查看所有合同的当前状态、重点程度和最近更新时间。
        </p>
      </div>

      <router-link
        to="/submit"
        class="inline-flex items-center gap-2 rounded-[var(--radius-md)] bg-gradient-to-r from-[var(--app-primary)] to-[#8b5cf6] px-4 py-2 text-sm font-medium text-white shadow-sm transition-all hover:shadow-lg hover:opacity-90"
      >
        <AppIcon name="upload" class="h-4 w-4" />
        提交新合同
      </router-link>
    </div>

    <SectionPanel
      title="全部合同"
      description="支持按名称搜索和按状态筛选。"
    >
      <template #actions>
        <ElInput
          v-model="workspace.reviewFilters.q"
          placeholder="搜索合同名称"
          :clearable="true"
          size="small"
          class="!w-full md:!w-[200px]"
          @keyup.enter="workspace.loadHealthAndRecentTasks"
        >
          <template #prefix>
            <AppIcon name="search" class="h-3.5 w-3.5" />
          </template>
        </ElInput>
        <ElSelect
          v-model="workspace.reviewFilters.status"
          :clearable="true"
          placeholder="全部状态"
          size="small"
          class="!w-full md:!w-[150px]"
        >
          <ElOption
            v-for="option in reviewStatusOptions"
            :key="option.value"
            :label="option.label"
            :value="option.value"
          />
        </ElSelect>
        <ElButton size="small" @click="workspace.loadHealthAndRecentTasks">
          <AppIcon name="refresh" class="mr-1 h-3 w-3" />
          刷新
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
</template>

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
  { label: '处理中', value: 'pending' },
  { label: '待处理', value: 'awaiting_human_review' },
  { label: '已完成', value: 'completed' },
  { label: '未完成', value: 'failed' },
] as const
</script>

<template>
  <div class="app-page">
    <div class="app-page-header-row">
      <div class="app-page-header">
        <h2 class="app-page-title">合同列表</h2>
        <p class="app-page-copy">
          查看合同状态和最近更新。
        </p>
      </div>

      <router-link
        to="/submit"
        class="app-action-secondary"
      >
        <AppIcon name="upload" class="h-4 w-4" />
        提交合同
      </router-link>
    </div>

    <SectionPanel
      title="合同"
      description="按名称或状态筛选。"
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
        empty-description="当前没有合同记录。"
        :on-open-task="workspace.openTaskDetail"
      />
    </SectionPanel>
  </div>
</template>

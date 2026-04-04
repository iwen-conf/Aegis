<script setup lang="ts">
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import {
  ElButton,
  ElInput,
  ElPopover,
} from 'element-plus'

import AppIcon from '@/components/AppIcon.vue'
import { useAegisWorkspace } from '@/composables/useAegisWorkspace'
import { formatDateTime } from '@/lib/format'

const workspace = useAegisWorkspace()
const route = useRoute()

const TaskDetailDrawer = defineAsyncComponent({
  loader: () => import('@/components/TaskDetailDrawer.vue'),
  suspensible: false,
})

/* ─── Sidebar navigation ─── */
const sidebarItems = [
  { routeName: 'dashboard', icon: 'house' as const, label: '概览' },
  { routeName: 'submit', icon: 'upload' as const, label: '提交合同' },
  { routeName: 'contracts', icon: 'document' as const, label: '合同列表' },
  { routeName: 'queue', icon: 'warn-triangle' as const, label: '待处理' },
  { routeName: 'knowledge', icon: 'reading' as const, label: '知识库' },
]

const queueCount = computed(
  () =>
    workspace.overview?.value?.human_review_queue?.length ??
    workspace.recentTasks.value.filter((item) => item.status === 'awaiting_human_review').length,
)

/* ─── Task detail deep-link ─── */
function parseTaskLocation(): string | null {
  if (typeof window === 'undefined') return null
  const url = new URL(window.location.href)
  const taskID = url.searchParams.get('task')?.trim()
  if (taskID) return taskID
  const hash = url.hash.startsWith('#') ? url.hash.slice(1) : url.hash
  if (hash.startsWith('task/')) return hash.slice('task/'.length).trim() || null
  return null
}

async function syncDrawerWithLocation() {
  if (typeof window === 'undefined') return
  const taskID = parseTaskLocation()
  if (!taskID) {
    workspace.closeTaskDetail()
    return
  }
  if (workspace.selectedTask.value?.task_id === taskID && workspace.detailOpen.value) return
  await workspace.openTaskDetail(taskID, { syncHash: false })
}

function handleVisibilityChange() {
  if (typeof document === 'undefined' || document.visibilityState !== 'visible') return
  void workspace.refreshLiveWorkspace()
}

let liveRefreshTimer: number | null = null

onMounted(() => {
  void workspace.refreshWorkspace()
  void syncDrawerWithLocation()

  if (typeof window !== 'undefined') {
    liveRefreshTimer = window.setInterval(() => {
      if (document.visibilityState === 'visible') {
        void workspace.refreshLiveWorkspace()
      }
    }, 8000)
  }

  window.addEventListener('hashchange', syncDrawerWithLocation)
  window.addEventListener('popstate', syncDrawerWithLocation)
  document.addEventListener('visibilitychange', handleVisibilityChange)
})

onBeforeUnmount(() => {
  if (liveRefreshTimer !== null && typeof window !== 'undefined') {
    window.clearInterval(liveRefreshTimer)
    liveRefreshTimer = null
  }

  window.removeEventListener('hashchange', syncDrawerWithLocation)
  window.removeEventListener('popstate', syncDrawerWithLocation)
  document.removeEventListener('visibilitychange', handleVisibilityChange)
})
</script>

<template>
  <div class="app-layout">
    <!-- Background glows -->
    <div class="bg-glow">
      <div class="bg-glow-orb bg-glow-orb-1" />
      <div class="bg-glow-orb bg-glow-orb-2" />
      <div class="bg-glow-orb bg-glow-orb-3" />
      <div class="bg-grid" />
    </div>

    <!-- Sidebar -->
    <nav class="app-sidebar">
      <router-link to="/" class="app-sidebar-logo">
        Æ
      </router-link>

      <div class="app-sidebar-nav">
        <router-link
          v-for="item in sidebarItems"
          :key="item.routeName"
          :to="{ name: item.routeName }"
          class="app-sidebar-item"
          :class="{ 'app-sidebar-item-active': route.name === item.routeName }"
        >
          <AppIcon :name="item.icon" class="h-5 w-5" />
          <span class="app-sidebar-tooltip">{{ item.label }}</span>

          <!-- Queue badge -->
          <span
            v-if="item.routeName === 'queue' && queueCount > 0"
            class="absolute -top-1 -right-1 flex h-[18px] min-w-[18px] items-center justify-center rounded-full bg-[var(--app-danger)] px-1 text-[10px] font-bold text-white"
            style="font-family: 'Inter', sans-serif;"
          >
            {{ queueCount > 9 ? '9+' : queueCount }}
          </span>
        </router-link>
      </div>

      <div class="app-sidebar-divider" />

      <ElPopover
        placement="right-start"
        :width="420"
        trigger="click"
      >
        <template #reference>
          <button type="button" class="app-sidebar-item">
            <AppIcon name="setting" class="h-5 w-5" />
            <span class="app-sidebar-tooltip">连接设置</span>
          </button>
        </template>

        <div class="space-y-4">
          <h3 class="text-sm font-semibold text-[var(--app-ink)]">连接与权限</h3>

          <div class="space-y-3">
            <label class="space-y-1.5">
              <span class="field-label">服务地址</span>
              <ElInput
                v-model="workspace.baseUrl.value"
                placeholder="默认通过本地代理 http://127.0.0.1:8080"
                size="small"
              />
            </label>

            <label class="space-y-1.5">
              <span class="field-label">访问口令</span>
              <ElInput
                v-model="workspace.adminToken.value"
                type="password"
                placeholder="填写后访问受保护的后台接口"
                size="small"
              />
            </label>
          </div>

          <div class="flex items-center justify-between gap-3">
            <p class="text-xs text-[var(--app-muted)]">
              未填口令时使用本地演示模式。
            </p>
            <div class="flex gap-2">
              <ElButton size="small" @click="workspace.refreshWorkspace">
                <AppIcon name="refresh" class="mr-1 h-3 w-3" />
                重新加载
              </ElButton>
              <ElButton type="primary" size="small" @click="workspace.saveConnection">
                保存
              </ElButton>
            </div>
          </div>
        </div>
      </ElPopover>
    </nav>

    <!-- Main content -->
    <div class="app-main">
      <!-- Topbar -->
      <header class="app-topbar">
        <div class="app-topbar-title">
          <h1 class="text-lg font-semibold tracking-[-0.03em] text-[var(--app-ink)]">
            合同审查工作台
          </h1>
          <div class="app-topbar-status">
            <span
              class="status-dot"
              :class="workspace.health.value?.status === 'ok' ? 'status-dot-ok' : 'status-dot-pending'"
            />
            <span :class="workspace.health.value?.status === 'ok' ? 'text-[var(--app-success)]' : 'text-[var(--app-warning)]'">
              {{ workspace.health.value?.status === 'ok' ? '已连接' : '等待连接' }}
            </span>
          </div>
        </div>

        <div class="flex items-center gap-3">
          <span v-if="workspace.lastRefreshAt.value" class="text-xs text-[var(--app-muted)]">
            最近刷新 {{ formatDateTime(workspace.lastRefreshAt.value.toISOString()) }}
          </span>
          <ElButton size="small" @click="workspace.refreshWorkspace">
            <AppIcon name="refresh" class="mr-1 h-3 w-3" />
            刷新
          </ElButton>
        </div>
      </header>

      <div class="app-content">
        <router-view />
      </div>
    </div>

    <TaskDetailDrawer
      v-if="workspace.detailOpen.value || workspace.loading.detail"
      :workspace="workspace"
    />
  </div>
</template>

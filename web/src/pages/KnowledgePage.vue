<script setup lang="ts">
import {
  ElAlert,
  ElButton,
  ElEmpty,
  ElInput,
  ElOption,
  ElSelect,
  ElTag,
} from 'element-plus'

import AppIcon from '@/components/AppIcon.vue'
import SectionPanel from '@/components/SectionPanel.vue'
import { useAegisWorkspace } from '@/composables/useAegisWorkspace'
import {
  formatAgentLabel,
  formatKnowledgeCategoryLabel,
  trimText,
} from '@/lib/format'

const workspace = useAegisWorkspace()

const knowledgeCategoryOptions = [
  { label: '条款参考', value: 'clause' },
  { label: '案例参考', value: 'precedent' },
] as const
</script>

<template>
  <div class="space-y-6 animate-fade-in">
    <!-- Page header -->
    <div>
      <h2 class="text-xl font-bold tracking-[-0.03em] text-[var(--app-ink)]">知识库</h2>
      <p class="mt-1 text-sm text-[var(--app-muted)]">
        查看常用条款和案例参考，支持按分类和关键词检索。
      </p>
    </div>

    <!-- Knowledge summary -->
    <div
      v-if="workspace.hasAdminToken.value"
      class="grid gap-4 sm:grid-cols-3 stagger-children"
    >
      <div class="glass-card glass-card-interactive p-5">
        <p class="delivery-meta-label">当前分类</p>
        <p class="delivery-meta-value mt-2 text-lg">
          {{ formatKnowledgeCategoryLabel(workspace.knowledgeFilters.category) }}
        </p>
      </div>
      <div class="glass-card glass-card-interactive p-5">
        <p class="delivery-meta-label">条款参考</p>
        <p class="delivery-meta-value mt-2 text-lg font-bold text-[var(--app-primary)]">
          {{ workspace.knowledgeSummary.value?.clause_count ?? 0 }}
        </p>
      </div>
      <div class="glass-card glass-card-interactive p-5">
        <p class="delivery-meta-label">案例参考</p>
        <p class="delivery-meta-value mt-2 text-lg font-bold text-[var(--app-warning)]">
          {{ workspace.knowledgeSummary.value?.precedent_count ?? 0 }}
        </p>
      </div>
    </div>

    <SectionPanel
      title="知识条目"
      description="查看全部知识库条目详情。"
    >
      <template #actions>
        <ElSelect
          v-model="workspace.knowledgeFilters.category"
          size="small"
          class="!w-full md:!w-[140px]"
        >
          <ElOption
            v-for="option in knowledgeCategoryOptions"
            :key="option.value"
            :label="option.label"
            :value="option.value"
          />
        </ElSelect>
        <ElInput
          v-model="workspace.knowledgeFilters.q"
          placeholder="搜索标题或摘要"
          :clearable="true"
          size="small"
          class="!w-full md:!w-[200px]"
          @keyup.enter="workspace.loadKnowledgeOnly"
        >
          <template #prefix>
            <AppIcon name="search" class="h-3.5 w-3.5" />
          </template>
        </ElInput>
        <ElButton size="small" @click="workspace.loadKnowledgeOnly">
          <AppIcon name="refresh" class="mr-1 h-3 w-3" />
          刷新
        </ElButton>
      </template>

      <!-- No token -->
      <ElAlert
        v-if="!workspace.hasAdminToken.value"
        class="mb-4"
        type="info"
        title="填写访问口令后，这里会展示知识条目列表。"
        :closable="false"
        show-icon
      />

      <!-- Loading -->
      <div v-if="workspace.loading.knowledge" class="space-y-3">
        <div
          v-for="row in 4"
          :key="row"
          class="rounded-[var(--radius-lg)] border border-[var(--app-line)] p-4"
        >
          <div class="skeleton-block h-5 w-[42%]" />
          <div class="skeleton-block mt-3 h-4 w-[80%]" />
          <div class="skeleton-block mt-2 h-4 w-[62%]" />
        </div>
      </div>

      <!-- Empty -->
      <div
        v-else-if="workspace.hasAdminToken.value && workspace.knowledgeSnippets.value.length === 0"
        class="rounded-[var(--radius-xl)] border border-dashed border-[var(--app-line)] py-12"
      >
        <ElEmpty description="当前筛选条件下暂无知识条目。" :image-size="100" />
      </div>

      <!-- Knowledge list -->
      <div v-else class="space-y-3">
        <div
          v-for="item in workspace.knowledgeSnippets.value"
          :key="item.id ?? item.title"
          class="knowledge-card"
        >
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div class="space-y-2">
              <div class="flex flex-wrap gap-2">
                <ElTag effect="plain" size="small">
                  {{ formatAgentLabel(item.agent) }}
                </ElTag>
                <ElTag type="warning" effect="light" size="small">
                  {{ formatKnowledgeCategoryLabel(workspace.knowledgeFilters.category) }}
                </ElTag>
              </div>
              <h3 class="text-sm font-semibold tracking-[-0.02em] text-[var(--app-ink)]">
                {{ trimText(item.title, '未命名知识条目') }}
              </h3>
            </div>
            <span class="text-xs text-[var(--app-muted)]">
              {{ trimText(item.source, '来源待补充') }}
            </span>
          </div>
          <p class="mt-3 text-sm leading-7 text-[var(--app-muted-strong)]">
            {{ trimText(item.summary, trimText(item.content)) }}
          </p>
          <div v-if="item.tags?.length" class="mt-3 flex flex-wrap gap-2">
            <ElTag v-for="tag in item.tags" :key="tag" effect="plain" size="small">
              {{ tag }}
            </ElTag>
          </div>
        </div>
      </div>
    </SectionPanel>
  </div>
</template>

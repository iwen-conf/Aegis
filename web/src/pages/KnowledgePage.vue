<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import {
  ElAlert,
  ElButton,
  ElEmpty,
  ElInput,
  ElMessageBox,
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
import { notifyWarning } from '@/lib/notify'
import type {
  KnowledgeCatalog,
  KnowledgeSnippet,
  SpecialistAgent,
} from '@/types/aegis'

const workspace = useAegisWorkspace()

const knowledgeCategoryOptions = [
  { label: '条款', value: 'clause' },
  { label: '案例', value: 'precedent' },
] as const

const knowledgeAgentOptions: Array<{ label: string; value: SpecialistAgent }> = [
  { label: '法务', value: 'legal' },
  { label: '财务', value: 'finance' },
  { label: '商务', value: 'business' },
  { label: '系统', value: 'system' },
]

const knowledgeEditor = reactive({
  category: workspace.knowledgeFilters.category,
  id: '',
  title: '',
  source: '',
  agent: 'legal' as SpecialistAgent,
  summary: '',
  content: '',
  tags: '',
})

const importPayload = ref('')
const activeEditingID = ref('')

const editorHeading = computed(() =>
  activeEditingID.value ? '编辑条目' : '新增条目',
)
const saveButtonLabel = computed(() =>
  activeEditingID.value ? '保存' : '保存',
)

const importExample = `{
  "clauses": [
    {
      "id": "payment_node_v1",
      "title": "付款节点参考",
      "source": "法务手册",
      "summary": "建议将预付款、里程碑款和尾款对应到明确交付物。",
      "content": "建议约定每个付款节点对应的验收材料、确认时限和逾期处理方式。",
      "tags": ["payment", "delivery"],
      "agent": "finance"
    }
  ],
  "precedents": []
}`

function resetKnowledgeEditor(category = workspace.knowledgeFilters.category) {
  activeEditingID.value = ''
  knowledgeEditor.category = category
  knowledgeEditor.id = ''
  knowledgeEditor.title = ''
  knowledgeEditor.source = ''
  knowledgeEditor.agent = 'legal'
  knowledgeEditor.summary = ''
  knowledgeEditor.content = ''
  knowledgeEditor.tags = ''
}

function normalizeTags(value: string): string[] {
  const items = value
    .split(/[,\n，]/)
    .map((item) => item.trim())
    .filter(Boolean)

  return Array.from(new Set(items))
}

function normalizeCatalog(value: unknown): KnowledgeCatalog | null {
  if (!value || typeof value !== 'object') {
    return null
  }

  const source = value as Partial<KnowledgeCatalog>
  return {
    clauses: Array.isArray(source.clauses) ? source.clauses : [],
    precedents: Array.isArray(source.precedents) ? source.precedents : [],
  }
}

function populateKnowledgeEditor(item: KnowledgeSnippet) {
  activeEditingID.value = item.id?.trim() || ''
  knowledgeEditor.category = workspace.knowledgeFilters.category
  knowledgeEditor.id = item.id?.trim() || ''
  knowledgeEditor.title = item.title?.trim() || ''
  knowledgeEditor.source = item.source?.trim() || ''
  knowledgeEditor.agent = item.agent ?? 'legal'
  knowledgeEditor.summary = item.summary?.trim() || ''
  knowledgeEditor.content = item.content?.trim() || ''
  knowledgeEditor.tags = item.tags?.join(', ') ?? ''
}

async function handleSaveKnowledge() {
  if (!workspace.hasAdminToken.value) {
    notifyWarning('先填写访问口令。')
    return
  }

  if (!knowledgeEditor.id.trim()) {
    notifyWarning('先填写知识编号。')
    return
  }

  if (!knowledgeEditor.title.trim()) {
    notifyWarning('先填写知识标题。')
    return
  }

  if (!knowledgeEditor.source.trim()) {
    notifyWarning('先填写知识来源。')
    return
  }

  if (!knowledgeEditor.summary.trim() && !knowledgeEditor.content.trim()) {
    notifyWarning('至少填写摘要或内容。')
    return
  }

  const category = knowledgeEditor.category
  await workspace.saveKnowledgeSnippet(category, {
    id: knowledgeEditor.id.trim(),
    title: knowledgeEditor.title.trim(),
    source: knowledgeEditor.source.trim(),
    agent: knowledgeEditor.agent,
    summary: knowledgeEditor.summary.trim(),
    content: knowledgeEditor.content.trim(),
    tags: normalizeTags(knowledgeEditor.tags),
  })

  if (workspace.knowledgeFilters.category !== category) {
    workspace.knowledgeFilters.category = category
  }

  resetKnowledgeEditor(category)
}

async function handleDeleteKnowledge(item: KnowledgeSnippet) {
  if (!workspace.hasAdminToken.value || !item.id?.trim()) {
    return
  }

  try {
    await ElMessageBox.confirm(
      `删除后，“${trimText(item.title, '这条知识内容')}”将不再参与后续审查。是否继续？`,
      '删除条目',
      {
        confirmButtonText: '删除',
        cancelButtonText: '取消',
        type: 'warning',
      },
    )
  } catch {
    return
  }

  await workspace.deleteKnowledgeSnippet(workspace.knowledgeFilters.category, item.id)

  if (activeEditingID.value === item.id) {
    resetKnowledgeEditor(workspace.knowledgeFilters.category)
  }
}

async function handleImportKnowledge() {
  if (!workspace.hasAdminToken.value) {
    notifyWarning('先填写访问口令。')
    return
  }

  if (!importPayload.value.trim()) {
    notifyWarning('先粘贴知识库 JSON。')
    return
  }

  let parsed: unknown
  try {
    parsed = JSON.parse(importPayload.value)
  } catch {
    notifyWarning('JSON 格式无法识别。')
    return
  }

  const catalog = normalizeCatalog(parsed)
  if (!catalog) {
    notifyWarning('请提供包含 clauses 或 precedents 的 JSON。')
    return
  }

  await workspace.importKnowledgeCatalog(catalog)
  importPayload.value = ''
}
</script>

<template>
  <div class="app-page">
    <div class="app-page-header">
      <h2 class="app-page-title">知识库</h2>
      <p class="app-page-copy">
        查看和维护条款、案例依据。
      </p>
    </div>

    <div
      v-if="workspace.hasAdminToken.value"
      class="grid gap-4 sm:grid-cols-3 stagger-children"
    >
      <div class="glass-card glass-card-interactive p-5">
        <p class="delivery-meta-label">分类</p>
        <p class="delivery-meta-value mt-2 text-lg">
          {{ formatKnowledgeCategoryLabel(workspace.knowledgeFilters.category) }}
        </p>
      </div>
      <div class="glass-card glass-card-interactive p-5">
        <p class="delivery-meta-label">条款</p>
        <p class="delivery-meta-value mt-2 text-lg font-bold">
          {{ workspace.knowledgeSummary.value?.clause_count ?? 0 }}
        </p>
      </div>
      <div class="glass-card glass-card-interactive p-5">
        <p class="delivery-meta-label">案例</p>
        <p class="delivery-meta-value mt-2 text-lg font-bold">
          {{ workspace.knowledgeSummary.value?.precedent_count ?? 0 }}
        </p>
      </div>
    </div>

    <SectionPanel
      title="维护"
      description="支持单条维护和整库导入。"
    >
      <div class="app-form-shell">
        <ElAlert
          type="info"
          title="Embedding 设置请前往“系统设置 > 检索设置”。"
          :closable="false"
          show-icon
        />

        <ElAlert
          v-if="!workspace.hasAdminToken.value"
          type="info"
          title="填写访问口令后可维护条目。"
          :closable="false"
          show-icon
        />

        <div
          v-if="workspace.adminError.value"
          class="rounded-[var(--radius-sm)] bg-[var(--app-danger-soft)] px-4 py-3 text-sm text-[var(--app-danger)]"
        >
          {{ workspace.adminError.value }}
        </div>

        <div v-if="workspace.hasAdminToken.value" class="app-form-grid xl:grid-cols-[minmax(0,1.1fr)_minmax(320px,0.9fr)]">
          <div class="app-form-card app-form-shell">
            <div class="app-form-head">
              <div>
                <h3 class="app-block-title">{{ editorHeading }}</h3>
                <p class="mt-1 app-note-copy">
                  使用稳定编号便于后续维护。
                </p>
              </div>
              <ElButton size="small" :disabled="workspace.loading.saveKnowledge" @click="resetKnowledgeEditor()">
                清空
              </ElButton>
            </div>

            <div class="app-form-grid-two lg:grid-cols-2">
              <label class="space-y-1.5" data-testid="knowledge-form-category">
                <span class="field-label">知识分类</span>
                <ElSelect
                  v-model="knowledgeEditor.category"
                  class="w-full"
                  size="small"
                >
                  <ElOption
                    v-for="option in knowledgeCategoryOptions"
                    :key="option.value"
                    :label="option.label"
                    :value="option.value"
                  />
                </ElSelect>
              </label>

              <label class="space-y-1.5" data-testid="knowledge-form-agent">
                <span class="field-label">适用角色</span>
                <ElSelect
                  v-model="knowledgeEditor.agent"
                  class="w-full"
                  size="small"
                >
                  <ElOption
                    v-for="option in knowledgeAgentOptions"
                    :key="option.value"
                    :label="option.label"
                    :value="option.value"
                  />
                </ElSelect>
              </label>

              <label class="space-y-1.5" data-testid="knowledge-form-id">
                <span class="field-label">知识编号</span>
                <ElInput
                  v-model="knowledgeEditor.id"
                  placeholder="如 payment_node_v1"
                  size="small"
                />
              </label>

              <label class="space-y-1.5" data-testid="knowledge-form-source">
                <span class="field-label">知识来源</span>
                <ElInput
                  v-model="knowledgeEditor.source"
                  placeholder="如 法务手册"
                  size="small"
                />
              </label>
            </div>

            <label class="space-y-1.5" data-testid="knowledge-form-title">
              <span class="field-label">知识标题</span>
              <ElInput
                v-model="knowledgeEditor.title"
                placeholder="如 付款节点参考"
                size="small"
              />
            </label>

            <label class="space-y-1.5" data-testid="knowledge-form-summary">
              <span class="field-label">摘要</span>
              <ElInput
                v-model="knowledgeEditor.summary"
                type="textarea"
                :rows="3"
                resize="vertical"
                placeholder="概括适用场景"
              />
            </label>

            <label class="space-y-1.5" data-testid="knowledge-form-content">
              <span class="field-label">详细内容</span>
              <ElInput
                v-model="knowledgeEditor.content"
                type="textarea"
                :rows="5"
                resize="vertical"
                placeholder="写入条款或案例内容"
              />
            </label>

            <label class="space-y-1.5" data-testid="knowledge-form-tags">
              <span class="field-label">标签</span>
              <ElInput
                v-model="knowledgeEditor.tags"
                placeholder="用逗号分隔标签"
                size="small"
              />
            </label>

            <div class="app-form-actions">
              <ElButton
                type="primary"
                size="small"
                data-testid="knowledge-save"
                :loading="workspace.loading.saveKnowledge"
                @click="handleSaveKnowledge"
              >
                {{ saveButtonLabel }}
              </ElButton>
            </div>
          </div>

          <div class="app-form-card app-form-shell">
            <div>
              <h3 class="app-block-title">批量导入 JSON</h3>
              <p class="mt-1 app-note-copy">
                导入后会整体替换当前内容。
              </p>
            </div>

            <div data-testid="knowledge-import-payload">
              <ElInput
                v-model="importPayload"
                type="textarea"
                :rows="16"
                resize="vertical"
                :placeholder="importExample"
              />
            </div>

            <div class="app-form-actions">
              <ElButton
                size="small"
                data-testid="knowledge-import"
                :loading="workspace.loading.importKnowledge"
                @click="handleImportKnowledge"
              >
                导入
              </ElButton>
            </div>
          </div>
        </div>
      </div>
    </SectionPanel>

    <SectionPanel
      title="条目"
      description="查看并维护当前分类。"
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
          placeholder="搜索条目"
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

      <ElAlert
        v-if="!workspace.hasAdminToken.value"
        class="mb-4"
        type="info"
        title="填写访问口令后可查看列表。"
        :closable="false"
        show-icon
      />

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

      <div
        v-else-if="workspace.hasAdminToken.value && workspace.knowledgeSnippets.value.length === 0"
        class="rounded-[var(--radius-xl)] border border-dashed border-[var(--app-line)] py-12"
      >
        <ElEmpty description="当前没有条目。" :image-size="100" />
      </div>

      <div v-else class="space-y-3">
        <div
          v-for="item in workspace.knowledgeSnippets.value"
          :key="item.id ?? item.title"
          class="knowledge-card"
        >
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div class="space-y-1.5">
              <div class="flex flex-wrap gap-2">
                <ElTag effect="plain" size="small">
                  {{ formatAgentLabel(item.agent) }}
                </ElTag>
                <span class="text-xs text-[var(--app-muted)]">
                  {{ trimText(item.id, '待补充') }}
                </span>
              </div>
              <h3 class="app-block-title">
                {{ trimText(item.title, '未命名条目') }}
              </h3>
            </div>
            <span class="text-xs text-[var(--app-muted)]">
              {{ trimText(item.source, '来源待补充') }}
            </span>
          </div>
          <p class="mt-2 text-sm leading-6 text-[var(--app-muted-strong)]">
            {{ trimText(item.summary, trimText(item.content)) }}
          </p>
          <div v-if="item.tags?.length" class="mt-2 flex flex-wrap gap-1.5">
            <ElTag v-for="tag in item.tags" :key="tag" effect="plain" size="small">
              {{ tag }}
            </ElTag>
          </div>
          <div
            v-if="workspace.hasAdminToken.value"
            class="mt-4 flex flex-wrap justify-end gap-2"
          >
            <ElButton
              size="small"
              :data-testid="`knowledge-edit-${item.id}`"
              @click="populateKnowledgeEditor(item)"
            >
              编辑
            </ElButton>
            <ElButton
              size="small"
              type="danger"
              plain
              :data-testid="`knowledge-delete-${item.id}`"
              :loading="workspace.loading.deleteKnowledge"
              @click="handleDeleteKnowledge(item)"
            >
              删除
            </ElButton>
          </div>
        </div>
      </div>
    </SectionPanel>
  </div>
</template>

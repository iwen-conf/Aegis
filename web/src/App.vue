<script setup lang="ts">
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import {
  ElButton,
  ElInput,
  ElOption,
  ElPopover,
  ElSelect,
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
        :width="520"
        trigger="click"
        @show="workspace.prepareSettingsPanel"
      >
        <template #reference>
          <button type="button" class="app-sidebar-item" data-testid="open-settings">
            <AppIcon name="setting" class="h-5 w-5" />
            <span class="app-sidebar-tooltip">连接设置</span>
          </button>
        </template>

        <div class="space-y-5">
          <section class="space-y-4">
            <div class="space-y-1">
              <h3 class="text-sm font-semibold text-[var(--app-ink)]">连接与权限</h3>
              <p class="text-xs text-[var(--app-muted)]">
                保存后会更新当前工作台的连接地址和访问口令。
              </p>
            </div>

            <div class="space-y-3">
              <label class="space-y-1.5" data-testid="connection-base-url-field">
                <span class="field-label">服务地址</span>
                <ElInput
                  v-model="workspace.baseUrl.value"
                  data-testid="connection-base-url"
                  placeholder="留空时默认通过本地代理连接"
                  size="small"
                />
              </label>

              <label class="space-y-1.5" data-testid="connection-access-token-field">
                <span class="field-label">访问口令</span>
                <ElInput
                  v-model="workspace.adminToken.value"
                  data-testid="connection-access-token"
                  type="password"
                  show-password
                  placeholder="需要访问受保护接口时填写"
                  size="small"
                />
              </label>

              <label class="space-y-1.5" data-testid="connection-scope-id-field">
                <span class="field-label">业务范围标识</span>
                <ElInput
                  v-model="workspace.scopeId.value"
                  data-testid="connection-scope-id"
                  placeholder="多业务范围账号时填写，例如 legal-north"
                  size="small"
                />
              </label>
            </div>

            <div class="flex items-center justify-between gap-3">
              <p class="text-xs text-[var(--app-muted)]">
                如果服务开启了访问保护，请填写访问口令；多业务范围账号还需要选择本次操作的业务范围。
              </p>
              <div class="flex gap-2">
                <ElButton size="small" data-testid="refresh-workspace" @click="workspace.refreshWorkspace">
                  <AppIcon name="refresh" class="mr-1 h-3 w-3" />
                  重新加载
                </ElButton>
                <ElButton type="primary" size="small" data-testid="save-connection" @click="workspace.saveConnection">
                  保存连接
                </ElButton>
              </div>
            </div>
          </section>

          <section class="space-y-4 border-t border-[var(--app-line)] pt-4">
            <div class="space-y-1">
              <h3 class="text-sm font-semibold text-[var(--app-ink)]">模型设置</h3>
              <p class="text-xs text-[var(--app-muted)]">
                这里的设置会保存到服务端，并在下一次审查时立即生效。
              </p>
            </div>

            <div class="rounded-[var(--radius-sm)] bg-[var(--app-primary-soft)] px-3 py-2.5">
              <div class="flex items-center justify-between gap-3">
                <p class="text-xs font-semibold text-[var(--app-ink)]">
                  当前生效配置
                </p>
                <span class="text-[11px] font-medium text-[var(--app-primary-strong)]">
                  {{ workspace.currentLLMProviderLabel.value }}
                </span>
              </div>
              <p class="mt-1 text-xs text-[var(--app-ink-secondary)]">
                {{ workspace.currentLLMStatusSummary.value }}
              </p>
            </div>

            <div
              v-if="workspace.llmSettingsError.value"
              class="rounded-[var(--radius-sm)] bg-[var(--app-danger-soft)] px-3 py-2 text-xs text-[var(--app-danger)]"
            >
              {{ workspace.llmSettingsError.value }}
            </div>

            <div class="space-y-3">
              <label class="space-y-1.5" data-testid="llm-provider-field">
                <span class="field-label">模型接入方式</span>
                <ElSelect
                  v-model="workspace.llmSettings.provider"
                  data-testid="llm-provider"
                  class="w-full"
                  size="small"
                  :loading="workspace.loading.settings"
                >
                  <ElOption label="内置审查" value="rulebased" />
                  <ElOption label="OpenAI 兼容服务" value="openai_compatible" />
                </ElSelect>
              </label>

              <label class="space-y-1.5" data-testid="llm-base-url-field">
                <span class="field-label">模型服务地址</span>
                <ElInput
                  v-model="workspace.llmSettings.baseUrl"
                  data-testid="llm-base-url"
                  :disabled="!workspace.usesExternalLLM.value"
                  placeholder="例如 https://api.openai.com/v1"
                  size="small"
                />
              </label>

              <label class="space-y-1.5" data-testid="llm-api-key-field">
                <div class="flex items-center justify-between gap-3">
                  <span class="field-label">访问密钥</span>
                  <span
                    v-if="workspace.llmAPIKeyConfigured.value"
                    class="text-[11px] font-medium text-[var(--app-success)]"
                  >
                    已保存
                  </span>
                </div>
                <ElInput
                  v-model="workspace.llmSettings.apiKey"
                  data-testid="llm-api-key"
                  :disabled="!workspace.usesExternalLLM.value"
                  type="password"
                  show-password
                  placeholder="留空保存会继续沿用当前密钥"
                  size="small"
                />
              </label>

              <label class="space-y-1.5" data-testid="llm-model-field">
                <span class="field-label">模型名称</span>
                <ElSelect
                  v-model="workspace.llmSettings.model"
                  data-testid="llm-model"
                  class="w-full"
                  size="small"
                  filterable
                  allow-create
                  default-first-option
                  clearable
                  :disabled="!workspace.usesExternalLLM.value"
                  placeholder="可先读取模型，也可直接填写"
                >
                  <ElOption
                    v-for="item in workspace.llmModelOptions.value"
                    :key="item.id"
                    :label="item.id"
                    :value="item.id"
                  />
                </ElSelect>
              </label>
            </div>

            <div class="flex items-center justify-between gap-3">
              <p class="text-xs text-[var(--app-muted)]">
                {{ workspace.llmAPIKeyHint.value }}
              </p>
              <div class="flex gap-2">
                <ElButton
                  size="small"
                  data-testid="restore-llm-settings"
                  :disabled="!workspace.llmSettingsDirty.value"
                  @click="workspace.restoreLLMSettings"
                >
                  恢复当前设置
                </ElButton>
                <ElButton
                  size="small"
                  data-testid="clear-llm-api-key"
                  :disabled="!workspace.canClearSavedLLMAPIKey.value"
                  @click="workspace.clearSavedLLMAPIKey"
                >
                  清除已保存密钥
                </ElButton>
                <ElButton
                  size="small"
                  type="danger"
                  plain
                  data-testid="disable-external-llm"
                  :disabled="!workspace.canDisableExternalLLM.value"
                  @click="workspace.disableExternalLLM"
                >
                  停用外部模型
                </ElButton>
                <ElButton
                  size="small"
                  data-testid="fetch-llm-models"
                  :disabled="!workspace.usesExternalLLM.value"
                  :loading="workspace.loading.models"
                  @click="workspace.fetchLLMModels()"
                >
                  <AppIcon name="refresh" class="mr-1 h-3 w-3" />
                  读取模型
                </ElButton>
                <ElButton
                  type="primary"
                  size="small"
                  data-testid="save-llm-settings"
                  :loading="workspace.loading.saveSettings"
                  :disabled="!workspace.canSaveLLMSettings.value"
                  @click="workspace.saveLLMConfiguration"
                >
                  保存模型设置
                </ElButton>
              </div>
            </div>
          </section>

          <section class="space-y-4 border-t border-[var(--app-line)] pt-4">
            <div class="space-y-1">
              <h3 class="text-sm font-semibold text-[var(--app-ink)]">检索设置</h3>
              <p class="text-xs text-[var(--app-muted)]">
                调整知识库召回后端、重排策略和向量检索参数。保存后，新发起的审查任务会立即使用新配置。
              </p>
            </div>

            <div
              v-if="workspace.retrieverSettingsError.value"
              class="rounded-[var(--radius-sm)] bg-[var(--app-danger-soft)] px-3 py-2 text-xs text-[var(--app-danger)]"
            >
              {{ workspace.retrieverSettingsError.value }}
            </div>

            <div class="space-y-3">
              <div class="grid grid-cols-1 gap-3 md:grid-cols-2">
                <label class="space-y-1.5">
                  <span class="field-label">检索后端</span>
                  <ElSelect v-model="workspace.retrieverSettings.provider" class="w-full" size="small">
                    <ElOption label="内置知识库" value="embedded" />
                    <ElOption label="文件知识库" value="file" />
                    <ElOption label="PostgreSQL 知识库" value="postgres" />
                    <ElOption label="向量检索" value="vectorstore" />
                  </ElSelect>
                </label>

                <label class="space-y-1.5">
                  <span class="field-label">召回策略</span>
                  <ElSelect
                    v-model="workspace.retrieverSettings.strategy"
                    class="w-full"
                    size="small"
                    :disabled="!workspace.usesVectorStoreRetriever.value"
                  >
                    <ElOption label="关键词" value="lexical" />
                    <ElOption label="向量" value="vector" />
                    <ElOption label="混合" value="hybrid" />
                  </ElSelect>
                </label>
              </div>

              <div class="grid grid-cols-1 gap-3 md:grid-cols-2">
                <label class="space-y-1.5">
                  <span class="field-label">结果条数上限</span>
                  <ElInputNumber
                    v-model="workspace.retrieverSettings.resultLimit"
                    :min="1"
                    :max="20"
                    controls-position="right"
                    class="w-full"
                  />
                </label>

                <label class="space-y-1.5">
                  <span class="field-label">候选条数上限</span>
                  <ElInputNumber
                    v-model="workspace.retrieverSettings.candidateLimit"
                    :min="10"
                    :max="500"
                    :step="10"
                    controls-position="right"
                    class="w-full"
                  />
                </label>
              </div>

              <template v-if="workspace.usesVectorStoreRetriever.value">
                <div class="grid grid-cols-1 gap-3 md:grid-cols-2">
                  <label class="space-y-1.5">
                    <span class="field-label">向量生成方式</span>
                    <ElSelect v-model="workspace.retrieverSettings.vectorEmbeddingProvider" class="w-full" size="small">
                      <ElOption label="本地 Hash 向量" value="hash" />
                      <ElOption label="OpenAI 兼容 Embeddings" value="openai_compatible" />
                    </ElSelect>
                  </label>

                  <label class="space-y-1.5">
                    <span class="field-label">向量索引后端</span>
                    <ElSelect v-model="workspace.retrieverSettings.vectorIndexBackend" class="w-full" size="small">
                      <ElOption label="内存索引" value="memory" />
                      <ElOption label="Qdrant" value="qdrant" />
                    </ElSelect>
                  </label>
                </div>

                <template v-if="workspace.usesOpenAIEmbeddings.value">
                  <div class="grid grid-cols-1 gap-3 md:grid-cols-2">
                    <label class="space-y-1.5">
                      <span class="field-label">Embedding 服务地址</span>
                      <ElInput
                        v-model="workspace.retrieverSettings.vectorEmbeddingBaseUrl"
                        placeholder="例如 https://api.openai.com/v1"
                        size="small"
                      />
                    </label>

                    <label class="space-y-1.5">
                      <div class="flex items-center justify-between gap-3">
                        <span class="field-label">Embedding 访问密钥</span>
                        <span
                          v-if="workspace.vectorEmbeddingAPIKeyConfigured.value"
                          class="text-[11px] font-medium text-[var(--app-success)]"
                        >
                          已保存
                        </span>
                      </div>
                      <ElInput
                        v-model="workspace.retrieverSettings.vectorEmbeddingApiKey"
                        type="password"
                        show-password
                        placeholder="留空保存会继续沿用当前密钥"
                        size="small"
                      />
                    </label>
                  </div>

                  <div class="grid grid-cols-1 gap-3 md:grid-cols-3">
                    <label class="space-y-1.5">
                      <span class="field-label">Embedding 模型</span>
                      <ElSelect
                        v-model="workspace.retrieverSettings.vectorEmbeddingModel"
                        class="w-full"
                        size="small"
                        filterable
                        allow-create
                        default-first-option
                        clearable
                        placeholder="可先读取模型，也可直接填写"
                      >
                        <ElOption
                          v-for="item in workspace.retrieverEmbeddingModels.value"
                          :key="item.id"
                          :label="item.id"
                          :value="item.id"
                        />
                      </ElSelect>
                    </label>
                    <label class="space-y-1.5">
                      <span class="field-label">向量维度</span>
                      <ElInputNumber
                        v-model="workspace.retrieverSettings.vectorEmbeddingDimensions"
                        :min="8"
                        :max="4096"
                        controls-position="right"
                        class="w-full"
                      />
                    </label>
                    <label class="space-y-1.5">
                      <span class="field-label">Embedding 超时（秒）</span>
                      <ElInputNumber
                        v-model="workspace.retrieverSettings.vectorEmbeddingTimeoutSeconds"
                        :min="1"
                        :max="120"
                        controls-position="right"
                        class="w-full"
                      />
                    </label>
                  </div>
                  <div class="flex justify-end">
                    <ElButton
                      size="small"
                      :loading="workspace.loading.retrieverModels"
                      @click="() => workspace.fetchRetrieverEmbeddingModels()"
                    >
                      读取 Embedding 模型
                    </ElButton>
                  </div>
                </template>

                <template v-if="workspace.usesQdrantIndex.value">
                  <div class="grid grid-cols-1 gap-3 md:grid-cols-2">
                    <label class="space-y-1.5">
                      <span class="field-label">Qdrant 地址</span>
                      <ElInput
                        v-model="workspace.retrieverSettings.vectorQdrantBaseUrl"
                        placeholder="例如 http://qdrant:6333"
                        size="small"
                      />
                    </label>

                    <label class="space-y-1.5">
                      <div class="flex items-center justify-between gap-3">
                        <span class="field-label">Qdrant API Key</span>
                        <span
                          v-if="workspace.vectorQdrantAPIKeyConfigured.value"
                          class="text-[11px] font-medium text-[var(--app-success)]"
                        >
                          已保存
                        </span>
                      </div>
                      <ElInput
                        v-model="workspace.retrieverSettings.vectorQdrantApiKey"
                        type="password"
                        show-password
                        placeholder="留空保存会继续沿用当前密钥"
                        size="small"
                      />
                    </label>
                  </div>

                  <div class="grid grid-cols-1 gap-3 md:grid-cols-2">
                    <label class="space-y-1.5">
                      <span class="field-label">Qdrant Collection</span>
                      <ElSelect
                        v-model="workspace.retrieverSettings.vectorQdrantCollection"
                        class="w-full"
                        size="small"
                        filterable
                        allow-create
                        default-first-option
                        clearable
                        placeholder="可先读取集合，也可直接填写"
                      >
                        <ElOption
                          v-for="item in workspace.retrieverCollections.value"
                          :key="item.id"
                          :label="item.id"
                          :value="item.id"
                        />
                      </ElSelect>
                    </label>
                    <label class="space-y-1.5">
                      <span class="field-label">Qdrant 超时（秒）</span>
                      <ElInputNumber
                        v-model="workspace.retrieverSettings.vectorQdrantTimeoutSeconds"
                        :min="1"
                        :max="120"
                        controls-position="right"
                        class="w-full"
                      />
                    </label>
                  </div>
                  <div class="flex justify-end">
                    <ElButton
                      size="small"
                      :loading="workspace.loading.retrieverCollections"
                      @click="() => workspace.fetchRetrieverCollections()"
                    >
                      读取 Collections
                    </ElButton>
                  </div>
                </template>
              </template>
            </div>

            <div class="flex items-center justify-between gap-3">
              <p class="text-xs text-[var(--app-muted)]">
                {{ workspace.retrieverSettingsHint.value }}
              </p>
              <div class="flex gap-2">
                <ElButton
                  size="small"
                  :loading="workspace.loading.probeRetriever"
                  :disabled="!workspace.canProbeRetrieverSettings.value"
                  @click="workspace.applySuggestedRetrieverDefaults"
                >
                  自动填充建议
                </ElButton>
                <ElButton
                  size="small"
                  :loading="workspace.loading.testRetriever"
                  :disabled="!workspace.canTestRetrieverSettings.value"
                  @click="workspace.testRetrieverConfiguration"
                >
                  测试连接
                </ElButton>
                <ElButton
                  size="small"
                  :disabled="!workspace.retrieverSettingsDirty.value"
                  @click="workspace.restoreRetrieverSettings"
                >
                  恢复当前设置
                </ElButton>
                <ElButton
                  type="primary"
                  size="small"
                  :loading="workspace.loading.saveRetriever"
                  :disabled="!workspace.canSaveRetrieverSettings.value"
                  @click="workspace.saveRetrieverConfiguration"
                >
                  保存检索设置
                </ElButton>
              </div>
            </div>

            <div
              v-if="workspace.retrieverProbe.value"
              class="space-y-2 rounded-[var(--radius-sm)] border border-[var(--app-line)] bg-[var(--app-primary-soft)] px-3 py-3"
            >
              <p class="text-xs font-semibold text-[var(--app-ink)]">环境探测建议</p>
              <p class="text-xs text-[var(--app-ink-secondary)]">
                推荐后端：{{ workspace.retrieverProbe.value.recommended_settings.provider }} /
                {{ workspace.retrieverProbe.value.recommended_settings.vector_index_backend }}
              </p>
              <div class="space-y-2">
                <div
                  v-for="check in workspace.retrieverProbe.value.checks"
                  :key="`probe-${check.name}-${check.message}`"
                  class="rounded-[var(--radius-sm)] bg-[var(--app-panel)] px-3 py-2"
                >
                  <div class="flex items-center justify-between gap-3">
                    <span class="text-xs font-medium text-[var(--app-ink)]">{{ check.name }}</span>
                    <span
                      class="text-[11px] font-semibold"
                      :class="
                        check.status === 'ok'
                          ? 'text-[var(--app-success)]'
                          : check.status === 'warning'
                            ? 'text-[var(--app-warning)]'
                            : 'text-[var(--app-danger)]'
                      "
                    >
                      {{ check.status }}
                    </span>
                  </div>
                  <p class="mt-1 text-xs text-[var(--app-ink-secondary)]">{{ check.message }}</p>
                  <p v-if="check.suggestion" class="mt-1 text-xs text-[var(--app-primary-strong)]">
                    建议：{{ check.suggestion }}
                  </p>
                </div>
              </div>
            </div>

            <div
              v-if="workspace.retrieverDiagnostics.value"
              class="space-y-2 rounded-[var(--radius-sm)] border border-[var(--app-line)] bg-[var(--app-panel)] px-3 py-3"
            >
              <div class="flex items-center justify-between gap-3">
                <p class="text-xs font-semibold text-[var(--app-ink)]">最近一次检索诊断</p>
                <span
                  class="text-[11px] font-medium"
                  :class="
                    workspace.retrieverDiagnostics.value.overall_status === 'ok'
                      ? 'text-[var(--app-success)]'
                      : 'text-[var(--app-danger)]'
                  "
                >
                  {{ workspace.retrieverDiagnostics.value.overall_status === 'ok' ? '通过' : '异常' }}
                </span>
              </div>

              <div class="space-y-2">
                <div
                  v-for="check in workspace.retrieverDiagnostics.value.checks"
                  :key="check.name"
                  class="rounded-[var(--radius-sm)] bg-[var(--app-primary-soft)] px-3 py-2"
                >
                  <div class="flex items-center justify-between gap-3">
                    <span class="text-xs font-medium text-[var(--app-ink)]">{{ check.name }}</span>
                    <span
                      class="text-[11px] font-semibold"
                      :class="check.status === 'ok' ? 'text-[var(--app-success)]' : 'text-[var(--app-danger)]'"
                    >
                      {{ check.status }}
                    </span>
                  </div>
                  <p class="mt-1 text-xs text-[var(--app-ink-secondary)]">{{ check.message }}</p>
                  <p v-if="check.suggestion" class="mt-1 text-xs text-[var(--app-primary-strong)]">
                    建议：{{ check.suggestion }}
                  </p>
                </div>
              </div>
            </div>
          </section>

          <section class="space-y-4 border-t border-[var(--app-line)] pt-4">
            <div class="space-y-1">
              <h3 class="text-sm font-semibold text-[var(--app-ink)]">专家提示词设置</h3>
              <p class="text-xs text-[var(--app-muted)]">
                这里可以直接调整法务、财务和商务专家的审查口径，无需重新发布后端服务。
              </p>
            </div>

            <div
              v-if="workspace.promptSettingsError.value"
              class="rounded-[var(--radius-sm)] bg-[var(--app-danger-soft)] px-3 py-2 text-xs text-[var(--app-danger)]"
            >
              {{ workspace.promptSettingsError.value }}
            </div>

            <div class="space-y-4">
              <article
                v-for="profile in workspace.promptProfiles.value"
                :key="profile.agent"
                class="space-y-3 rounded-[var(--radius-sm)] border border-[var(--app-line)] bg-[var(--app-panel)] px-3 py-3"
              >
                <div class="flex items-center justify-between gap-3">
                  <div>
                    <h4 class="text-sm font-semibold text-[var(--app-ink)]">{{ profile.label }}</h4>
                    <p class="text-xs text-[var(--app-muted)]">
                      当前角色：{{ profile.agent }}
                    </p>
                  </div>
                  <ElSwitch
                    v-model="profile.require_external_lookup"
                    inline-prompt
                    active-text="外部依据"
                    inactive-text="内部依据"
                  />
                </div>

                <label class="space-y-1.5">
                  <span class="field-label">系统提示词</span>
                  <ElInput
                    v-model="profile.system_prompt"
                    type="textarea"
                    :rows="4"
                    resize="vertical"
                    placeholder="描述该专家的职责、边界和输出要求。"
                  />
                </label>

                <label class="space-y-1.5">
                  <span class="field-label">审查要求</span>
                  <ElInput
                    v-model="profile.review_instructions"
                    type="textarea"
                    :rows="4"
                    resize="vertical"
                    placeholder="写明这一角色应重点检查的条款、风险和处理原则。"
                  />
                </label>

                <label class="space-y-1.5">
                  <span class="field-label">工具使用要求</span>
                  <ElInput
                    v-model="profile.tool_requirements"
                    type="textarea"
                    :rows="3"
                    resize="vertical"
                    placeholder="说明何时读取内部依据，何时读取外部参考。"
                  />
                </label>

                <div class="grid grid-cols-1 gap-3 md:grid-cols-3">
                  <label class="space-y-1.5">
                    <span class="field-label">合同上下文字数</span>
                    <ElInputNumber
                      v-model="profile.max_context_chars"
                      :min="2000"
                      :max="16000"
                      :step="500"
                      controls-position="right"
                      class="w-full"
                    />
                  </label>
                  <label class="space-y-1.5">
                    <span class="field-label">知识依据条数</span>
                    <ElInputNumber
                      v-model="profile.max_knowledge_snippets"
                      :min="1"
                      :max="12"
                      controls-position="right"
                      class="w-full"
                    />
                  </label>
                  <label class="space-y-1.5">
                    <span class="field-label">知识依据字数</span>
                    <ElInputNumber
                      v-model="profile.max_knowledge_chars"
                      :min="500"
                      :max="8000"
                      :step="100"
                      controls-position="right"
                      class="w-full"
                    />
                  </label>
                </div>
              </article>
            </div>

            <div class="flex items-center justify-between gap-3">
              <p class="text-xs text-[var(--app-muted)]">
                保存后，新发起的审查任务会立即使用最新专家口径。
              </p>
              <div class="flex gap-2">
                <ElButton
                  size="small"
                  :disabled="!workspace.promptSettingsDirty.value"
                  @click="workspace.restorePromptSettings"
                >
                  恢复当前设置
                </ElButton>
                <ElButton
                  type="primary"
                  size="small"
                  :loading="workspace.loading.savePrompts"
                  :disabled="!workspace.canSavePromptSettings.value"
                  @click="workspace.savePromptConfiguration"
                >
                  保存提示词设置
                </ElButton>
              </div>
            </div>
          </section>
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

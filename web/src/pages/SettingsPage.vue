<script setup lang="ts">
import { onMounted, ref } from 'vue'
import {
  ElAlert,
  ElButton,
  ElInput,
  ElInputNumber,
  ElOption,
  ElSelect,
  ElSwitch,
  ElTabPane,
  ElTabs,
} from 'element-plus'

import AppIcon from '@/components/AppIcon.vue'
import SectionPanel from '@/components/SectionPanel.vue'
import { useAegisWorkspace } from '@/composables/useAegisWorkspace'

const workspace = useAegisWorkspace()
const activeTab = ref('connection')

onMounted(() => {
  void workspace.prepareSettingsPanel()
})
</script>

<template>
  <div class="app-page">
    <div class="app-page-header">
      <h2 class="app-page-title">系统设置</h2>
      <p class="app-page-copy">
        管理连接、模型、检索和审查口径。
      </p>
    </div>

    <div class="rounded-[var(--radius-xl)] border border-[var(--app-line)] bg-white/70 p-5 shadow-[0_12px_40px_rgba(15,23,42,0.06)] backdrop-blur-xl">
      <ElTabs v-model="activeTab" class="settings-tabs">
        <ElTabPane name="connection">
          <template #label>
            <span data-testid="settings-tab-connection">连接与权限</span>
          </template>

          <SectionPanel
            title="连接"
            description="保存当前连接信息。"
          >
            <template #actions>
              <ElButton size="small" data-testid="refresh-workspace" @click="workspace.refreshWorkspace">
                <AppIcon name="refresh" class="mr-1 h-3 w-3" />
                重新加载
              </ElButton>
              <ElButton type="primary" size="small" data-testid="save-connection" @click="workspace.saveConnection">
                保存
              </ElButton>
            </template>

            <div class="app-form-grid xl:grid-cols-[minmax(0,1.2fr)_minmax(280px,0.8fr)]">
              <div class="app-form-grid-two md:grid-cols-2">
                <label class="space-y-1.5 md:col-span-2" data-testid="connection-base-url-field">
                  <span class="field-label">服务地址</span>
                  <ElInput
                    v-model="workspace.baseUrl.value"
                    data-testid="connection-base-url"
                    placeholder="留空使用本地代理"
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
                    placeholder="受保护接口时填写"
                    size="small"
                  />
                </label>

                <label class="space-y-1.5" data-testid="connection-scope-id-field">
                  <span class="field-label">业务范围标识</span>
                  <ElInput
                    v-model="workspace.scopeId.value"
                    data-testid="connection-scope-id"
                    placeholder="如 legal-north"
                    size="small"
                  />
                </label>
              </div>

              <div class="app-form-card">
                <p class="delivery-meta-label">连接说明</p>
                <p class="delivery-meta-value mt-2 text-base text-[var(--app-ink)]">
                  当前设置会影响页面访问权限。
                </p>
                <p class="mt-3 text-sm leading-7 text-[var(--app-muted)]">
                  受保护接口需要访问口令；多业务范围账号还需要填写业务范围标识。
                </p>
              </div>
            </div>
          </SectionPanel>
        </ElTabPane>

        <ElTabPane name="llm">
          <template #label>
            <span data-testid="settings-tab-llm">模型设置</span>
          </template>

          <SectionPanel
            title="模型"
            description="保存后对新审查生效。"
          >
            <template #actions>
              <ElButton
                size="small"
                data-testid="restore-llm-settings"
                :disabled="!workspace.llmSettingsDirty.value"
                @click="workspace.restoreLLMSettings"
              >
                恢复
              </ElButton>
              <ElButton
                size="small"
                data-testid="clear-llm-api-key"
                :disabled="!workspace.canClearSavedLLMAPIKey.value"
                @click="workspace.clearSavedLLMAPIKey"
              >
                清除密钥
              </ElButton>
              <ElButton
                size="small"
                type="danger"
                plain
                data-testid="disable-external-llm"
                :disabled="!workspace.canDisableExternalLLM.value"
                @click="workspace.disableExternalLLM"
              >
                停用外部
              </ElButton>
              <ElButton
                size="small"
                data-testid="fetch-llm-models"
                :disabled="!workspace.usesExternalLLM.value"
                :loading="workspace.loading.models"
                @click="workspace.fetchLLMModels()"
              >
                <AppIcon name="refresh" class="mr-1 h-3 w-3" />
                读取
              </ElButton>
              <ElButton
                type="primary"
                size="small"
                data-testid="save-llm-settings"
                :loading="workspace.loading.saveSettings"
                :disabled="!workspace.canSaveLLMSettings.value"
                @click="workspace.saveLLMConfiguration"
              >
                保存
              </ElButton>
            </template>

            <div class="app-form-shell">
              <ElAlert
                v-if="!workspace.hasAdminToken.value"
                type="info"
                title="填写访问口令后可保存模型设置。"
                :closable="false"
                show-icon
              />

              <div class="rounded-[var(--radius-sm)] bg-[var(--app-primary-soft)] px-4 py-3">
                <div class="flex flex-wrap items-center justify-between gap-3">
                  <p class="app-note-copy">当前配置</p>
                  <span class="text-[11px] font-medium text-[var(--app-primary-strong)]">
                    {{ workspace.currentLLMProviderLabel.value }}
                  </span>
                </div>
                <p class="mt-1 text-sm text-[var(--app-ink-secondary)]">
                  {{ workspace.currentLLMStatusSummary.value }}
                </p>
              </div>

              <div
                v-if="workspace.llmSettingsError.value"
                class="rounded-[var(--radius-sm)] bg-[var(--app-danger-soft)] px-4 py-3 text-sm text-[var(--app-danger)]"
              >
                {{ workspace.llmSettingsError.value }}
              </div>

              <div class="app-form-grid-two lg:grid-cols-2">
                <label class="space-y-1.5" data-testid="llm-provider-field">
                  <span class="field-label">模型接入方式</span>
                  <div class="provider-picker" data-testid="llm-provider">
                    <button
                      v-for="option in workspace.llmProviderOptions"
                      :key="option.value"
                      type="button"
                      class="provider-picker-option"
                      :class="{ 'provider-picker-option-active': workspace.llmSettings.provider === option.value }"
                      :data-testid="`llm-provider-option-${option.value}`"
                      @click="workspace.llmSettings.provider = option.value"
                    >
                      {{ option.label }}
                    </button>
                  </div>
                </label>

                <label class="space-y-1.5" data-testid="llm-base-url-field">
                  <span class="field-label">模型服务地址</span>
                  <ElInput
                    v-model="workspace.llmSettings.baseUrl"
                    data-testid="llm-base-url"
                    :disabled="!workspace.usesExternalLLM.value"
                    placeholder="如 https://api.openai.com/v1"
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
                    placeholder="留空沿用当前密钥"
                    size="small"
                  />
                </label>

                <label class="space-y-1.5" data-testid="llm-model-field">
                  <span class="field-label">默认模型</span>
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
                    placeholder="可读取或直接填写"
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

              <div class="space-y-3 rounded-[var(--radius-sm)] border border-[var(--app-line)] bg-white/70 px-4 py-4">
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <p class="field-label">专家独立档案</p>
                  <span class="text-[11px] text-[var(--app-muted)]">
                    关闭时沿用默认档案
                  </span>
                </div>

                <div class="grid gap-4">
                  <div
                    v-for="item in workspace.specialistLLMAgentOptions"
                    :key="item.agent"
                    class="space-y-4 rounded-[var(--radius-sm)] border border-[var(--app-line)] bg-[var(--app-surface)] px-4 py-4"
                    :data-testid="`llm-agent-profile-field-${item.agent}`"
                  >
                    <div class="flex flex-wrap items-center justify-between gap-3">
                      <div>
                        <p class="field-label">{{ item.label }}</p>
                        <p class="mt-1 text-sm text-[var(--app-muted)]">
                          {{ workspace.llmSettings.agentProfiles[item.agent].enabled ? '当前使用独立档案。' : '当前沿用默认档案。' }}
                        </p>
                      </div>
                      <ElSwitch
                        :model-value="workspace.llmSettings.agentProfiles[item.agent].enabled"
                        :active-text="workspace.llmSettings.agentProfiles[item.agent].enabled ? '已启用' : '未启用'"
                        @change="workspace.setLLMAgentProfileEnabled(item.agent, Boolean($event))"
                      />
                    </div>

                    <template v-if="workspace.llmSettings.agentProfiles[item.agent].enabled">
                      <div class="flex flex-wrap items-center justify-end gap-2">
                        <span
                          v-if="workspace.llmSettings.agentProfiles[item.agent].apiKeyConfigured"
                          class="text-[11px] font-medium text-[var(--app-success)]"
                        >
                          已保存密钥
                        </span>
                        <ElButton
                          size="small"
                          :disabled="!workspace.canClearSavedLLMAgentAPIKey(item.agent)"
                          @click="workspace.clearSavedLLMAgentAPIKey(item.agent)"
                        >
                          清除密钥
                        </ElButton>
                        <ElButton
                          size="small"
                          :loading="workspace.loading.models"
                          :disabled="workspace.llmSettings.agentProfiles[item.agent].provider === 'rulebased'"
                          @click="workspace.fetchLLMModels({ targetAgent: item.agent })"
                        >
                          读取
                        </ElButton>
                      </div>

                      <div class="app-form-grid-two lg:grid-cols-2">
                        <label class="space-y-1.5">
                          <span class="field-label">接入方式</span>
                          <div class="provider-picker">
                            <button
                              v-for="option in workspace.llmProviderOptions"
                              :key="option.value"
                              type="button"
                              class="provider-picker-option"
                              :class="{ 'provider-picker-option-active': workspace.llmSettings.agentProfiles[item.agent].provider === option.value }"
                              :data-testid="`llm-agent-provider-${item.agent}-${option.value}`"
                              @click="workspace.setLLMAgentProfileProvider(item.agent, option.value)"
                            >
                              {{ option.label }}
                            </button>
                          </div>
                        </label>

                        <label class="space-y-1.5">
                          <span class="field-label">服务地址</span>
                          <ElInput
                            v-model="workspace.llmSettings.agentProfiles[item.agent].baseUrl"
                            :disabled="workspace.llmSettings.agentProfiles[item.agent].provider === 'rulebased'"
                            placeholder="如 https://api.openai.com/v1"
                            size="small"
                          />
                        </label>

                        <label class="space-y-1.5">
                          <span class="field-label">访问密钥</span>
                          <ElInput
                            v-model="workspace.llmSettings.agentProfiles[item.agent].apiKey"
                            :disabled="workspace.llmSettings.agentProfiles[item.agent].provider === 'rulebased'"
                            type="password"
                            show-password
                            placeholder="留空沿用该专家已保存密钥"
                            size="small"
                          />
                        </label>

                        <label class="space-y-1.5">
                          <span class="field-label">模型名称</span>
                          <ElInput
                            v-model="workspace.llmSettings.agentProfiles[item.agent].model"
                            :data-testid="`llm-agent-model-${item.agent}`"
                            :disabled="workspace.llmSettings.agentProfiles[item.agent].provider === 'rulebased'"
                            placeholder="可读取或直接填写"
                            size="small"
                          />
                        </label>
                      </div>

                      <div
                        v-if="workspace.llmAgentModelOptions.value[item.agent]?.length"
                        class="space-y-2"
                      >
                        <span class="field-label">可选模型</span>
                        <div class="provider-picker">
                          <button
                            v-for="model in workspace.llmAgentModelOptions.value[item.agent]"
                            :key="`${item.agent}-${model.id}`"
                            type="button"
                            class="provider-picker-option"
                            :class="{ 'provider-picker-option-active': workspace.llmSettings.agentProfiles[item.agent].model === model.id }"
                            :data-testid="`llm-agent-model-option-${item.agent}-${model.id}`"
                            @click="workspace.llmSettings.agentProfiles[item.agent].model = model.id"
                          >
                            {{ model.id }}
                          </button>
                        </div>
                      </div>
                    </template>
                  </div>
                </div>
              </div>

              <div class="space-y-3 rounded-[var(--radius-sm)] border border-[var(--app-line)] bg-white/70 px-4 py-4" data-testid="llm-arbitration-profile-field">
                <div class="flex flex-wrap items-center justify-between gap-3">
                  <div>
                    <p class="field-label">仲裁独立档案</p>
                    <p class="mt-1 text-sm text-[var(--app-muted)]">
                      {{ workspace.llmSettings.arbitrationProfile.enabled ? '当前使用独立仲裁档案。' : '当前沿用默认外部档案。' }}
                    </p>
                  </div>
                  <ElSwitch
                    :model-value="workspace.llmSettings.arbitrationProfile.enabled"
                    :active-text="workspace.llmSettings.arbitrationProfile.enabled ? '已启用' : '未启用'"
                    @change="workspace.setLLMArbitrationProfileEnabled(Boolean($event))"
                  />
                </div>

                <template v-if="workspace.llmSettings.arbitrationProfile.enabled">
                  <div class="flex flex-wrap items-center justify-end gap-2">
                    <span
                      v-if="workspace.llmSettings.arbitrationProfile.apiKeyConfigured"
                      class="text-[11px] font-medium text-[var(--app-success)]"
                    >
                      已保存密钥
                    </span>
                    <ElButton
                      size="small"
                      :disabled="!workspace.canClearSavedLLMArbitrationAPIKey.value"
                      @click="workspace.clearSavedLLMArbitrationAPIKey"
                    >
                      清除密钥
                    </ElButton>
                    <ElButton
                      size="small"
                      :loading="workspace.loading.models"
                      :disabled="workspace.llmSettings.arbitrationProfile.provider === 'rulebased'"
                      @click="workspace.fetchLLMModels({ targetProfile: 'arbitration' })"
                    >
                      读取
                    </ElButton>
                  </div>

                  <div class="app-form-grid-two lg:grid-cols-2">
                    <label class="space-y-1.5">
                      <span class="field-label">接入方式</span>
                      <div class="provider-picker">
                        <button
                          v-for="option in workspace.llmProviderOptions"
                          :key="`arbitration-${option.value}`"
                          type="button"
                          class="provider-picker-option"
                          :class="{ 'provider-picker-option-active': workspace.llmSettings.arbitrationProfile.provider === option.value }"
                          :data-testid="`llm-arbitration-provider-${option.value}`"
                          @click="workspace.setLLMArbitrationProfileProvider(option.value)"
                        >
                          {{ option.label }}
                        </button>
                      </div>
                    </label>

                    <label class="space-y-1.5">
                      <span class="field-label">服务地址</span>
                      <ElInput
                        v-model="workspace.llmSettings.arbitrationProfile.baseUrl"
                        :disabled="workspace.llmSettings.arbitrationProfile.provider === 'rulebased'"
                        placeholder="如 https://api.openai.com/v1"
                        size="small"
                      />
                    </label>

                    <label class="space-y-1.5">
                      <span class="field-label">访问密钥</span>
                      <ElInput
                        v-model="workspace.llmSettings.arbitrationProfile.apiKey"
                        :disabled="workspace.llmSettings.arbitrationProfile.provider === 'rulebased'"
                        type="password"
                        show-password
                        placeholder="留空沿用已保存密钥"
                        size="small"
                      />
                    </label>

                    <label class="space-y-1.5">
                      <span class="field-label">模型名称</span>
                      <ElInput
                        v-model="workspace.llmSettings.arbitrationProfile.model"
                        data-testid="llm-arbitration-model"
                        :disabled="workspace.llmSettings.arbitrationProfile.provider === 'rulebased'"
                        placeholder="可读取或直接填写"
                        size="small"
                      />
                    </label>
                  </div>

                  <div
                    v-if="workspace.llmArbitrationModelOptions.value.length"
                    class="space-y-2"
                  >
                    <span class="field-label">可选模型</span>
                    <div class="provider-picker">
                      <button
                        v-for="model in workspace.llmArbitrationModelOptions.value"
                        :key="`arbitration-${model.id}`"
                        type="button"
                        class="provider-picker-option"
                        :class="{ 'provider-picker-option-active': workspace.llmSettings.arbitrationProfile.model === model.id }"
                        @click="workspace.llmSettings.arbitrationProfile.model = model.id"
                      >
                        {{ model.id }}
                      </button>
                    </div>
                  </div>
                </template>
              </div>

              <p class="text-sm leading-7 text-[var(--app-muted)]">
                {{ workspace.llmAPIKeyHint.value }}
              </p>
              <p class="text-sm leading-7 text-[var(--app-muted)]">
                默认档案用于未单独配置的专家；如果某位专家或仲裁器需要独立判断风格或不同服务地址，请为它开启独立档案。
              </p>
            </div>
          </SectionPanel>
        </ElTabPane>

        <ElTabPane name="retriever">
          <template #label>
            <span data-testid="settings-tab-retriever">检索设置</span>
          </template>

          <div class="app-form-shell">
            <SectionPanel
              title="检索"
              description="调整检索后端和向量参数。"
            >
              <template #actions>
                <ElButton
                  size="small"
                  :loading="workspace.loading.probeRetriever"
                  :disabled="!workspace.canProbeRetrieverSettings.value"
                  @click="workspace.applySuggestedRetrieverDefaults"
                >
                  自动填充
                </ElButton>
                <ElButton
                  size="small"
                  :loading="workspace.loading.testRetriever"
                  :disabled="!workspace.canTestRetrieverSettings.value"
                  @click="workspace.testRetrieverConfiguration"
                >
                  检测
                </ElButton>
                <ElButton
                  size="small"
                  :disabled="!workspace.retrieverSettingsDirty.value"
                  @click="workspace.restoreRetrieverSettings"
                >
                  恢复
                </ElButton>
                <ElButton
                  type="primary"
                  size="small"
                  :loading="workspace.loading.saveRetriever"
                  :disabled="!workspace.canSaveRetrieverSettings.value"
                  @click="workspace.saveRetrieverConfiguration"
                >
                  保存
                </ElButton>
              </template>

              <div class="app-form-shell">
                <ElAlert
                  v-if="!workspace.hasAdminToken.value"
                  type="info"
                  title="填写访问口令后可保存检索设置。"
                  :closable="false"
                  show-icon
                />

                <div
                  v-if="workspace.retrieverSettingsError.value"
                  class="rounded-[var(--radius-sm)] bg-[var(--app-danger-soft)] px-4 py-3 text-sm text-[var(--app-danger)]"
                >
                  {{ workspace.retrieverSettingsError.value }}
                </div>

              <div class="app-form-grid-two lg:grid-cols-2">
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

                <ElAlert
                  v-if="!workspace.usesVectorStoreRetriever.value"
                  type="info"
                  title="先切换到“向量检索”后再配置 Embedding。"
                  :closable="false"
                  show-icon
                />

                <template v-if="workspace.usesVectorStoreRetriever.value">
                  <div class="app-form-grid-two lg:grid-cols-2">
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

                  <ElAlert
                    v-if="!workspace.usesOpenAIEmbeddings.value"
                    type="info"
                    title="先切换到“OpenAI 兼容 Embeddings”。"
                    :closable="false"
                    show-icon
                  />

                  <template v-if="workspace.usesOpenAIEmbeddings.value">
                    <div class="app-form-grid-two lg:grid-cols-2">
                      <label class="space-y-1.5">
                        <span class="field-label">Embedding 服务地址</span>
                        <ElInput
                          v-model="workspace.retrieverSettings.vectorEmbeddingBaseUrl"
                          placeholder="如 https://api.openai.com/v1"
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
                          placeholder="留空沿用当前密钥"
                          size="small"
                        />
                      </label>
                    </div>

                    <div class="grid gap-4 lg:grid-cols-2 xl:grid-cols-4">
                      <label class="space-y-1.5 xl:col-span-2">
                        <span class="field-label">Embedding 模型</span>
                        <ElSelect
                          v-model="workspace.retrieverSettings.vectorEmbeddingModel"
                          class="w-full"
                          size="small"
                          filterable
                          allow-create
                          default-first-option
                          clearable
                          placeholder="可读取或直接填写"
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
                        @click="workspace.fetchRetrieverEmbeddingModels()"
                      >
                        读取模型
                      </ElButton>
                    </div>
                  </template>

                  <template v-if="workspace.usesQdrantIndex.value">
                    <div class="grid gap-4 lg:grid-cols-2">
                      <label class="space-y-1.5">
                        <span class="field-label">Qdrant 地址</span>
                        <ElInput
                          v-model="workspace.retrieverSettings.vectorQdrantBaseUrl"
                          placeholder="如 http://qdrant:6333"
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
                          placeholder="留空沿用当前密钥"
                          size="small"
                        />
                      </label>
                    </div>

                    <div class="grid gap-4 lg:grid-cols-2 xl:grid-cols-4">
                      <label class="space-y-1.5 xl:col-span-3">
                        <span class="field-label">Qdrant Collection</span>
                        <ElSelect
                          v-model="workspace.retrieverSettings.vectorQdrantCollection"
                          class="w-full"
                          size="small"
                          filterable
                          allow-create
                          default-first-option
                          clearable
                          placeholder="可读取或直接填写"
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
                        @click="workspace.fetchRetrieverCollections()"
                      >
                        读取集合
                      </ElButton>
                    </div>
                  </template>
                </template>

                <p class="text-sm leading-7 text-[var(--app-muted)]">
                  {{ workspace.retrieverSettingsHint.value }}
                </p>
              </div>
            </SectionPanel>

            <SectionPanel
              v-if="workspace.retrieverProbe.value"
              title="探测"
              description="查看推荐的检索方案。"
            >
              <div class="space-y-4">
                <div class="rounded-[var(--radius-sm)] bg-[var(--app-primary-soft)] px-4 py-3">
                  <p class="app-block-title">
                    推荐后端：{{ workspace.retrieverProbe.value.recommended_settings.provider }} /
                    {{ workspace.retrieverProbe.value.recommended_settings.vector_index_backend }}
                  </p>
                </div>

                <div class="grid gap-3 xl:grid-cols-2">
                  <div
                    v-for="check in workspace.retrieverProbe.value.checks"
                    :key="`probe-${check.name}-${check.message}`"
                    class="rounded-[var(--radius-sm)] border border-[var(--app-line)] bg-[var(--app-panel)] px-4 py-3"
                  >
                    <div class="flex items-center justify-between gap-3">
                      <span class="app-block-title">{{ check.name }}</span>
                      <span
                        class="text-[11px] font-semibold uppercase tracking-[0.08em]"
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
                    <p class="mt-2 text-sm leading-7 text-[var(--app-ink-secondary)]">{{ check.message }}</p>
                    <p v-if="check.suggestion" class="mt-2 text-sm leading-7 text-[var(--app-primary-strong)]">
                      建议：{{ check.suggestion }}
                    </p>
                  </div>
                </div>
              </div>
            </SectionPanel>

            <SectionPanel
              v-if="workspace.retrieverDiagnostics.value"
              title="诊断"
              description="查看最近一次检查结果。"
            >
              <div class="space-y-4">
                <div class="flex items-center justify-between gap-3 rounded-[var(--radius-sm)] bg-[var(--app-primary-soft)] px-4 py-3">
                  <p class="app-block-title">整体状态</p>
                  <span
                    class="text-sm font-semibold"
                    :class="
                      workspace.retrieverDiagnostics.value.overall_status === 'ok'
                        ? 'text-[var(--app-success)]'
                        : 'text-[var(--app-danger)]'
                    "
                  >
                    {{ workspace.retrieverDiagnostics.value.overall_status === 'ok' ? '通过' : '异常' }}
                  </span>
                </div>

                <div class="grid gap-3 xl:grid-cols-2">
                  <div
                    v-for="check in workspace.retrieverDiagnostics.value.checks"
                    :key="check.name"
                    class="rounded-[var(--radius-sm)] border border-[var(--app-line)] bg-[var(--app-panel)] px-4 py-3"
                  >
                    <div class="flex items-center justify-between gap-3">
                      <span class="app-block-title">{{ check.name }}</span>
                      <span
                        class="text-[11px] font-semibold uppercase tracking-[0.08em]"
                        :class="check.status === 'ok' ? 'text-[var(--app-success)]' : 'text-[var(--app-danger)]'"
                      >
                        {{ check.status }}
                      </span>
                    </div>
                    <p class="mt-2 text-sm leading-7 text-[var(--app-ink-secondary)]">{{ check.message }}</p>
                    <p v-if="check.suggestion" class="mt-2 text-sm leading-7 text-[var(--app-primary-strong)]">
                      建议：{{ check.suggestion }}
                    </p>
                  </div>
                </div>
              </div>
            </SectionPanel>
          </div>
        </ElTabPane>

        <ElTabPane name="prompts">
          <template #label>
            <span data-testid="settings-tab-prompts">审查口径</span>
          </template>

          <SectionPanel
            title="提示词"
            description="直接调整专家和仲裁口径。"
          >
            <template #actions>
              <ElButton
                size="small"
                :disabled="!workspace.promptSettingsDirty.value"
                @click="workspace.restorePromptSettings"
                >
                恢复
              </ElButton>
              <ElButton
                type="primary"
                size="small"
                :loading="workspace.loading.savePrompts"
                :disabled="!workspace.canSavePromptSettings.value"
                @click="workspace.savePromptConfiguration"
                >
                保存
              </ElButton>
            </template>

            <div class="space-y-5">
              <ElAlert
                v-if="!workspace.hasAdminToken.value"
                type="info"
                title="填写访问口令后可保存提示词。"
                :closable="false"
                show-icon
              />

              <div
                v-if="workspace.promptSettingsError.value"
                class="rounded-[var(--radius-sm)] bg-[var(--app-danger-soft)] px-4 py-3 text-sm text-[var(--app-danger)]"
              >
                {{ workspace.promptSettingsError.value }}
              </div>

              <article
                v-for="profile in workspace.promptProfiles.value"
                :key="profile.agent"
                class="space-y-4 rounded-[var(--radius-lg)] border border-[var(--app-line)] bg-[var(--app-panel)] px-4 py-4"
              >
                <div class="flex flex-wrap items-center justify-between gap-3">
                  <div>
                    <h4 class="app-block-title">{{ profile.label }}</h4>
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
                    placeholder="写明职责和输出要求"
                  />
                </label>

                <label class="space-y-1.5">
                  <span class="field-label">审查要求</span>
                  <ElInput
                    v-model="profile.review_instructions"
                    type="textarea"
                    :rows="4"
                    resize="vertical"
                    placeholder="写明重点检查项"
                  />
                </label>

                <label class="space-y-1.5">
                  <span class="field-label">工具使用要求</span>
                  <ElInput
                    v-model="profile.tool_requirements"
                    type="textarea"
                    :rows="3"
                    resize="vertical"
                    placeholder="写明何时读取依据"
                  />
                </label>

                <div class="grid gap-4 lg:grid-cols-3">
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

              <article
                v-if="workspace.arbitrationPromptProfile.value"
                data-testid="arbitration-prompt-card"
                class="space-y-4 rounded-[var(--radius-lg)] border border-[var(--app-line)] bg-[var(--app-panel)] px-4 py-4"
              >
                <div class="flex flex-wrap items-center justify-between gap-3">
                  <div>
                    <h4 class="app-block-title">{{ workspace.arbitrationPromptProfile.value.label }}</h4>
                    <p class="text-xs text-[var(--app-muted)]">
                      当前角色：仲裁聚合
                    </p>
                  </div>
                </div>

                <label class="space-y-1.5">
                  <span class="field-label">系统提示词</span>
                  <ElInput
                    v-model="workspace.arbitrationPromptProfile.value.system_prompt"
                    data-testid="arbitration-system-prompt"
                    type="textarea"
                    :rows="4"
                    resize="vertical"
                    placeholder="写明仲裁职责和边界"
                  />
                </label>

                <label class="space-y-1.5">
                  <span class="field-label">审查要求</span>
                  <ElInput
                    v-model="workspace.arbitrationPromptProfile.value.review_instructions"
                    data-testid="arbitration-review-instructions"
                    type="textarea"
                    :rows="4"
                    resize="vertical"
                    placeholder="写明如何识别跨域冲突与升级条件"
                  />
                </label>

                <label class="space-y-1.5">
                  <span class="field-label">工具使用要求</span>
                  <ElInput
                    v-model="workspace.arbitrationPromptProfile.value.tool_requirements"
                    data-testid="arbitration-tool-requirements"
                    type="textarea"
                    :rows="3"
                    resize="vertical"
                    placeholder="写明仲裁阶段是否允许补充依据"
                  />
                </label>
              </article>

              <p class="text-sm leading-7 text-[var(--app-muted)]">
                保存后，新发起的审查任务会立即使用最新专家与仲裁口径。
              </p>
            </div>
          </SectionPanel>
        </ElTabPane>
      </ElTabs>
    </div>
  </div>
</template>

<style scoped>
.settings-tabs :deep(.el-tabs__header) {
  margin-bottom: 1.5rem;
}

.settings-tabs :deep(.el-tabs__nav-wrap::after) {
  background-color: var(--app-line);
}

.settings-tabs :deep(.el-tabs__item) {
  height: 42px;
  color: var(--app-muted);
  font-weight: 600;
}

.settings-tabs :deep(.el-tabs__item.is-active) {
  color: var(--app-primary-strong);
}

.settings-tabs :deep(.el-tabs__active-bar) {
  height: 3px;
  border-radius: 999px;
  background: linear-gradient(135deg, var(--app-primary), #14b8a6);
}

.settings-tabs :deep(.el-tabs__content) {
  overflow: visible;
}
</style>

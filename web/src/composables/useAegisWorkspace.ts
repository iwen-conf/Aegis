import { computed, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'

import {
  createReviewFromFile,
  createReviewFromText,
  deleteKnowledge,
  exportReviewReport,
  getAdminOverview,
  getErrorMessage,
  getHealth,
  getLLMSettings,
  getPromptSettings,
  importKnowledge,
  probeRetrieverSettings,
  getRetrieverSettings,
  getReviewRuntime,
  getReviewReport,
  getTaskDetail,
  hasResponseStatus,
  listKnowledge,
  listLLMModels,
  listRetrieverCollections,
  listRetrieverEmbeddingModels,
  listReviewVersions,
  listReviews,
  rerunReview,
  upsertKnowledge,
  savePromptSettings,
  saveRetrieverSettings,
  saveLLMSettings,
  submitHumanReview,
  testRetrieverSettings,
  type WorkspaceConfig,
} from '@/lib/api'
import { notifyError, notifySuccess, notifyWarning } from '@/lib/notify'
import type {
  ContractReviewTask,
  CreateReviewSubmission,
  HealthPayload,
  HumanReviewSubmission,
  KnowledgeCatalog,
  KnowledgeCategory,
  KnowledgeSnippet,
  KnowledgeSummary,
  LLMModelOption,
  LLMProvider,
  LLMSettingsInput,
  LLMSettingsView,
  PromptProfile,
  PromptSettings,
  PromptSettingsInput,
  ReportFormat,
  RetrieverSettingsInput,
  RetrieverSettingsView,
  RetrieverProvider,
  RetrieverStrategy,
  RetrieverDiagnosticsView,
  RetrieverOption,
  RetrieverProbeView,
  ReviewAdminOverview,
  ReviewRuntimeState,
  ReviewTaskSummary,
  TaskStatus,
  VectorEmbeddingProvider,
  VectorIndexBackend,
} from '@/types/aegis'

const BASE_URL_STORAGE_KEY = 'aegis-workspace-base-url'
const ADMIN_TOKEN_STORAGE_KEY = 'aegis-workspace-admin-token'
const SCOPE_ID_STORAGE_KEY = 'aegis-workspace-scope-id'
const DEFAULT_LLM_BASE_URL = 'https://api.openai.com/v1'

interface LLMSettingsFormState {
  provider: LLMProvider
  baseUrl: string
  apiKey: string
  model: string
}

interface RetrieverSettingsFormState {
  provider: RetrieverProvider
  strategy: RetrieverStrategy
  resultLimit: number
  candidateLimit: number
  vectorEmbeddingProvider: VectorEmbeddingProvider
  vectorEmbeddingBaseUrl: string
  vectorEmbeddingApiKey: string
  vectorEmbeddingModel: string
  vectorEmbeddingDimensions: number
  vectorEmbeddingTimeoutSeconds: number
  vectorIndexBackend: VectorIndexBackend
  vectorQdrantBaseUrl: string
  vectorQdrantApiKey: string
  vectorQdrantCollection: string
  vectorQdrantTimeoutSeconds: number
}

function normalizeWorkspaceBaseUrl(value: string): string {
  const trimmed = value.trim()
  if (!trimmed || !import.meta.env.DEV || typeof window === 'undefined') {
    return trimmed
  }

  try {
    const parsed = new URL(trimmed)
    const isLocalBackend =
      (parsed.hostname === '127.0.0.1' || parsed.hostname === 'localhost') && parsed.port === '8080'

    if (isLocalBackend) {
      return ''
    }
  } catch {
    return trimmed
  }

  return trimmed
}

function readStoredValue(key: string, fallback = ''): string {
  if (typeof window === 'undefined') {
    return fallback
  }

  return window.localStorage.getItem(key) ?? fallback
}

function writeStoredValue(key: string, value: string) {
  if (typeof window === 'undefined') {
    return
  }

  if (value.trim()) {
    window.localStorage.setItem(key, value.trim())
    return
  }

  window.localStorage.removeItem(key)
}

function triggerDownload(blob: Blob, fileName: string) {
  if (typeof window === 'undefined') {
    return
  }

  const objectURL = window.URL.createObjectURL(blob)
  const link = window.document.createElement('a')
  link.href = objectURL
  link.download = fileName
  window.document.body.append(link)
  link.click()
  link.remove()

  window.setTimeout(() => {
    window.URL.revokeObjectURL(objectURL)
  }, 0)
}

function createAegisWorkspace() {
  const initialBaseUrl = normalizeWorkspaceBaseUrl(
    readStoredValue(BASE_URL_STORAGE_KEY, import.meta.env.VITE_AEGIS_BASE_URL ?? ''),
  )
  writeStoredValue(BASE_URL_STORAGE_KEY, initialBaseUrl)

  const baseUrl = ref(initialBaseUrl)
  const adminToken = ref(
    readStoredValue(
      ADMIN_TOKEN_STORAGE_KEY,
      import.meta.env.VITE_AEGIS_ACCESS_TOKEN ?? import.meta.env.VITE_AEGIS_ADMIN_TOKEN ?? '',
    ),
  )
  const scopeId = ref(
    readStoredValue(
      SCOPE_ID_STORAGE_KEY,
      import.meta.env.VITE_AEGIS_SCOPE_ID ?? '',
    ),
  )

  const health = ref<HealthPayload | null>(null)
  const overview = ref<ReviewAdminOverview | null>(null)
  const recentTasks = ref<ReviewTaskSummary[]>([])
  const knowledgeSnippets = ref<KnowledgeSnippet[]>([])
  const knowledgeSummary = ref<KnowledgeSummary | null>(null)
  const currentLLMSettings = ref<LLMSettingsView | null>(null)
  const currentPromptSettings = ref<PromptSettings | null>(null)
  const currentRetrieverSettings = ref<RetrieverSettingsView | null>(null)
  const retrieverDiagnostics = ref<RetrieverDiagnosticsView | null>(null)
  const retrieverProbe = ref<RetrieverProbeView | null>(null)
  const retrieverEmbeddingModels = ref<RetrieverOption[]>([])
  const retrieverCollections = ref<RetrieverOption[]>([])
  const promptProfiles = ref<PromptProfile[]>([])
  const llmModelOptions = ref<LLMModelOption[]>([])
  const llmSettingsError = ref('')
  const promptSettingsError = ref('')
  const retrieverSettingsError = ref('')
  const llmAPIKeyConfigured = ref(false)
  const vectorEmbeddingAPIKeyConfigured = ref(false)
  const vectorQdrantAPIKeyConfigured = ref(false)
  const selectedTask = ref<ContractReviewTask | null>(null)
  const selectedRuntime = ref<ReviewRuntimeState | null>(null)
  const taskVersions = ref<ReviewTaskSummary[]>([])
  const detailOpen = ref(false)
  const lastRefreshAt = ref<Date | null>(null)
  const activeDetailTaskID = ref('')
  const currentDownloadFormat = ref<ReportFormat | null>(null)

  const reviewFilters = reactive<{
    q: string
    status?: TaskStatus
  }>({
    q: '',
    status: undefined,
  })

  const knowledgeFilters = reactive<{
    q: string
    category: KnowledgeCategory
  }>({
    q: '',
    category: 'clause',
  })

  const humanReviewForm = reactive<HumanReviewSubmission>({
    reviewer: '法务负责人',
    action: 'needs_changes',
    notes: '请根据风险项逐条调整，并补充修订后的确认说明。',
  })

  const llmSettings = reactive<LLMSettingsFormState>({
    provider: 'rulebased',
    baseUrl: DEFAULT_LLM_BASE_URL,
    apiKey: '',
    model: '',
  })
  const retrieverSettings = reactive<RetrieverSettingsFormState>({
    provider: 'embedded',
    strategy: 'hybrid',
    resultLimit: 6,
    candidateLimit: 80,
    vectorEmbeddingProvider: 'hash',
    vectorEmbeddingBaseUrl: DEFAULT_LLM_BASE_URL,
    vectorEmbeddingApiKey: '',
    vectorEmbeddingModel: '',
    vectorEmbeddingDimensions: 128,
    vectorEmbeddingTimeoutSeconds: 15,
    vectorIndexBackend: 'memory',
    vectorQdrantBaseUrl: 'http://qdrant:6333',
    vectorQdrantApiKey: '',
    vectorQdrantCollection: 'aegis_knowledge',
    vectorQdrantTimeoutSeconds: 10,
  })

  const loading = reactive({
    workspace: false,
    recent: false,
    admin: false,
    settings: false,
    prompts: false,
    retriever: false,
    models: false,
    saveSettings: false,
    savePrompts: false,
    saveRetriever: false,
    testRetriever: false,
    probeRetriever: false,
    retrieverModels: false,
    retrieverCollections: false,
    knowledge: false,
    saveKnowledge: false,
    importKnowledge: false,
    deleteKnowledge: false,
    create: false,
    detail: false,
    report: false,
    versions: false,
    human: false,
    exportJson: false,
    exportMarkdown: false,
    rerun: false,
  })

  const workspaceError = ref('')
  const adminError = ref('')
  const createError = ref('')
  const detailError = ref('')
  const versionsError = ref('')

  const config = computed<WorkspaceConfig>(() => ({
    baseUrl: baseUrl.value.trim(),
    accessToken: adminToken.value.trim(),
    scopeId: scopeId.value.trim(),
  }))

  const hasAdminToken = computed(() => adminToken.value.trim().length > 0)
  const reportReady = computed(
    () =>
      Boolean(
        selectedTask.value?.report?.summary?.trim() ||
          selectedTask.value?.report?.recommended_next_step?.trim() ||
          selectedTask.value?.report?.risk_items?.length,
      ),
  )

  const canStartNewVersion = computed(() => {
    if (!selectedTask.value?.task_id) {
      return false
    }

    if (!selectedTask.value.original_text?.trim()) {
      return false
    }

    return (
      selectedTask.value.status !== 'pending' &&
      selectedTask.value.status !== 'awaiting_human_review'
    )
  })

  const liveTaskCount = computed(() => {
    const taskIDs = new Set<string>()

    for (const item of recentTasks.value) {
      const snapshot = item.runtime ?? item
      if (!item.task_id || (snapshot.status !== 'pending' && snapshot.status !== 'awaiting_human_review')) {
        continue
      }

      taskIDs.add(item.task_id)
    }

    const activeTaskID = activeDetailTaskID.value
    const activeStatus = selectedRuntime.value?.status ?? selectedTask.value?.status
    if (
      activeTaskID &&
      (activeStatus === 'pending' || activeStatus === 'awaiting_human_review')
    ) {
      taskIDs.add(activeTaskID)
    }

    return taskIDs.size
  })

  const usesExternalLLM = computed(() => llmSettings.provider === 'openai_compatible')
  const currentLLMProviderLabel = computed(() => {
    return currentLLMSettings.value?.provider === 'openai_compatible' ? 'OpenAI 兼容服务' : '内置审查'
  })
  const currentLLMStatusSummary = computed(() => {
    if (!currentLLMSettings.value) {
      return '正在读取当前生效配置。'
    }

    if (currentLLMSettings.value.provider === 'rulebased') {
      if (currentLLMSettings.value.api_key_configured) {
        return '当前服务端使用内置审查模式，但仍保留了一份已保存的外部访问密钥。'
      }

      return '当前服务端使用内置审查模式。'
    }

    const model = currentLLMSettings.value.model?.trim()
    if (!model) {
      return '当前服务端已切换到外部模型模式，但还没有选择模型。'
    }

    return `当前服务端使用 ${model}。`
  })
  const hasLLMAccessKey = computed(
    () => llmAPIKeyConfigured.value || llmSettings.apiKey.trim().length > 0,
  )
  const llmSettingsDirty = computed(() => {
    if (!currentLLMSettings.value) {
      return true
    }

    if (llmSettings.apiKey.trim()) {
      return true
    }

    return (
      currentLLMSettings.value.provider !== llmSettings.provider ||
      (currentLLMSettings.value.base_url?.trim() || DEFAULT_LLM_BASE_URL) !==
        (llmSettings.baseUrl.trim() || DEFAULT_LLM_BASE_URL) ||
      (currentLLMSettings.value.model?.trim() || '') !== llmSettings.model.trim()
    )
  })
  const promptSettingsDirty = computed(() => {
    const currentProfiles = currentPromptSettings.value?.profiles ?? []
    return JSON.stringify(currentProfiles) !== JSON.stringify(promptProfiles.value)
  })
  const retrieverSettingsDirty = computed(() => {
    if (!currentRetrieverSettings.value) {
      return true
    }
    if (retrieverSettings.vectorEmbeddingApiKey.trim() || retrieverSettings.vectorQdrantApiKey.trim()) {
      return true
    }
    return (
      currentRetrieverSettings.value.provider !== retrieverSettings.provider ||
      currentRetrieverSettings.value.strategy !== retrieverSettings.strategy ||
      currentRetrieverSettings.value.result_limit !== retrieverSettings.resultLimit ||
      currentRetrieverSettings.value.candidate_limit !== retrieverSettings.candidateLimit ||
      currentRetrieverSettings.value.vector_embedding_provider !== retrieverSettings.vectorEmbeddingProvider ||
      (currentRetrieverSettings.value.vector_embedding_base_url?.trim() || DEFAULT_LLM_BASE_URL) !==
        (retrieverSettings.vectorEmbeddingBaseUrl.trim() || DEFAULT_LLM_BASE_URL) ||
      (currentRetrieverSettings.value.vector_embedding_model?.trim() || '') !== retrieverSettings.vectorEmbeddingModel.trim() ||
      currentRetrieverSettings.value.vector_embedding_dimensions !== retrieverSettings.vectorEmbeddingDimensions ||
      currentRetrieverSettings.value.vector_embedding_timeout_seconds !== retrieverSettings.vectorEmbeddingTimeoutSeconds ||
      currentRetrieverSettings.value.vector_index_backend !== retrieverSettings.vectorIndexBackend ||
      (currentRetrieverSettings.value.vector_qdrant_base_url?.trim() || '') !== retrieverSettings.vectorQdrantBaseUrl.trim() ||
      (currentRetrieverSettings.value.vector_qdrant_collection?.trim() || '') !== retrieverSettings.vectorQdrantCollection.trim() ||
      currentRetrieverSettings.value.vector_qdrant_timeout_seconds !== retrieverSettings.vectorQdrantTimeoutSeconds
    )
  })
  const canSaveLLMSettings = computed(() => {
    if (!llmSettingsDirty.value) {
      return false
    }

    if (!usesExternalLLM.value) {
      return true
    }

    return hasLLMAccessKey.value && llmSettings.model.trim().length > 0
  })
  const canSavePromptSettings = computed(() => {
    if (!promptSettingsDirty.value || loading.savePrompts) {
      return false
    }

    return promptProfiles.value.every((profile) => {
      return profile.system_prompt.trim().length > 0 && profile.review_instructions.trim().length > 0
    })
  })
  const usesVectorStoreRetriever = computed(() => retrieverSettings.provider === 'vectorstore')
  const usesOpenAIEmbeddings = computed(
    () => usesVectorStoreRetriever.value && retrieverSettings.vectorEmbeddingProvider === 'openai_compatible',
  )
  const usesQdrantIndex = computed(
    () => usesVectorStoreRetriever.value && retrieverSettings.vectorIndexBackend === 'qdrant',
  )
  const canSaveRetrieverSettings = computed(() => {
    if (!retrieverSettingsDirty.value || loading.saveRetriever) {
      return false
    }
    if (retrieverSettings.resultLimit <= 0 || retrieverSettings.candidateLimit <= 0) {
      return false
    }
    if (!usesVectorStoreRetriever.value) {
      return true
    }
    if (usesOpenAIEmbeddings.value) {
      const hasKey = vectorEmbeddingAPIKeyConfigured.value || retrieverSettings.vectorEmbeddingApiKey.trim().length > 0
      if (!hasKey || !retrieverSettings.vectorEmbeddingModel.trim()) {
        return false
      }
    }
    if (usesQdrantIndex.value && !retrieverSettings.vectorQdrantBaseUrl.trim()) {
      return false
    }
    return true
  })
  const canTestRetrieverSettings = computed(() => {
    if (loading.testRetriever) {
      return false
    }
    if (!usesVectorStoreRetriever.value) {
      return true
    }
    if (usesOpenAIEmbeddings.value) {
      const hasKey = vectorEmbeddingAPIKeyConfigured.value || retrieverSettings.vectorEmbeddingApiKey.trim().length > 0
      if (!hasKey || !retrieverSettings.vectorEmbeddingModel.trim()) {
        return false
      }
    }
    if (usesQdrantIndex.value && !retrieverSettings.vectorQdrantBaseUrl.trim()) {
      return false
    }
    return true
  })
  const canProbeRetrieverSettings = computed(() => !loading.probeRetriever)
  const retrieverSettingsHint = computed(() => {
    if (!usesVectorStoreRetriever.value) {
      return '当前检索后端不依赖外部向量服务，保存后会直接使用新的召回方式。'
    }
    if (usesOpenAIEmbeddings.value && usesQdrantIndex.value) {
      return '当前会同时校验 Embedding 服务和 Qdrant 索引，请确保两边地址、模型和访问凭据都已填写。'
    }
    if (usesOpenAIEmbeddings.value) {
      return '当前会调用外部 Embedding 服务生成向量，请确认地址、模型和访问密钥有效。'
    }
    if (usesQdrantIndex.value) {
      return '当前会把向量写入 Qdrant，请确认地址、Collection 名称和访问凭据有效。'
    }
    return '当前使用本地 Hash 向量和内存索引，适合本地开发和演示。'
  })
  const canDisableExternalLLM = computed(() => {
    if (!currentLLMSettings.value || loading.saveSettings) {
      return false
    }

    return currentLLMSettings.value.provider === 'openai_compatible'
  })
  const canClearSavedLLMAPIKey = computed(() => {
    if (!currentLLMSettings.value || loading.saveSettings) {
      return false
    }

    return (
      currentLLMSettings.value.provider === 'rulebased' &&
      currentLLMSettings.value.api_key_configured
    )
  })
  const llmAPIKeyHint = computed(() => {
    if (usesExternalLLM.value) {
      if (llmAPIKeyConfigured.value) {
        return '当前已保存访问密钥。留空保存会继续沿用。'
      }

      return '填写访问密钥后，才能读取可用模型并保存设置。'
    }

    if (currentLLMSettings.value?.api_key_configured) {
      return '当前已切回内置审查；如果不再需要外部模型，可直接清除已保存的访问密钥。'
    }

    return '当前使用内置审查模式，无需额外填写模型服务信息。'
  })

  watch(
    () => reviewFilters.status,
    (nextStatus, previousStatus) => {
      if (nextStatus !== previousStatus) {
        void loadHealthAndRecentTasks()
      }
    },
  )

  watch(
    () => knowledgeFilters.category,
    (nextCategory, previousCategory) => {
      if (nextCategory !== previousCategory) {
        void loadKnowledgeOnly()
      }
    },
  )

  watch(
    () => llmSettings.provider,
    (nextProvider, previousProvider) => {
      if (nextProvider === previousProvider) {
        return
      }

      llmSettingsError.value = ''
      if (nextProvider === 'rulebased') {
        llmModelOptions.value = []
        return
      }

      if (!llmSettings.baseUrl.trim()) {
        llmSettings.baseUrl = DEFAULT_LLM_BASE_URL
      }
    },
  )

  watch(
    () => retrieverSettings.provider,
    (nextProvider, previousProvider) => {
      if (nextProvider === previousProvider) {
        return
      }

      retrieverSettingsError.value = ''
      retrieverDiagnostics.value = null
      retrieverProbe.value = null
      if (nextProvider !== 'vectorstore') {
        retrieverEmbeddingModels.value = []
        retrieverCollections.value = []
        return
      }

      void syncRetrieverOptions({ silent: true })
    },
  )

  watch(
    () => retrieverSettings.vectorEmbeddingProvider,
    (nextProvider, previousProvider) => {
      if (nextProvider === previousProvider) {
        return
      }

      retrieverDiagnostics.value = null
      if (nextProvider !== 'openai_compatible') {
        retrieverEmbeddingModels.value = []
        retrieverSettings.vectorEmbeddingApiKey = ''
        return
      }

      void syncRetrieverOptions({ silent: true })
    },
  )

  watch(
    () => retrieverSettings.vectorIndexBackend,
    (nextBackend, previousBackend) => {
      if (nextBackend === previousBackend) {
        return
      }

      retrieverDiagnostics.value = null
      if (nextBackend !== 'qdrant') {
        retrieverCollections.value = []
        retrieverSettings.vectorQdrantApiKey = ''
        return
      }

      void syncRetrieverOptions({ silent: true })
    },
  )

  watch(
    () => retrieverSettings.vectorEmbeddingBaseUrl,
    () => {
      retrieverDiagnostics.value = null
      retrieverProbe.value = null
      retrieverEmbeddingModels.value = []
    },
  )

  watch(
    () => retrieverSettings.vectorQdrantBaseUrl,
    () => {
      retrieverDiagnostics.value = null
      retrieverProbe.value = null
      retrieverCollections.value = []
    },
  )

  function syncHumanReviewForm(task: ContractReviewTask) {
    if (task.human_decision?.reviewer?.trim()) {
      humanReviewForm.reviewer = task.human_decision.reviewer
    }

    if (task.human_decision?.action) {
      humanReviewForm.action = task.human_decision.action
    }

    if (task.human_decision?.notes?.trim()) {
      humanReviewForm.notes = task.human_decision.notes
    }
  }

  function mergeTaskRuntime(
    task: ContractReviewTask,
    runtime: ReviewRuntimeState | null | undefined,
  ): ContractReviewTask {
    if (!runtime) {
      return task
    }

    return {
      ...task,
      status: runtime.status ?? task.status,
      current_stage: runtime.current_stage ?? task.current_stage,
      needs_human_review: runtime.needs_human_review ?? task.needs_human_review,
      last_error: runtime.last_error ?? task.last_error,
    }
  }

  function buildRuntimeSnapshot(task: ContractReviewTask): ReviewRuntimeState {
    return {
      task_id: task.task_id,
      status: task.status,
      current_stage: task.current_stage,
      needs_human_review: task.needs_human_review,
      last_error: task.last_error,
      updated_at_unix: task.updated_at
        ? Math.floor(new Date(task.updated_at).getTime() / 1000)
        : undefined,
    }
  }

  function setSelectedTaskState(
    task: ContractReviewTask,
    runtime?: ReviewRuntimeState | null,
  ) {
    const nextRuntime = runtime ?? buildRuntimeSnapshot(task)
    selectedRuntime.value = nextRuntime
    selectedTask.value = mergeTaskRuntime(task, nextRuntime)
    syncHumanReviewForm(selectedTask.value)
  }

  async function loadWorkspaceOnly() {
    loading.recent = true
    workspaceError.value = ''

    try {
      const [healthResponse, reviewResponse] = await Promise.all([
        getHealth(config.value),
        listReviews(config.value, {
          limit: 8,
          q: reviewFilters.q.trim() || undefined,
          status: reviewFilters.status,
        }),
      ])

      health.value = healthResponse.data
      recentTasks.value = reviewResponse.data.items ?? []
    } catch (error) {
      const msg = getErrorMessage(error)
      workspaceError.value = msg
      ElMessage.error(msg)
    } finally {
      loading.recent = false
    }
  }

  async function loadAdminPanels() {
    if (!hasAdminToken.value) {
      overview.value = null
      knowledgeSnippets.value = []
      knowledgeSummary.value = null
      adminError.value = ''
      loading.admin = false
      loading.knowledge = false
      return
    }

    await Promise.all([loadAdminOverviewOnly(), loadKnowledgeCatalogOnly()])
  }

  function applyLLMSettingsView(settings: LLMSettingsView) {
    currentLLMSettings.value = { ...settings }
    llmSettings.provider = settings.provider ?? 'rulebased'
    llmSettings.baseUrl = settings.base_url?.trim() || DEFAULT_LLM_BASE_URL
    llmSettings.model = settings.model?.trim() || ''
    llmSettings.apiKey = ''
    llmAPIKeyConfigured.value = Boolean(settings.api_key_configured)
  }

  function clonePromptProfile(profile: PromptProfile): PromptProfile {
    return {
      agent: profile.agent,
      label: profile.label,
      system_prompt: profile.system_prompt,
      review_instructions: profile.review_instructions,
      tool_requirements: profile.tool_requirements,
      max_context_chars: profile.max_context_chars,
      max_knowledge_snippets: profile.max_knowledge_snippets,
      max_knowledge_chars: profile.max_knowledge_chars,
      require_external_lookup: profile.require_external_lookup,
    }
  }

  function applyPromptSettingsView(settings: PromptSettings) {
    currentPromptSettings.value = {
      profiles: (settings.profiles ?? []).map(clonePromptProfile),
      updated_at: settings.updated_at,
    }
    promptProfiles.value = (settings.profiles ?? []).map(clonePromptProfile)
  }

  function applyRetrieverSettingsView(settings: RetrieverSettingsView) {
    currentRetrieverSettings.value = { ...settings }
    retrieverSettings.provider = settings.provider ?? 'embedded'
    retrieverSettings.strategy = settings.strategy ?? 'hybrid'
    retrieverSettings.resultLimit = settings.result_limit ?? 6
    retrieverSettings.candidateLimit = settings.candidate_limit ?? 80
    retrieverSettings.vectorEmbeddingProvider = settings.vector_embedding_provider ?? 'hash'
    retrieverSettings.vectorEmbeddingBaseUrl = settings.vector_embedding_base_url?.trim() || DEFAULT_LLM_BASE_URL
    retrieverSettings.vectorEmbeddingApiKey = ''
    retrieverSettings.vectorEmbeddingModel = settings.vector_embedding_model?.trim() || ''
    retrieverSettings.vectorEmbeddingDimensions = settings.vector_embedding_dimensions ?? 128
    retrieverSettings.vectorEmbeddingTimeoutSeconds = settings.vector_embedding_timeout_seconds ?? 15
    retrieverSettings.vectorIndexBackend = settings.vector_index_backend ?? 'memory'
    retrieverSettings.vectorQdrantBaseUrl = settings.vector_qdrant_base_url?.trim() || 'http://qdrant:6333'
    retrieverSettings.vectorQdrantApiKey = ''
    retrieverSettings.vectorQdrantCollection = settings.vector_qdrant_collection?.trim() || 'aegis_knowledge'
    retrieverSettings.vectorQdrantTimeoutSeconds = settings.vector_qdrant_timeout_seconds ?? 10
    vectorEmbeddingAPIKeyConfigured.value = Boolean(settings.vector_embedding_api_key_configured)
    vectorQdrantAPIKeyConfigured.value = Boolean(settings.vector_qdrant_api_key_configured)
  }

  function buildLLMSettingsInput(): LLMSettingsInput {
    const apiKey = llmSettings.apiKey.trim()
    const input: LLMSettingsInput = {
      provider: llmSettings.provider,
      base_url: llmSettings.baseUrl.trim() || DEFAULT_LLM_BASE_URL,
      model: llmSettings.model.trim(),
    }

    if (apiKey) {
      input.api_key = apiKey
    } else if (llmAPIKeyConfigured.value) {
      input.keep_existing_api_key = true
    }

    return input
  }

  function buildPromptSettingsInput(): PromptSettingsInput {
    return {
      profiles: promptProfiles.value.map(clonePromptProfile),
    }
  }

  function buildRetrieverSettingsInput(): RetrieverSettingsInput {
    const input: RetrieverSettingsInput = {
      provider: retrieverSettings.provider,
      strategy: retrieverSettings.strategy,
      result_limit: retrieverSettings.resultLimit,
      candidate_limit: retrieverSettings.candidateLimit,
      vector_embedding_provider: retrieverSettings.vectorEmbeddingProvider,
      vector_embedding_base_url: retrieverSettings.vectorEmbeddingBaseUrl.trim() || DEFAULT_LLM_BASE_URL,
      vector_embedding_model: retrieverSettings.vectorEmbeddingModel.trim(),
      vector_embedding_dimensions: retrieverSettings.vectorEmbeddingDimensions,
      vector_embedding_timeout_seconds: retrieverSettings.vectorEmbeddingTimeoutSeconds,
      vector_index_backend: retrieverSettings.vectorIndexBackend,
      vector_qdrant_base_url: retrieverSettings.vectorQdrantBaseUrl.trim(),
      vector_qdrant_collection: retrieverSettings.vectorQdrantCollection.trim(),
      vector_qdrant_timeout_seconds: retrieverSettings.vectorQdrantTimeoutSeconds,
    }

    const embeddingKey = retrieverSettings.vectorEmbeddingApiKey.trim()
    if (embeddingKey) {
      input.vector_embedding_api_key = embeddingKey
    } else if (vectorEmbeddingAPIKeyConfigured.value) {
      input.keep_existing_vector_embedding_api_key = true
    }

    const qdrantKey = retrieverSettings.vectorQdrantApiKey.trim()
    if (qdrantKey) {
      input.vector_qdrant_api_key = qdrantKey
    } else if (vectorQdrantAPIKeyConfigured.value) {
      input.keep_existing_vector_qdrant_api_key = true
    }

    return input
  }

  async function loadLLMSettingsOnly() {
    loading.settings = true
    llmSettingsError.value = ''

    try {
      const response = await getLLMSettings(config.value)
      applyLLMSettingsView(response.data)

      if (response.data.provider === 'openai_compatible' && response.data.api_key_configured) {
        await fetchLLMModels({ silent: true })
      } else {
        llmModelOptions.value = []
      }
    } catch (error) {
      llmSettingsError.value = getErrorMessage(error)
    } finally {
      loading.settings = false
    }
  }

  async function loadPromptSettingsOnly() {
    loading.prompts = true
    promptSettingsError.value = ''

    try {
      const response = await getPromptSettings(config.value)
      applyPromptSettingsView(response.data)
    } catch (error) {
      promptSettingsError.value = getErrorMessage(error)
    } finally {
      loading.prompts = false
    }
  }

  async function loadRetrieverSettingsOnly() {
    loading.retriever = true
    retrieverSettingsError.value = ''

    try {
      const response = await getRetrieverSettings(config.value)
      applyRetrieverSettingsView(response.data)
      await syncRetrieverOptions({ silent: true })
    } catch (error) {
      retrieverSettingsError.value = getErrorMessage(error)
    } finally {
      loading.retriever = false
    }
  }

  async function prepareSettingsPanel() {
    await Promise.all([loadLLMSettingsOnly(), loadPromptSettingsOnly(), loadRetrieverSettingsOnly()])
  }

  async function restoreLLMSettings() {
    if (!currentLLMSettings.value) {
      await loadLLMSettingsOnly()
      return
    }

    applyLLMSettingsView(currentLLMSettings.value)
    llmSettingsError.value = ''

    if (currentLLMSettings.value.provider === 'openai_compatible' && currentLLMSettings.value.api_key_configured) {
      await fetchLLMModels({ silent: true })
      return
    }

    llmModelOptions.value = []
  }

  async function restorePromptSettings() {
    if (!currentPromptSettings.value) {
      await loadPromptSettingsOnly()
      return
    }

    applyPromptSettingsView(currentPromptSettings.value)
    promptSettingsError.value = ''
  }

  async function restoreRetrieverSettings() {
    if (!currentRetrieverSettings.value) {
      await loadRetrieverSettingsOnly()
      return
    }

    applyRetrieverSettingsView(currentRetrieverSettings.value)
    retrieverSettingsError.value = ''
    await syncRetrieverOptions({ silent: true })
  }

  async function fetchLLMModels(options?: { silent?: boolean }) {
    if (!usesExternalLLM.value) {
      llmModelOptions.value = []
      return
    }

    loading.models = true
    llmSettingsError.value = ''

    try {
      const response = await listLLMModels(config.value, buildLLMSettingsInput())
      llmModelOptions.value = response.data.items ?? []

      if (!llmSettings.model.trim() && llmModelOptions.value[0]?.id) {
        llmSettings.model = llmModelOptions.value[0].id
      }

      if (!options?.silent) {
        notifySuccess('可选模型列表已更新。')
      }
    } catch (error) {
      const message = getErrorMessage(error)
      llmSettingsError.value = message
      if (!options?.silent) {
        notifyError(message)
      }
    } finally {
      loading.models = false
    }
  }

  async function saveLLMConfiguration() {
    if (!canSaveLLMSettings.value) {
      notifyError('请先补全模型服务信息，再保存设置。')
      return
    }

    loading.saveSettings = true
    llmSettingsError.value = ''

    try {
      const response = await saveLLMSettings(config.value, buildLLMSettingsInput())
      applyLLMSettingsView(response.data)
      notifySuccess('模型设置已保存并立即生效。')
    } catch (error) {
      const message = getErrorMessage(error)
      llmSettingsError.value = message
      notifyError(message)
    } finally {
      loading.saveSettings = false
    }
  }

  async function savePromptConfiguration() {
    if (!canSavePromptSettings.value) {
      notifyError('请先完善每位专家的提示词和审查要求，再保存设置。')
      return
    }

    loading.savePrompts = true
    promptSettingsError.value = ''

    try {
      const response = await savePromptSettings(config.value, buildPromptSettingsInput())
      applyPromptSettingsView(response.data)
      notifySuccess('提示词设置已保存并立即生效。')
    } catch (error) {
      const message = getErrorMessage(error)
      promptSettingsError.value = message
      notifyError(message)
    } finally {
      loading.savePrompts = false
    }
  }

  async function saveRetrieverConfiguration() {
    if (!canSaveRetrieverSettings.value) {
      notifyError('请先补全检索后端和向量服务信息，再保存设置。')
      return
    }

    loading.saveRetriever = true
    retrieverSettingsError.value = ''

    try {
      const response = await saveRetrieverSettings(config.value, buildRetrieverSettingsInput())
      applyRetrieverSettingsView(response.data)
      await syncRetrieverOptions({ silent: true, preferSelection: false })
      notifySuccess('检索设置已保存并立即生效。')
    } catch (error) {
      const message = getErrorMessage(error)
      retrieverSettingsError.value = message
      notifyError(message)
    } finally {
      loading.saveRetriever = false
    }
  }

  async function testRetrieverConfiguration() {
    if (!canTestRetrieverSettings.value) {
      notifyError('请先补全检索诊断所需的连接信息。')
      return
    }

    loading.testRetriever = true
    retrieverSettingsError.value = ''

    try {
      const response = await testRetrieverSettings(config.value, buildRetrieverSettingsInput())
      retrieverDiagnostics.value = response.data
      await syncRetrieverOptions({ silent: true, preferSelection: false })
      if (response.data.overall_status === 'ok') {
        notifySuccess('检索连接测试通过。')
      } else {
        notifyWarning('检索连接测试发现问题，请查看诊断结果。')
      }
    } catch (error) {
      const message = getErrorMessage(error)
      retrieverSettingsError.value = message
      notifyError(message)
    } finally {
      loading.testRetriever = false
    }
  }

  async function applySuggestedRetrieverDefaults() {
    loading.probeRetriever = true
    retrieverSettingsError.value = ''

    try {
      const response = await probeRetrieverSettings(config.value, buildRetrieverSettingsInput())
      retrieverProbe.value = response.data
      applyRetrieverSettingsView(response.data.recommended_settings)
      await syncRetrieverOptions({ silent: true, preferSelection: true })

      if (response.data.checks.some((check) => check.status === 'ok')) {
        notifySuccess('已根据当前环境填充检索建议。')
      } else {
        notifyWarning('已应用基础检索建议，请查看环境探测结果。')
      }
    } catch (error) {
      const message = getErrorMessage(error)
      retrieverSettingsError.value = message
      notifyError(message)
    } finally {
      loading.probeRetriever = false
    }
  }

  async function fetchRetrieverEmbeddingModels(options?: { silent?: boolean; preferSelection?: boolean }) {
    loading.retrieverModels = true
    retrieverSettingsError.value = ''

    try {
      const response = await listRetrieverEmbeddingModels(config.value, buildRetrieverSettingsInput())
      retrieverEmbeddingModels.value = response.data.items ?? []
      if (
        (!retrieverSettings.vectorEmbeddingModel.trim() || options?.preferSelection) &&
        retrieverEmbeddingModels.value[0]?.id
      ) {
        retrieverSettings.vectorEmbeddingModel = retrieverEmbeddingModels.value[0].id
      }
      if (!options?.silent) {
        notifySuccess('可用 Embedding 模型列表已更新。')
      }
    } catch (error) {
      const message = getErrorMessage(error)
      retrieverSettingsError.value = message
      if (!options?.silent) {
        notifyError(message)
      }
    } finally {
      loading.retrieverModels = false
    }
  }

  async function fetchRetrieverCollections(options?: { silent?: boolean; preferSelection?: boolean }) {
    loading.retrieverCollections = true
    retrieverSettingsError.value = ''

    try {
      const response = await listRetrieverCollections(config.value, buildRetrieverSettingsInput())
      retrieverCollections.value = response.data.items ?? []
      if (
        (!retrieverSettings.vectorQdrantCollection.trim() || options?.preferSelection) &&
        retrieverCollections.value[0]?.id
      ) {
        retrieverSettings.vectorQdrantCollection = retrieverCollections.value[0].id
      }
      if (!options?.silent) {
        notifySuccess('可用集合列表已更新。')
      }
    } catch (error) {
      const message = getErrorMessage(error)
      retrieverSettingsError.value = message
      if (!options?.silent) {
        notifyError(message)
      }
    } finally {
      loading.retrieverCollections = false
    }
  }

  async function syncRetrieverOptions(options?: { silent?: boolean; preferSelection?: boolean }) {
    if (!usesVectorStoreRetriever.value) {
      retrieverEmbeddingModels.value = []
      retrieverCollections.value = []
      return
    }

    const jobs: Promise<unknown>[] = []
    const hasEmbeddingKey =
      vectorEmbeddingAPIKeyConfigured.value || retrieverSettings.vectorEmbeddingApiKey.trim().length > 0
    if (usesOpenAIEmbeddings.value && hasEmbeddingKey) {
      jobs.push(fetchRetrieverEmbeddingModels(options))
    } else {
      retrieverEmbeddingModels.value = []
    }

    if (usesQdrantIndex.value && retrieverSettings.vectorQdrantBaseUrl.trim()) {
      jobs.push(fetchRetrieverCollections(options))
    } else {
      retrieverCollections.value = []
    }

    if (jobs.length > 0) {
      await Promise.all(jobs)
    }
  }

  async function disableExternalLLM() {
    if (!canDisableExternalLLM.value) {
      return
    }

    loading.saveSettings = true
    llmSettingsError.value = ''

    try {
      const response = await saveLLMSettings(config.value, {
        provider: 'rulebased',
        base_url: DEFAULT_LLM_BASE_URL,
        model: '',
        clear_api_key: true,
      })

      llmModelOptions.value = []
      applyLLMSettingsView(response.data)
      notifySuccess('已切回内置审查，并清除已保存的外部访问密钥。')
    } catch (error) {
      const message = getErrorMessage(error)
      llmSettingsError.value = message
      notifyError(message)
    } finally {
      loading.saveSettings = false
    }
  }

  async function clearSavedLLMAPIKey() {
    if (!canClearSavedLLMAPIKey.value) {
      return
    }

    loading.saveSettings = true
    llmSettingsError.value = ''

    try {
      const response = await saveLLMSettings(config.value, {
        provider: 'rulebased',
        base_url: DEFAULT_LLM_BASE_URL,
        model: '',
        clear_api_key: true,
      })

      applyLLMSettingsView(response.data)
      notifySuccess('已清除已保存的外部访问密钥。')
    } catch (error) {
      const message = getErrorMessage(error)
      llmSettingsError.value = message
      notifyError(message)
    } finally {
      loading.saveSettings = false
    }
  }

  async function loadAdminOverviewOnly() {
    if (!hasAdminToken.value) {
      overview.value = null
      adminError.value = ''
      loading.admin = false
      return
    }

    loading.admin = true
    adminError.value = ''

    try {
      const response = await getAdminOverview(config.value, 8)
      overview.value = response.data
    } catch (error) {
      const msg = getErrorMessage(error)
      adminError.value = msg
      ElMessage.error(msg)
    } finally {
      loading.admin = false
    }
  }

  async function loadKnowledgeCatalogOnly() {
    if (!hasAdminToken.value) {
      knowledgeSnippets.value = []
      knowledgeSummary.value = null
      loading.knowledge = false
      return
    }

    loading.knowledge = true
    adminError.value = ''

    try {
      const response = await listKnowledge(config.value, {
        limit: 8,
        q: knowledgeFilters.q.trim() || undefined,
        category: knowledgeFilters.category,
      })

      knowledgeSnippets.value = response.data.items ?? []
      knowledgeSummary.value = response.data.summary ?? null
    } catch (error) {
      const msg = getErrorMessage(error)
      adminError.value = msg
      ElMessage.error(msg)
    } finally {
      loading.knowledge = false
    }
  }

  async function saveKnowledgeSnippet(category: KnowledgeCategory, snippet: KnowledgeSnippet) {
    loading.saveKnowledge = true
    adminError.value = ''

    try {
      await upsertKnowledge(config.value, { category, snippet })
      await loadKnowledgeCatalogOnly()
      notifySuccess('知识条目已保存。')
    } catch (error) {
      const message = getErrorMessage(error)
      adminError.value = message
      notifyError(message)
    } finally {
      loading.saveKnowledge = false
    }
  }

  async function importKnowledgeCatalog(catalog: KnowledgeCatalog) {
    loading.importKnowledge = true
    adminError.value = ''

    try {
      const response = await importKnowledge(config.value, catalog)
      knowledgeSummary.value = response.data
      await loadKnowledgeCatalogOnly()
      notifySuccess('知识库已更新。')
    } catch (error) {
      const message = getErrorMessage(error)
      adminError.value = message
      notifyError(message)
    } finally {
      loading.importKnowledge = false
    }
  }

  async function deleteKnowledgeSnippet(category: KnowledgeCategory, snippetID: string) {
    loading.deleteKnowledge = true
    adminError.value = ''

    try {
      await deleteKnowledge(config.value, category, snippetID)
      await loadKnowledgeCatalogOnly()
      notifySuccess('知识条目已删除。')
    } catch (error) {
      const message = getErrorMessage(error)
      adminError.value = message
      notifyError(message)
    } finally {
      loading.deleteKnowledge = false
    }
  }

  async function loadTaskVersions(taskID: string) {
    loading.versions = true
    versionsError.value = ''

    try {
      const response = await listReviewVersions(config.value, taskID)
      if (activeDetailTaskID.value !== taskID) {
        return
      }

      taskVersions.value = response.data.items ?? []
    } catch (error) {
      if (activeDetailTaskID.value !== taskID) {
        return
      }

      taskVersions.value = []
      const msg = getErrorMessage(error)
      versionsError.value = msg
      ElMessage.error(msg)
    } finally {
      if (activeDetailTaskID.value === taskID) {
        loading.versions = false
      }
    }
  }

  async function loadTaskReport(taskID: string) {
    loading.report = true

    try {
      const response = await getReviewReport(config.value, taskID)
      if (activeDetailTaskID.value !== taskID || !selectedTask.value) {
        return
      }

      selectedTask.value = {
        ...selectedTask.value,
        report: response.data,
      }
    } catch (error) {
      if (activeDetailTaskID.value !== taskID || !selectedTask.value) {
        return
      }

      if (hasResponseStatus(error, 404)) {
        selectedTask.value = {
          ...selectedTask.value,
          report: undefined,
        }
        return
      }

      const msg = getErrorMessage(error)
      detailError.value = msg
      ElMessage.error(msg)
    } finally {
      if (activeDetailTaskID.value === taskID) {
        loading.report = false
      }
    }
  }

  watch(activeDetailTaskID, (taskID) => {
    if (!taskID) {
      selectedTask.value = null
      selectedRuntime.value = null
      taskVersions.value = []
      detailError.value = ''
      versionsError.value = ''
    }
  })

  async function refreshWorkspace() {
    loading.workspace = true

    try {
      await Promise.all([loadWorkspaceOnly(), loadAdminPanels()])
      lastRefreshAt.value = new Date()
    } finally {
      loading.workspace = false
    }
  }

  async function loadHealthAndRecentTasks() {
    await loadWorkspaceOnly()
    lastRefreshAt.value = new Date()
  }

  async function loadKnowledgeOnly() {
    await loadKnowledgeCatalogOnly()
    lastRefreshAt.value = new Date()
  }

  function syncTaskLocation(taskID: string) {
    if (typeof window === 'undefined') {
      return
    }

    const url = new URL(window.location.href)
    url.searchParams.set('task', taskID)
    url.hash = ''
    const next = `${url.pathname}${url.search}`

    if (`${window.location.pathname}${window.location.search}` !== next) {
      window.history.replaceState(null, '', next)
    }
  }

  function closeTaskDetail() {
    detailOpen.value = false
    activeDetailTaskID.value = ''
    selectedTask.value = null
    selectedRuntime.value = null
    taskVersions.value = []
    detailError.value = ''
    versionsError.value = ''
    loading.detail = false
    loading.report = false
    loading.versions = false

    if (typeof window !== 'undefined') {
      const url = new URL(window.location.href)
      url.searchParams.delete('task')
      url.hash = ''
      window.history.replaceState(null, '', `${url.pathname}${url.search}`)
    }
  }

  async function openTaskDetail(taskID: string, options?: { syncHash?: boolean }) {
    if (options?.syncHash !== false) {
      syncTaskLocation(taskID)
    }

    activeDetailTaskID.value = taskID
    detailOpen.value = true
    loading.detail = true
    loading.report = true
    loading.versions = true
    detailError.value = ''
    versionsError.value = ''
    taskVersions.value = []

    try {
      const response = await getTaskDetail(config.value, taskID)
      if (activeDetailTaskID.value !== taskID) {
        return
      }

      setSelectedTaskState(response.data, response.runtime)
      await Promise.all([loadTaskVersions(taskID), loadTaskReport(taskID)])
    } catch (error) {
      if (activeDetailTaskID.value !== taskID) {
        return
      }

      selectedTask.value = null
      taskVersions.value = []
      loading.report = false
      loading.versions = false
      const msg = getErrorMessage(error)
      detailError.value = msg
      ElMessage.error(msg)
    } finally {
      if (activeDetailTaskID.value === taskID) {
        loading.detail = false
      }
    }
  }

  async function submitReview(submission: CreateReviewSubmission) {
    loading.create = true
    createError.value = ''

    try {
      const response =
        submission.mode === 'text'
          ? await createReviewFromText(config.value, submission)
          : await createReviewFromFile(config.value, submission)

      const nextTaskID = response.data.task_id
      if (nextTaskID) {
        await openTaskDetail(nextTaskID)
      } else {
        setSelectedTaskState(response.data, response.runtime)
        detailOpen.value = true
      }

      await refreshWorkspace()
      createError.value = ''
      notifySuccess('合同已提交，页面已同步最新进度。')
      return response.data
    } catch (error) {
      const message = getErrorMessage(error)
      createError.value = message
      notifyError(message)
      throw error
    } finally {
      loading.create = false
    }
  }

  async function submitDecision() {
    if (!selectedTask.value?.task_id) {
      return
    }

    loading.human = true

    try {
      const taskID = selectedTask.value.task_id
      const response = await submitHumanReview(config.value, taskID, {
        ...humanReviewForm,
      })

      setSelectedTaskState(response.data, response.runtime)
      await Promise.all([
        loadWorkspaceOnly(),
        loadAdminOverviewOnly(),
        loadTaskVersions(taskID),
        loadTaskReport(taskID),
      ])
      lastRefreshAt.value = new Date()
      notifySuccess('处理结论已提交，合同状态已更新。')
    } catch (error) {
      notifyError(getErrorMessage(error))
    } finally {
      loading.human = false
    }
  }

  async function downloadSelectedReport(format: ReportFormat) {
    if (!selectedTask.value?.task_id) {
      return
    }

    currentDownloadFormat.value = format
    if (format === 'json') {
      loading.exportJson = true
    } else {
      loading.exportMarkdown = true
    }

    try {
      const result = await exportReviewReport(config.value, selectedTask.value.task_id, format)
      triggerDownload(result.blob, result.fileName)
      notifySuccess(format === 'json' ? '结构化结果已开始下载。' : '可读报告已开始下载。')
    } catch (error) {
      notifyError(getErrorMessage(error))
    } finally {
      loading.exportJson = false
      loading.exportMarkdown = false
      currentDownloadFormat.value = null
    }
  }

  async function startNewVersion() {
    if (!selectedTask.value?.task_id) {
      return
    }

    loading.rerun = true

    try {
      const response = await rerunReview(config.value, selectedTask.value.task_id)
      const nextTaskID = response.data.task_id

      await Promise.all([loadWorkspaceOnly(), loadAdminOverviewOnly()])

      if (nextTaskID) {
        await openTaskDetail(nextTaskID)
      } else {
        setSelectedTaskState(response.data, response.runtime)
      }

      lastRefreshAt.value = new Date()
      notifySuccess('已创建新的审查版本，页面已切换到最新结果。')
    } catch (error) {
      notifyError(getErrorMessage(error))
    } finally {
      loading.rerun = false
    }
  }

  function saveConnection() {
    const normalizedBaseUrl = normalizeWorkspaceBaseUrl(baseUrl.value)
    baseUrl.value = normalizedBaseUrl
    writeStoredValue(BASE_URL_STORAGE_KEY, normalizedBaseUrl)
    writeStoredValue(ADMIN_TOKEN_STORAGE_KEY, adminToken.value)
    writeStoredValue(SCOPE_ID_STORAGE_KEY, scopeId.value)
    void refreshWorkspace()
    notifySuccess('连接设置已保存。')
  }

  async function refreshOpenTaskRuntime() {
    if (!detailOpen.value || !activeDetailTaskID.value || !selectedTask.value) {
      return
    }

    const taskID = activeDetailTaskID.value

    try {
      const response = await getReviewRuntime(config.value, taskID)
      if (activeDetailTaskID.value !== taskID || !selectedTask.value) {
        return
      }

      const previousStatus = selectedRuntime.value?.status ?? selectedTask.value.status
      const previousStage = selectedRuntime.value?.current_stage ?? selectedTask.value.current_stage

      selectedRuntime.value = response.data
      selectedTask.value = mergeTaskRuntime(selectedTask.value, response.data)

      const nextStatus = response.data.status ?? selectedTask.value.status
      const nextStage = response.data.current_stage ?? selectedTask.value.current_stage

      if (previousStatus !== nextStatus || previousStage !== nextStage) {
        const detailResponse = await getTaskDetail(config.value, taskID)
        if (activeDetailTaskID.value !== taskID) {
          return
        }

        setSelectedTaskState(detailResponse.data, detailResponse.runtime)
        await Promise.all([loadTaskVersions(taskID), loadTaskReport(taskID)])
        return
      }

      if (
        nextStatus === 'completed' ||
        nextStatus === 'awaiting_human_review' ||
        nextStage === 'report' ||
        nextStage === 'human_review'
      ) {
        await loadTaskReport(taskID)
      }
    } catch (error) {
      if (activeDetailTaskID.value === taskID) {
        const msg = getErrorMessage(error)
        detailError.value = msg
        ElMessage.error(msg)
      }
    }
  }

  async function refreshLiveWorkspace() {
    if (loading.create || loading.human || loading.rerun || loading.workspace) {
      return
    }

    const hasActiveDetailTask =
      detailOpen.value &&
      (selectedRuntime.value?.status === 'pending' ||
        selectedRuntime.value?.status === 'awaiting_human_review' ||
        selectedTask.value?.status === 'pending' ||
        selectedTask.value?.status === 'awaiting_human_review')

    const hasActiveListTask = recentTasks.value.some((item) => {
      const snapshot = item.runtime ?? item
      return snapshot.status === 'pending' || snapshot.status === 'awaiting_human_review'
    })

    if (!hasActiveDetailTask && !hasActiveListTask) {
      return
    }

    const jobs: Promise<unknown>[] = [loadWorkspaceOnly()]

    if (hasAdminToken.value) {
      jobs.push(loadAdminOverviewOnly())
    }

    if (hasActiveDetailTask) {
      jobs.push(refreshOpenTaskRuntime())
    }

    await Promise.all(jobs)
    lastRefreshAt.value = new Date()
  }

  return {
    adminError,
    adminToken,
    baseUrl,
    scopeId,
    canClearSavedLLMAPIKey,
    canDisableExternalLLM,
    canSaveLLMSettings,
    canSavePromptSettings,
    canProbeRetrieverSettings,
    canSaveRetrieverSettings,
    canTestRetrieverSettings,
    createError,
    currentPromptSettings,
    currentRetrieverSettings,
    retrieverDiagnostics,
    retrieverProbe,
    retrieverCollections,
    retrieverEmbeddingModels,
    detailError,
    detailOpen,
    fetchLLMModels,
    fetchRetrieverCollections,
    fetchRetrieverEmbeddingModels,
    hasAdminToken,
    health,
    humanReviewForm,
    knowledgeFilters,
    knowledgeSnippets,
    knowledgeSummary,
    lastRefreshAt,
    llmAPIKeyConfigured,
    llmAPIKeyHint,
    currentLLMProviderLabel,
    currentLLMStatusSummary,
    llmModelOptions,
    llmSettings,
    llmSettingsError,
    llmSettingsDirty,
    liveTaskCount,
    loading,
    deleteKnowledgeSnippet,
    downloadSelectedReport,
    closeTaskDetail,
    clearSavedLLMAPIKey,
    loadHealthAndRecentTasks,
    loadKnowledgeOnly,
    importKnowledgeCatalog,
    openTaskDetail,
    overview,
    prepareSettingsPanel,
    refreshLiveWorkspace,
    reportReady,
    recentTasks,
    refreshWorkspace,
    reviewFilters,
    promptProfiles,
    promptSettingsDirty,
    promptSettingsError,
    retrieverSettings,
    retrieverSettingsDirty,
    retrieverSettingsError,
    retrieverSettingsHint,
    restoreRetrieverSettings,
    saveConnection,
    saveKnowledgeSnippet,
    saveLLMConfiguration,
    savePromptConfiguration,
    applySuggestedRetrieverDefaults,
    saveRetrieverConfiguration,
    testRetrieverConfiguration,
    disableExternalLLM,
    restoreLLMSettings,
    restorePromptSettings,
    selectedTask,
    selectedRuntime,
    startNewVersion,
    submitDecision,
    submitReview,
    taskVersions,
    usesExternalLLM,
    usesOpenAIEmbeddings,
    usesQdrantIndex,
    usesVectorStoreRetriever,
    vectorEmbeddingAPIKeyConfigured,
    vectorQdrantAPIKeyConfigured,
    canStartNewVersion,
    versionsError,
    workspaceError,
  }
}

type AegisWorkspace = ReturnType<typeof createAegisWorkspace>

let workspaceInstance: AegisWorkspace | null = null

export function useAegisWorkspace(): AegisWorkspace {
  if (!workspaceInstance) {
    workspaceInstance = createAegisWorkspace()
  }

  return workspaceInstance
}

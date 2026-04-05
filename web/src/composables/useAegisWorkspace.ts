import { computed, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'

import {
  createReviewFromFile,
  createReviewFromText,
  exportReviewReport,
  getAdminOverview,
  getErrorMessage,
  getHealth,
  getLLMSettings,
  getPromptSettings,
  getReviewRuntime,
  getReviewReport,
  getTaskDetail,
  hasResponseStatus,
  listKnowledge,
  listLLMModels,
  listReviewVersions,
  listReviews,
  rerunReview,
  savePromptSettings,
  saveLLMSettings,
  submitHumanReview,
  type WorkspaceConfig,
} from '@/lib/api'
import { notifyError, notifySuccess } from '@/lib/notify'
import type {
  ContractReviewTask,
  CreateReviewSubmission,
  HealthPayload,
  HumanReviewSubmission,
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
  ReviewAdminOverview,
  ReviewRuntimeState,
  ReviewTaskSummary,
  TaskStatus,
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

export function useAegisWorkspace() {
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
  const promptProfiles = ref<PromptProfile[]>([])
  const llmModelOptions = ref<LLMModelOption[]>([])
  const llmSettingsError = ref('')
  const promptSettingsError = ref('')
  const llmAPIKeyConfigured = ref(false)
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

  const loading = reactive({
    workspace: false,
    recent: false,
    admin: false,
    settings: false,
    prompts: false,
    models: false,
    saveSettings: false,
    savePrompts: false,
    knowledge: false,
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

  async function prepareSettingsPanel() {
    await Promise.all([loadLLMSettingsOnly(), loadPromptSettingsOnly()])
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
    createError,
    currentPromptSettings,
    detailError,
    detailOpen,
    fetchLLMModels,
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
    downloadSelectedReport,
    closeTaskDetail,
    clearSavedLLMAPIKey,
    loadHealthAndRecentTasks,
    loadKnowledgeOnly,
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
    saveConnection,
    saveLLMConfiguration,
    savePromptConfiguration,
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
    canStartNewVersion,
    versionsError,
    workspaceError,
  }
}

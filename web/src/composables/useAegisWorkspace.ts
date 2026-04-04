import { computed, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'

import {
  createReviewFromFile,
  createReviewFromText,
  exportReviewReport,
  getAdminOverview,
  getErrorMessage,
  getHealth,
  getReviewRuntime,
  getReviewReport,
  getTaskDetail,
  hasResponseStatus,
  listKnowledge,
  listReviewVersions,
  listReviews,
  rerunReview,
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
  ReportFormat,
  ReviewAdminOverview,
  ReviewRuntimeState,
  ReviewTaskSummary,
  TaskStatus,
} from '@/types/aegis'

const BASE_URL_STORAGE_KEY = 'aegis-workspace-base-url'
const ADMIN_TOKEN_STORAGE_KEY = 'aegis-workspace-admin-token'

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

  const health = ref<HealthPayload | null>(null)
  const overview = ref<ReviewAdminOverview | null>(null)
  const recentTasks = ref<ReviewTaskSummary[]>([])
  const knowledgeSnippets = ref<KnowledgeSnippet[]>([])
  const knowledgeSummary = ref<KnowledgeSummary | null>(null)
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

  const loading = reactive({
    workspace: false,
    recent: false,
    admin: false,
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
  const detailError = ref('')
  const versionsError = ref('')

  const config = computed<WorkspaceConfig>(() => ({
    baseUrl: baseUrl.value.trim(),
    accessToken: adminToken.value.trim(),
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
      notifySuccess('合同已提交，页面已同步最新进度。')
      return response.data
    } catch (error) {
      notifyError(getErrorMessage(error))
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
    void refreshWorkspace()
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
    detailError,
    detailOpen,
    hasAdminToken,
    health,
    humanReviewForm,
    knowledgeFilters,
    knowledgeSnippets,
    knowledgeSummary,
    lastRefreshAt,
    liveTaskCount,
    loading,
    downloadSelectedReport,
    closeTaskDetail,
    loadHealthAndRecentTasks,
    loadKnowledgeOnly,
    openTaskDetail,
    overview,
    refreshLiveWorkspace,
    reportReady,
    recentTasks,
    refreshWorkspace,
    reviewFilters,
    saveConnection,
    selectedTask,
    selectedRuntime,
    startNewVersion,
    submitDecision,
    submitReview,
    taskVersions,
    canStartNewVersion,
    versionsError,
    workspaceError,
  }
}

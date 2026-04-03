import { computed, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'

import {
  createReviewFromFile,
  createReviewFromText,
  exportReviewReport,
  getAdminOverview,
  getErrorMessage,
  getHealth,
  getReviewReport,
  getTaskDetail,
  listKnowledge,
  listReviewVersions,
  listReviews,
  rerunReview,
  ApiError,
  submitHumanReview,
  type WorkspaceConfig,
} from '@/lib/api'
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
  ReviewTaskSummary,
  TaskStatus,
} from '@/types/aegis'

const BASE_URL_STORAGE_KEY = 'aegis-workspace-base-url'
const ADMIN_TOKEN_STORAGE_KEY = 'aegis-workspace-admin-token'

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
  const baseUrl = ref(readStoredValue(BASE_URL_STORAGE_KEY, import.meta.env.VITE_AEGIS_BASE_URL ?? ''))
  const adminToken = ref(
    readStoredValue(ADMIN_TOKEN_STORAGE_KEY, import.meta.env.VITE_AEGIS_ADMIN_TOKEN ?? ''),
  )

  const health = ref<HealthPayload | null>(null)
  const overview = ref<ReviewAdminOverview | null>(null)
  const recentTasks = ref<ReviewTaskSummary[]>([])
  const knowledgeSnippets = ref<KnowledgeSnippet[]>([])
  const knowledgeSummary = ref<KnowledgeSummary | null>(null)
  const selectedTask = ref<ContractReviewTask | null>(null)
  const taskVersions = ref<ReviewTaskSummary[]>([])
  const detailOpen = ref(false)
  const lastRefreshAt = ref<Date | null>(null)
  const activeDetailTaskID = ref('')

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
    adminToken: adminToken.value.trim(),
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
      versionsError.value = getErrorMessage(error)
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

      if (error instanceof ApiError && error.status === 404) {
        selectedTask.value = {
          ...selectedTask.value,
          report: undefined,
        }
        return
      }

      detailError.value = getErrorMessage(error)
    } finally {
      if (activeDetailTaskID.value === taskID) {
        loading.report = false
      }
    }
  }

  async function loadHealthAndRecentTasks() {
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
      workspaceError.value = getErrorMessage(error)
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
      return
    }

    loading.admin = true
    loading.knowledge = true
    adminError.value = ''

    try {
      const [overviewResponse, knowledgeResponse] = await Promise.all([
        getAdminOverview(config.value, 8),
        listKnowledge(config.value, {
          limit: 8,
          q: knowledgeFilters.q.trim() || undefined,
          category: knowledgeFilters.category,
        }),
      ])

      overview.value = overviewResponse.data
      knowledgeSnippets.value = knowledgeResponse.data.items ?? []
      knowledgeSummary.value = knowledgeResponse.data.summary ?? null
    } catch (error) {
      adminError.value = getErrorMessage(error)
    } finally {
      loading.admin = false
      loading.knowledge = false
    }
  }

  async function refreshWorkspace() {
    loading.workspace = true
    await Promise.all([loadHealthAndRecentTasks(), loadAdminPanels()])
    lastRefreshAt.value = new Date()
    loading.workspace = false
  }

  async function loadKnowledgeOnly() {
    await loadAdminPanels()
    lastRefreshAt.value = new Date()
  }

  async function openTaskDetail(taskID: string) {
    activeDetailTaskID.value = taskID
    loading.detail = true
    detailError.value = ''
    detailOpen.value = true
    taskVersions.value = []
    versionsError.value = ''
    loading.versions = true
    loading.report = true

    try {
      const response = await getTaskDetail(config.value, taskID)
      if (activeDetailTaskID.value !== taskID) {
        return
      }

      selectedTask.value = response.data
      syncHumanReviewForm(response.data)
      void loadTaskVersions(taskID)
      void loadTaskReport(taskID)
    } catch (error) {
      if (activeDetailTaskID.value !== taskID) {
        return
      }

      detailError.value = getErrorMessage(error)
      selectedTask.value = null
      taskVersions.value = []
      loading.versions = false
      loading.report = false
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

      selectedTask.value = response.data
      detailOpen.value = true
      if (response.data.task_id) {
        activeDetailTaskID.value = response.data.task_id
        taskVersions.value = []
        void loadTaskVersions(response.data.task_id)
        void loadTaskReport(response.data.task_id)
      }

      await refreshWorkspace()
      ElMessage.success('合同已提交，页面已同步最新进度。')
      return response.data
    } catch (error) {
      ElMessage.error(getErrorMessage(error))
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
      const response = await submitHumanReview(config.value, taskID, humanReviewForm)
      selectedTask.value = response.data
      syncHumanReviewForm(response.data)
      await Promise.all([loadTaskVersions(taskID), loadTaskReport(taskID)])
      await refreshWorkspace()
      ElMessage.success('处理结论已提交，合同状态已更新。')
    } catch (error) {
      ElMessage.error(getErrorMessage(error))
    } finally {
      loading.human = false
    }
  }

  async function downloadSelectedReport(format: ReportFormat) {
    if (!selectedTask.value?.task_id) {
      return
    }

    const loadingKey = format === 'json' ? 'exportJson' : 'exportMarkdown'
    loading[loadingKey] = true

    try {
      const result = await exportReviewReport(config.value, selectedTask.value.task_id, format)
      triggerDownload(result.blob, result.fileName)
      ElMessage.success(format === 'json' ? '结构化结果已开始下载。' : '可读报告已开始下载。')
    } catch (error) {
      ElMessage.error(getErrorMessage(error))
    } finally {
      loading[loadingKey] = false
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

      await refreshWorkspace()

      if (nextTaskID) {
        await openTaskDetail(nextTaskID)
      } else {
        selectedTask.value = response.data
      }

      ElMessage.success('已创建新的审查版本，页面已切换到最新结果。')
    } catch (error) {
      ElMessage.error(getErrorMessage(error))
    } finally {
      loading.rerun = false
    }
  }

  function saveConnection() {
    writeStoredValue(BASE_URL_STORAGE_KEY, baseUrl.value)
    writeStoredValue(ADMIN_TOKEN_STORAGE_KEY, adminToken.value)
    void refreshWorkspace()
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
    loading,
    downloadSelectedReport,
    openTaskDetail,
    overview,
    reportReady,
    recentTasks,
    refreshWorkspace,
    reviewFilters,
    saveConnection,
    selectedTask,
    startNewVersion,
    submitDecision,
    submitReview,
    taskVersions,
    canStartNewVersion,
    versionsError,
    workspaceError,
    loadHealthAndRecentTasks,
    loadKnowledgeOnly,
  }
}

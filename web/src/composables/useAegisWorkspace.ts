import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { ElMessage } from 'element-plus'
import { computed, reactive, ref, toRef, watch, watchEffect } from 'vue'

import {
  createReviewFromFile,
  createReviewFromText,
  exportReviewReport,
  getAdminOverview,
  getErrorMessage,
  getHealth,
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
  const queryClient = useQueryClient()

  const baseUrl = ref(readStoredValue(BASE_URL_STORAGE_KEY, import.meta.env.VITE_AEGIS_BASE_URL ?? ''))
  const adminToken = ref(
    readStoredValue(ADMIN_TOKEN_STORAGE_KEY, import.meta.env.VITE_AEGIS_ADMIN_TOKEN ?? ''),
  )

  const detailOpen = ref(false)
  const lastRefreshAt = ref<Date | null>(null)
  const activeDetailTaskID = ref('')
  const manualRefreshPending = ref(false)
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

  const normalizedBaseUrl = computed(() => baseUrl.value.trim())
  const normalizedAdminToken = computed(() => adminToken.value.trim())
  const reviewQueryText = computed(() => reviewFilters.q.trim())
  const reviewStatus = toRef(reviewFilters, 'status')
  const knowledgeQueryText = computed(() => knowledgeFilters.q.trim())
  const knowledgeCategory = toRef(knowledgeFilters, 'category')

  const config = computed<WorkspaceConfig>(() => ({
    baseUrl: normalizedBaseUrl.value,
    adminToken: normalizedAdminToken.value,
  }))

  const hasAdminToken = computed(() => normalizedAdminToken.value.length > 0)
  const detailEnabled = computed(() => activeDetailTaskID.value.trim().length > 0)

  const workspaceQueryKey = ['workspace', normalizedBaseUrl, reviewQueryText, reviewStatus] as const
  const adminQueryKey = [
    'admin-panels',
    normalizedBaseUrl,
    normalizedAdminToken,
    knowledgeQueryText,
    knowledgeCategory,
  ] as const
  const taskDetailQueryKey = ['task-detail', normalizedBaseUrl, activeDetailTaskID] as const
  const taskVersionsQueryKey = ['task-versions', normalizedBaseUrl, activeDetailTaskID] as const
  const taskReportQueryKey = ['task-report', normalizedBaseUrl, activeDetailTaskID] as const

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

  const workspaceQuery = useQuery({
    queryKey: workspaceQueryKey,
    queryFn: async () => {
      const [healthResponse, reviewResponse] = await Promise.all([
        getHealth(config.value),
        listReviews(config.value, {
          limit: 8,
          q: reviewQueryText.value || undefined,
          status: reviewStatus.value,
        }),
      ])

      return {
        health: healthResponse.data,
        recentTasks: reviewResponse.data.items ?? [],
      }
    },
  })

  const adminQuery = useQuery({
    queryKey: adminQueryKey,
    enabled: hasAdminToken,
    queryFn: async () => {
      const [overviewResponse, knowledgeResponse] = await Promise.all([
        getAdminOverview(config.value, 8),
        listKnowledge(config.value, {
          limit: 8,
          q: knowledgeQueryText.value || undefined,
          category: knowledgeCategory.value,
        }),
      ])

      return {
        overview: overviewResponse.data,
        knowledgeSnippets: knowledgeResponse.data.items ?? [],
        knowledgeSummary: knowledgeResponse.data.summary ?? null,
      }
    },
  })

  const taskDetailQuery = useQuery({
    queryKey: taskDetailQueryKey,
    enabled: detailEnabled,
    queryFn: async () => {
      const response = await getTaskDetail(config.value, activeDetailTaskID.value)
      return response.data
    },
  })

  const taskVersionsQuery = useQuery({
    queryKey: taskVersionsQueryKey,
    enabled: detailEnabled,
    queryFn: async () => {
      const response = await listReviewVersions(config.value, activeDetailTaskID.value)
      return response.data.items ?? []
    },
  })

  const taskReportQuery = useQuery({
    queryKey: taskReportQueryKey,
    enabled: detailEnabled,
    queryFn: async () => {
      try {
        const response = await getReviewReport(config.value, activeDetailTaskID.value)
        return response.data
      } catch (error) {
        if (hasResponseStatus(error, 404)) {
          return null
        }

        throw error
      }
    },
  })

  const createReviewMutation = useMutation({
    mutationFn: (submission: CreateReviewSubmission) =>
      submission.mode === 'text'
        ? createReviewFromText(config.value, submission)
        : createReviewFromFile(config.value, submission),
  })

  const submitDecisionMutation = useMutation({
    mutationFn: ({
      taskID,
      submission,
    }: {
      taskID: string
      submission: HumanReviewSubmission
    }) => submitHumanReview(config.value, taskID, submission),
  })

  const rerunReviewMutation = useMutation({
    mutationFn: (taskID: string) => rerunReview(config.value, taskID),
  })

  const downloadReportMutation = useMutation({
    mutationFn: ({
      taskID,
      format,
    }: {
      taskID: string
      format: ReportFormat
    }) => exportReviewReport(config.value, taskID, format),
  })

  const health = computed<HealthPayload | null>(() => workspaceQuery.data.value?.health ?? null)
  const recentTasks = computed<ReviewTaskSummary[]>(() => workspaceQuery.data.value?.recentTasks ?? [])
  const overview = computed<ReviewAdminOverview | null>(() =>
    hasAdminToken.value ? adminQuery.data.value?.overview ?? null : null,
  )
  const knowledgeSnippets = computed<KnowledgeSnippet[]>(() =>
    hasAdminToken.value ? adminQuery.data.value?.knowledgeSnippets ?? [] : [],
  )
  const knowledgeSummary = computed<KnowledgeSummary | null>(() =>
    hasAdminToken.value ? adminQuery.data.value?.knowledgeSummary ?? null : null,
  )
  const taskVersions = computed<ReviewTaskSummary[]>(() => taskVersionsQuery.data.value ?? [])
  const selectedTask = computed<ContractReviewTask | null>(() => {
    const task = taskDetailQuery.data.value ?? null
    if (!task) {
      return null
    }

    if (!taskReportQuery.isSuccess.value) {
      return task
    }

    return {
      ...task,
      report: taskReportQuery.data.value ?? undefined,
    }
  })

  const workspaceError = computed(() =>
    workspaceQuery.error.value ? getErrorMessage(workspaceQuery.error.value) : '',
  )
  const adminError = computed(() =>
    hasAdminToken.value && adminQuery.error.value ? getErrorMessage(adminQuery.error.value) : '',
  )
  const detailError = computed(() => {
    if (taskDetailQuery.error.value) {
      return getErrorMessage(taskDetailQuery.error.value)
    }

    if (taskReportQuery.error.value) {
      return getErrorMessage(taskReportQuery.error.value)
    }

    return ''
  })
  const versionsError = computed(() =>
    taskVersionsQuery.error.value ? getErrorMessage(taskVersionsQuery.error.value) : '',
  )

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

  watch(
    () => taskDetailQuery.data.value,
    (task) => {
      if (task) {
        syncHumanReviewForm(task)
      }
    },
  )

  watch(
    [
      () => workspaceQuery.dataUpdatedAt.value,
      () => adminQuery.dataUpdatedAt.value,
      () => taskDetailQuery.dataUpdatedAt.value,
    ],
    (timestamps) => {
      if (timestamps.some((timestamp) => timestamp > 0)) {
        lastRefreshAt.value = new Date()
      }
    },
  )

  watchEffect(() => {
    loading.workspace = manualRefreshPending.value
    loading.recent = workspaceQuery.isPending.value || workspaceQuery.isFetching.value
    loading.admin =
      hasAdminToken.value && (adminQuery.isPending.value || adminQuery.isFetching.value)
    loading.knowledge = loading.admin
    loading.detail =
      detailEnabled.value && (taskDetailQuery.isPending.value || taskDetailQuery.isFetching.value)
    loading.report =
      detailEnabled.value && (taskReportQuery.isPending.value || taskReportQuery.isFetching.value)
    loading.versions =
      detailEnabled.value &&
      (taskVersionsQuery.isPending.value || taskVersionsQuery.isFetching.value)
    loading.create = createReviewMutation.isPending.value
    loading.human = submitDecisionMutation.isPending.value
    loading.rerun = rerunReviewMutation.isPending.value
    loading.exportJson =
      downloadReportMutation.isPending.value && currentDownloadFormat.value === 'json'
    loading.exportMarkdown =
      downloadReportMutation.isPending.value && currentDownloadFormat.value === 'markdown'
  })

  async function refreshWorkspace() {
    manualRefreshPending.value = true

    try {
      await Promise.all([
        workspaceQuery.refetch(),
        hasAdminToken.value ? adminQuery.refetch() : Promise.resolve(),
      ])
      lastRefreshAt.value = new Date()
    } finally {
      manualRefreshPending.value = false
    }
  }

  async function loadHealthAndRecentTasks() {
    await workspaceQuery.refetch()
    lastRefreshAt.value = new Date()
  }

  async function loadKnowledgeOnly() {
    if (!hasAdminToken.value) {
      lastRefreshAt.value = new Date()
      return
    }

    await adminQuery.refetch()
    lastRefreshAt.value = new Date()
  }

  async function openTaskDetail(taskID: string) {
    activeDetailTaskID.value = taskID
    detailOpen.value = true

    await Promise.all([
      taskDetailQuery.refetch(),
      taskVersionsQuery.refetch(),
      taskReportQuery.refetch(),
    ])
  }

  async function submitReview(submission: CreateReviewSubmission) {
    try {
      const response = await createReviewMutation.mutateAsync(submission)
      const nextTaskID = response.data.task_id

      if (nextTaskID) {
        detailOpen.value = true
        activeDetailTaskID.value = nextTaskID
        queryClient.setQueryData(taskDetailQueryKey, response.data)
        await Promise.all([
          workspaceQuery.refetch(),
          hasAdminToken.value ? adminQuery.refetch() : Promise.resolve(),
          taskDetailQuery.refetch(),
          taskVersionsQuery.refetch(),
          taskReportQuery.refetch(),
        ])
      } else {
        await refreshWorkspace()
      }

      ElMessage.success('合同已提交，页面已同步最新进度。')
      return response.data
    } catch (error) {
      ElMessage.error(getErrorMessage(error))
      throw error
    }
  }

  async function submitDecision() {
    if (!selectedTask.value?.task_id) {
      return
    }

    try {
      const response = await submitDecisionMutation.mutateAsync({
        taskID: selectedTask.value.task_id,
        submission: { ...humanReviewForm },
      })

      queryClient.setQueryData(taskDetailQueryKey, response.data)
      syncHumanReviewForm(response.data)

      await Promise.all([
        workspaceQuery.refetch(),
        hasAdminToken.value ? adminQuery.refetch() : Promise.resolve(),
        taskDetailQuery.refetch(),
        taskVersionsQuery.refetch(),
        taskReportQuery.refetch(),
      ])

      ElMessage.success('处理结论已提交，合同状态已更新。')
    } catch (error) {
      ElMessage.error(getErrorMessage(error))
    }
  }

  async function downloadSelectedReport(format: ReportFormat) {
    if (!selectedTask.value?.task_id) {
      return
    }

    currentDownloadFormat.value = format

    try {
      const result = await downloadReportMutation.mutateAsync({
        taskID: selectedTask.value.task_id,
        format,
      })
      triggerDownload(result.blob, result.fileName)
      ElMessage.success(format === 'json' ? '结构化结果已开始下载。' : '可读报告已开始下载。')
    } catch (error) {
      ElMessage.error(getErrorMessage(error))
    } finally {
      currentDownloadFormat.value = null
    }
  }

  async function startNewVersion() {
    if (!selectedTask.value?.task_id) {
      return
    }

    try {
      const response = await rerunReviewMutation.mutateAsync(selectedTask.value.task_id)
      const nextTaskID = response.data.task_id

      await Promise.all([
        workspaceQuery.refetch(),
        hasAdminToken.value ? adminQuery.refetch() : Promise.resolve(),
      ])

      if (nextTaskID) {
        detailOpen.value = true
        activeDetailTaskID.value = nextTaskID
        queryClient.setQueryData(taskDetailQueryKey, response.data)
        await Promise.all([
          taskDetailQuery.refetch(),
          taskVersionsQuery.refetch(),
          taskReportQuery.refetch(),
        ])
      }

      ElMessage.success('已创建新的审查版本，页面已切换到最新结果。')
    } catch (error) {
      ElMessage.error(getErrorMessage(error))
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
    loadHealthAndRecentTasks,
    loadKnowledgeOnly,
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
  }
}

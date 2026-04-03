import type {
  ApiResponse,
  ContractReviewTask,
  CreateReviewFileSubmission,
  CreateReviewTextSubmission,
  HealthPayload,
  HumanReviewSubmission,
  KnowledgeCategory,
  KnowledgeListData,
  ReportFormat,
  ReviewReport,
  ReviewAdminOverview,
  ReviewTaskListData,
  TaskStatus,
} from '@/types/aegis'

export interface WorkspaceConfig {
  baseUrl: string
  adminToken: string
}

export interface ReviewListQuery {
  limit?: number
  q?: string
  status?: TaskStatus
}

export interface KnowledgeListQuery {
  category?: KnowledgeCategory
  limit?: number
  q?: string
}

export interface ReportDownloadPayload {
  blob: Blob
  contentType: string
  fileName: string
}

export class ApiError extends Error {
  status: number

  constructor(message: string, status: number) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

function withBaseUrl(baseUrl: string, path: string): string {
  const normalizedBase = baseUrl.trim().replace(/\/$/, '')
  if (!normalizedBase) {
    return path
  }
  return `${normalizedBase}${path}`
}

function withQuery(path: string, params: Record<string, string | number | undefined>): string {
  const search = new URLSearchParams()

  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== '') {
      search.set(key, String(value))
    }
  })

  const query = search.toString()
  return query ? `${path}?${query}` : path
}

async function parseResponse<T>(response: Response): Promise<T> {
  const contentType = response.headers.get('content-type') ?? ''
  const isJSON = contentType.includes('application/json')
  const payload = isJSON ? ((await response.json()) as T | { message?: string }) : null

  if (!response.ok) {
    const message =
      (payload as { message?: string } | null)?.message ??
      `请求未成功，请稍后重试。(${response.status})`
    throw new ApiError(message, response.status)
  }

  return payload as T
}

async function request(
  config: WorkspaceConfig,
  path: string,
  init?: RequestInit,
): Promise<Response> {
  const response = await fetch(withBaseUrl(config.baseUrl, path), init)

  if (response.ok) {
    return response
  }

  const contentType = response.headers.get('content-type') ?? ''
  let message = `请求未成功，请稍后重试。(${response.status})`

  if (contentType.includes('application/json')) {
    const payload = (await response.json()) as { message?: string }
    message = payload.message ?? message
  } else {
    const text = (await response.text()).trim()
    if (text) {
      message = text
    }
  }

  throw new ApiError(message, response.status)
}

function buildHeaders(
  adminToken: string,
  options?: {
    isJSON?: boolean
    requiresAdmin?: boolean
    idempotency?: boolean
  },
): HeadersInit {
  const headers = new Headers()

  if (options?.isJSON) {
    headers.set('Content-Type', 'application/json')
  }

  if (options?.idempotency) {
    headers.set('Idempotency-Key', crypto.randomUUID())
  }

  if (options?.requiresAdmin && adminToken.trim()) {
    headers.set('Authorization', `Bearer ${adminToken.trim()}`)
  }

  return headers
}

async function requestJSON<T>(
  config: WorkspaceConfig,
  path: string,
  init?: RequestInit,
): Promise<T> {
  const response = await request(config, path, init)
  return parseResponse<T>(response)
}

function readAttachmentFileName(contentDisposition: string | null, fallback: string): string {
  if (!contentDisposition) {
    return fallback
  }

  const utf8Match = contentDisposition.match(/filename\*=UTF-8''([^;]+)/i)
  if (utf8Match?.[1]) {
    return decodeURIComponent(utf8Match[1])
  }

  const plainMatch = contentDisposition.match(/filename="?([^"]+)"?/i)
  return plainMatch?.[1] ?? fallback
}

export function getHealth(config: WorkspaceConfig) {
  return requestJSON<ApiResponse<HealthPayload>>(config, '/healthz')
}

export function listReviews(config: WorkspaceConfig, query: ReviewListQuery = {}) {
  return requestJSON<ApiResponse<ReviewTaskListData>>(
    config,
    withQuery('/v1/reviews', {
      limit: query.limit,
      q: query.q,
      status: query.status,
    }),
  )
}

export function getAdminOverview(config: WorkspaceConfig, limit = 8) {
  return requestJSON<ApiResponse<ReviewAdminOverview>>(config, `/v1/admin/overview?limit=${limit}`, {
    headers: buildHeaders(config.adminToken, { requiresAdmin: true }),
  })
}

export function listKnowledge(config: WorkspaceConfig, query: KnowledgeListQuery = {}) {
  return requestJSON<ApiResponse<KnowledgeListData>>(
    config,
    withQuery('/v1/admin/knowledge', {
      category: query.category,
      limit: query.limit,
      q: query.q,
    }),
    {
      headers: buildHeaders(config.adminToken, { requiresAdmin: true }),
    },
  )
}

export function getTaskDetail(config: WorkspaceConfig, taskID: string) {
  return requestJSON<ApiResponse<ContractReviewTask>>(config, `/v1/reviews/${taskID}`)
}

export function listReviewVersions(config: WorkspaceConfig, taskID: string) {
  return requestJSON<ApiResponse<ReviewTaskListData>>(config, `/v1/reviews/${taskID}/versions`)
}

export function getReviewReport(config: WorkspaceConfig, taskID: string) {
  return requestJSON<ApiResponse<ReviewReport>>(config, `/v1/reviews/${taskID}/report`)
}

export function createReviewFromText(config: WorkspaceConfig, submission: CreateReviewTextSubmission) {
  return requestJSON<ApiResponse<ContractReviewTask>>(config, '/v1/reviews', {
    method: 'POST',
    headers: buildHeaders(config.adminToken, { isJSON: true, idempotency: true }),
    body: JSON.stringify({
      contract_name: submission.contract_name,
      contract_type: submission.contract_type,
      content: submission.content,
    }),
  })
}

export function createReviewFromFile(config: WorkspaceConfig, submission: CreateReviewFileSubmission) {
  const formData = new FormData()
  formData.set('contract_name', submission.contract_name)
  formData.set('contract_type', submission.contract_type)
  formData.set('file', submission.file)

  return requestJSON<ApiResponse<ContractReviewTask>>(config, '/v1/reviews', {
    method: 'POST',
    headers: buildHeaders(config.adminToken, { idempotency: true }),
    body: formData,
  })
}

export function submitHumanReview(
  config: WorkspaceConfig,
  taskID: string,
  submission: HumanReviewSubmission,
) {
  return requestJSON<ApiResponse<ContractReviewTask>>(config, `/v1/reviews/${taskID}/resume`, {
    method: 'POST',
    headers: buildHeaders(config.adminToken, { isJSON: true, idempotency: true }),
    body: JSON.stringify(submission),
  })
}

export async function exportReviewReport(
  config: WorkspaceConfig,
  taskID: string,
  format: ReportFormat,
): Promise<ReportDownloadPayload> {
  const response = await request(
    config,
    withQuery(`/v1/reviews/${taskID}/report/export`, {
      format,
    }),
  )

  const extension = format === 'markdown' ? 'md' : 'json'

  return {
    blob: await response.blob(),
    contentType: response.headers.get('content-type') ?? 'application/octet-stream',
    fileName: readAttachmentFileName(
      response.headers.get('content-disposition'),
      `${taskID}.report.${extension}`,
    ),
  }
}

export function rerunReview(config: WorkspaceConfig, taskID: string) {
  return requestJSON<ApiResponse<ContractReviewTask>>(config, `/v1/reviews/${taskID}/rerun`, {
    method: 'POST',
    headers: buildHeaders(config.adminToken, { idempotency: true }),
  })
}

export function getErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    return error.message
  }

  if (error instanceof Error) {
    return error.message
  }

  return '暂时无法完成请求，请稍后重试。'
}

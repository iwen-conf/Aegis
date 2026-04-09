import axios, { isAxiosError, type AxiosRequestConfig } from "axios";

import type {
  ArbitrationFeedback,
  ApiMessageResponse,
  ApiResponse,
  ContractReviewTask,
  CreateReviewFileSubmission,
  CreateReviewTextSubmission,
  HealthPayload,
  HumanReviewSubmission,
  KnowledgeCatalog,
  KnowledgeCategory,
  KnowledgeListData,
  KnowledgeUpsertInput,
  KnowledgeSummary,
  LLMModelListData,
  LLMSettingsInput,
  LLMSettingsView,
  ProjectContext,
  PromptSettings,
  PromptSettingsInput,
  ReportFormat,
  RetrieverDiagnosticsView,
  RetrieverOptionListData,
  RetrieverProbeView,
  RetrieverSettingsInput,
  RetrieverSettingsView,
  ReviewRuntimeState,
  ReviewReport,
  ReviewAdminOverview,
  ReviewTaskListData,
  TaskApiResponse,
  TaskStatus,
} from "@/types/aegis";

export interface WorkspaceConfig {
  baseUrl: string;
  accessToken: string;
  scopeId?: string;
}

export interface ReviewListQuery {
  limit?: number;
  q?: string;
  status?: TaskStatus;
  arbitration_applied?: boolean;
  arbitration_feedback?: ArbitrationFeedback;
  contract_id?: string;
  project_id?: string;
}

export interface KnowledgeListQuery {
  category?: KnowledgeCategory;
  limit?: number;
  q?: string;
}

export interface ReportDownloadPayload {
  blob: Blob;
  contentType: string;
  fileName: string;
}

function createClient(config: WorkspaceConfig) {
  return axios.create({
    baseURL: config.baseUrl.trim() || undefined,
    headers: buildRequestHeaders(config),
  });
}

function buildParams(
  params?: Record<string, string | number | boolean | undefined>,
) {
  if (!params) {
    return undefined;
  }

  return Object.fromEntries(
    Object.entries(params).filter(
      ([, value]) => value !== undefined && value !== "",
    ),
  );
}

function buildAuthHeaders(accessToken: string): Record<string, string> {
  if (!accessToken.trim()) {
    return {};
  }

  return {
    Authorization: `Bearer ${accessToken.trim()}`,
  };
}

function buildRequestHeaders(config: WorkspaceConfig): Record<string, string> {
  const headers = buildAuthHeaders(config.accessToken);
  if (config.scopeId?.trim()) {
    headers["X-Aegis-Scope-ID"] = config.scopeId.trim();
  }
  return headers;
}

function buildHeaders(options?: {
  idempotency?: boolean;
}): Record<string, string> {
  const headers: Record<string, string> = {};

  if (options?.idempotency) {
    headers["Idempotency-Key"] = crypto.randomUUID();
  }

  return headers;
}

async function requestJSON<T>(
  config: WorkspaceConfig,
  requestConfig: AxiosRequestConfig,
): Promise<T> {
  const client = createClient(config);
  const { data } = await client.request<T>(requestConfig);
  return data;
}

function readAttachmentFileName(
  contentDisposition: string | undefined,
  fallback: string,
): string {
  if (!contentDisposition) {
    return fallback;
  }

  const utf8Match = contentDisposition.match(/filename\*=UTF-8''([^;]+)/i);
  if (utf8Match?.[1]) {
    return decodeURIComponent(utf8Match[1]);
  }

  const plainMatch = contentDisposition.match(/filename="?([^"]+)"?/i);
  return plainMatch?.[1] ?? fallback;
}

export function getHealth(config: WorkspaceConfig) {
  return requestJSON<ApiResponse<HealthPayload>>(config, {
    url: "/healthz",
    method: "GET",
  });
}

export function listReviews(
  config: WorkspaceConfig,
  query: ReviewListQuery = {},
) {
  return requestJSON<ApiResponse<ReviewTaskListData>>(config, {
    url: "/v1/reviews",
    method: "GET",
    params: buildParams({
      arbitration_applied: query.arbitration_applied,
      arbitration_feedback: query.arbitration_feedback,
      contract_id: query.contract_id,
      limit: query.limit,
      project_id: query.project_id,
      q: query.q,
      status: query.status,
    }),
  });
}

export function getProjectContext(config: WorkspaceConfig, projectID: string) {
  return requestJSON<ApiResponse<ProjectContext>>(config, {
    url: `/v1/projects/${projectID}`,
    method: "GET",
  });
}

export function getAdminOverview(config: WorkspaceConfig, limit = 8) {
  return requestJSON<ApiResponse<ReviewAdminOverview>>(config, {
    url: "/v1/admin/overview",
    method: "GET",
    params: buildParams({ limit }),
  });
}

export function listKnowledge(
  config: WorkspaceConfig,
  query: KnowledgeListQuery = {},
) {
  return requestJSON<ApiResponse<KnowledgeListData>>(config, {
    url: "/v1/admin/knowledge",
    method: "GET",
    params: buildParams({
      category: query.category,
      limit: query.limit,
      q: query.q,
    }),
  });
}

export function upsertKnowledge(
  config: WorkspaceConfig,
  input: KnowledgeUpsertInput,
) {
  return requestJSON<ApiMessageResponse>(config, {
    url: "/v1/admin/knowledge",
    method: "POST",
    data: input,
  });
}

export function deleteKnowledge(
  config: WorkspaceConfig,
  category: KnowledgeCategory,
  snippetID: string,
) {
  return requestJSON<ApiMessageResponse>(config, {
    url: `/v1/admin/knowledge/${encodeURIComponent(snippetID)}`,
    method: "DELETE",
    params: buildParams({ category }),
  });
}

export function importKnowledge(
  config: WorkspaceConfig,
  catalog: KnowledgeCatalog,
) {
  return requestJSON<ApiResponse<KnowledgeSummary>>(config, {
    url: "/v1/admin/knowledge/import",
    method: "POST",
    data: catalog,
  });
}

export function getLLMSettings(config: WorkspaceConfig) {
  return requestJSON<ApiResponse<LLMSettingsView>>(config, {
    url: "/v1/admin/settings/llm",
    method: "GET",
  });
}

export function saveLLMSettings(
  config: WorkspaceConfig,
  input: LLMSettingsInput,
) {
  return requestJSON<ApiResponse<LLMSettingsView>>(config, {
    url: "/v1/admin/settings/llm",
    method: "PUT",
    data: input,
  });
}

export function listLLMModels(
  config: WorkspaceConfig,
  input: LLMSettingsInput,
) {
  return requestJSON<ApiResponse<LLMModelListData>>(config, {
    url: "/v1/admin/settings/llm/models",
    method: "POST",
    data: input,
  });
}

export function getPromptSettings(config: WorkspaceConfig) {
  return requestJSON<ApiResponse<PromptSettings>>(config, {
    url: "/v1/admin/settings/prompts",
    method: "GET",
  });
}

export function savePromptSettings(
  config: WorkspaceConfig,
  input: PromptSettingsInput,
) {
  return requestJSON<ApiResponse<PromptSettings>>(config, {
    url: "/v1/admin/settings/prompts",
    method: "PUT",
    data: input,
  });
}

export function getRetrieverSettings(config: WorkspaceConfig) {
  return requestJSON<ApiResponse<RetrieverSettingsView>>(config, {
    url: "/v1/admin/settings/retriever",
    method: "GET",
  });
}

export function saveRetrieverSettings(
  config: WorkspaceConfig,
  input: RetrieverSettingsInput,
) {
  return requestJSON<ApiResponse<RetrieverSettingsView>>(config, {
    url: "/v1/admin/settings/retriever",
    method: "PUT",
    data: input,
  });
}

export function testRetrieverSettings(
  config: WorkspaceConfig,
  input: RetrieverSettingsInput,
) {
  return requestJSON<ApiResponse<RetrieverDiagnosticsView>>(config, {
    url: "/v1/admin/settings/retriever/test",
    method: "POST",
    data: input,
  });
}

export function probeRetrieverSettings(
  config: WorkspaceConfig,
  input: RetrieverSettingsInput,
) {
  return requestJSON<ApiResponse<RetrieverProbeView>>(config, {
    url: "/v1/admin/settings/retriever/probe",
    method: "POST",
    data: input,
  });
}

export function listRetrieverEmbeddingModels(
  config: WorkspaceConfig,
  input: RetrieverSettingsInput,
) {
  return requestJSON<ApiResponse<RetrieverOptionListData>>(config, {
    url: "/v1/admin/settings/retriever/models",
    method: "POST",
    data: input,
  });
}

export function listRetrieverCollections(
  config: WorkspaceConfig,
  input: RetrieverSettingsInput,
) {
  return requestJSON<ApiResponse<RetrieverOptionListData>>(config, {
    url: "/v1/admin/settings/retriever/collections",
    method: "POST",
    data: input,
  });
}

export function getTaskDetail(config: WorkspaceConfig, taskID: string) {
  return requestJSON<TaskApiResponse<ContractReviewTask>>(config, {
    url: `/v1/reviews/${taskID}`,
    method: "GET",
  });
}

export function getReviewRuntime(config: WorkspaceConfig, taskID: string) {
  return requestJSON<ApiResponse<ReviewRuntimeState>>(config, {
    url: `/v1/reviews/${taskID}/runtime`,
    method: "GET",
  });
}

export function listReviewVersions(config: WorkspaceConfig, taskID: string) {
  return requestJSON<ApiResponse<ReviewTaskListData>>(config, {
    url: `/v1/reviews/${taskID}/versions`,
    method: "GET",
  });
}

export function getReviewReport(config: WorkspaceConfig, taskID: string) {
  return requestJSON<ApiResponse<ReviewReport>>(config, {
    url: `/v1/reviews/${taskID}/report`,
    method: "GET",
  });
}

export function createReviewFromText(
  config: WorkspaceConfig,
  submission: CreateReviewTextSubmission,
) {
  return requestJSON<TaskApiResponse<ContractReviewTask>>(config, {
    url: "/v1/reviews",
    method: "POST",
    headers: buildHeaders({ idempotency: true }),
    data: {
      contract_name: submission.contract_name,
      contract_type: submission.contract_type,
      project_id: submission.project_id,
      project_name: submission.project_name,
      content: submission.content,
    },
  });
}

export function createReviewFromFile(
  config: WorkspaceConfig,
  submission: CreateReviewFileSubmission,
) {
  const formData = new FormData();
  formData.set("contract_name", submission.contract_name);
  formData.set("contract_type", submission.contract_type);
  if (submission.project_id?.trim()) {
    formData.set("project_id", submission.project_id.trim());
  }
  if (submission.project_name?.trim()) {
    formData.set("project_name", submission.project_name.trim());
  }
  formData.set("file", submission.file);

  return requestJSON<TaskApiResponse<ContractReviewTask>>(config, {
    url: "/v1/reviews",
    method: "POST",
    headers: buildHeaders({ idempotency: true }),
    data: formData,
  });
}

export function submitHumanReview(
  config: WorkspaceConfig,
  taskID: string,
  submission: HumanReviewSubmission,
) {
  return requestJSON<TaskApiResponse<ContractReviewTask>>(config, {
    url: `/v1/reviews/${taskID}/resume`,
    method: "POST",
    headers: buildHeaders({ idempotency: true }),
    data: submission,
  });
}

export async function exportReviewReport(
  config: WorkspaceConfig,
  taskID: string,
  format: ReportFormat,
): Promise<ReportDownloadPayload> {
  const client = createClient(config);
  const response = await client.get<Blob>(
    `/v1/reviews/${taskID}/report/export`,
    {
      params: buildParams({ format }),
      responseType: "blob",
    },
  );

  const extension = format === "markdown" ? "md" : "json";

  return {
    blob: response.data,
    contentType: response.headers["content-type"] ?? "application/octet-stream",
    fileName: readAttachmentFileName(
      response.headers["content-disposition"],
      `${taskID}.report.${extension}`,
    ),
  };
}

export function rerunReview(config: WorkspaceConfig, taskID: string) {
  return requestJSON<TaskApiResponse<ContractReviewTask>>(config, {
    url: `/v1/reviews/${taskID}/rerun`,
    method: "POST",
    headers: buildHeaders({ idempotency: true }),
  });
}

export function hasResponseStatus(error: unknown, status: number): boolean {
  return isAxiosError(error) && error.response?.status === status;
}

export function getErrorMessage(error: unknown): string {
  if (isAxiosError(error)) {
    if (error.response?.status === 401) {
      return "访问口令无效或已失效，请重新填写后再试。";
    }

    const responseMessage =
      typeof error.response?.data === "object" &&
      error.response?.data !== null &&
      "message" in error.response.data
        ? String((error.response.data as { message?: unknown }).message ?? "")
        : "";

    return responseMessage || error.message;
  }

  if (error instanceof Error) {
    return error.message;
  }

  return "暂时无法完成请求，请稍后重试。";
}

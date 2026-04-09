import { computed, reactive, ref, watch } from "vue";
import { ElMessage } from "element-plus";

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
} from "@/lib/api";
import { notifyError, notifySuccess, notifyWarning } from "@/lib/notify";
import type {
  ArbitrationFeedback,
  ConfigurableLLMAgent,
  ContractReviewTask,
  CreateReviewSubmission,
  HealthPayload,
  HumanReviewSubmission,
  KnowledgeCatalog,
  KnowledgeCategory,
  KnowledgeSnippet,
  KnowledgeSummary,
  LLMModelOption,
  LLMProfileInput,
  LLMProfileView,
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
} from "@/types/aegis";

const BASE_URL_STORAGE_KEY = "aegis-workspace-base-url";
const ADMIN_TOKEN_STORAGE_KEY = "aegis-workspace-admin-token";
const SCOPE_ID_STORAGE_KEY = "aegis-workspace-scope-id";
const DEFAULT_LLM_BASE_URL = "https://api.openai.com/v1";
const LLM_PROVIDER_OPTIONS: Array<{ value: LLMProvider; label: string }> = [
  { value: "rulebased", label: "内置审查" },
  { value: "openai_compatible", label: "OpenAI 兼容服务" },
  { value: "anthropic", label: "Anthropic" },
  { value: "gemini", label: "Gemini" },
  { value: "xai", label: "xAI / Grok" },
];
const SPECIALIST_LLM_AGENT_OPTIONS: Array<{
  agent: ConfigurableLLMAgent;
  label: string;
}> = [
  { agent: "legal", label: "法务专家" },
  { agent: "finance", label: "财务专家" },
  { agent: "business", label: "商务专家" },
];

interface LLMSettingsFormState {
  provider: LLMProvider;
  baseUrl: string;
  apiKey: string;
  model: string;
  agentProfiles: Record<ConfigurableLLMAgent, LLMAgentProfileFormState>;
  arbitrationProfile: LLMAgentProfileFormState;
}

interface LLMAgentProfileFormState {
  enabled: boolean;
  provider: LLMProvider;
  baseUrl: string;
  apiKey: string;
  model: string;
  apiKeyConfigured: boolean;
  clearSavedApiKey: boolean;
}

interface RetrieverSettingsFormState {
  provider: RetrieverProvider;
  strategy: RetrieverStrategy;
  resultLimit: number;
  candidateLimit: number;
  vectorEmbeddingProvider: VectorEmbeddingProvider;
  vectorEmbeddingBaseUrl: string;
  vectorEmbeddingApiKey: string;
  vectorEmbeddingModel: string;
  vectorEmbeddingDimensions: number;
  vectorEmbeddingTimeoutSeconds: number;
  vectorIndexBackend: VectorIndexBackend;
  vectorQdrantBaseUrl: string;
  vectorQdrantApiKey: string;
  vectorQdrantCollection: string;
  vectorQdrantTimeoutSeconds: number;
}

function normalizeWorkspaceBaseUrl(value: string): string {
  const trimmed = value.trim();
  if (!trimmed || !import.meta.env.DEV || typeof window === "undefined") {
    return trimmed;
  }

  try {
    const parsed = new URL(trimmed);
    const isLocalBackend =
      (parsed.hostname === "127.0.0.1" || parsed.hostname === "localhost") &&
      parsed.port === "8080";

    if (isLocalBackend) {
      return "";
    }
  } catch {
    return trimmed;
  }

  return trimmed;
}

function readStoredValue(key: string, fallback = ""): string {
  if (typeof window === "undefined") {
    return fallback;
  }

  return window.localStorage.getItem(key) ?? fallback;
}

function writeStoredValue(key: string, value: string) {
  if (typeof window === "undefined") {
    return;
  }

  if (value.trim()) {
    window.localStorage.setItem(key, value.trim());
    return;
  }

  window.localStorage.removeItem(key);
}

function triggerDownload(blob: Blob, fileName: string) {
  if (typeof window === "undefined") {
    return;
  }

  const objectURL = window.URL.createObjectURL(blob);
  const link = window.document.createElement("a");
  link.href = objectURL;
  link.download = fileName;
  window.document.body.append(link);
  link.click();
  link.remove();

  window.setTimeout(() => {
    window.URL.revokeObjectURL(objectURL);
  }, 0);
}

function createEmptyLLMAgentProfile(): LLMAgentProfileFormState {
  return {
    enabled: false,
    provider: "openai_compatible",
    baseUrl: defaultLLMBaseURLForProvider("openai_compatible"),
    apiKey: "",
    model: "",
    apiKeyConfigured: false,
    clearSavedApiKey: false,
  };
}

function createDefaultHumanReviewForm(): HumanReviewSubmission {
  return {
    reviewer: "法务负责人",
    action: "needs_changes",
    notes: "请根据风险项逐条调整，并补充修订后的确认说明。",
    arbitration_feedback: undefined,
  };
}

function taskHasArbitration(task?: ContractReviewTask | null): boolean {
  if (!task) {
    return false;
  }

  if (task.report?.arbitration_applied) {
    return true;
  }

  return (task.findings ?? []).some(
    (finding) => finding.kind === "arbitration",
  );
}

function defaultLLMBaseURLForProvider(provider: LLMProvider): string {
  switch (provider) {
    case "anthropic":
      return "https://api.anthropic.com/v1";
    case "gemini":
      return "https://generativelanguage.googleapis.com/v1beta";
    case "xai":
      return "https://api.x.ai/v1";
    case "openai_compatible":
      return DEFAULT_LLM_BASE_URL;
    case "rulebased":
    default:
      return DEFAULT_LLM_BASE_URL;
  }
}

function isExternalLLMProvider(provider: LLMProvider): boolean {
  return provider !== "rulebased";
}

function llmProviderLabel(provider?: LLMProvider): string {
  return (
    LLM_PROVIDER_OPTIONS.find((item) => item.value === provider)?.label ??
    "内置审查"
  );
}

function createEmptyLLMAgentProfiles(): Record<
  ConfigurableLLMAgent,
  LLMAgentProfileFormState
> {
  return {
    legal: createEmptyLLMAgentProfile(),
    finance: createEmptyLLMAgentProfile(),
    business: createEmptyLLMAgentProfile(),
  };
}

function normalizeLLMAgentProfiles(
  value?: Partial<Record<ConfigurableLLMAgent, LLMProfileView>>,
): Record<ConfigurableLLMAgent, LLMAgentProfileFormState> {
  const normalized = createEmptyLLMAgentProfiles();

  for (const item of SPECIALIST_LLM_AGENT_OPTIONS) {
    const profile = value?.[item.agent];
    if (!profile) {
      continue;
    }

    normalized[item.agent] = {
      enabled: true,
      provider: profile.provider ?? "openai_compatible",
      baseUrl:
        profile.base_url?.trim() ||
        defaultLLMBaseURLForProvider(profile.provider ?? "openai_compatible"),
      apiKey: "",
      model: profile.model?.trim() ?? "",
      apiKeyConfigured: Boolean(profile.api_key_configured),
      clearSavedApiKey: false,
    };
  }

  return normalized;
}

function normalizeLLMProfile(
  value?: LLMProfileView | null,
): LLMAgentProfileFormState {
  if (!value) {
    return createEmptyLLMAgentProfile();
  }

  return {
    enabled: true,
    provider: value.provider ?? "openai_compatible",
    baseUrl:
      value.base_url?.trim() ||
      defaultLLMBaseURLForProvider(value.provider ?? "openai_compatible"),
    apiKey: "",
    model: value.model?.trim() ?? "",
    apiKeyConfigured: Boolean(value.api_key_configured),
    clearSavedApiKey: false,
  };
}

function createDefaultArbitrationPromptProfile(): PromptProfile {
  return {
    agent: "system",
    label: "仲裁专家",
    system_prompt: "",
    review_instructions: "",
    tool_requirements: "",
    max_context_chars: 12000,
    max_knowledge_snippets: 0,
    max_knowledge_chars: 0,
    require_external_lookup: false,
  };
}

function buildLLMAgentProfilesInput(
  value: Record<ConfigurableLLMAgent, LLMAgentProfileFormState>,
): Partial<Record<ConfigurableLLMAgent, LLMProfileInput>> | undefined {
  const result: Partial<Record<ConfigurableLLMAgent, LLMProfileInput>> = {};

  for (const item of SPECIALIST_LLM_AGENT_OPTIONS) {
    const profile = value[item.agent];
    if (!profile.enabled) {
      continue;
    }

    const input: LLMProfileInput = {
      provider: profile.provider,
      base_url: profile.baseUrl.trim(),
      model: profile.model.trim(),
    };

    const apiKey = profile.apiKey.trim();
    if (apiKey) {
      input.api_key = apiKey;
    } else if (profile.clearSavedApiKey) {
      input.clear_api_key = true;
    } else if (profile.apiKeyConfigured) {
      input.keep_existing_api_key = true;
    }

    result[item.agent] = input;
  }

  return Object.keys(result).length > 0 ? result : undefined;
}

function buildLLMProfileInput(
  profile: LLMAgentProfileFormState,
): LLMProfileInput {
  const input: LLMProfileInput = {
    provider: profile.provider,
    base_url: profile.baseUrl.trim(),
    model: profile.model.trim(),
  };

  const apiKey = profile.apiKey.trim();
  if (apiKey) {
    input.api_key = apiKey;
  } else if (profile.clearSavedApiKey) {
    input.clear_api_key = true;
  } else if (profile.apiKeyConfigured) {
    input.keep_existing_api_key = true;
  }

  return input;
}

function countConfiguredLLMAgentProfiles(
  value?: Partial<Record<ConfigurableLLMAgent, LLMProfileView>>,
): number {
  let count = 0;

  for (const item of SPECIALIST_LLM_AGENT_OPTIONS) {
    if (value?.[item.agent]) {
      count += 1;
    }
  }

  return count;
}

function hasLLMProfileAccessKey(profile: LLMAgentProfileFormState): boolean {
  return (
    profile.apiKey.trim().length > 0 ||
    (profile.apiKeyConfigured && !profile.clearSavedApiKey)
  );
}

function needsDefaultLLMProfile(
  agentProfiles: Record<ConfigurableLLMAgent, LLMAgentProfileFormState>,
): boolean {
  return SPECIALIST_LLM_AGENT_OPTIONS.some(
    (item) => !agentProfiles[item.agent].enabled,
  );
}

function serializeLLMAgentProfilesForComparison(
  value: Record<ConfigurableLLMAgent, LLMAgentProfileFormState>,
): string {
  return JSON.stringify(
    SPECIALIST_LLM_AGENT_OPTIONS.map((item) => {
      const profile = value[item.agent];
      return {
        agent: item.agent,
        enabled: profile.enabled,
        provider: profile.provider,
        baseUrl: profile.baseUrl.trim(),
        model: profile.model.trim(),
        apiKeyConfigured: profile.apiKeyConfigured,
      };
    }),
  );
}

function serializeLLMProfileForComparison(
  profile: LLMAgentProfileFormState,
): string {
  return JSON.stringify({
    enabled: profile.enabled,
    provider: profile.provider,
    baseUrl: profile.baseUrl.trim(),
    model: profile.model.trim(),
    apiKeyConfigured: profile.apiKeyConfigured,
  });
}

function serializeCurrentLLMProfileForComparison(
  profile?: LLMProfileView,
): string {
  return JSON.stringify({
    enabled: Boolean(profile),
    provider: profile?.provider ?? "openai_compatible",
    baseUrl:
      profile?.base_url?.trim() ||
      defaultLLMBaseURLForProvider(profile?.provider ?? "openai_compatible"),
    model: profile?.model?.trim() ?? "",
    apiKeyConfigured: Boolean(profile?.api_key_configured),
  });
}

function serializeCurrentLLMAgentProfilesForComparison(
  value?: Partial<Record<ConfigurableLLMAgent, LLMProfileView>>,
): string {
  return JSON.stringify(
    SPECIALIST_LLM_AGENT_OPTIONS.map((item) => {
      const profile = value?.[item.agent];
      return {
        agent: item.agent,
        enabled: Boolean(profile),
        provider: profile?.provider ?? "openai_compatible",
        baseUrl:
          profile?.base_url?.trim() ||
          defaultLLMBaseURLForProvider(
            profile?.provider ?? "openai_compatible",
          ),
        model: profile?.model?.trim() ?? "",
        apiKeyConfigured: Boolean(profile?.api_key_configured),
      };
    }),
  );
}

function createAegisWorkspace() {
  const initialBaseUrl = normalizeWorkspaceBaseUrl(
    readStoredValue(
      BASE_URL_STORAGE_KEY,
      import.meta.env.VITE_AEGIS_BASE_URL ?? "",
    ),
  );
  writeStoredValue(BASE_URL_STORAGE_KEY, initialBaseUrl);

  const baseUrl = ref(initialBaseUrl);
  const adminToken = ref(
    readStoredValue(
      ADMIN_TOKEN_STORAGE_KEY,
      import.meta.env.VITE_AEGIS_ACCESS_TOKEN ??
        import.meta.env.VITE_AEGIS_ADMIN_TOKEN ??
        "",
    ),
  );
  const scopeId = ref(
    readStoredValue(
      SCOPE_ID_STORAGE_KEY,
      import.meta.env.VITE_AEGIS_SCOPE_ID ?? "",
    ),
  );

  const health = ref<HealthPayload | null>(null);
  const overview = ref<ReviewAdminOverview | null>(null);
  const recentTasks = ref<ReviewTaskSummary[]>([]);
  const reviewListItems = ref<ReviewTaskSummary[]>([]);
  const arbitrationItems = ref<ReviewTaskSummary[]>([]);
  const knowledgeSnippets = ref<KnowledgeSnippet[]>([]);
  const knowledgeSummary = ref<KnowledgeSummary | null>(null);
  const currentLLMSettings = ref<LLMSettingsView | null>(null);
  const currentPromptSettings = ref<PromptSettings | null>(null);
  const currentRetrieverSettings = ref<RetrieverSettingsView | null>(null);
  const retrieverDiagnostics = ref<RetrieverDiagnosticsView | null>(null);
  const retrieverProbe = ref<RetrieverProbeView | null>(null);
  const retrieverEmbeddingModels = ref<RetrieverOption[]>([]);
  const retrieverCollections = ref<RetrieverOption[]>([]);
  const promptProfiles = ref<PromptProfile[]>([]);
  const arbitrationPromptProfile = ref<PromptProfile | null>(null);
  const llmModelOptions = ref<LLMModelOption[]>([]);
  const llmAgentModelOptions = ref<
    Record<ConfigurableLLMAgent, LLMModelOption[]>
  >({
    legal: [],
    finance: [],
    business: [],
  });
  const llmArbitrationModelOptions = ref<LLMModelOption[]>([]);
  const llmSettingsError = ref("");
  const promptSettingsError = ref("");
  const retrieverSettingsError = ref("");
  const llmAPIKeyConfigured = ref(false);
  const vectorEmbeddingAPIKeyConfigured = ref(false);
  const vectorQdrantAPIKeyConfigured = ref(false);
  const selectedTask = ref<ContractReviewTask | null>(null);
  const selectedRuntime = ref<ReviewRuntimeState | null>(null);
  const taskVersions = ref<ReviewTaskSummary[]>([]);
  const detailOpen = ref(false);
  const lastRefreshAt = ref<Date | null>(null);
  const activeDetailTaskID = ref("");
  const currentDownloadFormat = ref<ReportFormat | null>(null);
  const reviewListLoaded = ref(false);
  const arbitrationListLoaded = ref(false);

  const reviewFilters = reactive<{
    q: string;
    status?: TaskStatus;
    arbitrationOnly: boolean;
    projectId: string;
    contractId: string;
  }>({
    q: "",
    status: undefined,
    arbitrationOnly: false,
    projectId: "",
    contractId: "",
  });

  const arbitrationFilters = reactive<{
    status?: TaskStatus;
    feedback?: ArbitrationFeedback;
  }>({
    status: undefined,
    feedback: undefined,
  });

  const knowledgeFilters = reactive<{
    q: string;
    category: KnowledgeCategory;
  }>({
    q: "",
    category: "clause",
  });

  const humanReviewForm = reactive<HumanReviewSubmission>(
    createDefaultHumanReviewForm(),
  );

  const llmSettings = reactive<LLMSettingsFormState>({
    provider: "rulebased",
    baseUrl: defaultLLMBaseURLForProvider("openai_compatible"),
    apiKey: "",
    model: "",
    agentProfiles: createEmptyLLMAgentProfiles(),
    arbitrationProfile: createEmptyLLMAgentProfile(),
  });
  const retrieverSettings = reactive<RetrieverSettingsFormState>({
    provider: "embedded",
    strategy: "hybrid",
    resultLimit: 6,
    candidateLimit: 80,
    vectorEmbeddingProvider: "hash",
    vectorEmbeddingBaseUrl: DEFAULT_LLM_BASE_URL,
    vectorEmbeddingApiKey: "",
    vectorEmbeddingModel: "",
    vectorEmbeddingDimensions: 128,
    vectorEmbeddingTimeoutSeconds: 15,
    vectorIndexBackend: "memory",
    vectorQdrantBaseUrl: "http://qdrant:6333",
    vectorQdrantApiKey: "",
    vectorQdrantCollection: "aegis_knowledge",
    vectorQdrantTimeoutSeconds: 10,
  });

  const loading = reactive({
    workspace: false,
    recent: false,
    reviewList: false,
    arbitrationList: false,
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
  });

  const workspaceError = ref("");
  const adminError = ref("");
  const createError = ref("");
  const detailError = ref("");
  const versionsError = ref("");

  const config = computed<WorkspaceConfig>(() => ({
    baseUrl: baseUrl.value.trim(),
    accessToken: adminToken.value.trim(),
    scopeId: scopeId.value.trim(),
  }));

  const hasAdminToken = computed(() => adminToken.value.trim().length > 0);
  const reportReady = computed(() =>
    Boolean(
      selectedTask.value?.report?.summary?.trim() ||
      selectedTask.value?.report?.recommended_next_step?.trim() ||
      selectedTask.value?.report?.risk_items?.length,
    ),
  );

  const canStartNewVersion = computed(() => {
    if (!selectedTask.value?.task_id) {
      return false;
    }

    if (!selectedTask.value.original_text?.trim()) {
      return false;
    }

    return (
      selectedTask.value.status !== "pending" &&
      selectedTask.value.status !== "awaiting_human_review"
    );
  });

  const selectedTaskNeedsArbitrationFeedback = computed(
    () =>
      taskHasArbitration(selectedTask.value) &&
      selectedRuntime.value?.status === "awaiting_human_review",
  );

  const liveTaskCount = computed(() => {
    const taskIDs = new Set<string>();

    for (const item of recentTasks.value) {
      const snapshot = item.runtime ?? item;
      if (
        !item.task_id ||
        (snapshot.status !== "pending" &&
          snapshot.status !== "awaiting_human_review")
      ) {
        continue;
      }

      taskIDs.add(item.task_id);
    }

    const activeTaskID = activeDetailTaskID.value;
    const activeStatus =
      selectedRuntime.value?.status ?? selectedTask.value?.status;
    if (
      activeTaskID &&
      (activeStatus === "pending" || activeStatus === "awaiting_human_review")
    ) {
      taskIDs.add(activeTaskID);
    }

    return taskIDs.size;
  });

  const usesExternalLLM = computed(() =>
    isExternalLLMProvider(llmSettings.provider),
  );
  const currentLLMProviderLabel = computed(() => {
    const configuredAgentProfiles = countConfiguredLLMAgentProfiles(
      currentLLMSettings.value?.agent_profiles,
    );
    if (configuredAgentProfiles > 0) {
      return "混合档案";
    }

    return llmProviderLabel(currentLLMSettings.value?.provider);
  });
  const currentLLMStatusSummary = computed(() => {
    if (!currentLLMSettings.value) {
      return "正在读取当前配置。";
    }

    const configuredAgentProfiles = countConfiguredLLMAgentProfiles(
      currentLLMSettings.value.agent_profiles,
    );
    const defaultExternal = isExternalLLMProvider(
      currentLLMSettings.value.provider,
    );

    if (!defaultExternal && configuredAgentProfiles === 0) {
      if (currentLLMSettings.value.api_key_configured) {
        return "当前使用内置审查，仍保留默认外部密钥。";
      }

      return "当前使用内置审查。";
    }

    if (defaultExternal && configuredAgentProfiles > 0) {
      return `当前默认档案启用了外部模型，并有 ${configuredAgentProfiles} 位专家使用独立档案。`;
    }
    if (defaultExternal && llmSettings.arbitrationProfile.enabled) {
      return "当前默认档案启用了外部模型，仲裁器使用独立档案。";
    }
    if (defaultExternal) {
      return "当前默认档案启用了外部模型。";
    }
    if (llmSettings.arbitrationProfile.enabled) {
      return `当前有 ${configuredAgentProfiles} 位专家使用独立外部档案，仲裁器也使用独立外部档案。`;
    }

    return `当前有 ${configuredAgentProfiles} 位专家使用独立外部档案，其余专家沿用内置审查。`;
  });
  const hasLLMAccessKey = computed(
    () => llmAPIKeyConfigured.value || llmSettings.apiKey.trim().length > 0,
  );
  const llmSettingsDirty = computed(() => {
    if (!currentLLMSettings.value) {
      return true;
    }

    if (llmSettings.apiKey.trim()) {
      return true;
    }
    if (
      SPECIALIST_LLM_AGENT_OPTIONS.some((item) => {
        const profile = llmSettings.agentProfiles[item.agent];
        return profile.apiKey.trim().length > 0 || profile.clearSavedApiKey;
      })
    ) {
      return true;
    }
    if (
      llmSettings.arbitrationProfile.apiKey.trim() ||
      llmSettings.arbitrationProfile.clearSavedApiKey
    ) {
      return true;
    }

    return (
      currentLLMSettings.value.provider !== llmSettings.provider ||
      (currentLLMSettings.value.base_url?.trim() ||
        defaultLLMBaseURLForProvider(currentLLMSettings.value.provider)) !==
        (llmSettings.baseUrl.trim() ||
          defaultLLMBaseURLForProvider(llmSettings.provider)) ||
      (currentLLMSettings.value.model?.trim() || "") !==
        llmSettings.model.trim() ||
      serializeCurrentLLMAgentProfilesForComparison(
        currentLLMSettings.value.agent_profiles,
      ) !== serializeLLMAgentProfilesForComparison(llmSettings.agentProfiles) ||
      serializeCurrentLLMProfileForComparison(
        currentLLMSettings.value.arbitration_profile,
      ) !== serializeLLMProfileForComparison(llmSettings.arbitrationProfile)
    );
  });
  const promptSettingsDirty = computed(() => {
    const currentProfiles = currentPromptSettings.value?.profiles ?? [];
    const currentArbitration = currentPromptSettings.value?.arbitration;
    return (
      JSON.stringify(currentProfiles) !==
        JSON.stringify(promptProfiles.value) ||
      JSON.stringify(currentArbitration ?? null) !==
        JSON.stringify(arbitrationPromptProfile.value ?? null)
    );
  });
  const retrieverSettingsDirty = computed(() => {
    if (!currentRetrieverSettings.value) {
      return true;
    }
    if (
      retrieverSettings.vectorEmbeddingApiKey.trim() ||
      retrieverSettings.vectorQdrantApiKey.trim()
    ) {
      return true;
    }
    return (
      currentRetrieverSettings.value.provider !== retrieverSettings.provider ||
      currentRetrieverSettings.value.strategy !== retrieverSettings.strategy ||
      currentRetrieverSettings.value.result_limit !==
        retrieverSettings.resultLimit ||
      currentRetrieverSettings.value.candidate_limit !==
        retrieverSettings.candidateLimit ||
      currentRetrieverSettings.value.vector_embedding_provider !==
        retrieverSettings.vectorEmbeddingProvider ||
      (currentRetrieverSettings.value.vector_embedding_base_url?.trim() ||
        DEFAULT_LLM_BASE_URL) !==
        (retrieverSettings.vectorEmbeddingBaseUrl.trim() ||
          DEFAULT_LLM_BASE_URL) ||
      (currentRetrieverSettings.value.vector_embedding_model?.trim() || "") !==
        retrieverSettings.vectorEmbeddingModel.trim() ||
      currentRetrieverSettings.value.vector_embedding_dimensions !==
        retrieverSettings.vectorEmbeddingDimensions ||
      currentRetrieverSettings.value.vector_embedding_timeout_seconds !==
        retrieverSettings.vectorEmbeddingTimeoutSeconds ||
      currentRetrieverSettings.value.vector_index_backend !==
        retrieverSettings.vectorIndexBackend ||
      (currentRetrieverSettings.value.vector_qdrant_base_url?.trim() || "") !==
        retrieverSettings.vectorQdrantBaseUrl.trim() ||
      (currentRetrieverSettings.value.vector_qdrant_collection?.trim() ||
        "") !== retrieverSettings.vectorQdrantCollection.trim() ||
      currentRetrieverSettings.value.vector_qdrant_timeout_seconds !==
        retrieverSettings.vectorQdrantTimeoutSeconds
    );
  });
  const canSaveLLMSettings = computed(() => {
    if (!llmSettingsDirty.value) {
      return false;
    }

    const defaultProfileRequired = needsDefaultLLMProfile(
      llmSettings.agentProfiles,
    );

    if (defaultProfileRequired && usesExternalLLM.value) {
      if (
        !hasLLMAccessKey.value ||
        !llmSettings.baseUrl.trim() ||
        !llmSettings.model.trim()
      ) {
        return false;
      }
    }

    for (const item of SPECIALIST_LLM_AGENT_OPTIONS) {
      const profile = llmSettings.agentProfiles[item.agent];
      if (!profile.enabled) {
        continue;
      }

      if (profile.provider === "rulebased") {
        continue;
      }

      if (
        !profile.baseUrl.trim() ||
        !profile.model.trim() ||
        !hasLLMProfileAccessKey(profile)
      ) {
        return false;
      }
    }

    if (
      llmSettings.arbitrationProfile.enabled &&
      llmSettings.arbitrationProfile.provider !== "rulebased"
    ) {
      if (
        !llmSettings.arbitrationProfile.baseUrl.trim() ||
        !llmSettings.arbitrationProfile.model.trim() ||
        !hasLLMProfileAccessKey(llmSettings.arbitrationProfile)
      ) {
        return false;
      }
    }

    return true;
  });
  const canSavePromptSettings = computed(() => {
    if (!promptSettingsDirty.value || loading.savePrompts) {
      return false;
    }

    return (
      promptProfiles.value.every((profile) => {
        return (
          profile.system_prompt.trim().length > 0 &&
          profile.review_instructions.trim().length > 0
        );
      }) &&
      Boolean(
        arbitrationPromptProfile.value?.system_prompt.trim().length &&
        arbitrationPromptProfile.value?.review_instructions.trim().length,
      )
    );
  });
  const usesVectorStoreRetriever = computed(
    () => retrieverSettings.provider === "vectorstore",
  );
  const usesOpenAIEmbeddings = computed(
    () =>
      usesVectorStoreRetriever.value &&
      retrieverSettings.vectorEmbeddingProvider === "openai_compatible",
  );
  const usesQdrantIndex = computed(
    () =>
      usesVectorStoreRetriever.value &&
      retrieverSettings.vectorIndexBackend === "qdrant",
  );
  const canSaveRetrieverSettings = computed(() => {
    if (!retrieverSettingsDirty.value || loading.saveRetriever) {
      return false;
    }
    if (
      retrieverSettings.resultLimit <= 0 ||
      retrieverSettings.candidateLimit <= 0
    ) {
      return false;
    }
    if (!usesVectorStoreRetriever.value) {
      return true;
    }
    if (usesOpenAIEmbeddings.value) {
      const hasKey =
        vectorEmbeddingAPIKeyConfigured.value ||
        retrieverSettings.vectorEmbeddingApiKey.trim().length > 0;
      if (!hasKey || !retrieverSettings.vectorEmbeddingModel.trim()) {
        return false;
      }
    }
    if (
      usesQdrantIndex.value &&
      !retrieverSettings.vectorQdrantBaseUrl.trim()
    ) {
      return false;
    }
    return true;
  });
  const canTestRetrieverSettings = computed(() => {
    if (loading.testRetriever) {
      return false;
    }
    if (!usesVectorStoreRetriever.value) {
      return true;
    }
    if (usesOpenAIEmbeddings.value) {
      const hasKey =
        vectorEmbeddingAPIKeyConfigured.value ||
        retrieverSettings.vectorEmbeddingApiKey.trim().length > 0;
      if (!hasKey || !retrieverSettings.vectorEmbeddingModel.trim()) {
        return false;
      }
    }
    if (
      usesQdrantIndex.value &&
      !retrieverSettings.vectorQdrantBaseUrl.trim()
    ) {
      return false;
    }
    return true;
  });
  const canProbeRetrieverSettings = computed(() => !loading.probeRetriever);
  const retrieverSettingsHint = computed(() => {
    if (!usesVectorStoreRetriever.value) {
      return "当前不依赖外部向量服务。";
    }
    if (usesOpenAIEmbeddings.value && usesQdrantIndex.value) {
      return "当前会同时校验 Embedding 和 Qdrant。";
    }
    if (usesOpenAIEmbeddings.value) {
      return "当前会调用外部 Embedding 服务。";
    }
    if (usesQdrantIndex.value) {
      return "当前会把向量写入 Qdrant。";
    }
    return "当前使用本地 Hash 向量和内存索引。";
  });
  const canDisableExternalLLM = computed(() => {
    if (!currentLLMSettings.value || loading.saveSettings) {
      return false;
    }

    if (isExternalLLMProvider(currentLLMSettings.value.provider)) {
      return true;
    }

    return (
      countConfiguredLLMAgentProfiles(currentLLMSettings.value.agent_profiles) >
        0 || Boolean(currentLLMSettings.value.arbitration_profile)
    );
  });
  const canClearSavedLLMAPIKey = computed(() => {
    if (!currentLLMSettings.value || loading.saveSettings) {
      return false;
    }

    return (
      currentLLMSettings.value.provider === "rulebased" &&
      currentLLMSettings.value.api_key_configured
    );
  });
  const canClearSavedLLMArbitrationAPIKey = computed(
    () =>
      llmSettings.arbitrationProfile.enabled &&
      llmSettings.arbitrationProfile.apiKeyConfigured &&
      !llmSettings.arbitrationProfile.clearSavedApiKey &&
      !loading.saveSettings,
  );
  const llmAPIKeyHint = computed(() => {
    if (usesExternalLLM.value) {
      if (llmAPIKeyConfigured.value) {
        return "默认档案已保存密钥。留空沿用。";
      }

      return "填写默认档案密钥后可读取模型并保存。";
    }

    if (currentLLMSettings.value?.api_key_configured) {
      return "默认档案已切回内置审查，可按需清除默认密钥。";
    }

    return "默认档案当前使用内置审查。";
  });

  watch(
    () => reviewFilters.status,
    (nextStatus, previousStatus) => {
      if (nextStatus !== previousStatus) {
        void loadReviewList();
      }
    },
  );

  watch(
    () => knowledgeFilters.category,
    (nextCategory, previousCategory) => {
      if (nextCategory !== previousCategory) {
        void loadKnowledgeOnly();
      }
    },
  );

  watch(
    () => llmSettings.provider,
    (nextProvider, previousProvider) => {
      if (nextProvider === previousProvider) {
        return;
      }

      llmSettingsError.value = "";
      if (nextProvider === "rulebased") {
        llmModelOptions.value = [];
        return;
      }

      const previousDefaultBaseURL =
        defaultLLMBaseURLForProvider(previousProvider);
      if (
        !llmSettings.baseUrl.trim() ||
        llmSettings.baseUrl.trim() === previousDefaultBaseURL
      ) {
        llmSettings.baseUrl = defaultLLMBaseURLForProvider(nextProvider);
      }
    },
  );

  watch(
    () => retrieverSettings.provider,
    (nextProvider, previousProvider) => {
      if (nextProvider === previousProvider) {
        return;
      }

      retrieverSettingsError.value = "";
      retrieverDiagnostics.value = null;
      retrieverProbe.value = null;
      if (nextProvider !== "vectorstore") {
        retrieverEmbeddingModels.value = [];
        retrieverCollections.value = [];
        return;
      }

      void syncRetrieverOptions({ silent: true });
    },
  );

  watch(
    () => retrieverSettings.vectorEmbeddingProvider,
    (nextProvider, previousProvider) => {
      if (nextProvider === previousProvider) {
        return;
      }

      retrieverDiagnostics.value = null;
      if (nextProvider !== "openai_compatible") {
        retrieverEmbeddingModels.value = [];
        retrieverSettings.vectorEmbeddingApiKey = "";
        return;
      }

      void syncRetrieverOptions({ silent: true });
    },
  );

  watch(
    () => retrieverSettings.vectorIndexBackend,
    (nextBackend, previousBackend) => {
      if (nextBackend === previousBackend) {
        return;
      }

      retrieverDiagnostics.value = null;
      if (nextBackend !== "qdrant") {
        retrieverCollections.value = [];
        retrieverSettings.vectorQdrantApiKey = "";
        return;
      }

      void syncRetrieverOptions({ silent: true });
    },
  );

  watch(
    () => retrieverSettings.vectorEmbeddingBaseUrl,
    () => {
      retrieverDiagnostics.value = null;
      retrieverProbe.value = null;
      retrieverEmbeddingModels.value = [];
    },
  );

  watch(
    () => retrieverSettings.vectorQdrantBaseUrl,
    () => {
      retrieverDiagnostics.value = null;
      retrieverProbe.value = null;
      retrieverCollections.value = [];
    },
  );

  function syncHumanReviewForm(task: ContractReviewTask) {
    Object.assign(humanReviewForm, createDefaultHumanReviewForm());

    if (task.human_decision?.reviewer?.trim()) {
      humanReviewForm.reviewer = task.human_decision.reviewer;
    }

    if (task.human_decision?.action) {
      humanReviewForm.action = task.human_decision.action;
    }

    if (task.human_decision?.notes?.trim()) {
      humanReviewForm.notes = task.human_decision.notes;
    }

    if (task.human_decision?.arbitration_feedback) {
      humanReviewForm.arbitration_feedback =
        task.human_decision.arbitration_feedback;
    }
  }

  function mergeTaskRuntime(
    task: ContractReviewTask,
    runtime: ReviewRuntimeState | null | undefined,
  ): ContractReviewTask {
    if (!runtime) {
      return task;
    }

    return {
      ...task,
      status: runtime.status ?? task.status,
      current_stage: runtime.current_stage ?? task.current_stage,
      needs_human_review: runtime.needs_human_review ?? task.needs_human_review,
      last_error: runtime.last_error ?? task.last_error,
    };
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
    };
  }

  function setSelectedTaskState(
    task: ContractReviewTask,
    runtime?: ReviewRuntimeState | null,
  ) {
    const nextRuntime = runtime ?? buildRuntimeSnapshot(task);
    selectedRuntime.value = nextRuntime;
    selectedTask.value = mergeTaskRuntime(task, nextRuntime);
    syncHumanReviewForm(selectedTask.value);
  }

  async function loadWorkspaceOnly() {
    loading.recent = true;
    workspaceError.value = "";

    try {
      const [healthResponse, reviewResponse] = await Promise.all([
        getHealth(config.value),
        listReviews(config.value, {
          limit: 8,
          q: reviewFilters.q.trim() || undefined,
          status: reviewFilters.status,
        }),
      ]);

      health.value = healthResponse.data;
      recentTasks.value = reviewResponse.data.items ?? [];
    } catch (error) {
      const msg = getErrorMessage(error);
      workspaceError.value = msg;
      ElMessage.error(msg);
    } finally {
      loading.recent = false;
    }
  }

  async function loadReviewList() {
    loading.reviewList = true;
    reviewListLoaded.value = true;

    try {
      const response = await listReviews(config.value, {
        limit: 50,
        q: reviewFilters.q.trim() || undefined,
        status: reviewFilters.status,
        arbitration_applied: reviewFilters.arbitrationOnly || undefined,
        project_id: reviewFilters.projectId.trim() || undefined,
        contract_id: reviewFilters.contractId.trim() || undefined,
      });

      reviewListItems.value = response.data.items ?? [];
    } catch (error) {
      const msg = getErrorMessage(error);
      ElMessage.error(msg);
    } finally {
      loading.reviewList = false;
    }
  }

  async function loadArbitrationList(options?: {
    status?: TaskStatus;
    feedback?: ArbitrationFeedback;
  }) {
    loading.arbitrationList = true;
    arbitrationListLoaded.value = true;

    if (options) {
      arbitrationFilters.status = options.status;
      arbitrationFilters.feedback = options.feedback;
    }

    try {
      const response = await listReviews(config.value, {
        limit: 50,
        status: arbitrationFilters.status,
        arbitration_applied: true,
        arbitration_feedback: arbitrationFilters.feedback,
      });

      arbitrationItems.value = response.data.items ?? [];
    } catch (error) {
      const msg = getErrorMessage(error);
      ElMessage.error(msg);
    } finally {
      loading.arbitrationList = false;
    }
  }

  async function loadAdminPanels() {
    if (!hasAdminToken.value) {
      overview.value = null;
      knowledgeSnippets.value = [];
      knowledgeSummary.value = null;
      adminError.value = "";
      loading.admin = false;
      loading.knowledge = false;
      return;
    }

    await Promise.all([loadAdminOverviewOnly(), loadKnowledgeCatalogOnly()]);
  }

  function applyLLMSettingsView(settings: LLMSettingsView) {
    currentLLMSettings.value = { ...settings };
    llmSettings.provider = settings.provider ?? "rulebased";
    llmSettings.baseUrl =
      settings.base_url?.trim() ||
      defaultLLMBaseURLForProvider(settings.provider ?? "openai_compatible");
    llmSettings.model = settings.model?.trim() || "";
    llmSettings.agentProfiles = normalizeLLMAgentProfiles(
      settings.agent_profiles,
    );
    llmSettings.arbitrationProfile = normalizeLLMProfile(
      settings.arbitration_profile,
    );
    llmSettings.apiKey = "";
    llmAPIKeyConfigured.value = Boolean(settings.api_key_configured);
    llmAgentModelOptions.value = {
      legal: [],
      finance: [],
      business: [],
    };
    llmArbitrationModelOptions.value = [];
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
    };
  }

  function applyPromptSettingsView(settings: PromptSettings) {
    currentPromptSettings.value = {
      profiles: (settings.profiles ?? []).map(clonePromptProfile),
      arbitration: settings.arbitration
        ? clonePromptProfile(settings.arbitration)
        : undefined,
      updated_at: settings.updated_at,
    };
    promptProfiles.value = (settings.profiles ?? []).map(clonePromptProfile);
    arbitrationPromptProfile.value = settings.arbitration
      ? clonePromptProfile(settings.arbitration)
      : createDefaultArbitrationPromptProfile();
  }

  function applyRetrieverSettingsView(settings: RetrieverSettingsView) {
    currentRetrieverSettings.value = { ...settings };
    retrieverSettings.provider = settings.provider ?? "embedded";
    retrieverSettings.strategy = settings.strategy ?? "hybrid";
    retrieverSettings.resultLimit = settings.result_limit ?? 6;
    retrieverSettings.candidateLimit = settings.candidate_limit ?? 80;
    retrieverSettings.vectorEmbeddingProvider =
      settings.vector_embedding_provider ?? "hash";
    retrieverSettings.vectorEmbeddingBaseUrl =
      settings.vector_embedding_base_url?.trim() || DEFAULT_LLM_BASE_URL;
    retrieverSettings.vectorEmbeddingApiKey = "";
    retrieverSettings.vectorEmbeddingModel =
      settings.vector_embedding_model?.trim() || "";
    retrieverSettings.vectorEmbeddingDimensions =
      settings.vector_embedding_dimensions ?? 128;
    retrieverSettings.vectorEmbeddingTimeoutSeconds =
      settings.vector_embedding_timeout_seconds ?? 15;
    retrieverSettings.vectorIndexBackend =
      settings.vector_index_backend ?? "memory";
    retrieverSettings.vectorQdrantBaseUrl =
      settings.vector_qdrant_base_url?.trim() || "http://qdrant:6333";
    retrieverSettings.vectorQdrantApiKey = "";
    retrieverSettings.vectorQdrantCollection =
      settings.vector_qdrant_collection?.trim() || "aegis_knowledge";
    retrieverSettings.vectorQdrantTimeoutSeconds =
      settings.vector_qdrant_timeout_seconds ?? 10;
    vectorEmbeddingAPIKeyConfigured.value = Boolean(
      settings.vector_embedding_api_key_configured,
    );
    vectorQdrantAPIKeyConfigured.value = Boolean(
      settings.vector_qdrant_api_key_configured,
    );
  }

  function buildLLMSettingsInput(
    targetAgent?: ConfigurableLLMAgent,
    targetProfile?: "arbitration",
  ): LLMSettingsInput {
    const apiKey = llmSettings.apiKey.trim();
    const input: LLMSettingsInput = {
      provider: llmSettings.provider,
      base_url:
        llmSettings.baseUrl.trim() ||
        defaultLLMBaseURLForProvider(llmSettings.provider),
      model: llmSettings.model.trim(),
      agent_profiles: buildLLMAgentProfilesInput(llmSettings.agentProfiles),
      arbitration_profile: llmSettings.arbitrationProfile.enabled
        ? buildLLMProfileInput(llmSettings.arbitrationProfile)
        : undefined,
    };

    if (apiKey) {
      input.api_key = apiKey;
    } else if (llmAPIKeyConfigured.value) {
      input.keep_existing_api_key = true;
    }

    if (targetAgent) {
      input.target_agent = targetAgent;
    }
    if (targetProfile) {
      input.target_profile = targetProfile;
    }

    return input;
  }

  function buildPromptSettingsInput(): PromptSettingsInput {
    return {
      profiles: promptProfiles.value.map(clonePromptProfile),
      arbitration: arbitrationPromptProfile.value
        ? clonePromptProfile(arbitrationPromptProfile.value)
        : undefined,
    };
  }

  function buildRetrieverSettingsInput(): RetrieverSettingsInput {
    const input: RetrieverSettingsInput = {
      provider: retrieverSettings.provider,
      strategy: retrieverSettings.strategy,
      result_limit: retrieverSettings.resultLimit,
      candidate_limit: retrieverSettings.candidateLimit,
      vector_embedding_provider: retrieverSettings.vectorEmbeddingProvider,
      vector_embedding_base_url:
        retrieverSettings.vectorEmbeddingBaseUrl.trim() || DEFAULT_LLM_BASE_URL,
      vector_embedding_model: retrieverSettings.vectorEmbeddingModel.trim(),
      vector_embedding_dimensions: retrieverSettings.vectorEmbeddingDimensions,
      vector_embedding_timeout_seconds:
        retrieverSettings.vectorEmbeddingTimeoutSeconds,
      vector_index_backend: retrieverSettings.vectorIndexBackend,
      vector_qdrant_base_url: retrieverSettings.vectorQdrantBaseUrl.trim(),
      vector_qdrant_collection: retrieverSettings.vectorQdrantCollection.trim(),
      vector_qdrant_timeout_seconds:
        retrieverSettings.vectorQdrantTimeoutSeconds,
    };

    const embeddingKey = retrieverSettings.vectorEmbeddingApiKey.trim();
    if (embeddingKey) {
      input.vector_embedding_api_key = embeddingKey;
    } else if (vectorEmbeddingAPIKeyConfigured.value) {
      input.keep_existing_vector_embedding_api_key = true;
    }

    const qdrantKey = retrieverSettings.vectorQdrantApiKey.trim();
    if (qdrantKey) {
      input.vector_qdrant_api_key = qdrantKey;
    } else if (vectorQdrantAPIKeyConfigured.value) {
      input.keep_existing_vector_qdrant_api_key = true;
    }

    return input;
  }

  async function loadLLMSettingsOnly() {
    loading.settings = true;
    llmSettingsError.value = "";

    try {
      const response = await getLLMSettings(config.value);
      applyLLMSettingsView(response.data);

      if (
        isExternalLLMProvider(response.data.provider) &&
        response.data.api_key_configured
      ) {
        await fetchLLMModels({ silent: true });
      } else {
        llmModelOptions.value = [];
      }
    } catch (error) {
      llmSettingsError.value = getErrorMessage(error);
    } finally {
      loading.settings = false;
    }
  }

  async function loadPromptSettingsOnly() {
    loading.prompts = true;
    promptSettingsError.value = "";

    try {
      const response = await getPromptSettings(config.value);
      applyPromptSettingsView(response.data);
    } catch (error) {
      promptSettingsError.value = getErrorMessage(error);
    } finally {
      loading.prompts = false;
    }
  }

  async function loadRetrieverSettingsOnly() {
    loading.retriever = true;
    retrieverSettingsError.value = "";

    try {
      const response = await getRetrieverSettings(config.value);
      applyRetrieverSettingsView(response.data);
      await syncRetrieverOptions({ silent: true });
    } catch (error) {
      retrieverSettingsError.value = getErrorMessage(error);
    } finally {
      loading.retriever = false;
    }
  }

  async function prepareSettingsPanel() {
    await Promise.all([
      loadLLMSettingsOnly(),
      loadPromptSettingsOnly(),
      loadRetrieverSettingsOnly(),
    ]);
  }

  async function restoreLLMSettings() {
    if (!currentLLMSettings.value) {
      await loadLLMSettingsOnly();
      return;
    }

    applyLLMSettingsView(currentLLMSettings.value);
    llmSettingsError.value = "";

    if (
      isExternalLLMProvider(currentLLMSettings.value.provider) &&
      currentLLMSettings.value.api_key_configured
    ) {
      await fetchLLMModels({ silent: true });
      return;
    }

    llmModelOptions.value = [];
  }

  async function restorePromptSettings() {
    if (!currentPromptSettings.value) {
      await loadPromptSettingsOnly();
      return;
    }

    applyPromptSettingsView(currentPromptSettings.value);
    promptSettingsError.value = "";
  }

  async function restoreRetrieverSettings() {
    if (!currentRetrieverSettings.value) {
      await loadRetrieverSettingsOnly();
      return;
    }

    applyRetrieverSettingsView(currentRetrieverSettings.value);
    retrieverSettingsError.value = "";
    await syncRetrieverOptions({ silent: true });
  }

  async function fetchLLMModels(options?: {
    silent?: boolean;
    targetAgent?: ConfigurableLLMAgent;
    targetProfile?: "arbitration";
  }) {
    if (
      !options?.targetAgent &&
      !options?.targetProfile &&
      !usesExternalLLM.value
    ) {
      llmModelOptions.value = [];
      return;
    }

    if (
      options?.targetAgent &&
      !llmSettings.agentProfiles[options.targetAgent].enabled
    ) {
      notifyError("先启用该专家的独立档案。");
      return;
    }
    if (
      options?.targetProfile === "arbitration" &&
      !llmSettings.arbitrationProfile.enabled
    ) {
      notifyError("先启用仲裁独立档案。");
      return;
    }

    loading.models = true;
    llmSettingsError.value = "";

    try {
      const response = await listLLMModels(
        config.value,
        buildLLMSettingsInput(options?.targetAgent, options?.targetProfile),
      );
      const items = response.data.items ?? [];

      if (options?.targetAgent) {
        llmAgentModelOptions.value = {
          ...llmAgentModelOptions.value,
          [options.targetAgent]: items,
        };
        if (
          !llmSettings.agentProfiles[options.targetAgent].model.trim() &&
          items[0]?.id
        ) {
          llmSettings.agentProfiles[options.targetAgent].model = items[0].id;
        }
      } else if (options?.targetProfile === "arbitration") {
        llmArbitrationModelOptions.value = items;
        if (!llmSettings.arbitrationProfile.model.trim() && items[0]?.id) {
          llmSettings.arbitrationProfile.model = items[0].id;
        }
      } else {
        llmModelOptions.value = items;
        if (!llmSettings.model.trim() && items[0]?.id) {
          llmSettings.model = items[0].id;
        }
      }

      if (!options?.silent) {
        notifySuccess("模型列表已更新。");
      }
    } catch (error) {
      const message = getErrorMessage(error);
      llmSettingsError.value = message;
      if (!options?.silent) {
        notifyError(message);
      }
    } finally {
      loading.models = false;
    }
  }

  async function saveLLMConfiguration() {
    if (!canSaveLLMSettings.value) {
      notifyError("先补全模型信息。");
      return;
    }

    loading.saveSettings = true;
    llmSettingsError.value = "";

    try {
      const response = await saveLLMSettings(
        config.value,
        buildLLMSettingsInput(),
      );
      applyLLMSettingsView(response.data);
      notifySuccess("模型已保存。");
    } catch (error) {
      const message = getErrorMessage(error);
      llmSettingsError.value = message;
      notifyError(message);
    } finally {
      loading.saveSettings = false;
    }
  }

  async function savePromptConfiguration() {
    if (!canSavePromptSettings.value) {
      notifyError("先补全提示词。");
      return;
    }

    loading.savePrompts = true;
    promptSettingsError.value = "";

    try {
      const response = await savePromptSettings(
        config.value,
        buildPromptSettingsInput(),
      );
      applyPromptSettingsView(response.data);
      notifySuccess("提示词已保存。");
    } catch (error) {
      const message = getErrorMessage(error);
      promptSettingsError.value = message;
      notifyError(message);
    } finally {
      loading.savePrompts = false;
    }
  }

  async function saveRetrieverConfiguration() {
    if (!canSaveRetrieverSettings.value) {
      notifyError("先补全检索信息。");
      return;
    }

    loading.saveRetriever = true;
    retrieverSettingsError.value = "";

    try {
      const response = await saveRetrieverSettings(
        config.value,
        buildRetrieverSettingsInput(),
      );
      applyRetrieverSettingsView(response.data);
      await syncRetrieverOptions({ silent: true, preferSelection: false });
      notifySuccess("检索设置已保存。");
    } catch (error) {
      const message = getErrorMessage(error);
      retrieverSettingsError.value = message;
      notifyError(message);
    } finally {
      loading.saveRetriever = false;
    }
  }

  async function testRetrieverConfiguration() {
    if (!canTestRetrieverSettings.value) {
      notifyError("先补全检测信息。");
      return;
    }

    loading.testRetriever = true;
    retrieverSettingsError.value = "";

    try {
      const response = await testRetrieverSettings(
        config.value,
        buildRetrieverSettingsInput(),
      );
      retrieverDiagnostics.value = response.data;
      await syncRetrieverOptions({ silent: true, preferSelection: false });
      if (response.data.overall_status === "ok") {
        notifySuccess("检测通过。");
      } else {
        notifyWarning("检测发现问题。");
      }
    } catch (error) {
      const message = getErrorMessage(error);
      retrieverSettingsError.value = message;
      notifyError(message);
    } finally {
      loading.testRetriever = false;
    }
  }

  async function applySuggestedRetrieverDefaults() {
    loading.probeRetriever = true;
    retrieverSettingsError.value = "";

    try {
      const response = await probeRetrieverSettings(
        config.value,
        buildRetrieverSettingsInput(),
      );
      retrieverProbe.value = response.data;
      applyRetrieverSettingsView(response.data.recommended_settings);
      await syncRetrieverOptions({ silent: true, preferSelection: true });

      if (response.data.checks.some((check) => check.status === "ok")) {
        notifySuccess("已填入推荐设置。");
      } else {
        notifyWarning("已填入基础设置。");
      }
    } catch (error) {
      const message = getErrorMessage(error);
      retrieverSettingsError.value = message;
      notifyError(message);
    } finally {
      loading.probeRetriever = false;
    }
  }

  async function fetchRetrieverEmbeddingModels(options?: {
    silent?: boolean;
    preferSelection?: boolean;
  }) {
    loading.retrieverModels = true;
    retrieverSettingsError.value = "";

    try {
      const response = await listRetrieverEmbeddingModels(
        config.value,
        buildRetrieverSettingsInput(),
      );
      retrieverEmbeddingModels.value = response.data.items ?? [];
      if (
        (!retrieverSettings.vectorEmbeddingModel.trim() ||
          options?.preferSelection) &&
        retrieverEmbeddingModels.value[0]?.id
      ) {
        retrieverSettings.vectorEmbeddingModel =
          retrieverEmbeddingModels.value[0].id;
      }
      if (!options?.silent) {
        notifySuccess("Embedding 模型已更新。");
      }
    } catch (error) {
      const message = getErrorMessage(error);
      retrieverSettingsError.value = message;
      if (!options?.silent) {
        notifyError(message);
      }
    } finally {
      loading.retrieverModels = false;
    }
  }

  async function fetchRetrieverCollections(options?: {
    silent?: boolean;
    preferSelection?: boolean;
  }) {
    loading.retrieverCollections = true;
    retrieverSettingsError.value = "";

    try {
      const response = await listRetrieverCollections(
        config.value,
        buildRetrieverSettingsInput(),
      );
      retrieverCollections.value = response.data.items ?? [];
      if (
        (!retrieverSettings.vectorQdrantCollection.trim() ||
          options?.preferSelection) &&
        retrieverCollections.value[0]?.id
      ) {
        retrieverSettings.vectorQdrantCollection =
          retrieverCollections.value[0].id;
      }
      if (!options?.silent) {
        notifySuccess("集合列表已更新。");
      }
    } catch (error) {
      const message = getErrorMessage(error);
      retrieverSettingsError.value = message;
      if (!options?.silent) {
        notifyError(message);
      }
    } finally {
      loading.retrieverCollections = false;
    }
  }

  async function syncRetrieverOptions(options?: {
    silent?: boolean;
    preferSelection?: boolean;
  }) {
    if (!usesVectorStoreRetriever.value) {
      retrieverEmbeddingModels.value = [];
      retrieverCollections.value = [];
      return;
    }

    const jobs: Promise<unknown>[] = [];
    const hasEmbeddingKey =
      vectorEmbeddingAPIKeyConfigured.value ||
      retrieverSettings.vectorEmbeddingApiKey.trim().length > 0;
    if (usesOpenAIEmbeddings.value && hasEmbeddingKey) {
      jobs.push(fetchRetrieverEmbeddingModels(options));
    } else {
      retrieverEmbeddingModels.value = [];
    }

    if (usesQdrantIndex.value && retrieverSettings.vectorQdrantBaseUrl.trim()) {
      jobs.push(fetchRetrieverCollections(options));
    } else {
      retrieverCollections.value = [];
    }

    if (jobs.length > 0) {
      await Promise.all(jobs);
    }
  }

  async function disableExternalLLM() {
    if (!canDisableExternalLLM.value) {
      return;
    }

    loading.saveSettings = true;
    llmSettingsError.value = "";

    try {
      const response = await saveLLMSettings(config.value, {
        provider: "rulebased",
        base_url: defaultLLMBaseURLForProvider("openai_compatible"),
        model: "",
        clear_api_key: true,
        agent_profiles: {},
        arbitration_profile: {
          provider: "rulebased",
          base_url: defaultLLMBaseURLForProvider("openai_compatible"),
          model: "",
          clear_api_key: true,
        },
      });

      llmModelOptions.value = [];
      applyLLMSettingsView(response.data);
      notifySuccess("已切回内置审查。");
    } catch (error) {
      const message = getErrorMessage(error);
      llmSettingsError.value = message;
      notifyError(message);
    } finally {
      loading.saveSettings = false;
    }
  }

  async function clearSavedLLMAPIKey() {
    if (!canClearSavedLLMAPIKey.value) {
      return;
    }

    loading.saveSettings = true;
    llmSettingsError.value = "";

    try {
      const response = await saveLLMSettings(config.value, {
        provider: "rulebased",
        base_url: defaultLLMBaseURLForProvider("openai_compatible"),
        model: "",
        clear_api_key: true,
        agent_profiles: buildLLMAgentProfilesInput(llmSettings.agentProfiles),
        arbitration_profile: llmSettings.arbitrationProfile.enabled
          ? buildLLMProfileInput(llmSettings.arbitrationProfile)
          : undefined,
      });

      applyLLMSettingsView(response.data);
      notifySuccess("密钥已清除。");
    } catch (error) {
      const message = getErrorMessage(error);
      llmSettingsError.value = message;
      notifyError(message);
    } finally {
      loading.saveSettings = false;
    }
  }

  function setLLMAgentProfileEnabled(
    agent: ConfigurableLLMAgent,
    enabled: boolean,
  ) {
    const profile = llmSettings.agentProfiles[agent];
    profile.enabled = enabled;

    if (!enabled) {
      profile.provider = "openai_compatible";
      profile.baseUrl = defaultLLMBaseURLForProvider("openai_compatible");
      profile.apiKey = "";
      profile.model = "";
      profile.apiKeyConfigured = false;
      profile.clearSavedApiKey = false;
      llmAgentModelOptions.value = {
        ...llmAgentModelOptions.value,
        [agent]: [],
      };
      return;
    }

    if (!profile.model.trim() && llmSettings.model.trim()) {
      profile.model = llmSettings.model.trim();
    }
    if (!profile.baseUrl.trim()) {
      profile.baseUrl =
        llmSettings.baseUrl.trim() ||
        defaultLLMBaseURLForProvider(llmSettings.provider);
    }
    if (
      profile.provider === "rulebased" &&
      isExternalLLMProvider(llmSettings.provider)
    ) {
      profile.provider = llmSettings.provider;
    }
  }

  function setLLMAgentProfileProvider(
    agent: ConfigurableLLMAgent,
    provider: LLMProvider,
  ) {
    const profile = llmSettings.agentProfiles[agent];
    const previousProvider = profile.provider;
    const previousDefaultBaseURL =
      defaultLLMBaseURLForProvider(previousProvider);
    profile.provider = provider;
    if (
      !profile.baseUrl.trim() ||
      profile.baseUrl.trim() === previousDefaultBaseURL ||
      !isExternalLLMProvider(provider)
    ) {
      profile.baseUrl = defaultLLMBaseURLForProvider(provider);
    }
    if (!isExternalLLMProvider(provider)) {
      profile.model = "";
      profile.apiKey = "";
      llmAgentModelOptions.value = {
        ...llmAgentModelOptions.value,
        [agent]: [],
      };
    }
  }

  function setLLMArbitrationProfileEnabled(enabled: boolean) {
    llmSettings.arbitrationProfile.enabled = enabled;
    if (!enabled) {
      llmSettings.arbitrationProfile = createEmptyLLMAgentProfile();
      llmArbitrationModelOptions.value = [];
      return;
    }

    if (!llmSettings.arbitrationProfile.baseUrl.trim()) {
      llmSettings.arbitrationProfile.baseUrl =
        llmSettings.baseUrl.trim() ||
        defaultLLMBaseURLForProvider(llmSettings.provider);
    }
    if (
      llmSettings.arbitrationProfile.provider === "rulebased" &&
      isExternalLLMProvider(llmSettings.provider)
    ) {
      llmSettings.arbitrationProfile.provider = llmSettings.provider;
    }
  }

  function setLLMArbitrationProfileProvider(provider: LLMProvider) {
    const previousProvider = llmSettings.arbitrationProfile.provider;
    const previousDefaultBaseURL =
      defaultLLMBaseURLForProvider(previousProvider);
    llmSettings.arbitrationProfile.provider = provider;
    if (
      !llmSettings.arbitrationProfile.baseUrl.trim() ||
      llmSettings.arbitrationProfile.baseUrl.trim() ===
        previousDefaultBaseURL ||
      !isExternalLLMProvider(provider)
    ) {
      llmSettings.arbitrationProfile.baseUrl =
        defaultLLMBaseURLForProvider(provider);
    }
    if (!isExternalLLMProvider(provider)) {
      llmSettings.arbitrationProfile.model = "";
      llmSettings.arbitrationProfile.apiKey = "";
      llmArbitrationModelOptions.value = [];
    }
  }

  function clearSavedLLMArbitrationAPIKey() {
    if (!canClearSavedLLMArbitrationAPIKey.value) {
      return;
    }
    llmSettings.arbitrationProfile.apiKey = "";
    llmSettings.arbitrationProfile.clearSavedApiKey = true;
  }

  function canClearSavedLLMAgentAPIKey(agent: ConfigurableLLMAgent): boolean {
    const profile = llmSettings.agentProfiles[agent];
    return (
      profile.enabled &&
      profile.apiKeyConfigured &&
      !profile.clearSavedApiKey &&
      !loading.saveSettings
    );
  }

  function clearSavedLLMAgentAPIKey(agent: ConfigurableLLMAgent) {
    const profile = llmSettings.agentProfiles[agent];
    if (!canClearSavedLLMAgentAPIKey(agent)) {
      return;
    }

    profile.apiKey = "";
    profile.clearSavedApiKey = true;
  }

  async function loadAdminOverviewOnly() {
    if (!hasAdminToken.value) {
      overview.value = null;
      adminError.value = "";
      loading.admin = false;
      return;
    }

    loading.admin = true;
    adminError.value = "";

    try {
      const response = await getAdminOverview(config.value, 8);
      overview.value = response.data;
    } catch (error) {
      const msg = getErrorMessage(error);
      adminError.value = msg;
      ElMessage.error(msg);
    } finally {
      loading.admin = false;
    }
  }

  async function loadKnowledgeCatalogOnly() {
    if (!hasAdminToken.value) {
      knowledgeSnippets.value = [];
      knowledgeSummary.value = null;
      loading.knowledge = false;
      return;
    }

    loading.knowledge = true;
    adminError.value = "";

    try {
      const response = await listKnowledge(config.value, {
        limit: 8,
        q: knowledgeFilters.q.trim() || undefined,
        category: knowledgeFilters.category,
      });

      knowledgeSnippets.value = response.data.items ?? [];
      knowledgeSummary.value = response.data.summary ?? null;
    } catch (error) {
      const msg = getErrorMessage(error);
      adminError.value = msg;
      ElMessage.error(msg);
    } finally {
      loading.knowledge = false;
    }
  }

  async function saveKnowledgeSnippet(
    category: KnowledgeCategory,
    snippet: KnowledgeSnippet,
  ) {
    loading.saveKnowledge = true;
    adminError.value = "";

    try {
      await upsertKnowledge(config.value, { category, snippet });
      await loadKnowledgeCatalogOnly();
      notifySuccess("条目已保存。");
    } catch (error) {
      const message = getErrorMessage(error);
      adminError.value = message;
      notifyError(message);
    } finally {
      loading.saveKnowledge = false;
    }
  }

  async function importKnowledgeCatalog(catalog: KnowledgeCatalog) {
    loading.importKnowledge = true;
    adminError.value = "";

    try {
      const response = await importKnowledge(config.value, catalog);
      knowledgeSummary.value = response.data;
      await loadKnowledgeCatalogOnly();
      notifySuccess("知识库已更新。");
    } catch (error) {
      const message = getErrorMessage(error);
      adminError.value = message;
      notifyError(message);
    } finally {
      loading.importKnowledge = false;
    }
  }

  async function deleteKnowledgeSnippet(
    category: KnowledgeCategory,
    snippetID: string,
  ) {
    loading.deleteKnowledge = true;
    adminError.value = "";

    try {
      await deleteKnowledge(config.value, category, snippetID);
      await loadKnowledgeCatalogOnly();
      notifySuccess("条目已删除。");
    } catch (error) {
      const message = getErrorMessage(error);
      adminError.value = message;
      notifyError(message);
    } finally {
      loading.deleteKnowledge = false;
    }
  }

  async function loadTaskVersions(taskID: string) {
    loading.versions = true;
    versionsError.value = "";

    try {
      const response = await listReviewVersions(config.value, taskID);
      if (activeDetailTaskID.value !== taskID) {
        return;
      }

      taskVersions.value = response.data.items ?? [];
    } catch (error) {
      if (activeDetailTaskID.value !== taskID) {
        return;
      }

      taskVersions.value = [];
      const msg = getErrorMessage(error);
      versionsError.value = msg;
      ElMessage.error(msg);
    } finally {
      if (activeDetailTaskID.value === taskID) {
        loading.versions = false;
      }
    }
  }

  async function loadTaskReport(taskID: string) {
    loading.report = true;

    try {
      const response = await getReviewReport(config.value, taskID);
      if (activeDetailTaskID.value !== taskID || !selectedTask.value) {
        return;
      }

      selectedTask.value = {
        ...selectedTask.value,
        report: response.data,
      };
    } catch (error) {
      if (activeDetailTaskID.value !== taskID || !selectedTask.value) {
        return;
      }

      if (hasResponseStatus(error, 404)) {
        selectedTask.value = {
          ...selectedTask.value,
          report: undefined,
        };
        return;
      }

      const msg = getErrorMessage(error);
      detailError.value = msg;
      ElMessage.error(msg);
    } finally {
      if (activeDetailTaskID.value === taskID) {
        loading.report = false;
      }
    }
  }

  watch(activeDetailTaskID, (taskID) => {
    if (!taskID) {
      selectedTask.value = null;
      selectedRuntime.value = null;
      taskVersions.value = [];
      detailError.value = "";
      versionsError.value = "";
    }
  });

  async function refreshWorkspace() {
    loading.workspace = true;

    try {
      await Promise.all([loadWorkspaceOnly(), loadAdminPanels()]);
      lastRefreshAt.value = new Date();
    } finally {
      loading.workspace = false;
    }
  }

  async function loadHealthAndRecentTasks() {
    await loadWorkspaceOnly();
    lastRefreshAt.value = new Date();
  }

  async function loadKnowledgeOnly() {
    await loadKnowledgeCatalogOnly();
    lastRefreshAt.value = new Date();
  }

  function syncTaskLocation(taskID: string) {
    if (typeof window === "undefined") {
      return;
    }

    const url = new URL(window.location.href);
    url.searchParams.set("task", taskID);
    url.hash = "";
    const next = `${url.pathname}${url.search}`;

    if (`${window.location.pathname}${window.location.search}` !== next) {
      window.history.replaceState(null, "", next);
    }
  }

  function closeTaskDetail() {
    detailOpen.value = false;
    activeDetailTaskID.value = "";
    selectedTask.value = null;
    selectedRuntime.value = null;
    taskVersions.value = [];
    detailError.value = "";
    versionsError.value = "";
    loading.detail = false;
    loading.report = false;
    loading.versions = false;

    if (typeof window !== "undefined") {
      const url = new URL(window.location.href);
      url.searchParams.delete("task");
      url.hash = "";
      window.history.replaceState(null, "", `${url.pathname}${url.search}`);
    }
  }

  async function openTaskDetail(
    taskID: string,
    options?: { syncHash?: boolean },
  ) {
    if (options?.syncHash !== false) {
      syncTaskLocation(taskID);
    }

    activeDetailTaskID.value = taskID;
    detailOpen.value = true;
    loading.detail = true;
    loading.report = true;
    loading.versions = true;
    detailError.value = "";
    versionsError.value = "";
    taskVersions.value = [];

    try {
      const response = await getTaskDetail(config.value, taskID);
      if (activeDetailTaskID.value !== taskID) {
        return;
      }

      setSelectedTaskState(response.data, response.runtime);
      await Promise.all([loadTaskVersions(taskID), loadTaskReport(taskID)]);
    } catch (error) {
      if (activeDetailTaskID.value !== taskID) {
        return;
      }

      selectedTask.value = null;
      taskVersions.value = [];
      loading.report = false;
      loading.versions = false;
      const msg = getErrorMessage(error);
      detailError.value = msg;
      ElMessage.error(msg);
    } finally {
      if (activeDetailTaskID.value === taskID) {
        loading.detail = false;
      }
    }
  }

  async function submitReview(submission: CreateReviewSubmission) {
    loading.create = true;
    createError.value = "";

    try {
      const response =
        submission.mode === "text"
          ? await createReviewFromText(config.value, submission)
          : await createReviewFromFile(config.value, submission);

      const nextTaskID = response.data.task_id;
      if (nextTaskID) {
        await openTaskDetail(nextTaskID);
      } else {
        setSelectedTaskState(response.data, response.runtime);
        detailOpen.value = true;
      }

      await refreshWorkspace();
      await refreshReviewListIfLoaded();
      await refreshArbitrationListIfLoaded();
      createError.value = "";
      notifySuccess("合同已提交。");
      return response.data;
    } catch (error) {
      const message = getErrorMessage(error);
      createError.value = message;
      notifyError(message);
      throw error;
    } finally {
      loading.create = false;
    }
  }

  async function submitDecision() {
    if (!selectedTask.value?.task_id) {
      return;
    }

    if (
      selectedTaskNeedsArbitrationFeedback.value &&
      !humanReviewForm.arbitration_feedback
    ) {
      notifyWarning("请先补充你对仲裁判断的反馈。");
      return;
    }

    loading.human = true;

    try {
      const taskID = selectedTask.value.task_id;
      const response = await submitHumanReview(config.value, taskID, {
        ...humanReviewForm,
      });

      setSelectedTaskState(response.data, response.runtime);
      await Promise.all([
        loadWorkspaceOnly(),
        loadAdminOverviewOnly(),
        loadTaskVersions(taskID),
        loadTaskReport(taskID),
        refreshReviewListIfLoaded(),
        refreshArbitrationListIfLoaded(),
      ]);
      lastRefreshAt.value = new Date();
      notifySuccess("结论已提交。");
    } catch (error) {
      notifyError(getErrorMessage(error));
    } finally {
      loading.human = false;
    }
  }

  async function downloadSelectedReport(format: ReportFormat) {
    if (!selectedTask.value?.task_id) {
      return;
    }

    currentDownloadFormat.value = format;
    if (format === "json") {
      loading.exportJson = true;
    } else {
      loading.exportMarkdown = true;
    }

    try {
      const result = await exportReviewReport(
        config.value,
        selectedTask.value.task_id,
        format,
      );
      triggerDownload(result.blob, result.fileName);
      notifySuccess(
        format === "json" ? "结果已开始下载。" : "报告已开始下载。",
      );
    } catch (error) {
      notifyError(getErrorMessage(error));
    } finally {
      loading.exportJson = false;
      loading.exportMarkdown = false;
      currentDownloadFormat.value = null;
    }
  }

  async function startNewVersion() {
    if (!selectedTask.value?.task_id) {
      return;
    }

    loading.rerun = true;

    try {
      const response = await rerunReview(
        config.value,
        selectedTask.value.task_id,
      );
      const nextTaskID = response.data.task_id;

      await Promise.all([
        loadWorkspaceOnly(),
        loadAdminOverviewOnly(),
        refreshReviewListIfLoaded(),
        refreshArbitrationListIfLoaded(),
      ]);

      if (nextTaskID) {
        await openTaskDetail(nextTaskID);
      } else {
        setSelectedTaskState(response.data, response.runtime);
      }

      lastRefreshAt.value = new Date();
      notifySuccess("已新建版本。");
    } catch (error) {
      notifyError(getErrorMessage(error));
    } finally {
      loading.rerun = false;
    }
  }

  function saveConnection() {
    const normalizedBaseUrl = normalizeWorkspaceBaseUrl(baseUrl.value);
    baseUrl.value = normalizedBaseUrl;
    writeStoredValue(BASE_URL_STORAGE_KEY, normalizedBaseUrl);
    writeStoredValue(ADMIN_TOKEN_STORAGE_KEY, adminToken.value);
    writeStoredValue(SCOPE_ID_STORAGE_KEY, scopeId.value);
    void refreshWorkspace();
    notifySuccess("连接已保存。");
  }

  async function refreshOpenTaskRuntime() {
    if (!detailOpen.value || !activeDetailTaskID.value || !selectedTask.value) {
      return;
    }

    const taskID = activeDetailTaskID.value;

    try {
      const response = await getReviewRuntime(config.value, taskID);
      if (activeDetailTaskID.value !== taskID || !selectedTask.value) {
        return;
      }

      const previousStatus =
        selectedRuntime.value?.status ?? selectedTask.value.status;
      const previousStage =
        selectedRuntime.value?.current_stage ??
        selectedTask.value.current_stage;

      selectedRuntime.value = response.data;
      selectedTask.value = mergeTaskRuntime(selectedTask.value, response.data);

      const nextStatus = response.data.status ?? selectedTask.value.status;
      const nextStage =
        response.data.current_stage ?? selectedTask.value.current_stage;

      if (previousStatus !== nextStatus || previousStage !== nextStage) {
        const detailResponse = await getTaskDetail(config.value, taskID);
        if (activeDetailTaskID.value !== taskID) {
          return;
        }

        setSelectedTaskState(detailResponse.data, detailResponse.runtime);
        await Promise.all([loadTaskVersions(taskID), loadTaskReport(taskID)]);
        return;
      }

      if (
        nextStatus === "completed" ||
        nextStatus === "awaiting_human_review" ||
        nextStage === "report" ||
        nextStage === "human_review"
      ) {
        await loadTaskReport(taskID);
      }
    } catch (error) {
      if (activeDetailTaskID.value === taskID) {
        const msg = getErrorMessage(error);
        detailError.value = msg;
        ElMessage.error(msg);
      }
    }
  }

  async function refreshLiveWorkspace() {
    if (loading.create || loading.human || loading.rerun || loading.workspace) {
      return;
    }

    const hasActiveDetailTask =
      detailOpen.value &&
      (selectedRuntime.value?.status === "pending" ||
        selectedRuntime.value?.status === "awaiting_human_review" ||
        selectedTask.value?.status === "pending" ||
        selectedTask.value?.status === "awaiting_human_review");

    const hasActiveListTask = recentTasks.value.some((item) => {
      const snapshot = item.runtime ?? item;
      return (
        snapshot.status === "pending" ||
        snapshot.status === "awaiting_human_review"
      );
    });

    if (!hasActiveDetailTask && !hasActiveListTask) {
      return;
    }

    const jobs: Promise<unknown>[] = [loadWorkspaceOnly()];

    if (hasAdminToken.value) {
      jobs.push(loadAdminOverviewOnly());
    }

    if (hasActiveDetailTask) {
      jobs.push(refreshOpenTaskRuntime());
    }

    await Promise.all(jobs);
    lastRefreshAt.value = new Date();
  }

  async function refreshReviewListIfLoaded() {
    if (!reviewListLoaded.value) {
      return;
    }
    await loadReviewList();
  }

  async function refreshArbitrationListIfLoaded() {
    if (!arbitrationListLoaded.value) {
      return;
    }
    await loadArbitrationList({
      status: arbitrationFilters.status,
      feedback: arbitrationFilters.feedback,
    });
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
    arbitrationPromptProfile,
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
    llmProviderOptions: LLM_PROVIDER_OPTIONS,
    specialistLLMAgentOptions: SPECIALIST_LLM_AGENT_OPTIONS,
    llmAgentModelOptions,
    llmArbitrationModelOptions,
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
    clearSavedLLMAgentAPIKey,
    canClearSavedLLMAgentAPIKey,
    canClearSavedLLMArbitrationAPIKey,
    clearSavedLLMArbitrationAPIKey,
    loadHealthAndRecentTasks,
    loadKnowledgeOnly,
    importKnowledgeCatalog,
    openTaskDetail,
    overview,
    prepareSettingsPanel,
    refreshLiveWorkspace,
    reportReady,
    recentTasks,
    reviewListItems,
    arbitrationItems,
    arbitrationFilters,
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
    loadReviewList,
    loadArbitrationList,
    saveRetrieverConfiguration,
    testRetrieverConfiguration,
    disableExternalLLM,
    setLLMAgentProfileEnabled,
    setLLMAgentProfileProvider,
    setLLMArbitrationProfileEnabled,
    setLLMArbitrationProfileProvider,
    restoreLLMSettings,
    restorePromptSettings,
    selectedTask,
    selectedRuntime,
    selectedTaskNeedsArbitrationFeedback,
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
  };
}

type AegisWorkspace = ReturnType<typeof createAegisWorkspace>;

let workspaceInstance: AegisWorkspace | null = null;

export function useAegisWorkspace(): AegisWorkspace {
  if (!workspaceInstance) {
    workspaceInstance = createAegisWorkspace();
  }

  return workspaceInstance;
}

export type ContractType = "unknown" | "software_development_agreement" | "nda";
export type TaskStatus =
  | "pending"
  | "awaiting_human_review"
  | "completed"
  | "failed";
export type ReviewStage =
  | "ingest"
  | "parse"
  | "rules"
  | "specialist_review"
  | "aggregate"
  | "human_review"
  | "report";
export type RiskLevel = "low" | "medium" | "high";
export type SpecialistAgent =
  | "legal"
  | "finance"
  | "business"
  | "system"
  | "human_reviewer";
export type ConfigurableLLMAgent = Extract<
  SpecialistAgent,
  "legal" | "finance" | "business"
>;
export type KnowledgeCategory = "clause" | "precedent";
export type HumanReviewAction = "approved" | "needs_changes" | "rejected";
export type ArbitrationFeedback = "correct" | "insufficient" | "wrong";
export type ReportFormat = "json" | "markdown";
export type LLMProvider =
  | "rulebased"
  | "openai_compatible"
  | "anthropic"
  | "gemini"
  | "xai";
export type RetrieverProvider =
  | "embedded"
  | "file"
  | "postgres"
  | "vectorstore";
export type RetrieverStrategy = "lexical" | "vector" | "hybrid";
export type VectorEmbeddingProvider = "hash" | "openai_compatible";
export type VectorIndexBackend = "memory" | "qdrant";

export interface ApiMessageResponse {
  message: string;
}

export interface HealthPayload {
  status: "ok";
}

export interface ApiResponse<T> extends ApiMessageResponse {
  data: T;
}

export interface TaskApiResponse<T> extends ApiResponse<T> {
  runtime?: ReviewRuntimeState;
}

export interface ReviewRuntimeState {
  task_id?: string;
  status?: TaskStatus;
  current_stage?: ReviewStage;
  needs_human_review?: boolean;
  last_error?: string;
  checkpoint_id?: string;
  resume_action?: "submit_human_review";
  updated_at_unix?: number;
}

export interface RiskItem {
  id?: string;
  clause_ref?: string;
  risk_level?: RiskLevel;
  title?: string;
  description?: string;
  recommendation?: string;
  source_agent?: SpecialistAgent;
  evidence_refs?: string[];
  created_at?: string;
}

export interface SpecialistFinding {
  agent?: SpecialistAgent;
  kind?: "specialist" | "arbitration";
  summary?: string;
  risk_items?: RiskItem[];
}

export interface AlertResult {
  status?: string;
  message?: string;
  sent_at?: string;
}

export interface HumanReviewDecision {
  action?: HumanReviewAction;
  reviewer?: string;
  notes?: string;
  arbitration_feedback?: ArbitrationFeedback;
  decided_at?: string;
}

export interface ReviewCounts {
  high?: number;
  medium?: number;
  low?: number;
}

export interface ReviewReport {
  task_id?: string;
  summary?: string;
  arbitration_summary?: string;
  arbitration_reasons?: string[];
  arbitration_feedback?: ArbitrationFeedback;
  recommended_next_step?: string;
  counts?: ReviewCounts;
  risk_items?: RiskItem[];
  pending_questions?: string[];
  human_review_applied?: boolean;
  arbitration_applied?: boolean;
  generated_at?: string;
}

export interface TaskEvent {
  type?: string;
  stage?: ReviewStage;
  message?: string;
  metadata?: Record<string, string>;
  created_at?: string;
}

export interface ProjectContractLink {
  contract_id?: string;
  task_id?: string;
  contract_name?: string;
  contract_type?: ContractType;
  status?: TaskStatus;
  current_stage?: ReviewStage;
  high_risk_count?: number;
  medium_risk_count?: number;
  low_risk_count?: number;
  report_summary?: string;
  content_excerpt?: string;
  updated_at?: string;
}

export interface ProjectContext {
  project_id?: string;
  project_name?: string;
  contracts?: ProjectContractLink[];
  generated_at?: string;
}

export interface ContractReviewTask {
  task_id?: string;
  root_task_id?: string;
  parent_task_id?: string;
  contract_id?: string;
  project_id?: string;
  project_name?: string;
  scope_id?: string;
  created_by?: string;
  revision?: number;
  version?: number;
  checkpoint_id?: string;
  contract_name?: string;
  contract_type?: ContractType;
  status?: TaskStatus;
  current_stage?: ReviewStage;
  original_text?: string;
  blocks?: Record<string, string>;
  validation_errors?: string[];
  rule_hits?: string[];
  findings?: SpecialistFinding[];
  risk_items?: RiskItem[];
  needs_human_review?: boolean;
  pending_questions?: string[];
  alert?: AlertResult;
  human_decision?: HumanReviewDecision;
  report?: ReviewReport;
  project_context?: ProjectContext;
  timeline?: TaskEvent[];
  last_error?: string;
  created_at?: string;
  updated_at?: string;
}

export interface ReviewTaskSummary {
  task_id: string;
  root_task_id?: string;
  parent_task_id?: string;
  contract_id?: string;
  project_id?: string;
  project_name?: string;
  scope_id?: string;
  revision?: number;
  version?: number;
  contract_name?: string;
  contract_type?: ContractType;
  status?: TaskStatus;
  current_stage?: ReviewStage;
  needs_human_review?: boolean;
  human_review_applied?: boolean;
  arbitration_applied?: boolean;
  arbitration_feedback?: ArbitrationFeedback;
  high_risk_count?: number;
  medium_risk_count?: number;
  low_risk_count?: number;
  report_summary?: string;
  arbitration_summary?: string;
  arbitration_reasons?: string[];
  content_excerpt?: string;
  runtime?: ReviewRuntimeState;
  created_at?: string;
  updated_at?: string;
}

export interface ReviewStatusCounts {
  total?: number;
  pending?: number;
  awaiting_human_review?: number;
  completed?: number;
  failed?: number;
}

export interface ReviewContractTypeCounts {
  software_development_agreement?: number;
  nda?: number;
  unknown?: number;
}

export interface ReviewAutomationCounts {
  measured_total?: number;
  auto_completed?: number;
  escalated_to_human_review?: number;
  arbitration_applied?: number;
  arbitration_correct?: number;
  arbitration_insufficient?: number;
  arbitration_wrong?: number;
  arbitration_rate?: number;
  arbitrated_escalated_to_human_review?: number;
  arbitrated_escalation_rate?: number;
  auto_completion_rate?: number;
}

export interface ReviewAdminOverview {
  status_counts?: ReviewStatusCounts;
  contract_type_counts?: ReviewContractTypeCounts;
  automation_counts?: ReviewAutomationCounts;
  recent_items?: ReviewTaskSummary[];
  human_review_queue?: ReviewTaskSummary[];
  generated_at?: string;
}

export interface KnowledgeSnippet {
  id?: string;
  title?: string;
  source?: string;
  summary?: string;
  content?: string;
  tags?: string[];
  agent?: SpecialistAgent;
}

export interface KnowledgeSummary {
  clause_count?: number;
  precedent_count?: number;
  updated_at?: string;
}

export interface KnowledgeUpsertInput {
  category: KnowledgeCategory;
  snippet: KnowledgeSnippet;
}

export interface KnowledgeCatalog {
  clauses: KnowledgeSnippet[];
  precedents: KnowledgeSnippet[];
}

export interface ReviewTaskListData {
  items: ReviewTaskSummary[];
  count?: number;
}

export interface KnowledgeListData {
  items: KnowledgeSnippet[];
  count?: number;
  summary?: KnowledgeSummary;
}

export interface LLMSettingsView {
  provider: LLMProvider;
  base_url: string;
  model: string;
  agent_profiles?: Partial<Record<ConfigurableLLMAgent, LLMProfileView>>;
  arbitration_profile?: LLMProfileView;
  api_key_configured: boolean;
}

export interface LLMSettingsInput {
  provider: LLMProvider;
  base_url: string;
  api_key?: string;
  model: string;
  agent_profiles?: Partial<Record<ConfigurableLLMAgent, LLMProfileInput>>;
  arbitration_profile?: LLMProfileInput;
  keep_existing_api_key?: boolean;
  clear_api_key?: boolean;
  target_agent?: ConfigurableLLMAgent;
  target_profile?: "arbitration";
}

export interface LLMProfileView {
  provider: LLMProvider;
  base_url: string;
  model: string;
  api_key_configured: boolean;
}

export interface LLMProfileInput {
  provider: LLMProvider;
  base_url: string;
  api_key?: string;
  model: string;
  keep_existing_api_key?: boolean;
  clear_api_key?: boolean;
}

export interface LLMModelOption {
  id: string;
}

export interface LLMModelListData {
  items: LLMModelOption[];
  count?: number;
}

export interface PromptProfile {
  agent: SpecialistAgent;
  label: string;
  system_prompt: string;
  review_instructions: string;
  tool_requirements: string;
  max_context_chars: number;
  max_knowledge_snippets: number;
  max_knowledge_chars: number;
  require_external_lookup: boolean;
}

export interface PromptSettings {
  profiles: PromptProfile[];
  arbitration?: PromptProfile;
  updated_at?: string;
}

export interface PromptSettingsInput {
  profiles: PromptProfile[];
  arbitration?: PromptProfile;
}

export interface RetrieverSettingsView {
  provider: RetrieverProvider;
  strategy: RetrieverStrategy;
  result_limit: number;
  candidate_limit: number;
  vector_embedding_provider: VectorEmbeddingProvider;
  vector_embedding_base_url: string;
  vector_embedding_model: string;
  vector_embedding_dimensions: number;
  vector_embedding_timeout_seconds: number;
  vector_embedding_api_key_configured: boolean;
  vector_index_backend: VectorIndexBackend;
  vector_qdrant_base_url: string;
  vector_qdrant_collection: string;
  vector_qdrant_timeout_seconds: number;
  vector_qdrant_api_key_configured: boolean;
}

export interface RetrieverSettingsInput {
  provider: RetrieverProvider;
  strategy: RetrieverStrategy;
  result_limit: number;
  candidate_limit: number;
  vector_embedding_provider: VectorEmbeddingProvider;
  vector_embedding_base_url: string;
  vector_embedding_api_key?: string;
  vector_embedding_model: string;
  vector_embedding_dimensions: number;
  vector_embedding_timeout_seconds: number;
  keep_existing_vector_embedding_api_key?: boolean;
  clear_vector_embedding_api_key?: boolean;
  vector_index_backend: VectorIndexBackend;
  vector_qdrant_base_url: string;
  vector_qdrant_api_key?: string;
  vector_qdrant_collection: string;
  vector_qdrant_timeout_seconds: number;
  keep_existing_vector_qdrant_api_key?: boolean;
  clear_vector_qdrant_api_key?: boolean;
}

export interface RetrieverDiagnosticCheck {
  name: string;
  status: "ok" | "warning" | "error" | string;
  message: string;
  suggestion?: string;
}

export interface RetrieverDiagnosticsView {
  provider: RetrieverProvider;
  overall_status: "ok" | "warning" | "error" | string;
  checks: RetrieverDiagnosticCheck[];
  checked_at?: string;
}

export interface RetrieverProbeView {
  recommended_settings: RetrieverSettingsView;
  checks: RetrieverDiagnosticCheck[];
  checked_at?: string;
}

export interface RetrieverOption {
  id: string;
}

export interface RetrieverOptionListData {
  items: RetrieverOption[];
  count?: number;
}

export interface CreateReviewTextSubmission {
  mode: "text";
  contract_name: string;
  contract_type: ContractType;
  project_id?: string;
  project_name?: string;
  content: string;
}

export interface CreateReviewFileSubmission {
  mode: "file";
  contract_name: string;
  contract_type: ContractType;
  project_id?: string;
  project_name?: string;
  file: File;
}

export type CreateReviewSubmission =
  | CreateReviewTextSubmission
  | CreateReviewFileSubmission;

export interface HumanReviewSubmission {
  reviewer: string;
  action: HumanReviewAction;
  notes: string;
  arbitration_feedback?: ArbitrationFeedback;
}

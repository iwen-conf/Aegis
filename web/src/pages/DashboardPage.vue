<script setup lang="ts">
import { computed } from "vue";
import { ElButton, ElEmpty, ElTag } from "element-plus";

import AppIcon from "@/components/AppIcon.vue";
import SectionPanel from "@/components/SectionPanel.vue";
import StatusBadge from "@/components/StatusBadge.vue";
import { useAegisWorkspace } from "@/composables/useAegisWorkspace";
import {
  formatArbitrationFeedbackLabel,
  formatContractTypeLabel,
  formatDateTime,
  formatStageLabel,
  formatTaskNextStep,
  trimText,
} from "@/lib/format";
import {
  prioritizeReviewAttention,
  reviewAttentionLabel,
} from "@/lib/reviewPriority";

const workspace = useAegisWorkspace();

const queueSourceItems = computed(
  () =>
    workspace.overview?.value?.human_review_queue ??
    workspace.recentTasks.value.filter(
      (item) => item.status === "awaiting_human_review",
    ),
);
const queueItems = computed(() =>
  prioritizeReviewAttention(queueSourceItems.value),
);

const pendingCount = computed(
  () =>
    workspace.overview.value?.status_counts?.pending ??
    workspace.recentTasks.value.filter((item) => item.status === "pending")
      .length,
);

const completedCount = computed(
  () =>
    workspace.overview.value?.status_counts?.completed ??
    workspace.recentTasks.value.filter((item) => item.status === "completed")
      .length,
);

const knowledgeCount = computed(() => {
  const clauseCount = workspace.knowledgeSummary.value?.clause_count ?? 0;
  const precedentCount = workspace.knowledgeSummary.value?.precedent_count ?? 0;
  return clauseCount + precedentCount;
});
const arbitrationCount = computed(
  () => workspace.overview.value?.automation_counts?.arbitration_applied ?? 0,
);
const arbitrationRate = computed(
  () => workspace.overview.value?.automation_counts?.arbitration_rate ?? 0,
);
const arbitratedEscalationRate = computed(
  () =>
    workspace.overview.value?.automation_counts?.arbitrated_escalation_rate ??
    0,
);
const recentActivityItems = computed(() =>
  workspace.recentTasks.value.slice(0, 3),
);

const queuePrimaryItem = computed(() => queueItems.value[0] ?? null);
const queueSecondaryItems = computed(() => queueItems.value.slice(1, 5));
const queuePriorityLabel = computed(() =>
  reviewAttentionLabel(queuePrimaryItem.value),
);
const dashboardIntroEyebrow = computed(() => {
  if (queueItems.value.length > 0) {
    return queuePrimaryItem.value?.arbitration_feedback === "wrong"
      ? "优先纠偏"
      : queuePrimaryItem.value?.arbitration_feedback === "insufficient"
        ? "优先补充"
        : "当前任务";
  }

  if (workspace.liveTaskCount.value > 0) {
    return "处理进展";
  }

  return "开始工作";
});
const dashboardIntroTitle = computed(() => {
  if (queueItems.value.length > 0) {
    return queuePrimaryItem.value?.arbitration_feedback === "wrong"
      ? "先处理需要纠正仲裁判断的合同"
      : queuePrimaryItem.value?.arbitration_feedback === "insufficient"
        ? "先补充仲裁信息不足的合同"
        : "先处理待处理合同";
  }

  if (workspace.liveTaskCount.value > 0) {
    return "查看正在处理的合同";
  }

  return "可以提交新合同";
});
const dashboardIntroCopy = computed(() => {
  if (queuePrimaryItem.value) {
    if (queuePrimaryItem.value.arbitration_feedback === "wrong") {
      return `${trimText(queuePrimaryItem.value.contract_name, "当前合同")} 的仲裁判断需要先纠正，完成后首页会自动切换到下一份。`;
    }

    if (queuePrimaryItem.value.arbitration_feedback === "insufficient") {
      return `${trimText(queuePrimaryItem.value.contract_name, "当前合同")} 还需要补充仲裁依据，确认后再继续处理其余合同。`;
    }

    return `${trimText(queuePrimaryItem.value.contract_name, "当前合同")} 需要先提交处理结论。完成后，首页会自动切换到下一份。`;
  }

  if (workspace.liveTaskCount.value > 0) {
    return "系统仍在整理合同。你可以先查看处理进展。";
  }

  return "当前没有待处理合同，可以直接提交新合同。";
});
const focusTitle = computed(() => {
  if (queueItems.value.length > 0) {
    return "当前第一优先";
  }

  if (workspace.liveTaskCount.value > 0) {
    return "当前仍有合同在处理中";
  }

  return "可以提交新合同";
});
const focusDescription = computed(() => {
  if (queuePrimaryItem.value) {
    if (queuePrimaryItem.value.arbitration_feedback === "wrong") {
      return `${trimText(queuePrimaryItem.value.contract_name, "当前合同")} 的仲裁判断需要先纠正，避免错误结论继续扩散。`;
    }

    if (queuePrimaryItem.value.arbitration_feedback === "insufficient") {
      return `${trimText(queuePrimaryItem.value.contract_name, "当前合同")} 还缺少足够依据，建议先补充后再推进。`;
    }

    return `${trimText(queuePrimaryItem.value.contract_name, "当前合同")} 是现在最需要先完成的一份合同。`;
  }

  if (workspace.liveTaskCount.value > 0) {
    return "系统仍在整理合同，完成后会自动同步到列表。";
  }

  return "当前没有待处理合同。";
});
const focusStatLabel = computed(() => {
  if (queueItems.value.length > 0) {
    return queuePrimaryItem.value?.arbitration_feedback ? "优先级" : "待处理";
  }

  if (workspace.liveTaskCount.value > 0) {
    return "进行中";
  }

  return "当前状态";
});
const focusStatValue = computed<string | number>(() => {
  if (queueItems.value.length > 0) {
    return queuePrimaryItem.value?.arbitration_feedback
      ? queuePriorityLabel.value
      : queueItems.value.length;
  }

  if (workspace.liveTaskCount.value > 0) {
    return workspace.liveTaskCount.value;
  }

  return "空闲";
});

async function handleResumeTask(taskID: string) {
  await workspace.openTaskDetail(taskID);
}
</script>

<template>
  <div class="app-page">
    <section class="dashboard-intro">
      <div class="space-y-3">
        <p class="dashboard-intro-kicker">{{ dashboardIntroEyebrow }}</p>
        <h2 class="dashboard-intro-title">{{ dashboardIntroTitle }}</h2>
        <p class="dashboard-intro-copy">{{ dashboardIntroCopy }}</p>

        <div class="dashboard-intro-chips">
          <span class="dashboard-intro-chip">
            <span>待处理</span>
            <strong>{{ queueItems.length }}</strong>
          </span>
          <span class="dashboard-intro-chip">
            <span>进行中</span>
            <strong>{{ pendingCount }}</strong>
          </span>
          <span class="dashboard-intro-chip">
            <span>已完成</span>
            <strong>{{ completedCount }}</strong>
          </span>
        </div>
      </div>

      <div class="dashboard-intro-actions">
        <router-link
          v-if="queueItems.length > 0"
          to="/queue"
          class="app-action-primary"
        >
          打开队列
        </router-link>
        <router-link
          v-else-if="workspace.liveTaskCount.value > 0"
          to="/contracts"
          class="app-action-primary"
        >
          查看合同
        </router-link>
        <router-link v-else to="/submit" class="app-action-primary">
          提交合同
        </router-link>

        <router-link to="/contracts" class="app-action-secondary">
          打开列表
        </router-link>
      </div>
    </section>

    <section class="dashboard-focus-layout stagger-children">
      <article class="dashboard-focus-card">
        <div class="flex flex-wrap items-start justify-between gap-4">
          <div class="space-y-3">
            <p class="dashboard-focus-kicker">焦点</p>
            <h3 class="dashboard-focus-title">{{ focusTitle }}</h3>
            <p class="dashboard-focus-copy">{{ focusDescription }}</p>
          </div>

          <div class="dashboard-focus-stat">
            <span class="dashboard-focus-stat-label">{{ focusStatLabel }}</span>
            <strong class="dashboard-focus-stat-value">{{
              focusStatValue
            }}</strong>
          </div>
        </div>

        <div v-if="queuePrimaryItem" class="dashboard-focus-primary">
          <div class="space-y-2">
            <div class="flex flex-wrap gap-2">
              <ElTag
                v-if="queuePrimaryItem.arbitration_feedback"
                :type="
                  queuePrimaryItem.arbitration_feedback === 'wrong'
                    ? 'danger'
                    : queuePrimaryItem.arbitration_feedback === 'insufficient'
                      ? 'warning'
                      : 'info'
                "
                effect="light"
                size="small"
                data-testid="dashboard-primary-priority"
              >
                {{ queuePriorityLabel }}
              </ElTag>
              <ElTag effect="plain" size="small">
                {{ formatContractTypeLabel(queuePrimaryItem.contract_type) }}
              </ElTag>
              <StatusBadge :status="queuePrimaryItem.status" />
              <ElTag
                v-if="queuePrimaryItem.arbitration_applied"
                type="success"
                effect="light"
                size="small"
              >
                仲裁
              </ElTag>
            </div>
            <p class="app-card-title" data-testid="dashboard-primary-title">
              {{ trimText(queuePrimaryItem.contract_name, "未命名合同") }}
            </p>
            <p class="dashboard-focus-copy">
              {{
                formatTaskNextStep(queuePrimaryItem.runtime ?? queuePrimaryItem)
              }}
            </p>
            <p
              v-if="queuePrimaryItem.arbitration_summary"
              class="text-sm leading-7 text-[var(--app-primary-strong)]"
            >
              仲裁：{{ trimText(queuePrimaryItem.arbitration_summary) }}
            </p>
            <p
              v-if="queuePrimaryItem.arbitration_feedback"
              class="text-xs leading-6 text-[var(--app-muted)]"
            >
              当前反馈：{{
                formatArbitrationFeedbackLabel(
                  queuePrimaryItem.arbitration_feedback,
                )
              }}
            </p>
          </div>

          <div class="dashboard-focus-actions">
            <ElButton
              type="warning"
              size="small"
              @click="handleResumeTask(queuePrimaryItem.task_id)"
            >
              处理
            </ElButton>
            <ElButton
              size="small"
              @click="workspace.openTaskDetail(queuePrimaryItem.task_id)"
            >
              查看
            </ElButton>
            <router-link to="/queue" class="app-action-link">
              打开队列
            </router-link>
          </div>
        </div>

        <div v-else class="dashboard-focus-actions">
          <router-link
            v-if="workspace.liveTaskCount.value > 0"
            to="/contracts"
            class="app-action-secondary"
          >
            查看合同
          </router-link>
          <router-link v-else to="/submit" class="app-action-primary">
            提交合同
          </router-link>
        </div>
      </article>

      <aside class="dashboard-support-rail">
        <div class="dashboard-support-header">
          <p class="dashboard-focus-kicker">概况</p>
        </div>

        <article class="dashboard-support-item">
          <div class="dashboard-support-icon">
            <AppIcon name="data-line" class="h-4 w-4" />
          </div>
          <div class="min-w-0 flex-1">
            <div class="dashboard-support-meta">
              <span class="dashboard-support-label">进行中的合同</span>
              <strong class="dashboard-support-value">{{
                pendingCount
              }}</strong>
            </div>
            <p class="dashboard-support-copy">仍在处理中。</p>
          </div>
        </article>

        <article class="dashboard-support-item">
          <div class="dashboard-support-icon">
            <AppIcon name="finished" class="h-4 w-4" />
          </div>
          <div class="min-w-0 flex-1">
            <div class="dashboard-support-meta">
              <span class="dashboard-support-label">已完成</span>
              <strong class="dashboard-support-value">{{
                completedCount
              }}</strong>
            </div>
            <p class="dashboard-support-copy">已可回看结果。</p>
          </div>
        </article>

        <article class="dashboard-support-item">
          <div class="dashboard-support-icon">
            <AppIcon name="reading" class="h-4 w-4" />
          </div>
          <div class="min-w-0 flex-1">
            <div class="dashboard-support-meta">
              <span class="dashboard-support-label">知识条目</span>
              <strong class="dashboard-support-value">{{
                workspace.hasAdminToken.value ? knowledgeCount : "--"
              }}</strong>
            </div>
            <p class="dashboard-support-copy">当前依据规模。</p>
          </div>
        </article>

        <article class="dashboard-support-item">
          <div class="dashboard-support-icon">
            <AppIcon name="setting" class="h-4 w-4" />
          </div>
          <div class="min-w-0 flex-1">
            <div class="dashboard-support-meta">
              <span class="dashboard-support-label">仲裁命中</span>
              <strong class="dashboard-support-value">{{
                workspace.hasAdminToken.value ? arbitrationCount : "--"
              }}</strong>
            </div>
            <p class="dashboard-support-copy">已触发二次仲裁。</p>
          </div>
        </article>

        <article class="dashboard-support-item">
          <div class="dashboard-support-icon">
            <AppIcon name="data-line" class="h-4 w-4" />
          </div>
          <div class="min-w-0 flex-1">
            <div class="dashboard-support-meta">
              <span class="dashboard-support-label">仲裁命中率</span>
              <strong class="dashboard-support-value">
                {{
                  workspace.hasAdminToken.value
                    ? `${Math.round(arbitrationRate * 100)}%`
                    : "--"
                }}
              </strong>
            </div>
            <p class="dashboard-support-copy">
              进入自动主流程后的仲裁覆盖比例。
            </p>
          </div>
        </article>

        <article class="dashboard-support-item">
          <div class="dashboard-support-icon">
            <AppIcon name="warn-triangle" class="h-4 w-4" />
          </div>
          <div class="min-w-0 flex-1">
            <div class="dashboard-support-meta">
              <span class="dashboard-support-label">仲裁后升级率</span>
              <strong class="dashboard-support-value">
                {{
                  workspace.hasAdminToken.value
                    ? `${Math.round(arbitratedEscalationRate * 100)}%`
                    : "--"
                }}
              </strong>
            </div>
            <p class="dashboard-support-copy">触发仲裁后仍需人工处理的比例。</p>
          </div>
        </article>
      </aside>
    </section>

    <SectionPanel title="队列" description="按顺序处理当前队列。">
      <template #actions>
        <span class="queue-label">
          <span
            class="text-[10px] font-semibold uppercase tracking-[0.2em] text-[var(--app-muted)]"
            style="font-family: &quot;Inter&quot;, sans-serif"
          >
            QUEUE
          </span>
          <span v-if="queueItems.length > 0" class="queue-label-count">{{
            queueItems.length
          }}</span>
        </span>
        <router-link
          v-if="queueItems.length > 0"
          to="/queue"
          class="app-action-link"
        >
          打开队列
        </router-link>
      </template>

      <div
        v-if="workspace.loading.admin || workspace.loading.workspace"
        class="queue-overview"
      >
        <div class="queue-spotlight-card">
          <div class="skeleton-block h-6 w-[34%]" />
          <div class="skeleton-block mt-4 h-5 w-[58%]" />
          <div class="skeleton-block mt-3 h-4 w-[82%]" />
          <div class="skeleton-block mt-2 h-4 w-[68%]" />
        </div>
        <div class="queue-summary-card">
          <div class="skeleton-block h-5 w-[42%]" />
          <div class="skeleton-block mt-4 h-10 w-[56%]" />
          <div class="skeleton-block mt-4 h-4 w-[84%]" />
          <div class="skeleton-block mt-2 h-4 w-[72%]" />
        </div>
      </div>

      <div
        v-else-if="queueItems.length === 0"
        class="rounded-[var(--radius-lg)] border border-dashed border-[var(--app-line)] py-10"
      >
        <ElEmpty description="当前没有待处理合同。" :image-size="96" />
      </div>

      <template v-else>
        <div v-if="queuePrimaryItem" class="queue-overview">
          <article class="queue-spotlight-card">
            <p class="queue-panel-kicker">{{ queuePriorityLabel }}</p>

            <div class="mt-4 flex flex-wrap items-start justify-between gap-4">
              <div class="space-y-2">
                <h3 class="queue-spotlight-title">
                  {{ trimText(queuePrimaryItem.contract_name, "未命名合同") }}
                </h3>
                <div class="flex flex-wrap gap-2">
                  <ElTag
                    v-if="queuePrimaryItem.arbitration_feedback"
                    :type="
                      queuePrimaryItem.arbitration_feedback === 'wrong'
                        ? 'danger'
                        : queuePrimaryItem.arbitration_feedback ===
                            'insufficient'
                          ? 'warning'
                          : 'info'
                    "
                    effect="light"
                    size="small"
                  >
                    {{
                      formatArbitrationFeedbackLabel(
                        queuePrimaryItem.arbitration_feedback,
                      )
                    }}
                  </ElTag>
                  <ElTag effect="plain" size="small">
                    {{
                      formatContractTypeLabel(queuePrimaryItem.contract_type)
                    }}
                  </ElTag>
                  <StatusBadge :status="queuePrimaryItem.status" />
                  <ElTag
                    v-if="queuePrimaryItem.arbitration_applied"
                    type="success"
                    effect="light"
                    size="small"
                  >
                    仲裁
                  </ElTag>
                  <ElTag effect="plain" size="small">
                    更新
                    {{
                      formatDateTime(
                        queuePrimaryItem.updated_at ??
                          queuePrimaryItem.runtime?.updated_at_unix,
                      )
                    }}
                  </ElTag>
                </div>
              </div>
              <div class="queue-summary-tile queue-summary-tile-compact">
                <span class="queue-summary-label">总数</span>
                <strong class="queue-summary-value">{{
                  queueItems.length
                }}</strong>
              </div>
            </div>

            <div class="queue-spotlight-grid">
              <div class="queue-fact-card">
                <span class="queue-fact-label">阶段</span>
                <p class="queue-fact-value">
                  {{
                    formatStageLabel(
                      queuePrimaryItem.runtime?.current_stage ??
                        queuePrimaryItem.current_stage,
                    )
                  }}
                </p>
              </div>
              <div class="queue-fact-card">
                <span class="queue-fact-label">动作</span>
                <p class="queue-fact-value">
                  {{
                    formatTaskNextStep(
                      queuePrimaryItem.runtime ?? queuePrimaryItem,
                    )
                  }}
                </p>
              </div>
            </div>

            <div class="mt-4 flex flex-wrap gap-2">
              <ElTag type="danger" effect="light" size="small"
                >优先 {{ queuePrimaryItem.high_risk_count ?? 0 }}</ElTag
              >
              <ElTag type="warning" effect="light" size="small"
                >关注 {{ queuePrimaryItem.medium_risk_count ?? 0 }}</ElTag
              >
            </div>

            <div class="mt-5 flex flex-wrap items-center gap-3">
              <ElButton
                type="warning"
                size="small"
                @click="handleResumeTask(queuePrimaryItem.task_id)"
              >
                处理当前合同
              </ElButton>
              <ElButton
                size="small"
                @click="workspace.openTaskDetail(queuePrimaryItem.task_id)"
              >
                查看
              </ElButton>
            </div>
          </article>

          <aside class="queue-summary-card">
            <p class="queue-panel-kicker">建议</p>
            <h3 class="queue-summary-title">
              {{
                queueItems.length > 1
                  ? `先完成“${trimText(queuePrimaryItem.contract_name, "当前合同")}”，再继续处理其余 ${queueItems.length - 1} 份。`
                  : "先完成当前待处理合同。"
              }}
            </h3>
            <p class="queue-preview-summary">
              {{
                queueItems.length > 1
                  ? "其余待处理项保留在下方，便于继续切换。"
                  : "完成后即可继续新的合同审查。"
              }}
            </p>

            <div class="queue-summary-metrics">
              <div class="queue-summary-tile">
                <span class="queue-summary-label">优先</span>
                <strong class="queue-summary-value">1</strong>
              </div>
              <div class="queue-summary-tile">
                <span class="queue-summary-label">剩余</span>
                <strong class="queue-summary-value">{{
                  Math.max(queueItems.length - 1, 0)
                }}</strong>
              </div>
            </div>

            <router-link to="/queue" class="app-action-link mt-5">
              <AppIcon name="warn-triangle" class="mr-2 h-4 w-4" />
              打开队列
            </router-link>
          </aside>
        </div>

        <div v-if="queueSecondaryItems.length > 0" class="queue-preview-grid">
          <article
            v-for="item in queueSecondaryItems"
            :key="item.task_id"
            class="queue-preview-item"
          >
            <div class="flex flex-wrap items-start justify-between gap-3">
              <div class="space-y-1">
                <button
                  type="button"
                  class="queue-preview-title"
                  @click="workspace.openTaskDetail(item.task_id)"
                >
                  {{ trimText(item.contract_name, "未命名合同") }}
                </button>
                <p class="text-xs text-[var(--app-muted)]">
                  {{ formatContractTypeLabel(item.contract_type) }}
                </p>
                <p
                  v-if="item.arbitration_summary"
                  class="text-xs text-[var(--app-primary-strong)]"
                >
                  仲裁：{{ trimText(item.arbitration_summary) }}
                </p>
                <p
                  v-if="item.arbitration_feedback"
                  class="text-xs text-[var(--app-muted)]"
                >
                  当前反馈：{{
                    formatArbitrationFeedbackLabel(item.arbitration_feedback)
                  }}
                </p>
              </div>
              <div class="flex flex-wrap items-center gap-2">
                <StatusBadge :status="item.status" />
                <ElTag
                  v-if="item.arbitration_applied"
                  type="success"
                  effect="light"
                  size="small"
                >
                  仲裁
                </ElTag>
              </div>
            </div>

            <div class="queue-preview-meta">
              <span>{{
                formatStageLabel(
                  item.runtime?.current_stage ?? item.current_stage,
                )
              }}</span>
              <span>{{
                formatDateTime(item.updated_at ?? item.runtime?.updated_at_unix)
              }}</span>
            </div>

            <div class="mt-4 flex flex-wrap items-center justify-between gap-3">
              <router-link
                :to="`/queue?task=${item.task_id}`"
                class="app-action-link"
                @click.prevent="workspace.openTaskDetail(item.task_id)"
              >
                查看
              </router-link>

              <ElButton
                type="warning"
                size="small"
                @click="handleResumeTask(item.task_id)"
              >
                处理
              </ElButton>
            </div>
          </article>
        </div>

        <div v-if="queueItems.length > 5" class="mt-4 flex justify-center">
          <router-link to="/queue" class="app-action-link">
            <AppIcon name="warn-triangle" class="mr-1 h-3 w-3 inline" />
            查看全部 {{ queueItems.length }} 项
          </router-link>
        </div>
      </template>
    </SectionPanel>

    <SectionPanel title="最近更新" description="补充查看最近变化。">
      <template #actions>
        <router-link to="/contracts" class="app-action-link">
          打开列表
        </router-link>
      </template>

      <div
        v-if="workspace.loading.recent || workspace.loading.workspace"
        class="recent-activity-list"
      >
        <div v-for="row in 3" :key="row" class="recent-activity-item">
          <div class="skeleton-block h-5 w-[38%]" />
          <div class="skeleton-block mt-3 h-4 w-[64%]" />
          <div class="skeleton-block mt-2 h-4 w-[48%]" />
        </div>
      </div>

      <div
        v-else-if="recentActivityItems.length === 0"
        class="rounded-[var(--radius-lg)] border border-dashed border-[var(--app-line)] py-10"
      >
        <ElEmpty description="暂无合同动态。" :image-size="96" />
      </div>

      <div v-else class="recent-activity-list">
        <article
          v-for="item in recentActivityItems"
          :key="item.task_id"
          class="recent-activity-item"
        >
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div class="space-y-1">
              <button
                type="button"
                class="queue-preview-title"
                @click="workspace.openTaskDetail(item.task_id)"
              >
                {{ trimText(item.contract_name, "未命名合同") }}
              </button>
              <div class="recent-activity-meta">
                <span>{{ formatContractTypeLabel(item.contract_type) }}</span>
                <span
                  >更新于
                  {{
                    formatDateTime(
                      item.updated_at ?? item.runtime?.updated_at_unix,
                    )
                  }}</span
                >
              </div>
            </div>
            <StatusBadge :status="item.status" />
          </div>

          <p class="recent-activity-summary">
            {{ formatTaskNextStep(item.runtime ?? item) }}
          </p>

          <div class="mt-3 flex justify-end">
            <router-link
              :to="`/contracts?task=${item.task_id}`"
              class="app-action-link"
              @click.prevent="workspace.openTaskDetail(item.task_id)"
            >
              查看
            </router-link>
          </div>
        </article>
      </div>
    </SectionPanel>
  </div>
</template>

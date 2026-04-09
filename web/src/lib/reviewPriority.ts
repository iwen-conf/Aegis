import type {
  ArbitrationFeedback,
  ReviewTaskSummary,
  TaskStatus,
} from "@/types/aegis";

export function arbitrationFeedbackPriority(
  value?: ArbitrationFeedback,
): number {
  switch (value) {
    case "wrong":
      return 0;
    case "insufficient":
      return 1;
    case undefined:
      return 2;
    case "correct":
      return 3;
    default:
      return 4;
  }
}

export function reviewStatusPriority(value?: TaskStatus): number {
  switch (value) {
    case "awaiting_human_review":
      return 0;
    case "pending":
      return 1;
    case "failed":
      return 2;
    case "completed":
      return 3;
    default:
      return 4;
  }
}

export function reviewUpdatedAtValue(item: ReviewTaskSummary): number {
  if (item.updated_at) {
    const value = new Date(item.updated_at).getTime();
    if (!Number.isNaN(value)) {
      return value;
    }
  }

  return (item.runtime?.updated_at_unix ?? 0) * 1000;
}

export function compareReviewAttention(
  left: ReviewTaskSummary,
  right: ReviewTaskSummary,
): number {
  const feedbackPriorityDiff =
    arbitrationFeedbackPriority(left.arbitration_feedback) -
    arbitrationFeedbackPriority(right.arbitration_feedback);
  if (feedbackPriorityDiff !== 0) {
    return feedbackPriorityDiff;
  }

  if (left.arbitration_applied !== right.arbitration_applied) {
    return left.arbitration_applied ? -1 : 1;
  }

  const statusPriorityDiff =
    reviewStatusPriority(left.status) - reviewStatusPriority(right.status);
  if (statusPriorityDiff !== 0) {
    return statusPriorityDiff;
  }

  return reviewUpdatedAtValue(right) - reviewUpdatedAtValue(left);
}

export function prioritizeReviewAttention(
  items: ReviewTaskSummary[],
): ReviewTaskSummary[] {
  return [...items].sort(compareReviewAttention);
}

export function reviewAttentionLabel(item?: ReviewTaskSummary | null): string {
  switch (item?.arbitration_feedback) {
    case "wrong":
      return "优先纠偏";
    case "insufficient":
      return "优先补充";
    default:
      if (item?.status === "awaiting_human_review") {
        return "优先处理";
      }
      return "当前重点";
  }
}

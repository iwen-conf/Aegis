#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://127.0.0.1:8080}"
TASK_ID="${1:?usage: 10-resume-review.sh <task_id> [reviewer] [action] [notes] [arbitration_feedback] }"
REVIEWER="${2:-法务负责人}"
ACTION="${3:-needs_changes}"
NOTES="${4:-请调整付款节点、争议解决条款和成果归属。}"
ARBITRATION_FEEDBACK="${5:-correct}"
IDEMPOTENCY_KEY="${IDEMPOTENCY_KEY:-example-resume-review-${TASK_ID}-$(date +%s)}"
. "$(dirname "$0")/auth.sh"

auth_curl -X POST "${BASE_URL}/v1/reviews/${TASK_ID}/resume" \
  -H 'Content-Type: application/json' \
  -H "Idempotency-Key: ${IDEMPOTENCY_KEY}" \
  -d "{
    \"reviewer\": \"${REVIEWER}\",
    \"action\": \"${ACTION}\",
    \"notes\": \"${NOTES}\",
    \"arbitration_feedback\": \"${ARBITRATION_FEEDBACK}\"
  }"

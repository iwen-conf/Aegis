#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://127.0.0.1:8080}"
LIMIT="${LIMIT:-10}"
. "$(dirname "$0")/auth.sh"

if ! command -v jq >/dev/null 2>&1; then
  echo "This example requires jq." >&2
  exit 1
fi

echo '--- RECENT TASKS ---'
auth_curl "${BASE_URL}/v1/reviews?limit=${LIMIT}" | jq '{
  message,
  items: [
    .data.items[] | {
      task_id,
      contract_name,
      status,
      current_stage,
      high_risk_count,
      medium_risk_count,
      resume_action: .runtime.resume_action
    }
  ]
}'

echo
echo '--- WAITING FOR HUMAN REVIEW ---'
auth_curl "${BASE_URL}/v1/reviews?status=awaiting_human_review&limit=${LIMIT}" | jq '{
  message,
  items: [
    .data.items[] | {
      task_id,
      contract_name,
      current_stage,
      resume_action: .runtime.resume_action,
      checkpoint_id: .runtime.checkpoint_id
    }
  ]
}'

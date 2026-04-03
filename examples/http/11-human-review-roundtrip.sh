#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://127.0.0.1:8080}"
REVIEWER="${REVIEWER:-法务负责人}"
ACTION="${ACTION:-needs_changes}"
NOTES="${NOTES:-请调整付款节点、争议解决条款和成果归属。}"

if ! command -v jq >/dev/null 2>&1; then
  echo "This example requires jq." >&2
  exit 1
fi

echo '--- CREATE HIGH-RISK TASK ---'
CREATE_RESPONSE="$(BASE_URL="${BASE_URL}" ./examples/http/09-create-high-risk-json.sh)"
printf '%s\n' "${CREATE_RESPONSE}" | jq .

TASK_ID="$(printf '%s\n' "${CREATE_RESPONSE}" | jq -r '.data.task_id')"
RESUME_ACTION="$(printf '%s\n' "${CREATE_RESPONSE}" | jq -r '.runtime.resume_action // empty')"

if [[ -z "${TASK_ID}" || "${TASK_ID}" == "null" ]]; then
  echo "Failed to extract task_id from create response." >&2
  exit 1
fi

echo
echo '--- RUNTIME ---'
RUNTIME_RESPONSE="$(BASE_URL="${BASE_URL}" ./examples/http/08-get-runtime.sh "${TASK_ID}")"
printf '%s\n' "${RUNTIME_RESPONSE}" | jq .

if [[ "${RESUME_ACTION}" != "submit_human_review" ]]; then
  echo "Task ${TASK_ID} did not enter the human review queue." >&2
  exit 1
fi

echo
echo '--- SUBMIT HUMAN REVIEW ---'
RESUME_RESPONSE="$(BASE_URL="${BASE_URL}" REVIEWER="${REVIEWER}" ACTION="${ACTION}" NOTES="${NOTES}" ./examples/http/10-resume-review.sh "${TASK_ID}" "${REVIEWER}" "${ACTION}" "${NOTES}")"
printf '%s\n' "${RESUME_RESPONSE}" | jq .

echo
BASE_URL="${BASE_URL}" ./examples/http/05-get-report.sh "${TASK_ID}"

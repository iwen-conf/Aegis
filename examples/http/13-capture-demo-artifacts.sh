#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://127.0.0.1:8080}"
OUTPUT_DIR="${OUTPUT_DIR:-./tmp/demo-artifacts-$(date +%Y%m%d-%H%M%S)}"
REVIEWER="${REVIEWER:-法务负责人}"
ACTION="${ACTION:-needs_changes}"
NOTES="${NOTES:-请调整付款节点、争议解决条款和成果归属。}"
. "$(dirname "$0")/auth.sh"

if ! command -v jq >/dev/null 2>&1; then
  echo "This example requires jq." >&2
  exit 1
fi

mkdir -p "${OUTPUT_DIR}"

echo "Saving demo artifacts to ${OUTPUT_DIR}"

BASE_URL="${BASE_URL}" ./examples/http/09-create-high-risk-json.sh > "${OUTPUT_DIR}/01-create.json"
TASK_ID="$(jq -r '.data.task_id' "${OUTPUT_DIR}/01-create.json")"

if [[ -z "${TASK_ID}" || "${TASK_ID}" == "null" ]]; then
  echo "Failed to extract task_id from ${OUTPUT_DIR}/01-create.json" >&2
  exit 1
fi

BASE_URL="${BASE_URL}" ./examples/http/08-get-runtime.sh "${TASK_ID}" > "${OUTPUT_DIR}/02-runtime-before.json"
BASE_URL="${BASE_URL}" ./examples/http/04-list-reviews.sh > "${OUTPUT_DIR}/03-list-reviews.json"
BASE_URL="${BASE_URL}" ./examples/http/12-runtime-dashboard-view.sh > "${OUTPUT_DIR}/04-dashboard.txt"
BASE_URL="${BASE_URL}" ./examples/http/10-resume-review.sh "${TASK_ID}" "${REVIEWER}" "${ACTION}" "${NOTES}" > "${OUTPUT_DIR}/05-resume.json"
BASE_URL="${BASE_URL}" ./examples/http/08-get-runtime.sh "${TASK_ID}" > "${OUTPUT_DIR}/06-runtime-after.json"
auth_curl "${BASE_URL}/v1/reviews/${TASK_ID}/report" > "${OUTPUT_DIR}/07-report.json"
auth_curl "${BASE_URL}/v1/reviews/${TASK_ID}/report/export?format=markdown" > "${OUTPUT_DIR}/08-report.md"

cat > "${OUTPUT_DIR}/README.txt" <<EOF
Task ID: ${TASK_ID}

Artifacts:
- 01-create.json          create review response
- 02-runtime-before.json  runtime before manual review
- 03-list-reviews.json    recent task list
- 04-dashboard.txt        queue-style runtime dashboard view
- 05-resume.json          manual review submission response
- 06-runtime-after.json   runtime after manual review
- 07-report.json          structured final report
- 08-report.md            markdown final report
EOF

echo "Captured task ${TASK_ID}"

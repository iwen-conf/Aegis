#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://127.0.0.1:8080}"
TASK_ID="${1:?usage: 05-get-report.sh <task_id>}"
. "$(dirname "$0")/auth.sh"

echo '--- REPORT ---'
auth_curl "${BASE_URL}/v1/reviews/${TASK_ID}/report"
echo
echo '--- MARKDOWN EXPORT ---'
auth_curl "${BASE_URL}/v1/reviews/${TASK_ID}/report/export?format=markdown"

#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://127.0.0.1:8080}"
FILE_PATH="${1:-./sample.txt}"
. "$(dirname "$0")/auth.sh"

auth_curl -X POST "${BASE_URL}/v1/reviews" \
  -H 'Idempotency-Key: example-create-upload-001' \
  -F 'contract_name=示例上传合同' \
  -F 'contract_type=nda' \
  -F "file=@${FILE_PATH}"

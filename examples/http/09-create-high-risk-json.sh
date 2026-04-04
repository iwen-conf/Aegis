#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://127.0.0.1:8080}"
IDEMPOTENCY_KEY="${IDEMPOTENCY_KEY:-example-create-high-risk-$(date +%s)}"
. "$(dirname "$0")/auth.sh"

auth_curl -X POST "${BASE_URL}/v1/reviews" \
  -H 'Content-Type: application/json' \
  -H "Idempotency-Key: ${IDEMPOTENCY_KEY}" \
  -d '{
    "contract_name": "高风险示例合同",
    "contract_type": "software_development_agreement",
    "content": "甲方：甲公司\n乙方：乙公司\n\n争议由乙方所在地法院管辖。\n付款方式为一次性全款。\n按行业惯例处理验收事项。\n源码归乙方所有。"
  }'

#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://127.0.0.1:8080}"
. "$(dirname "$0")/auth.sh"

auth_curl -X POST "${BASE_URL}/v1/reviews" \
  -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: example-create-json-001' \
  -d '{
    "contract_name": "示例开发合同",
    "contract_type": "software_development_agreement",
    "content": "甲方：甲公司\n乙方：乙公司\n\n付款方式为一次性全款。\n源码归乙方所有。"
  }'

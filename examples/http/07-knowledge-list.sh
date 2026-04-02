#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://127.0.0.1:8080}"
ADMIN_TOKEN="${ADMIN_TOKEN:?set ADMIN_TOKEN first}"

curl -s "${BASE_URL}/v1/admin/knowledge?category=clause&limit=20" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}"

#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://127.0.0.1:8080}"
. "$(dirname "$0")/auth.sh"

if [[ -z "${ACCESS_TOKEN}" ]]; then
  echo "set ACCESS_TOKEN or ADMIN_TOKEN first" >&2
  exit 1
fi

curl -s "${BASE_URL}/v1/admin/knowledge?category=clause&limit=20" \
  "${AUTH_ARGS[@]}"

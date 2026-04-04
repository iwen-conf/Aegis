#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://127.0.0.1:8080}"
. "$(dirname "$0")/auth.sh"

auth_curl "${BASE_URL}/v1/reviews?limit=20"

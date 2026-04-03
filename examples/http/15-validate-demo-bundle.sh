#!/usr/bin/env bash
set -euo pipefail

BUNDLE_DIR="${1:-./tmp/demo-bundle-live}"
MANIFEST_PATH="${BUNDLE_DIR}/manifest.json"

required_paths=(
  "${BUNDLE_DIR}/artifacts/01-create.json"
  "${BUNDLE_DIR}/artifacts/02-runtime-before.json"
  "${BUNDLE_DIR}/artifacts/03-list-reviews.json"
  "${BUNDLE_DIR}/artifacts/04-dashboard.txt"
  "${BUNDLE_DIR}/artifacts/05-resume.json"
  "${BUNDLE_DIR}/artifacts/06-runtime-after.json"
  "${BUNDLE_DIR}/artifacts/07-report.json"
  "${BUNDLE_DIR}/artifacts/08-report.md"
  "${BUNDLE_DIR}/artifacts/README.txt"
  "${BUNDLE_DIR}/screenshots/README.txt"
  "${BUNDLE_DIR}/notes.md"
  "${MANIFEST_PATH}"
)

for path in "${required_paths[@]}"; do
  if [[ ! -f "${path}" ]]; then
    echo "Missing required bundle file: ${path}" >&2
    exit 1
  fi
done

if command -v jq >/dev/null 2>&1; then
  jq -e '.bundle_version == "v1"' "${MANIFEST_PATH}" >/dev/null
  jq -e '.artifacts | length == 9' "${MANIFEST_PATH}" >/dev/null
else
  echo "jq not found; skipping manifest content validation" >&2
fi

echo "Demo bundle is valid: ${BUNDLE_DIR}"

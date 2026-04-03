#!/usr/bin/env bash
set -euo pipefail

SOURCE_DIR="${SOURCE_DIR:-./tmp/demo-artifacts-live}"
OUTPUT_DIR="${OUTPUT_DIR:-./tmp/demo-bundle-$(date +%Y%m%d-%H%M%S)}"

required_files=(
  "01-create.json"
  "02-runtime-before.json"
  "03-list-reviews.json"
  "04-dashboard.txt"
  "05-resume.json"
  "06-runtime-after.json"
  "07-report.json"
  "08-report.md"
  "README.txt"
)

if [[ ! -d "${SOURCE_DIR}" ]]; then
  echo "Source directory not found: ${SOURCE_DIR}" >&2
  exit 1
fi

for file in "${required_files[@]}"; do
  if [[ ! -f "${SOURCE_DIR}/${file}" ]]; then
    echo "Missing required artifact: ${SOURCE_DIR}/${file}" >&2
    exit 1
  fi
done

mkdir -p "${OUTPUT_DIR}/artifacts" "${OUTPUT_DIR}/screenshots"
cp "${SOURCE_DIR}/"*.json "${OUTPUT_DIR}/artifacts/"
cp "${SOURCE_DIR}/"*.md "${OUTPUT_DIR}/artifacts/"
cp "${SOURCE_DIR}/README.txt" "${OUTPUT_DIR}/artifacts/"
cp "${SOURCE_DIR}/04-dashboard.txt" "${OUTPUT_DIR}/artifacts/"

TASK_ID="<fill-task-id>"
if command -v jq >/dev/null 2>&1; then
  parsed_task_id="$(jq -r '.data.task_id // empty' "${SOURCE_DIR}/01-create.json")"
  if [[ -n "${parsed_task_id}" ]]; then
    TASK_ID="${parsed_task_id}"
  fi
fi

cat > "${OUTPUT_DIR}/screenshots/README.txt" <<EOF
Recommended screenshot files:
- 01-health.png
- 02-create-high-risk.png
- 03-runtime-before-review.png
- 04-dashboard-view.png
- 05-resume-result.png
- 06-report-json.png
- 07-report-markdown.png
EOF

cat > "${OUTPUT_DIR}/notes.md" <<EOF
# Demo Bundle Notes

Task ID: ${TASK_ID}

## Bundle Contents

- artifacts/: captured API responses and report outputs
- screenshots/: recommended screenshot file names

## Recommended Review Order

1. Health check
2. High-risk task creation
3. Runtime before manual review
4. Queue/dashboard view
5. Manual review submission
6. Final JSON report
7. Final Markdown report

## Recommended References

- ../docs/06-接入与部署/04-人工复核闭环演示.md
- ../docs/06-接入与部署/05-演示与验收清单.md
- ../docs/06-接入与部署/06-演示截图建议.md
- ../releases/demo-bundle-template.md
EOF

cat > "${OUTPUT_DIR}/manifest.json" <<EOF
{
  "bundle_version": "v1",
  "source_dir": "${SOURCE_DIR}",
  "task_id": "${TASK_ID}",
  "artifacts": [
    "artifacts/01-create.json",
    "artifacts/02-runtime-before.json",
    "artifacts/03-list-reviews.json",
    "artifacts/04-dashboard.txt",
    "artifacts/05-resume.json",
    "artifacts/06-runtime-after.json",
    "artifacts/07-report.json",
    "artifacts/08-report.md",
    "artifacts/README.txt"
  ],
  "screenshots_readme": "screenshots/README.txt",
  "notes": "notes.md"
}
EOF

echo "Packaged demo bundle at ${OUTPUT_DIR}"

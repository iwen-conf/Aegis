#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"

raw_status_file="$(mktemp)"
combined_status_file="$(mktemp)"
grouped_status_file="$(mktemp)"

cleanup() {
  rm -f "${raw_status_file}" "${combined_status_file}" "${grouped_status_file}"
}
trap cleanup EXIT

while IFS= read -r -d '' file; do
  [[ -n "$file" ]] && printf '%s\t%s\n' "$file" "modified" >> "${raw_status_file}"
done < <(git diff --name-only -z)

while IFS= read -r -d '' file; do
  [[ -n "$file" ]] && printf '%s\t%s\n' "$file" "staged" >> "${raw_status_file}"
done < <(git diff --cached --name-only -z)

while IFS= read -r -d '' file; do
  [[ -n "$file" ]] && printf '%s\t%s\n' "$file" "untracked" >> "${raw_status_file}"
done < <(git ls-files --others --exclude-standard -z)

if [[ ! -s "${raw_status_file}" ]]; then
  echo "Worktree is clean."
  exit 0
fi

awk -F '\t' '
{
  if (status[$1] == "") {
    order[++n] = $1
    status[$1] = $2
    next
  }
  split(status[$1], parts, ",")
  seen = 0
  for (i in parts) {
    if (parts[i] == $2) {
      seen = 1
      break
    }
  }
  if (!seen) {
    status[$1] = status[$1] "," $2
  }
}
END {
  for (i = 1; i <= n; i++) {
    print order[i] "\t" status[order[i]]
  }
}
' "${raw_status_file}" > "${combined_status_file}"

group_of() {
  case "$1" in
    internal/domain/review.go|\
    internal/adk/checkpoint/*|\
    internal/adk/resume/*|\
    internal/adk/runner/*|\
    internal/app/app.go|\
    internal/service/review_service_test.go|\
    internal/transport/http/handler.go|\
    internal/transport/http/runtime_test.go|\
    internal/workflow/review/engine.go)
      echo "1-runtime-and-manual-review-core"
      ;;
    internal/workflow/branch/*|internal/workflow/mapping/*)
      echo "2-workflow-boundaries"
      ;;
    openapi/openapi.yaml|internal/transport/http/openapi.yaml|internal/transport/http/openapi_sync_test.go)
      echo "3-openapi-and-http-contract"
      ;;
    Makefile|\
    docs/06-接入与部署/00-快速开始.md|\
    docs/06-接入与部署/02-HTTP接口总览.md|\
    docs/06-接入与部署/04-人工复核闭环演示.md|\
    examples/http/08-get-runtime.sh|\
    examples/http/09-create-high-risk-json.sh|\
    examples/http/10-resume-review.sh|\
    examples/http/11-human-review-roundtrip.sh|\
    examples/http/12-runtime-dashboard-view.sh|\
    examples/http/13-capture-demo-artifacts.sh|\
    examples/http/14-package-demo-bundle.sh|\
    examples/http/15-validate-demo-bundle.sh|\
    scripts/v0.1.4-submit-helper.sh|\
    scripts/v0.1.4-stage-audit.sh)
      echo "4-integration-docs-and-examples"
      ;;
    CHANGELOG.md|\
    README.md|\
    docs/README.md|\
    docs/06-接入与部署/05-演示与验收清单.md|\
    docs/06-接入与部署/06-演示截图建议.md|\
    docs/06-接入与部署/07-演示产物归档规则.md|\
    docs/06-接入与部署/08-最终交付总览.md|\
    docs/06-接入与部署/09-提交前检查清单.md|\
    examples/http/README.md|\
    releases/*)
      echo "5-release-materials"
      ;;
    tasks/todo.md)
      echo "supplemental-local-task-log"
      ;;
    *)
      echo "unmatched"
      ;;
  esac
}

while IFS=$'\t' read -r file statuses; do
  printf '%s\t%s\t%s\n' "$(group_of "$file")" "$statuses" "$file" >> "${grouped_status_file}"
done < "${combined_status_file}"

print_group() {
  local group="$1"
  local title="$2"
  local lines

  lines="$(awk -F '\t' -v group="$group" '$1 == group { print "  - [" $2 "] " $3 }' "${grouped_status_file}")"

  if [[ -n "${lines}" ]]; then
    echo "${title}"
    printf '%s\n' "${lines}"
    echo
  fi
}

print_group "1-runtime-and-manual-review-core" "Commit 1: runtime and manual-review core"
print_group "2-workflow-boundaries" "Commit 2: workflow boundaries"
print_group "3-openapi-and-http-contract" "Commit 3: OpenAPI and HTTP contract"
print_group "4-integration-docs-and-examples" "Commit 4: integration docs and examples"
print_group "5-release-materials" "Commit 5: release materials"
print_group "supplemental-local-task-log" "Supplemental: local task log (decide manually)"
print_group "unmatched" "Unmatched: review manually before staging"

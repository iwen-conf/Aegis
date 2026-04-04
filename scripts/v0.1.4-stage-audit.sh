#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"

mode="${1:-summary}"

usage() {
  cat <<'EOF'
Usage:
  ./scripts/v0.1.4-stage-audit.sh
  ./scripts/v0.1.4-stage-audit.sh --summary
  ./scripts/v0.1.4-stage-audit.sh --commands
  ./scripts/v0.1.4-stage-audit.sh --sequence
EOF
}

case "${mode}" in
  summary|--summary|"")
    mode="summary"
    ;;
  --commands)
    mode="commands"
    ;;
  --sequence)
    mode="sequence"
    ;;
  -h|--help)
    usage
    exit 0
    ;;
  *)
    usage
    exit 1
    ;;
esac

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
    .gitea/workflows/ci.yml|\
    .gitignore|\
    internal/app/llm_settings_test.go|\
    internal/transport/http/llm_settings_test.go|\
    web/e2e/*|\
    web/playwright.config.ts|\
    web/package.json|\
    web/package-lock.json|\
    web/README.md|\
    web/src/App.vue|\
    web/src/composables/useAegisWorkspace.ts|\
    web/src/components/ReviewComposer.vue|\
    web/src/lib/api.ts|\
    web/src/main.ts|\
    web/src/types/aegis.ts|\
    web/vite.config.ts)
      echo "3-http-contract-and-verification"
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

if [[ "${mode}" == "summary" || "${mode}" == "commands" ]]; then
  print_group "1-runtime-and-manual-review-core" "Commit 1: runtime and manual-review core"
  print_group "2-workflow-boundaries" "Commit 2: workflow boundaries"
  print_group "3-http-contract-and-verification" "Commit 3: HTTP contract and verification"
  print_group "4-integration-docs-and-examples" "Commit 4: integration docs and examples"
  print_group "5-release-materials" "Commit 5: release materials"
  print_group "supplemental-local-task-log" "Supplemental: local task log (decide manually)"
  print_group "unmatched" "Unmatched: review manually before staging"
fi

print_add_commands() {
  local group="$1"
  local title="$2"
  local files=()

  while IFS= read -r file; do
    [[ -n "${file}" ]] && files+=("${file}")
  done < <(awk -F '\t' -v group="$group" '$1 == group { print $3 }' "${grouped_status_file}")

  if [[ "${#files[@]}" -eq 0 ]]; then
    return
  fi

  echo "${title}"
  echo "git add \\"
  for index in "${!files[@]}"; do
    if (( index == ${#files[@]} - 1 )); then
      printf '  %s\n' "${files[index]}"
    else
      printf '  %s \\\n' "${files[index]}"
    fi
  done
  echo
}

commit_message_for() {
  case "$1" in
    1-runtime-and-manual-review-core)
      echo 'feat: unify runtime state and harden human review recovery'
      ;;
    2-workflow-boundaries)
      echo 'refactor: extract workflow branch and payload mapping helpers'
      ;;
    3-http-contract-and-verification)
      echo 'test: add browser smoke coverage and unify verification entrypoints'
      ;;
    4-integration-docs-and-examples)
      echo 'docs: add runtime and human-review integration examples'
      ;;
    5-release-materials)
      echo 'docs: add v0.1.4 release and demo handoff materials'
      ;;
    *)
      return 1
      ;;
  esac
}

print_commit_sequence() {
  local group="$1"
  local title="$2"
  local message

  message="$(commit_message_for "$group" 2>/dev/null || true)"
  if [[ -z "${message}" ]]; then
    return
  fi

  local files=()
  while IFS= read -r file; do
    [[ -n "${file}" ]] && files+=("${file}")
  done < <(awk -F '\t' -v group="$group" '$1 == group { print $3 }' "${grouped_status_file}")

  if [[ "${#files[@]}" -eq 0 ]]; then
    return
  fi

  echo "${title}"
  echo "git add \\"
  for index in "${!files[@]}"; do
    if (( index == ${#files[@]} - 1 )); then
      printf '  %s\n' "${files[index]}"
    else
      printf '  %s \\\n' "${files[index]}"
    fi
  done
  printf 'git commit -m "%s"\n' "${message}"
  echo
}

if [[ "${mode}" == "commands" ]]; then
  echo "Current worktree git add commands:"
  echo
  print_add_commands "1-runtime-and-manual-review-core" "Commit 1: runtime and manual-review core"
  print_add_commands "2-workflow-boundaries" "Commit 2: workflow boundaries"
  print_add_commands "3-http-contract-and-verification" "Commit 3: HTTP contract and verification"
  print_add_commands "4-integration-docs-and-examples" "Commit 4: integration docs and examples"
  print_add_commands "5-release-materials" "Commit 5: release materials"
  print_add_commands "supplemental-local-task-log" "Supplemental: local task log (decide manually)"

  unmatched_lines="$(awk -F '\t' '$1 == "unmatched" { print $3 }' "${grouped_status_file}")"
  if [[ -n "${unmatched_lines}" ]]; then
    echo "Unmatched files still require manual review before staging:"
    printf '%s\n' "${unmatched_lines}"
    echo
  fi
fi

if [[ "${mode}" == "sequence" ]]; then
  echo "Current worktree commit sequence:"
  echo
  print_commit_sequence "1-runtime-and-manual-review-core" "Commit 1: runtime and manual-review core"
  print_commit_sequence "2-workflow-boundaries" "Commit 2: workflow boundaries"
  print_commit_sequence "3-http-contract-and-verification" "Commit 3: HTTP contract and verification"
  print_commit_sequence "4-integration-docs-and-examples" "Commit 4: integration docs and examples"
  print_commit_sequence "5-release-materials" "Commit 5: release materials"

  supplemental_lines="$(awk -F '\t' '$1 == "supplemental-local-task-log" { print $3 }' "${grouped_status_file}")"
  if [[ -n "${supplemental_lines}" ]]; then
    echo "Supplemental local task log remains optional:"
    printf '%s\n' "${supplemental_lines}" | while IFS= read -r file; do
      [[ -n "${file}" ]] && printf '  - %s\n' "${file}"
    done
    echo
  fi

  unmatched_lines="$(awk -F '\t' '$1 == "unmatched" { print $3 }' "${grouped_status_file}")"
  if [[ -n "${unmatched_lines}" ]]; then
    echo "Unmatched files still require manual review before staging:"
    printf '%s\n' "${unmatched_lines}"
    echo
  fi
fi

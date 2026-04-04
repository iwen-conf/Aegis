#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

usage() {
  cat <<'EOF'
Usage:
  ./scripts/v0.1.4-submit-helper.sh
  ./scripts/v0.1.4-submit-helper.sh --checks
  ./scripts/v0.1.4-submit-helper.sh --commands
  ./scripts/v0.1.4-submit-helper.sh --current-commands
  ./scripts/v0.1.4-submit-helper.sh --current-sequence
  ./scripts/v0.1.4-submit-helper.sh --now
  ./scripts/v0.1.4-submit-helper.sh --audit
  ./scripts/v0.1.4-submit-helper.sh --multi-commit
  ./scripts/v0.1.4-submit-helper.sh --single-commit

This helper is non-destructive:
- it does not run git add
- it does not create commits
- it only prints guidance or runs verification commands when requested
EOF
}

print_overview() {
  cat <<'EOF'
Recommended submission path: multi-commit

Primary references:
- releases/v0.1.4-submit-strategy.md
- releases/v0.1.4-stage-commands.md
- releases/v0.1.4-pr-body.md
- docs/06-接入与部署/09-提交前检查清单.md

Recommended PR title:
Finalize runtime model, human-review flow, and demo delivery materials

Next commands:
1. ./scripts/v0.1.4-submit-helper.sh --checks
2. ./scripts/v0.1.4-submit-helper.sh --current-sequence
3. ./scripts/v0.1.4-submit-helper.sh --multi-commit
EOF
}

print_multi_commit() {
  cat <<'EOF'
Recommended multi-commit titles:
1. feat: unify runtime state and harden human review recovery
2. refactor: extract workflow branch and payload mapping helpers
3. test: add browser smoke coverage and unify verification entrypoints
4. docs: add runtime and human-review integration examples
5. docs: add v0.1.4 release and demo handoff materials

Open this file for exact git add groups:
- releases/v0.1.4-stage-commands.md
EOF
}

print_commands() {
  cat <<'EOF'
Recommended command sequence:

1. Final checks
   - make verify
   - go test -race ./internal/service ./internal/adk/runner ./internal/app ./internal/transport/http
   - bash -n examples/http/13-capture-demo-artifacts.sh
   - bash -n examples/http/14-package-demo-bundle.sh
   - bash -n examples/http/15-validate-demo-bundle.sh
   - ./examples/http/15-validate-demo-bundle.sh ./tmp/demo-bundle-live

2. Open this file for exact stage groups:
   - releases/v0.1.4-stage-commands.md

3. Open this file for the one-page sequence:
   - releases/v0.1.4-command-sequence.md

4. Open this file for the PR body:
   - releases/v0.1.4-pr-body.md
EOF
}

print_now() {
  cat <<'EOF'
Submit now recommendation:

- Use multi-commit
- Run the final checks first
- Follow releases/v0.1.4-submit-now.md

Primary files:
- releases/v0.1.4-submit-now.md
- releases/v0.1.4-stage-commands.md
- releases/v0.1.4-pr-body.md
- releases/v0.1.4-submit-strategy.md
EOF
}

run_audit() {
  "${ROOT_DIR}/scripts/v0.1.4-stage-audit.sh"
}

run_current_commands() {
  "${ROOT_DIR}/scripts/v0.1.4-stage-audit.sh" --commands
}

run_current_sequence() {
  "${ROOT_DIR}/scripts/v0.1.4-stage-audit.sh" --sequence
}

print_single_commit() {
  cat <<'EOF'
Single-commit fallback:

git add CHANGELOG.md Makefile README.md docs/ examples/ internal/ releases/ scripts/ web/
git commit -m "feat: finalize runtime, manual review, and demo delivery workflow"
EOF
}

run_checks() {
  cd "${ROOT_DIR}"

  echo "==> make verify"
  make verify

  echo "==> bash -n examples/http/13-capture-demo-artifacts.sh"
  bash -n examples/http/13-capture-demo-artifacts.sh

  echo "==> bash -n examples/http/14-package-demo-bundle.sh"
  bash -n examples/http/14-package-demo-bundle.sh

  echo "==> bash -n examples/http/15-validate-demo-bundle.sh"
  bash -n examples/http/15-validate-demo-bundle.sh

  if [[ -d ./tmp/demo-bundle-live ]]; then
    echo "==> ./examples/http/15-validate-demo-bundle.sh ./tmp/demo-bundle-live"
    ./examples/http/15-validate-demo-bundle.sh ./tmp/demo-bundle-live
  else
    echo "skip: ./tmp/demo-bundle-live not found"
  fi

  echo "All requested checks passed."
}

case "${1:-}" in
  "")
    print_overview
    ;;
  --checks)
    run_checks
    ;;
  --commands)
    print_commands
    ;;
  --now)
    print_now
    ;;
  --audit)
    run_audit
    ;;
  --current-commands)
    run_current_commands
    ;;
  --current-sequence)
    run_current_sequence
    ;;
  --multi-commit)
    print_multi_commit
    ;;
  --single-commit)
    print_single_commit
    ;;
  -h|--help)
    usage
    ;;
  *)
    usage
    exit 1
    ;;
esac

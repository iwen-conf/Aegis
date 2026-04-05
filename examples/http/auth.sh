#!/usr/bin/env bash

ACCESS_TOKEN="${ACCESS_TOKEN:-${ADMIN_TOKEN:-}}"
SCOPE_ID="${SCOPE_ID:-}"

auth_curl() {
  if [[ -n "${ACCESS_TOKEN}" ]]; then
    if [[ -n "${SCOPE_ID}" ]]; then
      curl -s -H "Authorization: Bearer ${ACCESS_TOKEN}" -H "X-Aegis-Scope-ID: ${SCOPE_ID}" "$@"
      return
    fi
    curl -s -H "Authorization: Bearer ${ACCESS_TOKEN}" "$@"
    return
  fi

  if [[ -n "${SCOPE_ID}" ]]; then
    curl -s -H "X-Aegis-Scope-ID: ${SCOPE_ID}" "$@"
    return
  fi

  curl -s "$@"
}

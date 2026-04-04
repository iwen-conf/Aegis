#!/usr/bin/env bash

ACCESS_TOKEN="${ACCESS_TOKEN:-${ADMIN_TOKEN:-}}"

auth_curl() {
  if [[ -n "${ACCESS_TOKEN}" ]]; then
    curl -s -H "Authorization: Bearer ${ACCESS_TOKEN}" "$@"
    return
  fi

  curl -s "$@"
}

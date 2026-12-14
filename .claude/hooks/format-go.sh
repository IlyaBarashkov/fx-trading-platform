#!/usr/bin/env bash
# PostToolUse hook (Edit|MultiEdit|Write): formats a Go file right after
# Claude changes it, so diffs never contain formatting noise.
# Input: hook JSON on stdin. Output: nothing; never blocks.
set -uo pipefail

command -v jq >/dev/null 2>&1 || exit 0
file=$(jq -r '.tool_input.file_path // empty')
[[ "$file" == *.go && -f "$file" ]] || exit 0

if command -v golangci-lint >/dev/null 2>&1; then
  # Uses gofmt + goimports settings from .golangci.yml (local import prefix).
  (cd "$(dirname "$file")" && golangci-lint fmt "$(basename "$file")") || true
else
  gofmt -w "$file" || true
fi
exit 0

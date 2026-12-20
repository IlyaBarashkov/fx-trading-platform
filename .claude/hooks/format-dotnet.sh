#!/usr/bin/env bash
# PostToolUse hook (Edit|MultiEdit|Write): formats a C# file right after
# Claude changes it, so diffs never contain whitespace noise.
# Uses `dotnet format whitespace --folder`: no project load, about a second.
# Style and analyzer fixes run in `make fmt` and are checked by CI.
# Input: hook JSON on stdin. Output: nothing; never blocks.
set -uo pipefail

command -v jq >/dev/null 2>&1 || exit 0
command -v dotnet >/dev/null 2>&1 || exit 0
file=$(jq -r '.tool_input.file_path // empty')
[[ "$file" == *.cs && -f "$file" ]] || exit 0

root=$(git -C "$(dirname "$file")" rev-parse --show-toplevel 2>/dev/null) || exit 0
rel=${file#"$root"/}
(cd "$root" && dotnet format whitespace --folder --include "$rel" >/dev/null 2>&1) || true
exit 0

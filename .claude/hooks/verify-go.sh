#!/usr/bin/env bash
# Stop hook: before Claude finishes, runs golangci-lint and go test -race on
# every Go module with uncommitted or unpushed changes. On failure it exits 2,
# and Claude gets the output and keeps working. On a repeated failure (Claude
# is already continuing because of this hook) it lets Claude stop and warns
# the user instead, so the loop cannot run forever.
set -uo pipefail

input=$(cat)
command -v jq >/dev/null 2>&1 || exit 0
active=$(jq -r '.stop_hook_active // false' <<<"$input")

root=$(git rev-parse --show-toplevel 2>/dev/null) || exit 0
cd "$root" || exit 0

# Changed Go files: working tree + commits not yet on the upstream branch.
base=$(git merge-base HEAD origin/main 2>/dev/null || git rev-parse HEAD)
changed=$( { git diff --name-only "$base"; git diff --name-only; git ls-files --others --exclude-standard; } \
  | grep -E '(\.go|go\.mod|go\.sum)$' | sort -u)
[[ -n "$changed" ]] || exit 0

# Map files to workspace modules.
modules=$(go work edit -json | jq -r '.Use[].DiskPath | ltrimstr("./")')
targets=()
for m in $modules; do
  grep -q "^$m/" <<<"$changed" && targets+=("$m")
done
[[ ${#targets[@]} -gt 0 ]] || exit 0

log=$(mktemp)
status=0
for m in "${targets[@]}"; do
  if command -v golangci-lint >/dev/null 2>&1; then
    echo "==> golangci-lint $m" >>"$log"
    (cd "$m" && golangci-lint run ./...) >>"$log" 2>&1 || status=1
  fi
  echo "==> go test -race $m" >>"$log"
  go test -race -count=1 "./$m/..." >>"$log" 2>&1 || status=1
done

if [[ $status -eq 0 ]]; then
  rm -f "$log"
  exit 0
fi

if [[ "$active" == "true" ]]; then
  jq -n --arg msg "verify-go: lint or tests still fail in ${targets[*]}. Run make check." \
    '{systemMessage: $msg}'
  rm -f "$log"
  exit 0
fi

{
  echo "verify-go: lint or tests failed in: ${targets[*]}. Fix them before finishing."
  tail -n 80 "$log"
} >&2
rm -f "$log"
exit 2

#!/usr/bin/env bash
# Stop hook: before Claude finishes, checks the code it changed.
#   .NET changes  -> dotnet format --verify-no-changes, build (warnings are errors), test
#   notion-bridge -> go vet and go test -race in tools/notion-bridge
# On failure it exits 2, and Claude gets the output and keeps working. On a
# repeated failure (Claude is already continuing because of this hook) it lets
# Claude stop and warns the user instead, so the loop cannot run forever.
set -uo pipefail

input=$(cat)
command -v jq >/dev/null 2>&1 || exit 0
active=$(jq -r '.stop_hook_active // false' <<<"$input")

root=$(git rev-parse --show-toplevel 2>/dev/null) || exit 0
cd "$root" || exit 0

# Changed files: working tree + commits not yet on main.
base=$(git merge-base HEAD origin/main 2>/dev/null || git rev-parse HEAD)
changed=$( { git diff --name-only "$base"; git diff --name-only; git ls-files --others --exclude-standard; } | sort -u)
[[ -n "$changed" ]] || exit 0

export DOTNET_CLI_TELEMETRY_OPTOUT=1 DOTNET_NOLOGO=1 TESTINGPLATFORM_TELEMETRY_OPTOUT=1
log=$(mktemp)
status=0
checked=()

if grep -Eq '\.(cs|csproj|props|targets|slnx)$|(^|/)(global|packages\.lock)\.json$|(^|/)\.editorconfig$' <<<"$changed" \
  && command -v dotnet >/dev/null 2>&1; then
  checked+=(".NET")
  { echo "==> dotnet format --verify-no-changes"; dotnet format FxTrading.slnx --verify-no-changes; } >>"$log" 2>&1 || status=1
  { echo "==> dotnet build"; dotnet build FxTrading.slnx -c Release; } >>"$log" 2>&1 || status=1
  { echo "==> dotnet test"; dotnet test --solution FxTrading.slnx -c Release --no-build; } >>"$log" 2>&1 || status=1
fi

if grep -q '^tools/notion-bridge/' <<<"$changed" && command -v go >/dev/null 2>&1; then
  checked+=("notion-bridge")
  { echo "==> go vet + go test (notion-bridge)"; cd tools/notion-bridge && go vet ./... && go test -race -count=1 ./...; } >>"$log" 2>&1 || status=1
  cd "$root" || exit 0
fi

[[ ${#checked[@]} -gt 0 ]] || { rm -f "$log"; exit 0; }

if [[ $status -eq 0 ]]; then
  rm -f "$log"
  exit 0
fi

if [[ "$active" == "true" ]]; then
  jq -n --arg msg "verify-dotnet: checks still fail in ${checked[*]}. Run make check." '{systemMessage: $msg}'
  rm -f "$log"
  exit 0
fi

{
  echo "verify-dotnet: checks failed in: ${checked[*]}. Fix them before finishing."
  tail -n 80 "$log"
} >&2
rm -f "$log"
exit 2

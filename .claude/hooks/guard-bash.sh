#!/usr/bin/env bash
# PreToolUse hook (Bash): blocks commands that break the team workflow.
# Exit code 2 blocks the call and sends stderr back to Claude as the reason.
set -uo pipefail

command -v jq >/dev/null 2>&1 || exit 0
cmd=$(jq -r '.tool_input.command // empty')

block() {
  echo "Blocked by .claude/hooks/guard-bash.sh: $1" >&2
  exit 2
}

if grep -Eq 'git[[:space:]]+push' <<<"$cmd"; then
  grep -Eq -- '(--force([^-]|$)|[[:space:]]-f([[:space:]]|$))' <<<"$cmd" \
    && block "force push is not allowed. Use --force-with-lease on your own branch, or ask the lead."
  grep -Eq '(origin|upstream)[[:space:]]+(HEAD:)?(main|master)([[:space:]]|$)' <<<"$cmd" \
    && block "never push to main. Push a branch and open a PR."
fi

grep -Eq -- '--no-verify' <<<"$cmd" \
  && block "skipping git hooks (--no-verify) is not allowed. Fix the failing check instead."

grep -Eq '(^|[[:space:]/])\.env(\.|[[:space:]]|$)' <<<"$cmd" \
  && grep -Eq '(cat|less|more|head|tail|source|\.)[[:space:]]' <<<"$cmd" \
  && block "reading .env files is not allowed; secrets stay out of the session."

exit 0

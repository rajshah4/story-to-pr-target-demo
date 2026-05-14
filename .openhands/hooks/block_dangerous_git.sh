#!/usr/bin/env bash
set -euo pipefail

payload="$(cat || true)"

command="$(
PAYLOAD="$payload" python3 - <<'PY' 2>/dev/null || true
import json
import os

payload = os.environ.get("PAYLOAD", "")
try:
    data = json.loads(payload or "{}")
except json.JSONDecodeError:
    data = {}
tool_input = data.get("tool_input") or {}
print(tool_input.get("command") or data.get("command") or "")
PY
)"

if [[ -z "$command" ]]; then
    exit 0
fi

deny() {
    local reason="$1"
    printf '{"decision":"deny","reason":"%s"}\n' "$reason"
    exit 2
}

if [[ "$command" =~ (^|[[:space:]])rm[[:space:]]+-[^[:space:]]*r[^[:space:]]*f ]]; then
    deny "Blocked destructive rm command. Page a human if deletion is required."
fi

if [[ "$command" =~ git[[:space:]]+reset[[:space:]]+--hard ]]; then
    deny "Blocked git reset --hard. This can discard user or agent work."
fi

if [[ "$command" =~ git[[:space:]]+clean[[:space:]]+- ]]; then
    deny "Blocked git clean. This can delete untracked files."
fi

if [[ "$command" =~ git[[:space:]]+checkout[[:space:]]+-- ]]; then
    deny "Blocked git checkout --. This can discard local changes."
fi

_re_force='git[[:space:]]+push[^;&|]*--force'
if [[ "$command" =~ $_re_force ]]; then
    deny "Blocked force push. Human approval is required."
fi

_re_protected='git[[:space:]]+push[[:space:]]+[^;&|]*(origin[[:space:]]+)?(develop|main|master)([[:space:]]|$)'
if [[ "$command" =~ $_re_protected ]]; then
    deny "Blocked direct push to a protected base branch. Use a PR."
fi

if [[ "$command" =~ gh[[:space:]]+pr[[:space:]]+merge ]]; then
    deny "Blocked PR merge. Story and final PR merges require human approval."
fi

exit 0

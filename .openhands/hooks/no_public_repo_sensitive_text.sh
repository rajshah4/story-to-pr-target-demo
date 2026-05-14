#!/usr/bin/env bash
set -euo pipefail

if [[ "${PUBLIC_REPO_GUARD:-1}" != "1" ]]; then
    exit 0
fi

payload="$(cat || true)"

text="$(
PAYLOAD="$payload" python3 - <<'PY' 2>/dev/null || true
import json
import os

payload = os.environ.get("PAYLOAD", "")
try:
    data = json.loads(payload or "{}")
except json.JSONDecodeError:
    data = {}

parts = []
if isinstance(data.get("message"), str):
    parts.append(data["message"])
tool_input = data.get("tool_input") or {}
for value in tool_input.values():
    if isinstance(value, str):
        parts.append(value)
print("\n".join(parts))
PY
)"

if [[ -z "$text" ]]; then
    exit 0
fi

patterns_file="${SENSITIVE_PATTERNS_FILE:-.story-to-pr/sensitive_patterns.txt}"
patterns=(
    "customer-[A-Za-z0-9_-]+"
    "run[_-]id[:=][A-Za-z0-9_-]+"
    "https://[^[:space:]]*(internal|corp|prod|customer)[^[:space:]]*"
    "github.example.com"
)

if [[ -f "$patterns_file" ]]; then
    while IFS= read -r line; do
        [[ -z "$line" || "$line" =~ ^# ]] && continue
        patterns+=("$line")
    done < "$patterns_file"
fi

for pattern in "${patterns[@]}"; do
    if printf '%s\n' "$text" | grep -Eiq "$pattern"; then
        printf '{"decision":"deny","reason":"Public repo guard blocked text matching sensitive pattern: %s"}\n' "$pattern"
        exit 2
    fi
done

exit 0

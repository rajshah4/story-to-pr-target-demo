#!/usr/bin/env bash
set -euo pipefail

project_dir="${OPENHANDS_PROJECT_DIR:-$(pwd)}"
cd "$project_dir"

required="${MERGE_READINESS_REQUIRED:-0}"
if [[ -f ".story-to-pr/require_merge_readiness" ]]; then
    required="1"
fi

if [[ "$required" != "1" ]]; then
    exit 0
fi

failures=()

add_failure() {
    failures+=("$1")
}

story_file="${STORY_FILE:-}"
if [[ -z "$story_file" && -f ".story-to-pr/current_story" ]]; then
    story_file="$(cat .story-to-pr/current_story)"
fi

if [[ -n "$story_file" ]]; then
    if [[ ! -f "$story_file" ]]; then
        add_failure "Story file not found: $story_file"
    else
        if ! grep -Eq '^jira_status:[[:space:]]*Done[[:space:]]*$' "$story_file"; then
            add_failure "Story doc must contain 'jira_status: Done'."
        fi
        if grep -Eq '^- \[ \]' "$story_file"; then
            add_failure "Story doc still has unchecked required acceptance criteria."
        fi
    fi
else
    add_failure "STORY_FILE or .story-to-pr/current_story is required for merge readiness."
fi

traceability_file="${TRACEABILITY_FILE:-docs/traceability.md}"
story_id="${STORY_ID:-}"
if [[ -n "$story_id" ]]; then
    if [[ ! -f "$traceability_file" ]]; then
        add_failure "Traceability file not found: $traceability_file"
    else
        grep -Fq "$story_id" "$traceability_file" || add_failure "Traceability does not mention story $story_id."
        if ! grep -F "$story_id" "$traceability_file" | grep -Eiq 'status:[[:space:]]*implemented'; then
            add_failure "Traceability row for $story_id must include status: implemented."
        fi
    fi
fi

if command -v pre-commit >/dev/null 2>&1 && [[ -f ".pre-commit-config.yaml" ]]; then
    if ! pre-commit run --all-files >/tmp/openhands-precommit.log 2>&1; then
        add_failure "pre-commit run --all-files failed. See /tmp/openhands-precommit.log."
    fi
fi

if [[ -f "Makefile" ]]; then
    for target in lint vet test; do
        if grep -Eq "^${target}:" Makefile; then
            if ! make "$target" >/tmp/openhands-make-${target}.log 2>&1; then
                add_failure "make $target failed. See /tmp/openhands-make-${target}.log."
            fi
        fi
    done
fi

persona_file=".story-to-pr/persona-review.json"
if [[ -f "$persona_file" ]]; then
    if grep -Eiq '"status"[[:space:]]*:[[:space:]]*"blocked"' "$persona_file"; then
        add_failure "Persona review still has unresolved blockers."
    fi
else
    add_failure "Persona review evidence missing: $persona_file"
fi

if [[ "${#failures[@]}" -gt 0 ]]; then
    reason="$(printf '%s; ' "${failures[@]}" | sed 's/; $//')"
    REASON="$reason" python3 - <<'PY'
import json
import os

print(json.dumps({
    "decision": "deny",
    "reason": os.environ["REASON"],
    "additionalContext": "Fix merge-readiness failures before finishing. If blocked by product/security/review judgment, page a human through the orchestrator."
}))
PY
    exit 2
fi

exit 0

#!/usr/bin/env bash
set -euo pipefail

export GOMODCACHE="${GOMODCACHE:-$HOME/go/pkg/mod}"

echo "OpenHands repository setup"
echo "GOMODCACHE=${GOMODCACHE}"

require_cmd() {
    if ! command -v "$1" >/dev/null 2>&1; then
        echo "missing required command: $1" >&2
        exit 1
    fi
}

require_cmd git
require_cmd gh

if command -v go >/dev/null 2>&1; then
    go version
else
    echo "go not installed; Go quality gates will be skipped unless the target repo requires them"
fi

if command -v pre-commit >/dev/null 2>&1; then
    pre-commit --version
else
    echo "pre-commit not installed; pre-commit gate will be skipped unless installed in the target repo"
fi

git --version
gh --version | head -1

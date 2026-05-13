#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT_DIR"

export GOCACHE="${GOCACHE:-${ROOT_DIR}/.cache/go-build}"

go test ./internal/e2e -run TestSAMSandboxSmoke -v

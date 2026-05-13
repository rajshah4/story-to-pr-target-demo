# Story to PR Target Demo

Fake product repository for exercising the Story-to-PR OpenHands orchestrator.

The repo is intentionally small but realistic enough for a full demo:

- Go HTTP service in `cmd/server`
- identity resolver logic in `internal/identity`
- story docs under `docs/releases/q4fy26/stories`
- ADR and traceability docs
- local quality gates via `make lint`, `make vet`, and `make test`
- fake SAM sandbox e2e script in `scripts/sam_sandbox_e2e.sh`

## Local Checks

```bash
make lint
make vet
make test
./scripts/sam_sandbox_e2e.sh
```

## Demo Story

The seeded feature request is composite identity:

```text
tenant_id + provider + subject -> account
```

The initial implementation works for simple identities but does not yet model cross-tenant identity collisions as a first-class key. That gives OpenHands a safe, bounded story to implement and test.

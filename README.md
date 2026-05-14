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

## Demo Epic

The seeded epic is safe account lookup:

```text
tenant_id + provider + subject -> account
```

The full epic has five story requests:

| Story | Purpose |
| --- | --- |
| CODE-01 | Policies for safe accounts |
| CODE-02 | Request for safe account lookup |
| CODE-03 | Request account lookup audit events |
| CODE-04 | Request batch safe account lookup |
| CODE-05 | Request safe account e2e evidence |

The 15-minute demo usually runs a small slice of this epic. A longer validation
run can let the orchestrator process all five stories in order.

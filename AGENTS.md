# Repository Guidelines

This is a fake product repository for the Story-to-PR automation demo.

## Branch Rules

- Human-owned base branch: `develop`.
- Epic branches must use `feature/<epic-slug>`.
- Story branches must use `story/<story-id>-<slug>`.
- Do not push directly to `develop` or `main`.
- Do not merge PRs. The demo requires a human to merge story PRs and final PRs.

## Story Workflow

OpenHands workers should:

1. Read the requested story file fully.
2. Read referenced ADRs and traceability docs.
3. Search existing code before changing behavior.
4. Implement the smallest change that satisfies the acceptance criteria.
5. Add focused tests for the changed behavior.
6. Run `make lint`, `make vet`, and `make test`.
7. Update story status and traceability.
8. Open a PR into the epic feature branch.

## Generated Files

There are no generated source files in this fake repo.

## Quality Gates

Use these commands when applicable:

```bash
make lint
make vet
make test
./scripts/sam_sandbox_e2e.sh
```

## Sensitive Data

This repo must contain only fake tenant, provider, account, and endpoint values.

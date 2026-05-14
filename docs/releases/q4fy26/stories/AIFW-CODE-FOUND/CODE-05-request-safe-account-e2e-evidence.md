---
story_id: CODE-05
jira_status: To Do
title: Request safe account e2e evidence
---

# CODE-05: Request Safe Account E2E Evidence

## Goal

Create final end-to-end evidence that the safe account lookup feature works
across the story set.

## Plain-English Problem

Unit tests prove individual pieces. Before the final PR, the team also wants a
small end-to-end check that exercises the HTTP API the way a caller would use
it.

This story focuses on evidence, not new product behavior.

## Context

Read:

- `docs/adr/ADR-0019-composite-identity.md`
- `internal/app/app.go`
- `internal/e2e/sam_sandbox_test.go`
- `scripts/sam_sandbox_e2e.sh`
- `docs/traceability.md`

## Acceptance Criteria

- [ ] E2E coverage proves two tenants can use the same provider and subject without resolving to the same account.
- [ ] E2E coverage proves the existing `/identity` smoke path still works.
- [ ] If CODE-04 is implemented, e2e coverage includes `POST /identity/batch`.
- [ ] `scripts/sam_sandbox_e2e.sh` runs the relevant e2e package or command.
- [ ] Final evidence is recorded in traceability.
- [ ] Traceability lists final files and includes `status: implemented`.

## Non-Goals

- Do not require AWS credentials.
- Do not require an external SAM stack.
- Do not add flaky timing or network dependencies.

## Suggested Implementation Plan

| File | Expected Change |
| --- | --- |
| `internal/e2e/sam_sandbox_test.go` | Add safe account lookup scenarios through the HTTP handler. |
| `scripts/sam_sandbox_e2e.sh` | Ensure the script runs the e2e checks needed for this feature. |
| `docs/traceability.md` | Update CODE-05 row with final file list and test evidence. |

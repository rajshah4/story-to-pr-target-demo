---
story_id: CODE-04
jira_status: To Do
title: Request batch safe account lookup
---

# CODE-04: Request Batch Safe Account Lookup

## Goal

Add a small batch lookup endpoint so callers can resolve several safe account
lookups in one request.

## Plain-English Problem

Some callers need to validate multiple external identities at once. They should
not have to call `/identity` repeatedly when they already have a small batch of
tenant-aware lookup requests.

The batch endpoint must use the same safe lookup rule as CODE-02:

```text
tenant_id + provider + subject
```

## Context

Read:

- `docs/adr/ADR-0019-composite-identity.md`
- `internal/app/app.go`
- `internal/identity/resolver.go`
- `internal/identity/resolver_test.go`
- `docs/traceability.md`

## Acceptance Criteria

- [ ] Add `POST /identity/batch`.
- [ ] Request body accepts an array of lookup objects with `tenant_id`, `provider`, and `subject`.
- [ ] Response body returns one result per request item, preserving request order.
- [ ] Successful items include the resolved account.
- [ ] Failed items include an error string but do not fail the entire batch.
- [ ] Invalid JSON returns HTTP 400.
- [ ] Tests cover mixed success and failure results.
- [ ] Existing `GET /identity` behavior remains unchanged.
- [ ] Traceability lists final files and includes `status: implemented`.

## Non-Goals

- Do not add authentication.
- Do not add pagination.
- Do not add external dependencies.
- Do not change the existing resolver API unless needed for clean implementation.

## Suggested Implementation Plan

| File | Expected Change |
| --- | --- |
| `internal/app/app.go` | Add JSON request and response types plus a `/identity/batch` handler. |
| `internal/app/app_test.go` | Add batch handler tests, including invalid JSON and mixed outcomes. |
| `docs/traceability.md` | Update CODE-04 row with final file list and test evidence. |

---
story_id: CODE-03
jira_status: To Do
title: Request account lookup audit events
---

# CODE-03: Request Account Lookup Audit Events

## Goal

Record lightweight audit evidence whenever the app handles a safe account
lookup request.

## Plain-English Problem

CODE-02 makes lookup safer by requiring `tenant_id + provider + subject`.
Operators also need to know whether lookup requests are succeeding or failing
without reading raw HTTP logs.

This story adds a small in-memory audit trail for the demo. It is intentionally
not a production database or streaming system.

## Context

Read:

- `docs/adr/ADR-0019-composite-identity.md`
- `internal/app/app.go`
- `internal/identity/resolver.go`
- `docs/traceability.md`

## Acceptance Criteria

- [ ] Successful `/identity` lookups record an audit event with tenant ID, provider, subject, outcome, and account ID.
- [ ] Failed `/identity` lookups record an audit event with tenant ID, provider, subject, outcome, and error message.
- [ ] Audit storage is in-memory and safe for concurrent HTTP requests.
- [ ] Tests cover one successful event and one failed event.
- [ ] No external dependency, database, queue, or network service is added.
- [ ] Traceability lists final files and includes `status: implemented`.

## Non-Goals

- Do not add a database.
- Do not send audit events to an external service.
- Do not change the existing `/identity` response shape.
- Do not log secrets. The demo identity values in this repo are safe test data.

## Suggested Implementation Plan

| File | Expected Change |
| --- | --- |
| `internal/app/app.go` | Add a small audit recorder interface or struct and record lookup outcomes from the `/identity` handler. |
| `internal/app/app_test.go` | Add handler tests that verify success and failure audit events. |
| `docs/traceability.md` | Update CODE-03 row with final file list and test evidence. |

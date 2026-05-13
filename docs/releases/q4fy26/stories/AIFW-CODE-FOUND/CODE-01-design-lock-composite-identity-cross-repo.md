---
story_id: CODE-01
jira_status: Done
title: Design lock composite identity cross-repo
---

# CODE-01: Design Lock Composite Identity Cross-Repo

## Goal

Lock the identity model so implementation stories consistently use tenant-aware identity resolution.

## Context

Read:

- `docs/adr/ADR-0019-composite-identity.md`
- `internal/identity/resolver.go`
- `docs/traceability.md`

## Acceptance Criteria

- [x] ADR-0019 is cited in the story completion notes.
- [x] Existing identity lookup code is searched and summarized.
- [x] Traceability identifies the implementation files that CODE-02 must touch.
- [x] No generated files are edited.

## Implementation Notes

This story may be documentation-only. If the existing ADR and traceability are sufficient, update the story status and traceability with evidence.

## Completion Notes

### ADR-0019 Reference

Per **ADR-0019** (status: Accepted for demo), the canonical lookup key for
external identity is `tenant_id + provider + subject`. Provider matching is
case-insensitive; tenant and subject values are exact after whitespace trimming.

### Existing Identity Lookup Summary

**`internal/identity/resolver.go`** — The current `Resolver` indexes bindings
with `legacyKey(provider, subject)` which builds a key from
`strings.ToLower(provider) + ":" + subject`. Tenant ID is **not** part of the
index key. The `Resolve` method accepts `tenantID` and post-checks it against
the account's `TenantID` field, but the index itself cannot distinguish two
bindings that share the same provider and subject across different tenants.
This is the gap ADR-0019 addresses.

**`internal/identity/resolver_test.go`** — Contains four tests covering basic
resolve, provider case normalisation, missing-fields rejection, and unknown
identity. No test covers cross-tenant collision with the same provider+subject.

**`internal/app/app.go`** — Provides `DefaultResolver()` with demo data for
tenants `alpha` and `beta`, and an HTTP handler exposing `/identity` and
`/health`. The `/identity` endpoint accepts `tenant_id`, `provider`, and
`subject` query parameters.

**`cmd/server/main.go`** — Wires the handler and starts the HTTP server.

**`internal/e2e/sam_sandbox_test.go`** — Smoke test hitting `/health` and
`/identity` via `httptest`.

### Files CODE-02 Must Touch

| File | Change Required |
| --- | --- |
| `internal/identity/resolver.go` | Replace `legacyKey(provider, subject)` with a composite key including `tenantID` in both `NewResolver` and `Resolve`. |
| `internal/identity/resolver_test.go` | Add cross-tenant collision test: two tenants, same provider+subject, different accounts. |
| `docs/traceability.md` | Update CODE-02 row to `status: implemented` with final file list. |

### No Generated Files Edited

This repository has no generated source files (confirmed in `AGENTS.md`).
This story is documentation-only; no source code was modified.

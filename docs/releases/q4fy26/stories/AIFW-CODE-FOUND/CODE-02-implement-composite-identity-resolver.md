---
story_id: CODE-02
jira_status: To Do
title: Implement composite identity resolver
---

# CODE-02: Implement Composite Identity Resolver

## Goal

Update the identity resolver so it indexes by `tenant_id + provider + subject`, not by provider and subject alone.

## Context

Read:

- `docs/adr/ADR-0019-composite-identity.md`
- `internal/identity/resolver.go`
- `internal/identity/resolver_test.go`
- `cmd/server/main.go`
- `docs/traceability.md`

## Acceptance Criteria

- [ ] Resolver lookup key includes tenant ID.
- [ ] Existing provider case-normalization behavior is preserved.
- [ ] Unit tests cover two tenants with the same provider and subject resolving to different accounts.
- [ ] API smoke path still resolves existing demo identities.
- [ ] Traceability lists final files and includes `status: implemented`.

## Non-Goals

- Do not add a database.
- Do not add external dependencies.
- Do not change the public `/identity` query parameter names.

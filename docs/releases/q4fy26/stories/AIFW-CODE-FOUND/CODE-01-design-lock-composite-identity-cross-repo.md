---
story_id: CODE-01
jira_status: Done
title: Policies for safe accounts
---

# CODE-01: Policies for Safe Accounts

## Goal

Create the implementation plan and policy notes for CODE-02. This is a
planning story, not a code-change story.

The plan should make the account lookup rule clear before OpenHands changes
the resolver code.

## Plain-English Problem

The demo app finds a customer account from a login identity. Today that lookup
can be described as:

```text
provider + external_user_id
```

For example:

```text
github + octo-alice
```

That is not safe enough for a multi-customer app. Two customers could use the
same provider and the same external user ID. The safe lookup includes the
customer first:

```text
tenant_id + provider + external_user_id
```

For example:

```text
alpha + github + octo-alice
beta  + github + octo-alice
```

Those must resolve to different accounts.

## Context

Read:

- `docs/adr/ADR-0019-composite-identity.md`
- `internal/identity/resolver.go`
- `docs/traceability.md`

## Acceptance Criteria

- [x] Explain the safe lookup rule in plain language.
- [x] Cite ADR-0019 in the completion notes.
- [x] Search and summarize the existing identity lookup code.
- [x] Identify the exact files CODE-02 must touch.
- [x] Confirm no generated files are edited.

## Implementation Notes

This story is expected to be documentation-only. It should produce evidence and
a short implementation plan for CODE-02.

## Completion Notes

### Planning Decision

Use a tenant-aware account lookup key:

```text
tenant_id + provider + subject
```

Per **ADR-0019** (status: Accepted for demo), provider matching is
case-insensitive. Tenant and subject values are exact after whitespace trimming.

### Existing Code Summary

**`internal/identity/resolver.go`** - This is the main file CODE-02 must
change. The resolver builds an in-memory index of external login bindings. The
index must use tenant ID, provider, and subject together so two customers cannot
collide when they share the same provider and subject.

**`internal/identity/resolver_test.go`** - This is where CODE-02 must add the
regression test. The important case is two tenants with the same provider and
subject resolving to two different accounts.

**`internal/app/app.go`** - This exposes the demo HTTP endpoint. CODE-02 should
preserve the existing `/identity` query parameters: `tenant_id`, `provider`,
and `subject`.

**`cmd/server/main.go`** - This wires the HTTP server. No change is expected.

**`internal/e2e/sam_sandbox_test.go`** - This provides the API smoke path used
by the demo e2e check.

### CODE-02 Implementation Plan

| File | Change Required |
| --- | --- |
| `internal/identity/resolver.go` | Build and read resolver index entries with `tenantID`, normalized `provider`, and `subject`. |
| `internal/identity/resolver_test.go` | Add cross-tenant collision test: two tenants, same provider+subject, different accounts. |
| `docs/traceability.md` | Update CODE-02 row to `status: implemented` with final file list. |

### No Generated Files Edited

This repository has no generated source files (confirmed in `AGENTS.md`).
This planning story is documentation-only; no source code was modified.

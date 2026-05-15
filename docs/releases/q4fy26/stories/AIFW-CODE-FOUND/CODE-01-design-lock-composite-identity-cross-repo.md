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

All planning output is captured in
[CODE-01-implementation-plan.md](CODE-01-implementation-plan.md).

### Safe lookup rule

The safe lookup key is `tenant_id + provider + subject`. Every resolution
must scope to the requesting tenant first, preventing cross-tenant collisions
when two tenants share the same provider and external user ID.

### ADR-0019 reference

The plan implements the decision from
[ADR-0019: Composite External Identity](../../../adr/ADR-0019-composite-identity.md),
which mandates `tenant_id + provider + subject` as the canonical lookup key.

### Existing code summary

- `internal/identity/resolver.go` — uses `legacyKey(provider, subject)` which
  omits tenant ID, causing silent binding collisions across tenants.
- `internal/identity/resolver_test.go` — covers basic resolution, provider case
  normalization, missing fields, and unknown identity; lacks cross-tenant
  collision coverage.
- `internal/app/app.go` — wires demo data and HTTP handler; current demo data
  avoids the collision scenario by using distinct subjects per tenant.
- `cmd/server/main.go` — thin entry point; no changes expected.

### Files CODE-02 must touch

- `internal/identity/resolver.go` — replace `legacyKey` with composite key
  including `tenant_id`.
- `internal/identity/resolver_test.go` — add cross-tenant collision test.

### Generated files

No generated source files exist in this repository. CODE-02 does not need to
edit any generated files.

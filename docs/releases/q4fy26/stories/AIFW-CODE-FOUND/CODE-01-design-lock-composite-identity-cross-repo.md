---
story_id: CODE-01
jira_status: To Do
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

- [ ] Explain the safe lookup rule in plain language.
- [ ] Cite ADR-0019 in the completion notes.
- [ ] Search and summarize the existing identity lookup code.
- [ ] Identify the exact files CODE-02 must touch.
- [ ] Confirm no generated files are edited.

## Implementation Notes

This story is expected to be documentation-only. It should produce evidence and
a short implementation plan for CODE-02.

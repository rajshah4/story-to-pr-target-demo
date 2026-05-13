---
story_id: CODE-01
jira_status: To Do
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

- [ ] ADR-0019 is cited in the story completion notes.
- [ ] Existing identity lookup code is searched and summarized.
- [ ] Traceability identifies the implementation files that CODE-02 must touch.
- [ ] No generated files are edited.

## Implementation Notes

This story may be documentation-only. If the existing ADR and traceability are sufficient, update the story status and traceability with evidence.

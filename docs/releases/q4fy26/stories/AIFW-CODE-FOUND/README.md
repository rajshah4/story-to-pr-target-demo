# Safe Account Lookup Epic

This epic is intentionally larger than the 15-minute live demo path. The short
demo usually shows CODE-01, CODE-02, webhook routing, and review batching. A
longer validation run can process the full story list.

## Feature Goal

Make account lookup safe across customers.

```text
Bad lookup:
provider + external_user_id

Safe lookup:
tenant_id + provider + external_user_id
```

## Story List

| Story | Purpose | Expected PR Type |
| --- | --- | --- |
| CODE-01 | Policies for safe accounts | Planning and traceability |
| CODE-02 | Request for safe account lookup | Resolver code and unit tests |
| CODE-03 | Request account lookup audit events | Handler code and tests |
| CODE-04 | Request batch safe account lookup | API endpoint and tests |
| CODE-05 | Request safe account e2e evidence | E2E coverage and final evidence |

## Demo Guidance

For a short customer demo, run only the first story or replay the review event
fixture. For a full validation run, let the orchestrator process each story in
order and require a human merge into the feature branch after each story PR.

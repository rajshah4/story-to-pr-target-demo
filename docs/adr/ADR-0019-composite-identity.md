# ADR-0019: Composite External Identity

## Status

Accepted for demo.

## Context

External providers can reuse a subject value across tenants. A resolver that keys only by provider and subject can lose tenant isolation when two tenants use the same provider subject.

## Decision

The canonical lookup key for external identity is:

```text
tenant_id + provider + subject
```

Provider matching is case-insensitive. Tenant and subject values are exact after whitespace trimming.

## Consequences

- Resolver indexes must include tenant ID.
- Tests must cover same-provider and same-subject identities across different tenants.
- Traceability must record resolver, API, and test updates.

# CODE-01: Implementation Plan for Safe Account Lookup

This document captures the planning output required by story CODE-01 and
provides the implementation roadmap for CODE-02.

## Safe Lookup Rule (Plain Language)

Today the resolver identifies a customer account using only two pieces of
information: the identity **provider** (e.g. `github`) and the **external user
ID** (e.g. `octo-alice`). This is unsafe in a multi-tenant application because
two different customers could register the same provider and external user ID,
causing a collision.

The safe lookup rule adds the **tenant ID** as the first component of the key:

```text
tenant_id + provider + external_user_id
```

Every account resolution must scope to the requesting tenant first. Two tenants
that happen to share the same provider and external user ID must resolve to
separate, independent accounts:

| Tenant | Provider | Subject    | Account        |
| ------ | -------- | ---------- | -------------- |
| alpha  | github   | octo-alice | acct-alpha-001 |
| beta   | github   | octo-alice | acct-beta-001  |

Provider matching remains **case-insensitive**. Tenant ID and subject are
**exact matches** after whitespace trimming.

## ADR-0019 Citation

This plan implements the decision recorded in
[ADR-0019: Composite External Identity](../../../adr/ADR-0019-composite-identity.md):

> The canonical lookup key for external identity is:
> `tenant_id + provider + subject`.
> Provider matching is case-insensitive. Tenant and subject values are exact
> after whitespace trimming.

ADR-0019 also requires:

- Resolver indexes must include tenant ID.
- Tests must cover same-provider and same-subject identities across different
  tenants.
- Traceability must record resolver, API, and test updates.

## Existing Identity Lookup Code Summary

### `internal/identity/resolver.go`

- **`legacyKey(provider, subject string) string`** — Builds the index key as
  `lower(provider) + ":" + subject`. This is the root of the problem: it omits
  tenant ID, so two tenants with the same provider+subject collide in the map.
- **`NewResolver(accounts, bindings)`** — Populates `accountsByID` and builds
  `bindings` map using `legacyKey`. Because the map is keyed without tenant ID,
  a second binding with the same provider+subject silently overwrites the first.
- **`Resolve(tenantID, provider, subject)`** — Validates inputs, looks up by
  `legacyKey`, then post-checks `account.TenantID != tenantID`. The post-check
  catches mismatches but cannot recover from the overwritten binding.

### `internal/identity/resolver_test.go`

- Four tests: known identity, provider case normalization, missing fields,
  unknown identity.
- No test for two tenants sharing the same provider+subject (the collision
  scenario).

### `internal/app/app.go`

- `DefaultResolver()` wires demo accounts and bindings. Current demo data uses
  distinct subjects across tenants (`octo-alice` for alpha, `octo-bob` for
  beta), so the collision is not visible in default data.
- `NewHandler()` exposes `/identity?tenant_id=&provider=&subject=` — query
  parameter names are stable and must not change per CODE-02 non-goals.

### `cmd/server/main.go`

- Thin entry point; calls `app.DefaultResolver()` and `app.NewHandler()`.
  Unlikely to require changes for CODE-02.

## Files CODE-02 Must Touch

| File | Change |
| ---- | ------ |
| `internal/identity/resolver.go` | Replace `legacyKey` with a composite key function that includes `tenant_id`. Update `NewResolver` to index by the new key. Update `Resolve` to look up by the new key. |
| `internal/identity/resolver_test.go` | Add a cross-tenant collision test: two tenants, same provider, same subject, must resolve to different accounts. Verify existing tests still pass. |

### Files That Should NOT Need Changes

| File | Reason |
| ---- | ------ |
| `internal/app/app.go` | May optionally add collision demo data, but not strictly required. API query parameters are unchanged. |
| `cmd/server/main.go` | No interface changes. |

### Generated Files

There are **no generated source files** in this repository (confirmed in
`AGENTS.md`). CODE-02 does not need to edit any generated files.

## Suggested Implementation Steps for CODE-02

1. Rename `legacyKey` to `compositeKey(tenantID, provider, subject string)`.
   Build key as `trimSpace(tenantID) + ":" + lower(trimSpace(provider)) + ":" + trimSpace(subject)`.
2. Update `NewResolver` to index bindings by
   `compositeKey(binding.TenantID, binding.Provider, binding.Subject)`.
3. Update `Resolve` to look up by
   `compositeKey(tenantID, provider, subject)`. The post-check on
   `account.TenantID` can remain as a defense-in-depth guard.
4. Add test in `resolver_test.go`:
   - Two bindings with the same provider+subject but different tenant IDs.
   - Assert each tenant resolves to its own account.
   - Assert that a tenant not matching any binding returns `ErrIdentityNotFound`.
5. Run `make lint`, `make vet`, `make test`.
6. Update traceability.

package identity

import (
	"errors"
	"testing"
)

func TestResolveKnownIdentity(t *testing.T) {
	resolver := testResolver()

	account, err := resolver.Resolve("alpha", "github", "octo-alice")
	if err != nil {
		t.Fatalf("Resolve returned error: %v", err)
	}

	if account.ID != "acct-alpha-001" {
		t.Fatalf("account ID = %q, want acct-alpha-001", account.ID)
	}
}

func TestResolveNormalizesProviderCase(t *testing.T) {
	resolver := testResolver()

	account, err := resolver.Resolve("beta", "GitHub", "octo-bob")
	if err != nil {
		t.Fatalf("Resolve returned error: %v", err)
	}

	if account.ID != "acct-beta-001" {
		t.Fatalf("account ID = %q, want acct-beta-001", account.ID)
	}
}

func TestResolveRejectsMissingFields(t *testing.T) {
	resolver := testResolver()

	_, err := resolver.Resolve("", "github", "octo-alice")
	if !errors.Is(err, ErrInvalidIdentity) {
		t.Fatalf("error = %v, want ErrInvalidIdentity", err)
	}
}

func TestResolveUnknownIdentity(t *testing.T) {
	resolver := testResolver()

	_, err := resolver.Resolve("alpha", "github", "missing")
	if !errors.Is(err, ErrIdentityNotFound) {
		t.Fatalf("error = %v, want ErrIdentityNotFound", err)
	}
}

func TestResolveCrossTenantSameProviderSubject(t *testing.T) {
	resolver := NewResolver(
		[]Account{
			{ID: "acct-alpha-shared", TenantID: "alpha", DisplayName: "Shared Alpha"},
			{ID: "acct-beta-shared", TenantID: "beta", DisplayName: "Shared Beta"},
		},
		[]Binding{
			{TenantID: "alpha", Provider: "github", Subject: "shared-user", AccountID: "acct-alpha-shared"},
			{TenantID: "beta", Provider: "github", Subject: "shared-user", AccountID: "acct-beta-shared"},
		},
	)

	alphaAccount, err := resolver.Resolve("alpha", "github", "shared-user")
	if err != nil {
		t.Fatalf("Resolve alpha returned error: %v", err)
	}
	if alphaAccount.ID != "acct-alpha-shared" {
		t.Fatalf("alpha account ID = %q, want acct-alpha-shared", alphaAccount.ID)
	}

	betaAccount, err := resolver.Resolve("beta", "github", "shared-user")
	if err != nil {
		t.Fatalf("Resolve beta returned error: %v", err)
	}
	if betaAccount.ID != "acct-beta-shared" {
		t.Fatalf("beta account ID = %q, want acct-beta-shared", betaAccount.ID)
	}

	if alphaAccount.ID == betaAccount.ID {
		t.Fatal("cross-tenant identities must resolve to different accounts")
	}
}

func testResolver() *Resolver {
	return NewResolver(
		[]Account{
			{ID: "acct-alpha-001", TenantID: "alpha", DisplayName: "Alice Alpha"},
			{ID: "acct-beta-001", TenantID: "beta", DisplayName: "Bob Beta"},
		},
		[]Binding{
			{TenantID: "alpha", Provider: "github", Subject: "octo-alice", AccountID: "acct-alpha-001"},
			{TenantID: "beta", Provider: "github", Subject: "octo-bob", AccountID: "acct-beta-001"},
		},
	)
}

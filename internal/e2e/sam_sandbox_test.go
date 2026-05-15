package e2e

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rajshah4/story-to-pr-target-demo/internal/app"
	"github.com/rajshah4/story-to-pr-target-demo/internal/identity"
)

func TestSAMSandboxSmoke(t *testing.T) {
	handler := app.NewHandler(app.DefaultResolver(), app.NewAuditRecorder())

	assertContains(t, handler, "/health", `"status":"ok"`)
	assertContains(t, handler, "/identity?tenant_id=alpha&provider=github&subject=octo-alice", `"id":"acct-alpha-001"`)
}

// TestSAMSandboxCrossTenantIsolation verifies that two tenants sharing the
// same provider and subject resolve to different accounts through the HTTP API.
// This is the core ADR-0019 guarantee exercised end-to-end.
func TestSAMSandboxCrossTenantIsolation(t *testing.T) {
	resolver := identity.NewResolver(
		[]identity.Account{
			{ID: "acct-alpha-001", TenantID: "alpha", DisplayName: "Alice Alpha"},
			{ID: "acct-beta-001", TenantID: "beta", DisplayName: "Bob Beta"},
		},
		[]identity.Binding{
			{TenantID: "alpha", Provider: "github", Subject: "shared-user", AccountID: "acct-alpha-001"},
			{TenantID: "beta", Provider: "github", Subject: "shared-user", AccountID: "acct-beta-001"},
		},
	)
	handler := app.NewHandler(resolver, app.NewAuditRecorder())

	// Same provider + subject, different tenants → different accounts.
	alphaBody := getJSON(t, handler, "/identity?tenant_id=alpha&provider=github&subject=shared-user")
	betaBody := getJSON(t, handler, "/identity?tenant_id=beta&provider=github&subject=shared-user")

	if alphaBody["id"] == betaBody["id"] {
		t.Fatalf("cross-tenant isolation failed: alpha id %q == beta id %q", alphaBody["id"], betaBody["id"])
	}
	if alphaBody["id"] != "acct-alpha-001" {
		t.Errorf("alpha id = %q, want %q", alphaBody["id"], "acct-alpha-001")
	}
	if betaBody["id"] != "acct-beta-001" {
		t.Errorf("beta id = %q, want %q", betaBody["id"], "acct-beta-001")
	}

	// An unbound tenant with the same subject must fail.
	req := httptest.NewRequest("GET", "/identity?tenant_id=gamma&provider=github&subject=shared-user", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("gamma lookup status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

// TestSAMSandboxBatchLookup exercises POST /identity/batch through the HTTP
// handler, proving CODE-04 batch behavior works end-to-end.
func TestSAMSandboxBatchLookup(t *testing.T) {
	handler := app.NewHandler(app.DefaultResolver(), app.NewAuditRecorder())

	body := `[
		{"tenant_id":"alpha","provider":"github","subject":"octo-alice"},
		{"tenant_id":"beta","provider":"github","subject":"octo-bob"},
		{"tenant_id":"alpha","provider":"github","subject":"no-such-user"}
	]`
	req := httptest.NewRequest("POST", "/identity/batch", strings.NewReader(body))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("batch status = %d, want %d", rec.Code, http.StatusOK)
	}

	var results []app.BatchResultItem
	if err := json.NewDecoder(rec.Body).Decode(&results); err != nil {
		t.Fatalf("decode batch response: %v", err)
	}

	if len(results) != 3 {
		t.Fatalf("results length = %d, want 3", len(results))
	}

	// First item: alpha resolves.
	if results[0].Account == nil || results[0].Account.ID != "acct-alpha-001" {
		t.Errorf("results[0] account id = %v, want acct-alpha-001", results[0].Account)
	}
	// Second item: beta resolves.
	if results[1].Account == nil || results[1].Account.ID != "acct-beta-001" {
		t.Errorf("results[1] account id = %v, want acct-beta-001", results[1].Account)
	}
	// Third item: failure, does not break the batch.
	if results[2].Account != nil {
		t.Errorf("results[2] account = %v, want nil", results[2].Account)
	}
	if results[2].Error == "" {
		t.Error("results[2] error is empty, want error message")
	}
}

func assertContains(t *testing.T, handler http.Handler, path string, want string) {
	t.Helper()

	request := httptest.NewRequest("GET", path, nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	body := response.Body.String()

	if !strings.Contains(body, want) {
		t.Fatalf("GET %s body = %s, want to contain %s", path, body, want)
	}
}

func getJSON(t *testing.T, handler http.Handler, path string) map[string]string {
	t.Helper()

	req := httptest.NewRequest("GET", path, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d, want %d; body = %s", path, rec.Code, http.StatusOK, rec.Body.String())
	}

	var result map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&result); err != nil {
		t.Fatalf("GET %s decode: %v", path, err)
	}
	return result
}

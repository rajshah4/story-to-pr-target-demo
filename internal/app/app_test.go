package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIdentitySuccessAuditEvent(t *testing.T) {
	auditor := NewAuditRecorder()
	handler := NewHandler(DefaultResolver(), auditor)

	req := httptest.NewRequest("GET", "/identity?tenant_id=alpha&provider=github&subject=octo-alice", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	events := auditor.Events()
	if len(events) != 1 {
		t.Fatalf("audit events = %d, want 1", len(events))
	}

	ev := events[0]
	if ev.TenantID != "alpha" {
		t.Errorf("TenantID = %q, want %q", ev.TenantID, "alpha")
	}
	if ev.Provider != "github" {
		t.Errorf("Provider = %q, want %q", ev.Provider, "github")
	}
	if ev.Subject != "octo-alice" {
		t.Errorf("Subject = %q, want %q", ev.Subject, "octo-alice")
	}
	if ev.Outcome != "success" {
		t.Errorf("Outcome = %q, want %q", ev.Outcome, "success")
	}
	if ev.AccountID != "acct-alpha-001" {
		t.Errorf("AccountID = %q, want %q", ev.AccountID, "acct-alpha-001")
	}
	if ev.Error != "" {
		t.Errorf("Error = %q, want empty", ev.Error)
	}
	if ev.Timestamp.IsZero() {
		t.Error("Timestamp is zero")
	}
}

func TestIdentityFailureAuditEvent(t *testing.T) {
	auditor := NewAuditRecorder()
	handler := NewHandler(DefaultResolver(), auditor)

	req := httptest.NewRequest("GET", "/identity?tenant_id=alpha&provider=github&subject=unknown-user", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}

	events := auditor.Events()
	if len(events) != 1 {
		t.Fatalf("audit events = %d, want 1", len(events))
	}

	ev := events[0]
	if ev.TenantID != "alpha" {
		t.Errorf("TenantID = %q, want %q", ev.TenantID, "alpha")
	}
	if ev.Provider != "github" {
		t.Errorf("Provider = %q, want %q", ev.Provider, "github")
	}
	if ev.Subject != "unknown-user" {
		t.Errorf("Subject = %q, want %q", ev.Subject, "unknown-user")
	}
	if ev.Outcome != "failure" {
		t.Errorf("Outcome = %q, want %q", ev.Outcome, "failure")
	}
	if ev.AccountID != "" {
		t.Errorf("AccountID = %q, want empty", ev.AccountID)
	}
	if ev.Error == "" {
		t.Error("Error is empty, want error message")
	}
	if ev.Timestamp.IsZero() {
		t.Error("Timestamp is zero")
	}
}

func TestIdentityResponseShapeUnchanged(t *testing.T) {
	auditor := NewAuditRecorder()
	handler := NewHandler(DefaultResolver(), auditor)

	req := httptest.NewRequest("GET", "/identity?tenant_id=alpha&provider=github&subject=octo-alice", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if body["id"] != "acct-alpha-001" {
		t.Errorf("id = %q, want %q", body["id"], "acct-alpha-001")
	}
	if body["tenant_id"] != "alpha" {
		t.Errorf("tenant_id = %q, want %q", body["tenant_id"], "alpha")
	}
	if body["display_name"] != "Alice Alpha" {
		t.Errorf("display_name = %q, want %q", body["display_name"], "Alice Alpha")
	}
}

func TestBatchMixedSuccessAndFailure(t *testing.T) {
	handler := NewHandler(DefaultResolver(), nil)

	body := `[
		{"tenant_id":"alpha","provider":"github","subject":"octo-alice"},
		{"tenant_id":"alpha","provider":"github","subject":"missing"},
		{"tenant_id":"beta","provider":"github","subject":"octo-bob"}
	]`
	req := httptest.NewRequest("POST", "/identity/batch", strings.NewReader(body))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var results []BatchResultItem
	if err := json.NewDecoder(rec.Body).Decode(&results); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if len(results) != 3 {
		t.Fatalf("results length = %d, want 3", len(results))
	}

	// First item: success
	if results[0].Account == nil {
		t.Fatal("results[0].Account is nil, want resolved account")
	}
	if results[0].Account.ID != "acct-alpha-001" {
		t.Errorf("results[0].Account.ID = %q, want %q", results[0].Account.ID, "acct-alpha-001")
	}
	if results[0].Error != "" {
		t.Errorf("results[0].Error = %q, want empty", results[0].Error)
	}

	// Second item: failure
	if results[1].Account != nil {
		t.Error("results[1].Account is not nil, want nil for failed lookup")
	}
	if results[1].Error == "" {
		t.Error("results[1].Error is empty, want error message")
	}

	// Third item: success
	if results[2].Account == nil {
		t.Fatal("results[2].Account is nil, want resolved account")
	}
	if results[2].Account.ID != "acct-beta-001" {
		t.Errorf("results[2].Account.ID = %q, want %q", results[2].Account.ID, "acct-beta-001")
	}
}

func TestBatchInvalidJSON(t *testing.T) {
	handler := NewHandler(DefaultResolver(), nil)

	req := httptest.NewRequest("POST", "/identity/batch", strings.NewReader(`{not json`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if body["error"] != "invalid JSON" {
		t.Errorf("error = %q, want %q", body["error"], "invalid JSON")
	}
}

func TestBatchPreservesRequestOrder(t *testing.T) {
	handler := NewHandler(DefaultResolver(), nil)

	body := `[
		{"tenant_id":"beta","provider":"github","subject":"octo-bob"},
		{"tenant_id":"alpha","provider":"github","subject":"octo-alice"}
	]`
	req := httptest.NewRequest("POST", "/identity/batch", strings.NewReader(body))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var results []BatchResultItem
	if err := json.NewDecoder(rec.Body).Decode(&results); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("results length = %d, want 2", len(results))
	}
	if results[0].Account.ID != "acct-beta-001" {
		t.Errorf("results[0].Account.ID = %q, want %q", results[0].Account.ID, "acct-beta-001")
	}
	if results[1].Account.ID != "acct-alpha-001" {
		t.Errorf("results[1].Account.ID = %q, want %q", results[1].Account.ID, "acct-alpha-001")
	}
}

func TestBatchEmptyArray(t *testing.T) {
	handler := NewHandler(DefaultResolver(), nil)

	req := httptest.NewRequest("POST", "/identity/batch", strings.NewReader(`[]`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var results []BatchResultItem
	if err := json.NewDecoder(rec.Body).Decode(&results); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if len(results) != 0 {
		t.Fatalf("results length = %d, want 0", len(results))
	}
}

func TestBatchAllFailures(t *testing.T) {
	handler := NewHandler(DefaultResolver(), nil)

	body := `[
		{"tenant_id":"alpha","provider":"github","subject":"no-one"},
		{"tenant_id":"","provider":"github","subject":"octo-alice"}
	]`
	req := httptest.NewRequest("POST", "/identity/batch", strings.NewReader(body))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var results []BatchResultItem
	if err := json.NewDecoder(rec.Body).Decode(&results); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("results length = %d, want 2", len(results))
	}
	for i, r := range results {
		if r.Account != nil {
			t.Errorf("results[%d].Account is not nil, want nil", i)
		}
		if r.Error == "" {
			t.Errorf("results[%d].Error is empty, want error message", i)
		}
	}
}

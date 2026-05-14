package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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

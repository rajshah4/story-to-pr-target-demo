package app

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/rajshah4/story-to-pr-target-demo/internal/identity"
)

const maxBatchLookupItems = 100

// AuditEvent records the outcome of a single /identity lookup request.
type AuditEvent struct {
	Timestamp time.Time `json:"timestamp"`
	TenantID  string    `json:"tenant_id"`
	Provider  string    `json:"provider"`
	Subject   string    `json:"subject"`
	Outcome   string    `json:"outcome"`
	AccountID string    `json:"account_id,omitempty"`
	Error     string    `json:"error,omitempty"`
}

// AuditRecorder stores audit events in memory. It is safe for concurrent use.
type AuditRecorder struct {
	mu     sync.Mutex
	events []AuditEvent
}

// NewAuditRecorder returns an empty, ready-to-use recorder.
func NewAuditRecorder() *AuditRecorder {
	return &AuditRecorder{}
}

// Record appends an event to the in-memory log.
func (ar *AuditRecorder) Record(event AuditEvent) {
	ar.mu.Lock()
	defer ar.mu.Unlock()
	ar.events = append(ar.events, event)
}

// Events returns a copy of the recorded events.
func (ar *AuditRecorder) Events() []AuditEvent {
	ar.mu.Lock()
	defer ar.mu.Unlock()
	out := make([]AuditEvent, len(ar.events))
	copy(out, ar.events)
	return out
}

func DefaultResolver() *identity.Resolver {
	return identity.NewResolver(
		[]identity.Account{
			{ID: "acct-alpha-001", TenantID: "alpha", DisplayName: "Alice Alpha"},
			{ID: "acct-beta-001", TenantID: "beta", DisplayName: "Bob Beta"},
		},
		[]identity.Binding{
			{TenantID: "alpha", Provider: "github", Subject: "octo-alice", AccountID: "acct-alpha-001"},
			{TenantID: "beta", Provider: "github", Subject: "octo-bob", AccountID: "acct-beta-001"},
		},
	)
}

// BatchLookupItem represents a single lookup request in a batch.
type BatchLookupItem struct {
	TenantID string `json:"tenant_id"`
	Provider string `json:"provider"`
	Subject  string `json:"subject"`
}

// BatchResultItem represents the outcome of a single lookup in a batch response.
type BatchResultItem struct {
	Account *identity.Account `json:"account,omitempty"`
	Error   string            `json:"error,omitempty"`
}

func NewHandler(resolver *identity.Resolver, auditor *AuditRecorder) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/identity/batch", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}

		var items []BatchLookupItem
		if err := json.NewDecoder(r.Body).Decode(&items); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
			return
		}
		if len(items) > maxBatchLookupItems {
			writeJSON(
				w,
				http.StatusRequestEntityTooLarge,
				map[string]string{"error": fmt.Sprintf("batch size exceeds limit of %d", maxBatchLookupItems)},
			)
			return
		}

		results := make([]BatchResultItem, len(items))
		for i, item := range items {
			account, err := resolver.Resolve(item.TenantID, item.Provider, item.Subject)
			if err != nil {
				recordAudit(auditor, item.TenantID, item.Provider, item.Subject, "failure", "", err.Error())
				results[i] = BatchResultItem{Error: err.Error()}
			} else {
				recordAudit(auditor, item.TenantID, item.Provider, item.Subject, "success", account.ID, "")
				acct := account
				results[i] = BatchResultItem{Account: &acct}
			}
		}
		writeJSON(w, http.StatusOK, results)
	})
	mux.HandleFunc("/identity", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		tenantID := query.Get("tenant_id")
		provider := query.Get("provider")
		subject := query.Get("subject")

		account, err := resolver.Resolve(tenantID, provider, subject)
		if err != nil {
			recordAudit(auditor, tenantID, provider, subject, "failure", "", err.Error())
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}

		recordAudit(auditor, tenantID, provider, subject, "success", account.ID, "")
		writeJSON(w, http.StatusOK, account)
	})
	return mux
}

func recordAudit(
	auditor *AuditRecorder,
	tenantID string,
	provider string,
	subject string,
	outcome string,
	accountID string,
	errorMessage string,
) {
	if auditor == nil {
		return
	}
	auditor.Record(AuditEvent{
		Timestamp: time.Now(),
		TenantID:  tenantID,
		Provider:  provider,
		Subject:   subject,
		Outcome:   outcome,
		AccountID: accountID,
		Error:     errorMessage,
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write response: %v", err)
	}
}

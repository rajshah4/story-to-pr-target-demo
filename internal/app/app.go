package app

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/rajshah4/story-to-pr-target-demo/internal/identity"
)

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

func NewHandler(resolver *identity.Resolver) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/identity", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		account, err := resolver.Resolve(
			query.Get("tenant_id"),
			query.Get("provider"),
			query.Get("subject"),
		)
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, account)
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write response: %v", err)
	}
}

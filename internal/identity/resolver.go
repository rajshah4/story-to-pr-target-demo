package identity

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrInvalidIdentity  = errors.New("identity must include tenant_id, provider, and subject")
	ErrIdentityNotFound = errors.New("identity not found")
)

type Account struct {
	ID          string `json:"id"`
	TenantID    string `json:"tenant_id"`
	DisplayName string `json:"display_name"`
}

type Binding struct {
	TenantID  string
	Provider  string
	Subject   string
	AccountID string
}

type Resolver struct {
	accountsByID map[string]Account
	bindings     map[string]string
}

func NewResolver(accounts []Account, bindings []Binding) *Resolver {
	accountsByID := make(map[string]Account, len(accounts))
	for _, account := range accounts {
		accountsByID[account.ID] = account
	}

	index := make(map[string]string, len(bindings))
	for _, binding := range bindings {
		index[compositeKey(binding.TenantID, binding.Provider, binding.Subject)] = binding.AccountID
	}

	return &Resolver{
		accountsByID: accountsByID,
		bindings:     index,
	}
}

func (r *Resolver) Resolve(tenantID, provider, subject string) (Account, error) {
	tenantID = strings.TrimSpace(tenantID)
	provider = strings.TrimSpace(provider)
	subject = strings.TrimSpace(subject)
	if tenantID == "" || provider == "" || subject == "" {
		return Account{}, ErrInvalidIdentity
	}

	accountID, ok := r.bindings[compositeKey(tenantID, provider, subject)]
	if !ok {
		return Account{}, fmt.Errorf("%w: %s/%s/%s", ErrIdentityNotFound, tenantID, provider, subject)
	}

	account, ok := r.accountsByID[accountID]
	if !ok {
		return Account{}, fmt.Errorf("%w: %s/%s/%s", ErrIdentityNotFound, tenantID, provider, subject)
	}
	return account, nil
}

// compositeKey builds the canonical lookup key per ADR-0019:
// tenant_id + provider (case-insensitive) + subject (exact after trim).
func compositeKey(tenantID, provider, subject string) string {
	return strings.TrimSpace(tenantID) + ":" + strings.ToLower(strings.TrimSpace(provider)) + ":" + strings.TrimSpace(subject)
}

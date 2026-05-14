package e2e

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rajshah4/story-to-pr-target-demo/internal/app"
)

func TestSAMSandboxSmoke(t *testing.T) {
	handler := app.NewHandler(app.DefaultResolver(), app.NewAuditRecorder())

	assertContains(t, handler, "/health", `"status":"ok"`)
	assertContains(t, handler, "/identity?tenant_id=alpha&provider=github&subject=octo-alice", `"id":"acct-alpha-001"`)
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

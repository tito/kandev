package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func instanceAuthStatus(t *testing.T, source InstanceCredentialSource, staticToken, header string) int {
	t.Helper()
	s := &Server{credentialSource: source}
	r := gin.New()
	r.Use(s.instanceAuth(staticToken, "/health"))
	r.GET("/api/v1/workspace/tree", func(c *gin.Context) { c.Status(http.StatusOK) })
	req := httptest.NewRequest(http.MethodGet, "/api/v1/workspace/tree", nil)
	if header != "" {
		req.Header.Set("Authorization", header)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code
}

func TestInstanceAuth_EmptyControlCredentialDisablesAuth(t *testing.T) {
	if got := instanceAuthStatus(t, newCredentialState(""), "", ""); got != http.StatusOK {
		t.Fatalf("status = %d, want 200 when the control server has no credential", got)
	}
}

func TestInstanceAuth_EmptyControlCredentialFallsBackToStaticToken(t *testing.T) {
	if got := instanceAuthStatus(t, newCredentialState(""), "static", ""); got != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 without a header", got)
	}
	if got := instanceAuthStatus(t, newCredentialState(""), "static", "Bearer static"); got != http.StatusOK {
		t.Fatalf("status = %d, want 200 with the static token", got)
	}
}

func TestInstanceAuth_ControlCredentialStillEnforced(t *testing.T) {
	source := newCredentialState("secret")
	if got := instanceAuthStatus(t, source, "", ""); got != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 without a header", got)
	}
	if got := instanceAuthStatus(t, source, "", "Bearer secret"); got != http.StatusOK {
		t.Fatalf("status = %d, want 200 with the control credential", got)
	}
}

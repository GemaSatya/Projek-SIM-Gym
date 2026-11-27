package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
)

type roleTestAuthenticator struct {
	user  models.Pengguna
	valid bool
}

func (a roleTestAuthenticator) Authenticate(string) (models.Pengguna, bool) {
	return a.user, a.valid
}

func TestRequireRoleRejectsUnauthenticatedRequest(t *testing.T) {
	handler := RequireRole(roleTestAuthenticator{}, "pemilik", http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("unauthenticated request reached protected handler")
	}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/owner", nil))

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
}

func TestRequireRoleRejectsOtherRole(t *testing.T) {
	auth := roleTestAuthenticator{
		user:  models.Pengguna{ID: 1, Peran: "petugas"},
		valid: true,
	}
	handler := RequireRole(auth, "pemilik", http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("petugas reached owner-only handler")
	}))
	request := httptest.NewRequest(http.MethodGet, "/api/owner", nil)
	request.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "test-session"})
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusForbidden)
	}
}

func TestRequireRoleAllowsMatchingRole(t *testing.T) {
	auth := roleTestAuthenticator{
		user:  models.Pengguna{ID: 2, Peran: "pemilik"},
		valid: true,
	}
	handler := RequireRole(auth, "pemilik", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	request := httptest.NewRequest(http.MethodGet, "/api/owner", nil)
	request.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "test-session"})
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
}

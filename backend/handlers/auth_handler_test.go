package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/GemaSatya/ProjectSimGym/backend/middleware"
	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/services"
	"golang.org/x/crypto/bcrypt"
)

type handlerUserRepository struct {
	user models.Pengguna
}

func (r handlerUserRepository) GetPenggunaByUsername(context.Context, string) (models.Pengguna, error) {
	return r.user, nil
}

func TestLoginReturnsSafeUserAndHttpOnlyCookie(t *testing.T) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("password-test"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	auth := services.NewAuthService(handlerUserRepository{
		user: models.Pengguna{
			ID:           4,
			Nama:         "Petugas",
			Username:     "petugas",
			PasswordHash: string(passwordHash),
			Peran:        "petugas",
			Status:       "aktif",
		},
	})
	handler := NewAuthHandler(auth, false)
	request := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(
		`{"username":"petugas","password":"password-test"}`,
	))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	handler.Login(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	cookie := response.Result().Cookies()
	if len(cookie) != 1 || cookie[0].Name != middleware.SessionCookieName || !cookie[0].HttpOnly {
		t.Fatalf("expected HttpOnly session cookie, got %#v", cookie)
	}

	var body struct {
		User publicUser `json:"user"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.User.ID != 4 || body.User.Peran != "petugas" {
		t.Fatalf("unexpected public user: %+v", body.User)
	}
	if strings.Contains(response.Body.String(), "password_hash") || strings.Contains(response.Body.String(), string(passwordHash)) {
		t.Fatal("login response exposed password hash")
	}
}

func TestSessionEndpointRequiresAuthentication(t *testing.T) {
	auth := services.NewAuthService(handlerUserRepository{})
	handler := NewAuthHandler(auth, false)
	protected := middleware.RequireAuth(auth, http.HandlerFunc(handler.Session))

	request := httptest.NewRequest(http.MethodGet, "/api/session", nil)
	response := httptest.NewRecorder()
	protected.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
}

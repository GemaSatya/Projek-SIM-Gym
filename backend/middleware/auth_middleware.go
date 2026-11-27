package middleware

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
)

const SessionCookieName = "sim_session"

type Authenticator interface {
	Authenticate(string) (models.Pengguna, bool)
}

type userContextKey struct{}

func RequireAuth(auth Authenticator, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(SessionCookieName)
		if err != nil {
			writeUnauthorized(w)
			return
		}

		user, ok := auth.Authenticate(cookie.Value)
		if !ok {
			writeUnauthorized(w)
			return
		}
		ctx := context.WithValue(r.Context(), userContextKey{}, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func RequireRole(auth Authenticator, requiredRole string, next http.Handler) http.Handler {
	return RequireAuth(auth, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := UserFromContext(r.Context())
		if !ok || user.Peran != requiredRole {
			writeForbidden(w)
			return
		}
		next.ServeHTTP(w, r)
	}))
}

func UserFromContext(ctx context.Context) (models.Pengguna, bool) {
	user, ok := ctx.Value(userContextKey{}).(models.Pengguna)
	return user, ok
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"message": "Silakan login untuk melanjutkan.",
	})
}

func writeForbidden(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusForbidden)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"message": "Anda tidak memiliki akses ke fitur ini.",
	})
}

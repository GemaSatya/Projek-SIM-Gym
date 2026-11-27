package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/GemaSatya/ProjectSimGym/backend/middleware"
	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/services"
)

type AuthHandler struct {
	auth         *services.AuthService
	secureCookie bool
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type publicUser struct {
	ID       int64  `json:"id_pengguna"`
	Nama     string `json:"nama"`
	Username string `json:"username"`
	Peran    string `json:"peran"`
}

func NewAuthHandler(auth *services.AuthService, secureCookie bool) *AuthHandler {
	return &AuthHandler{auth: auth, secureCookie: secureCookie}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var request loginRequest
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Format permintaan login tidak valid.",
		})
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Permintaan login harus berisi satu objek JSON.",
		})
		return
	}

	user, token, err := h.auth.Login(r.Context(), request.Username, request.Password)
	if errors.Is(err, services.ErrInvalidCredentials) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "Username atau kata sandi tidak valid.",
		})
		return
	}
	if err != nil {
		log.Printf("proses login gagal: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Terjadi kesalahan saat memproses login.",
		})
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(services.SessionDuration),
		MaxAge:   int(services.SessionDuration.Seconds()),
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Login berhasil.",
		"user":    toPublicUser(user),
	})
}

func (h *AuthHandler) Session(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "Silakan login untuk melanjutkan.",
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user": toPublicUser(user),
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(middleware.SessionCookieName); err == nil {
		h.auth.Logout(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
	})
	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Logout berhasil.",
	})
}

func toPublicUser(user models.Pengguna) publicUser {
	return publicUser{
		ID:       user.ID,
		Nama:     user.Nama,
		Username: user.Username,
		Peran:    user.Peran,
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("gagal mengirim response JSON: %v", err)
	}
}

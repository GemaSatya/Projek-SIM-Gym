package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/services"
)

type penggunaManagementService interface {
	List(context.Context) ([]models.Pengguna, error)
	Create(context.Context, models.PenggunaCreateRequest) (models.Pengguna, error)
	Update(context.Context, int64, models.PenggunaUpdateRequest) (models.Pengguna, error)
}

type userSessionInvalidator interface {
	InvalidateUserSessions(int64)
}

type PenggunaHandler struct {
	service     penggunaManagementService
	invalidator userSessionInvalidator
}

func NewPenggunaHandler(service penggunaManagementService, invalidator userSessionInvalidator) *PenggunaHandler {
	return &PenggunaHandler{service: service, invalidator: invalidator}
}

func (h *PenggunaHandler) List(w http.ResponseWriter, r *http.Request) {
	pengguna, err := h.service.List(r.Context())
	if err != nil {
		log.Printf("gagal mengambil daftar pengguna: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Gagal mengambil daftar pengguna."})
		return
	}
	writeJSON(w, http.StatusOK, pengguna)
}

func (h *PenggunaHandler) Create(w http.ResponseWriter, r *http.Request) {
	var request models.PenggunaCreateRequest
	if !decodeManagementJSON(w, r, &request) {
		return
	}
	pengguna, err := h.service.Create(r.Context(), request)
	switch {
	case errors.Is(err, services.ErrPenggunaTidakValid):
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Data pengguna tidak valid. Kata sandi harus 8–72 byte."})
		return
	case errors.Is(err, services.ErrUsernameSudahDigunakan):
		writeJSON(w, http.StatusConflict, map[string]string{"message": "Username sudah digunakan."})
		return
	case err != nil:
		log.Printf("gagal membuat pengguna: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Pengguna gagal dibuat."})
		return
	}
	writeJSON(w, http.StatusCreated, pengguna)
}

func (h *PenggunaHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseManagementID(w, r)
	if !ok {
		return
	}
	var request models.PenggunaUpdateRequest
	if !decodeManagementJSON(w, r, &request) {
		return
	}
	pengguna, err := h.service.Update(r.Context(), id, request)
	switch {
	case errors.Is(err, services.ErrPenggunaTidakValid):
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Data pengguna tidak valid. Kata sandi baru harus 8–72 byte."})
		return
	case errors.Is(err, services.ErrUsernameSudahDigunakan):
		writeJSON(w, http.StatusConflict, map[string]string{"message": "Username sudah digunakan."})
		return
	case errors.Is(err, services.ErrPenggunaTidakAda):
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "Pengguna tidak ditemukan."})
		return
	case errors.Is(err, services.ErrPemilikAktifTerakhir):
		writeJSON(w, http.StatusConflict, map[string]string{"message": "Pemilik aktif terakhir tidak dapat dinonaktifkan atau diubah perannya."})
		return
	case err != nil:
		log.Printf("gagal memperbarui pengguna %d: %v", id, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Pengguna gagal diperbarui."})
		return
	}
	if h.invalidator != nil {
		h.invalidator.InvalidateUserSessions(id)
	}
	writeJSON(w, http.StatusOK, pengguna)
}

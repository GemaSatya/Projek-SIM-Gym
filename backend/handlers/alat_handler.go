package handlers

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/services"
)

type alatService interface {
	ListAktif(context.Context) ([]models.Alat, error)
	ListSemua(context.Context) ([]models.Alat, error)
	Create(context.Context, models.Alat) (models.Alat, error)
	Update(context.Context, int64, models.Alat) (models.Alat, error)
}

type AlatHandler struct {
	service alatService
}

func NewAlatHandler(service alatService) *AlatHandler {
	return &AlatHandler{service: service}
}

func (h *AlatHandler) ListAktif(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.ListAktif(r.Context())
	if err != nil {
		log.Printf("gagal mengambil panduan alat aktif: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Gagal mengambil daftar panduan alat."})
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *AlatHandler) ListSemua(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.ListSemua(r.Context())
	if err != nil {
		log.Printf("gagal mengambil seluruh panduan alat: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Gagal mengambil daftar panduan alat."})
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *AlatHandler) Create(w http.ResponseWriter, r *http.Request) {
	var request models.Alat
	if !decodeManagementJSON(w, r, &request) {
		return
	}
	result, err := h.service.Create(r.Context(), request)
	if errors.Is(err, services.ErrAlatTidakValid) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Data panduan alat tidak valid."})
		return
	}
	if err != nil {
		log.Printf("gagal menyimpan panduan alat: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Panduan alat gagal disimpan."})
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *AlatHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseManagementID(w, r)
	if !ok {
		return
	}
	var request models.Alat
	if !decodeManagementJSON(w, r, &request) {
		return
	}
	result, err := h.service.Update(r.Context(), id, request)
	switch {
	case errors.Is(err, services.ErrAlatTidakValid):
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Data panduan alat tidak valid."})
		return
	case errors.Is(err, services.ErrAlatTidakAda), errors.Is(err, sql.ErrNoRows):
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "Panduan alat tidak ditemukan."})
		return
	case err != nil:
		log.Printf("gagal memperbarui panduan alat %d: %v", id, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Panduan alat gagal diperbarui."})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

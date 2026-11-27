package handlers

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"

	"github.com/GemaSatya/ProjectSimGym/backend/middleware"
	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/services"
)

type pelanggaranService interface {
	List(context.Context) ([]models.Pelanggaran, error)
	Create(context.Context, int64, models.PelanggaranRequest) (models.Pelanggaran, error)
}

type PelanggaranHandler struct {
	service pelanggaranService
}

func NewPelanggaranHandler(service pelanggaranService) *PelanggaranHandler {
	return &PelanggaranHandler{service: service}
}

func (h *PelanggaranHandler) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.List(r.Context())
	if err != nil {
		log.Printf("gagal mengambil riwayat pelanggaran: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Gagal mengambil riwayat pelanggaran."})
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *PelanggaranHandler) Create(w http.ResponseWriter, r *http.Request) {
	var request models.PelanggaranRequest
	if !decodeManagementJSON(w, r, &request) {
		return
	}
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Silakan login untuk melanjutkan."})
		return
	}
	result, err := h.service.Create(r.Context(), user.ID, request)
	switch {
	case errors.Is(err, services.ErrPelanggaranTidakValid):
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Anggota, peraturan, atau catatan pelanggaran tidak valid."})
		return
	case errors.Is(err, services.ErrAturanTidakAktif):
		writeJSON(w, http.StatusConflict, map[string]string{"message": "Peraturan yang dipilih sudah tidak aktif."})
		return
	case errors.Is(err, sql.ErrNoRows):
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "Anggota atau peraturan tidak ditemukan."})
		return
	case err != nil:
		log.Printf("gagal mencatat pelanggaran anggota %d: %v", request.IDAnggota, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Pelanggaran gagal disimpan."})
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/services"
)

type pengaturanService interface {
	GetManagement(context.Context) (models.PengaturanManajemen, error)
	Update(context.Context, models.PengaturanUpdateRequest) (models.PengaturanManajemen, error)
}

type PengaturanHandler struct {
	service pengaturanService
}

func NewPengaturanHandler(service pengaturanService) *PengaturanHandler {
	return &PengaturanHandler{service: service}
}

func (h *PengaturanHandler) Get(w http.ResponseWriter, r *http.Request) {
	pengaturan, err := h.service.GetManagement(r.Context())
	if err != nil {
		log.Printf("gagal mengambil pengaturan manajemen: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Gagal mengambil pengaturan manajemen."})
		return
	}
	writeJSON(w, http.StatusOK, pengaturan)
}

func (h *PengaturanHandler) Update(w http.ResponseWriter, r *http.Request) {
	var request models.PengaturanUpdateRequest
	if !decodeManagementJSON(w, r, &request) {
		return
	}
	pengaturan, err := h.service.Update(r.Context(), request)
	if errors.Is(err, services.ErrPengaturanTidakValid) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Harga tidak valid dan minimal satu metode pembayaran harus aktif."})
		return
	}
	if err != nil {
		log.Printf("gagal menyimpan pengaturan manajemen: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Pengaturan gagal disimpan."})
		return
	}
	writeJSON(w, http.StatusOK, pengaturan)
}

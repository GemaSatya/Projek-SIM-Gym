package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/services"
)

type laporanService interface {
	GetReport(context.Context, string) (models.LaporanResponse, error)
}

type LaporanHandler struct {
	service laporanService
}

func NewLaporanHandler(service laporanService) *LaporanHandler {
	return &LaporanHandler{service: service}
}

func (h *LaporanHandler) Get(w http.ResponseWriter, r *http.Request) {
	report, err := h.service.GetReport(r.Context(), r.URL.Query().Get("bulan"))
	if errors.Is(err, services.ErrBulanTidakValid) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Format bulan harus YYYY-MM."})
		return
	}
	if err != nil {
		log.Printf("gagal mengambil laporan dasbor: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Gagal mengambil laporan."})
		return
	}
	writeJSON(w, http.StatusOK, report)
}

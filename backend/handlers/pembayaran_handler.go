package handlers

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
)

type pembayaranService interface {
	ListPembayaran(context.Context) ([]models.PembayaranDetail, error)
	GetPembayaran(context.Context, int64) (models.PembayaranDetail, error)
}

type PembayaranHandler struct {
	service pembayaranService
}

func NewPembayaranHandler(service pembayaranService) *PembayaranHandler {
	return &PembayaranHandler{service: service}
}

func (h *PembayaranHandler) List(w http.ResponseWriter, r *http.Request) {
	pembayaran, err := h.service.ListPembayaran(r.Context())
	if err != nil {
		log.Printf("gagal mengambil riwayat pembayaran: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Gagal mengambil riwayat pembayaran.",
		})
		return
	}
	writeJSON(w, http.StatusOK, pembayaran)
}

func (h *PembayaranHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "ID pembayaran tidak valid.",
		})
		return
	}

	pembayaran, err := h.service.GetPembayaran(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"message": "Pembayaran tidak ditemukan.",
		})
		return
	}
	if err != nil {
		log.Printf("gagal mengambil detail pembayaran %d: %v", id, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Gagal mengambil detail pembayaran.",
		})
		return
	}
	writeJSON(w, http.StatusOK, pembayaran)
}

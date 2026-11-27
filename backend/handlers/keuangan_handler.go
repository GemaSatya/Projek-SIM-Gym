package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/GemaSatya/ProjectSimGym/backend/middleware"
	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/services"
)

type keuanganService interface {
	ListByMonth(context.Context, string) (models.KeuanganResponse, error)
	CreateManual(context.Context, int64, models.TransaksiKeuanganRequest) (models.TransaksiKeuangan, error)
}

type KeuanganHandler struct {
	service keuanganService
}

func NewKeuanganHandler(service keuanganService) *KeuanganHandler {
	return &KeuanganHandler{service: service}
}

func (h *KeuanganHandler) List(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListByMonth(r.Context(), r.URL.Query().Get("bulan"))
	if errors.Is(err, services.ErrBulanTidakValid) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Format bulan harus YYYY-MM."})
		return
	}
	if err != nil {
		log.Printf("gagal mengambil buku keuangan: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Gagal mengambil data keuangan."})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *KeuanganHandler) CreateManual(w http.ResponseWriter, r *http.Request) {
	var request models.TransaksiKeuanganRequest
	if !decodeManagementJSON(w, r, &request) {
		return
	}
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Silakan login untuk melanjutkan."})
		return
	}
	transaction, err := h.service.CreateManual(r.Context(), user.ID, request)
	if errors.Is(err, services.ErrKeuanganTidakValid) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Jenis, kategori, jumlah, tanggal, atau keterangan transaksi tidak valid."})
		return
	}
	if err != nil {
		log.Printf("gagal menyimpan transaksi keuangan manual: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Transaksi manual gagal disimpan."})
		return
	}
	writeJSON(w, http.StatusCreated, transaction)
}

package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/GemaSatya/ProjectSimGym/backend/middleware"
	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/services"
)

type perpanjanganService interface {
	Perpanjang(context.Context, int64, int64, models.PerpanjanganRequest) (models.PerpanjanganResult, error)
}

type PerpanjanganHandler struct {
	service perpanjanganService
}

func NewPerpanjanganHandler(service perpanjanganService) *PerpanjanganHandler {
	return &PerpanjanganHandler{service: service}
}

func (h *PerpanjanganHandler) Perpanjang(w http.ResponseWriter, r *http.Request) {
	idAnggota, ok := parseAnggotaID(w, r)
	if !ok {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var request models.PerpanjanganRequest
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Format data perpanjangan tidak valid.",
		})
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Permintaan perpanjangan harus berisi satu objek JSON.",
		})
		return
	}

	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "Silakan login untuk melanjutkan.",
		})
		return
	}

	result, err := h.service.Perpanjang(r.Context(), idAnggota, user.ID, request)
	switch {
	case errors.Is(err, services.ErrPendaftaranTidakValid):
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Paket dan metode pembayaran harus valid.",
		})
		return
	case errors.Is(err, services.ErrPaketTidakTersedia):
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Paket yang dipilih tidak tersedia.",
		})
		return
	case errors.Is(err, services.ErrPromosiTidakTersedia):
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Promosi yang dipilih sudah tidak tersedia.",
		})
		return
	case errors.Is(err, services.ErrMetodeTidakTersedia):
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Metode pembayaran yang dipilih tidak aktif.",
		})
		return
	case errors.Is(err, services.ErrBelumAdaKeanggotaan):
		writeJSON(w, http.StatusConflict, map[string]string{
			"message": "Anggota belum memiliki keanggotaan yang dapat diperpanjang.",
		})
		return
	case errors.Is(err, sql.ErrNoRows):
		writeJSON(w, http.StatusNotFound, map[string]string{
			"message": "Anggota tidak ditemukan.",
		})
		return
	case err != nil:
		log.Printf("gagal menyelesaikan perpanjangan anggota %d: %v", idAnggota, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Perpanjangan gagal disimpan. Tidak ada perubahan yang diterapkan.",
		})
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/GemaSatya/ProjectSimGym/backend/middleware"
	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/services"
)

type pendaftaranService interface {
	ListPaketAktif(context.Context) ([]models.Paket, error)
	ListPromosiAktif(context.Context) ([]models.Promosi, error)
	GetPengaturan(context.Context) (map[string]string, error)
	Daftarkan(context.Context, int64, models.PendaftaranRequest) (models.PendaftaranResult, error)
}

type PendaftaranHandler struct {
	service pendaftaranService
}

func NewPendaftaranHandler(service pendaftaranService) *PendaftaranHandler {
	return &PendaftaranHandler{service: service}
}

func (h *PendaftaranHandler) ListPaket(w http.ResponseWriter, r *http.Request) {
	paket, err := h.service.ListPaketAktif(r.Context())
	if err != nil {
		log.Printf("gagal mengambil paket aktif: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Gagal mengambil daftar paket.",
		})
		return
	}
	writeJSON(w, http.StatusOK, paket)
}

func (h *PendaftaranHandler) ListPromosi(w http.ResponseWriter, r *http.Request) {
	promosi, err := h.service.ListPromosiAktif(r.Context())
	if err != nil {
		log.Printf("gagal mengambil promosi aktif: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Gagal mengambil daftar promosi.",
		})
		return
	}
	writeJSON(w, http.StatusOK, promosi)
}

func (h *PendaftaranHandler) GetPengaturan(w http.ResponseWriter, r *http.Request) {
	pengaturan, err := h.service.GetPengaturan(r.Context())
	if err != nil {
		log.Printf("gagal mengambil pengaturan: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Gagal mengambil pengaturan.",
		})
		return
	}
	writeJSON(w, http.StatusOK, pengaturan)
}

func (h *PendaftaranHandler) Daftarkan(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var request models.PendaftaranRequest
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Format data pendaftaran tidak valid.",
		})
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Permintaan pendaftaran harus berisi satu objek JSON.",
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

	result, err := h.service.Daftarkan(r.Context(), user.ID, request)
	switch {
	case errors.Is(err, services.ErrPendaftaranTidakValid):
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Nama, nomor telepon, paket, tanggal mulai, atau metode pembayaran tidak valid.",
		})
		return
	case errors.Is(err, services.ErrTeleponSudahTerdaftar):
		writeJSON(w, http.StatusConflict, map[string]string{
			"message": "Nomor telepon sudah terdaftar.",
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
	case err != nil:
		log.Printf("gagal menyelesaikan pendaftaran anggota: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Pendaftaran gagal disimpan. Tidak ada perubahan yang diterapkan.",
		})
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

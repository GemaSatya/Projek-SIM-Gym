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

type pembayaranHarianService interface {
	BayarHarian(context.Context, int64, int64, models.PembayaranHarianRequest) (models.PembayaranHarianResult, error)
	DaftarHarian(context.Context, int64, models.PendaftaranHarianRequest) (models.PembayaranHarianResult, error)
}

type PembayaranHarianHandler struct {
	service pembayaranHarianService
}

func NewPembayaranHarianHandler(service pembayaranHarianService) *PembayaranHarianHandler {
	return &PembayaranHarianHandler{service: service}
}

func (h *PembayaranHarianHandler) Bayar(w http.ResponseWriter, r *http.Request) {
	idAnggota, ok := parseAnggotaID(w, r)
	if !ok {
		return
	}

	var request models.PembayaranHarianRequest
	if !decodeHarianRequest(w, r, &request) {
		return
	}

	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "Silakan login untuk melanjutkan.",
		})
		return
	}

	result, err := h.service.BayarHarian(r.Context(), idAnggota, user.ID, request)
	switch {
	case errors.Is(err, services.ErrPendaftaranTidakValid):
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Metode pembayaran tidak valid.",
		})
		return
	case errors.Is(err, services.ErrMetodeTidakTersedia):
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Metode pembayaran yang dipilih tidak aktif.",
		})
		return
	case errors.Is(err, services.ErrAnggotaMasihAktif):
		writeJSON(w, http.StatusConflict, map[string]string{
			"message": "Pembayaran harian hanya tersedia bagi anggota yang masa aktifnya berakhir atau belum memiliki keanggotaan.",
		})
		return
	case errors.Is(err, sql.ErrNoRows):
		writeJSON(w, http.StatusNotFound, map[string]string{
			"message": "Anggota tidak ditemukan.",
		})
		return
	case err != nil:
		log.Printf("gagal mencatat pembayaran harian anggota %d: %v", idAnggota, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Pembayaran harian gagal disimpan. Tidak ada perubahan yang diterapkan.",
		})
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *PembayaranHarianHandler) Daftar(w http.ResponseWriter, r *http.Request) {
	var request models.PendaftaranHarianRequest
	if !decodeHarianRequest(w, r, &request) {
		return
	}

	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "Silakan login untuk melanjutkan.",
		})
		return
	}

	result, err := h.service.DaftarHarian(r.Context(), user.ID, request)
	switch {
	case errors.Is(err, services.ErrPendaftaranTidakValid):
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Nama, nomor telepon, atau metode pembayaran tidak valid.",
		})
		return
	case errors.Is(err, services.ErrMetodeTidakTersedia):
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Metode pembayaran yang dipilih tidak aktif.",
		})
		return
	case errors.Is(err, services.ErrAnggotaMasihAktif):
		writeJSON(w, http.StatusConflict, map[string]string{
			"message": "Pengunjung ini masih memiliki keanggotaan aktif.",
		})
		return
	case err != nil:
		log.Printf("gagal mencatat pengunjung harian: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Kunjungan harian gagal disimpan. Tidak ada perubahan yang diterapkan.",
		})
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func decodeHarianRequest(w http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Format data pembayaran harian tidak valid.",
		})
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Permintaan harus berisi satu objek JSON.",
		})
		return false
	}
	return true
}

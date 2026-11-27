package handlers

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/GemaSatya/ProjectSimGym/backend/middleware"
	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/services"
)

type anggotaService interface {
	List(context.Context, string, string) ([]models.AnggotaListItem, error)
	GetByID(context.Context, int64) (models.AnggotaDetail, error)
	GetStatus(context.Context, int64) (models.AnggotaStatus, error)
	CatatKunjungan(context.Context, int64, int64) (int64, error)
}

type AnggotaHandler struct {
	service anggotaService
}

func NewAnggotaHandler(service anggotaService) *AnggotaHandler {
	return &AnggotaHandler{service: service}
}

func (h *AnggotaHandler) List(w http.ResponseWriter, r *http.Request) {
	anggota, err := h.service.List(r.Context(), r.URL.Query().Get("search"), r.URL.Query().Get("status"))
	if errors.Is(err, services.ErrInvalidAnggotaStatus) {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "Filter status anggota tidak valid.",
		})
		return
	}
	if err != nil {
		log.Printf("gagal mengambil daftar anggota: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Gagal mengambil daftar anggota.",
		})
		return
	}
	writeJSON(w, http.StatusOK, anggota)
}

func (h *AnggotaHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, ok := parseAnggotaID(w, r)
	if !ok {
		return
	}

	anggota, err := h.service.GetByID(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"message": "Anggota tidak ditemukan.",
		})
		return
	}
	if err != nil {
		log.Printf("gagal mengambil detail anggota %d: %v", id, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Gagal mengambil detail anggota.",
		})
		return
	}
	writeJSON(w, http.StatusOK, anggota)
}

func (h *AnggotaHandler) GetStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := parseAnggotaID(w, r)
	if !ok {
		return
	}

	status, err := h.service.GetStatus(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"message": "Anggota tidak ditemukan.",
		})
		return
	}
	if err != nil {
		log.Printf("gagal mengambil status anggota %d: %v", id, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Gagal mengambil status anggota.",
		})
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (h *AnggotaHandler) CatatKunjungan(w http.ResponseWriter, r *http.Request) {
	idAnggota, ok := parseAnggotaID(w, r)
	if !ok {
		return
	}
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "Silakan login untuk melanjutkan.",
		})
		return
	}

	idKunjungan, err := h.service.CatatKunjungan(r.Context(), idAnggota, user.ID)
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"message": "Anggota tidak ditemukan.",
		})
		return
	}
	if errors.Is(err, services.ErrAnggotaTidakAktif) {
		writeJSON(w, http.StatusConflict, map[string]string{
			"message": "Kunjungan hanya dapat dicatat untuk anggota dengan keanggotaan aktif.",
		})
		return
	}
	if err != nil {
		log.Printf("gagal mencatat kunjungan anggota %d: %v", idAnggota, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Gagal mencatat kunjungan.",
		})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"message":            "Kunjungan berhasil dicatat.",
		"id_kunjungan":       idKunjungan,
		"id_anggota":         idAnggota,
		"status_saat_datang": "aktif",
	})
}

func parseAnggotaID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "ID anggota tidak valid.",
		})
		return 0, false
	}
	return id, true
}

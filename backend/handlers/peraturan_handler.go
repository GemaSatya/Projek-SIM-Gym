package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/services"
)

type peraturanService interface {
	ListAktif(context.Context) ([]models.Peraturan, error)
	ListSemua(context.Context) ([]models.Peraturan, error)
	Create(context.Context, models.Peraturan) (models.Peraturan, error)
	Update(context.Context, int64, models.Peraturan) (models.Peraturan, error)
}

type PeraturanHandler struct {
	service peraturanService
}

func NewPeraturanHandler(service peraturanService) *PeraturanHandler {
	return &PeraturanHandler{service: service}
}

func (h *PeraturanHandler) ListAktif(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.ListAktif(r.Context())
	if err != nil {
		log.Printf("gagal mengambil peraturan aktif: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Gagal mengambil daftar peraturan."})
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *PeraturanHandler) ListSemua(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.ListSemua(r.Context())
	if err != nil {
		log.Printf("gagal mengambil seluruh peraturan: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Gagal mengambil daftar peraturan."})
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *PeraturanHandler) Create(w http.ResponseWriter, r *http.Request) {
	var request models.Peraturan
	if !decodeManagementJSON(w, r, &request) {
		return
	}
	result, err := h.service.Create(r.Context(), request)
	if errors.Is(err, services.ErrPeraturanTidakValid) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Isi atau status peraturan tidak valid."})
		return
	}
	if err != nil {
		log.Printf("gagal menyimpan peraturan: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Peraturan gagal disimpan."})
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *PeraturanHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseManagementID(w, r)
	if !ok {
		return
	}
	var request models.Peraturan
	if !decodeManagementJSON(w, r, &request) {
		return
	}
	result, err := h.service.Update(r.Context(), id, request)
	switch {
	case errors.Is(err, services.ErrPeraturanTidakValid):
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Isi atau status peraturan tidak valid."})
		return
	case errors.Is(err, services.ErrPeraturanTidakAda), errors.Is(err, sql.ErrNoRows):
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "Peraturan tidak ditemukan."})
		return
	case errors.Is(err, services.ErrPeraturanUtama):
		writeJSON(w, http.StatusConflict, map[string]string{"message": "Peraturan larangan memakai sandal di gym harus tetap aktif dan tidak boleh dihapus."})
		return
	case err != nil:
		log.Printf("gagal memperbarui peraturan %d: %v", id, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Peraturan gagal diperbarui."})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func parseManagementID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "ID tidak valid."})
		return 0, false
	}
	return id, true
}

func decodeManagementJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Format data tidak valid."})
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Permintaan harus berisi satu objek JSON."})
		return false
	}
	return true
}

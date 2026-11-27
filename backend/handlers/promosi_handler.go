package handlers

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/services"
)

type promosiService interface {
	ListSemua(context.Context) ([]models.Promosi, error)
	Create(context.Context, models.PromosiRequest) (models.Promosi, error)
	Update(context.Context, int64, models.PromosiRequest) (models.Promosi, error)
}

type PromosiHandler struct {
	service promosiService
}

func NewPromosiHandler(service promosiService) *PromosiHandler {
	return &PromosiHandler{service: service}
}

func (h *PromosiHandler) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.ListSemua(r.Context())
	if err != nil {
		log.Printf("gagal mengambil daftar promosi: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Gagal mengambil daftar promosi."})
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *PromosiHandler) Create(w http.ResponseWriter, r *http.Request) {
	var request models.PromosiRequest
	if !decodeManagementJSON(w, r, &request) {
		return
	}
	promotion, err := h.service.Create(r.Context(), request)
	if errors.Is(err, services.ErrPromosiTidakValid) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Nama, tanggal, atau status promosi tidak valid."})
		return
	}
	if err != nil {
		log.Printf("gagal menyimpan promosi: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Promosi gagal disimpan."})
		return
	}
	writeJSON(w, http.StatusCreated, promotion)
}

func (h *PromosiHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseManagementID(w, r)
	if !ok {
		return
	}
	var request models.PromosiRequest
	if !decodeManagementJSON(w, r, &request) {
		return
	}
	promotion, err := h.service.Update(r.Context(), id, request)
	switch {
	case errors.Is(err, services.ErrPromosiTidakValid):
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Nama, tanggal, atau status promosi tidak valid."})
		return
	case errors.Is(err, services.ErrPromosiTidakAda), errors.Is(err, sql.ErrNoRows):
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "Promosi tidak ditemukan."})
		return
	case err != nil:
		log.Printf("gagal memperbarui promosi %d: %v", id, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Promosi gagal diperbarui."})
		return
	}
	writeJSON(w, http.StatusOK, promotion)
}

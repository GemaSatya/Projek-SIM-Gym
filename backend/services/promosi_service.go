package services

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/repositories"
)

var (
	ErrPromosiTidakValid = errors.New("data promosi tidak valid")
	ErrPromosiTidakAda   = errors.New("promosi tidak ditemukan")
)

type PromosiService struct {
	repository *repositories.Repository
}

func NewPromosiService(repository *repositories.Repository) *PromosiService {
	return &PromosiService{repository: repository}
}

func (s *PromosiService) ListSemua(ctx context.Context) ([]models.Promosi, error) {
	promotions, err := s.repository.ListPromosi(ctx)
	if err != nil {
		return nil, err
	}
	for i := range promotions {
		promotions[i].Potongan = formatMoneyCents(promotionDiscountCents)
	}
	return promotions, nil
}

func (s *PromosiService) Create(ctx context.Context, request models.PromosiRequest) (models.Promosi, error) {
	promotion, err := normalizePromosi(request)
	if err != nil {
		return models.Promosi{}, err
	}
	if promotion.Status == "" {
		promotion.Status = "aktif"
	}
	promotion.Potongan = formatMoneyCents(promotionDiscountCents)
	if err := s.repository.CreatePromosi(ctx, &promotion); err != nil {
		return models.Promosi{}, err
	}
	return promotion, nil
}

func (s *PromosiService) Update(ctx context.Context, id int64, request models.PromosiRequest) (models.Promosi, error) {
	if id < 1 {
		return models.Promosi{}, ErrPromosiTidakValid
	}
	current, err := s.repository.GetPromosiByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Promosi{}, ErrPromosiTidakAda
	}
	if err != nil {
		return models.Promosi{}, err
	}
	promotion, err := normalizePromosi(request)
	if err != nil {
		return models.Promosi{}, err
	}
	if promotion.Status == "" {
		promotion.Status = current.Status
	}
	promotion.ID = id
	promotion.Potongan = formatMoneyCents(promotionDiscountCents)
	if err := s.repository.UpdatePromosi(ctx, promotion); err != nil {
		return models.Promosi{}, err
	}
	return promotion, nil
}

func normalizePromosi(request models.PromosiRequest) (models.Promosi, error) {
	name := strings.TrimSpace(request.Nama)
	status := strings.ToLower(strings.TrimSpace(request.Status))
	if name == "" || utf8.RuneCountInString(name) > 150 {
		return models.Promosi{}, ErrPromosiTidakValid
	}
	if status != "" && status != "aktif" && status != "nonaktif" {
		return models.Promosi{}, ErrPromosiTidakValid
	}
	start, err := time.Parse("2006-01-02", request.TanggalMulai)
	if err != nil || start.Format("2006-01-02") != request.TanggalMulai {
		return models.Promosi{}, ErrPromosiTidakValid
	}
	end, err := time.Parse("2006-01-02", request.TanggalSelesai)
	if err != nil || end.Format("2006-01-02") != request.TanggalSelesai || end.Before(start) {
		return models.Promosi{}, ErrPromosiTidakValid
	}
	return models.Promosi{
		Nama:           name,
		TanggalMulai:   start,
		TanggalSelesai: end,
		Status:         status,
	}, nil
}

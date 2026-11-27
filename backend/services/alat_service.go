package services

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/repositories"
)

var (
	ErrAlatTidakValid = errors.New("data panduan alat tidak valid")
	ErrAlatTidakAda   = errors.New("panduan alat tidak ditemukan")
)

type AlatService struct {
	repository *repositories.Repository
}

func NewAlatService(repository *repositories.Repository) *AlatService {
	return &AlatService{repository: repository}
}

func (s *AlatService) ListAktif(ctx context.Context) ([]models.Alat, error) {
	return s.repository.ListAlatAktif(ctx)
}

func (s *AlatService) ListSemua(ctx context.Context) ([]models.Alat, error) {
	return s.repository.ListAlat(ctx)
}

func (s *AlatService) Create(ctx context.Context, alat models.Alat) (models.Alat, error) {
	alat, err := normalizeAlat(alat)
	if err != nil {
		return models.Alat{}, err
	}
	if alat.Status == "" {
		alat.Status = "aktif"
	}
	if err := s.repository.CreateAlat(ctx, &alat); err != nil {
		return models.Alat{}, err
	}
	return alat, nil
}

func (s *AlatService) Update(ctx context.Context, id int64, alat models.Alat) (models.Alat, error) {
	if id < 1 {
		return models.Alat{}, ErrAlatTidakValid
	}
	current, err := s.repository.GetAlatByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Alat{}, ErrAlatTidakAda
	} else if err != nil {
		return models.Alat{}, err
	}
	alat, err = normalizeAlat(alat)
	if err != nil {
		return models.Alat{}, err
	}
	if alat.Status == "" {
		alat.Status = current.Status
	}
	alat.ID = id
	if err := s.repository.UpdateAlat(ctx, alat); err != nil {
		return models.Alat{}, err
	}
	return alat, nil
}

func normalizeAlat(alat models.Alat) (models.Alat, error) {
	alat.Nama = strings.TrimSpace(alat.Nama)
	alat.OtotTarget = strings.TrimSpace(alat.OtotTarget)
	alat.Status = strings.ToLower(strings.TrimSpace(alat.Status))
	if alat.Nama == "" || utf8.RuneCountInString(alat.Nama) > 100 ||
		alat.OtotTarget == "" || utf8.RuneCountInString(alat.OtotTarget) > 100 {
		return models.Alat{}, ErrAlatTidakValid
	}
	if alat.Status != "" && alat.Status != "aktif" && alat.Status != "nonaktif" {
		return models.Alat{}, ErrAlatTidakValid
	}
	if len(alat.CaraPenggunaan) == 0 || len(alat.CaraPenggunaan) > 30 {
		return models.Alat{}, ErrAlatTidakValid
	}
	for i := range alat.CaraPenggunaan {
		alat.CaraPenggunaan[i] = strings.TrimSpace(alat.CaraPenggunaan[i])
		if alat.CaraPenggunaan[i] == "" || utf8.RuneCountInString(alat.CaraPenggunaan[i]) > 500 {
			return models.Alat{}, ErrAlatTidakValid
		}
	}
	return alat, nil
}

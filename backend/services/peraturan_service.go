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
	ErrPeraturanTidakValid = errors.New("data peraturan tidak valid")
	ErrPeraturanTidakAda   = errors.New("peraturan tidak ditemukan")
	ErrPeraturanUtama      = errors.New("peraturan larangan sandal harus tetap aktif")
)

type PeraturanService struct {
	repository *repositories.Repository
}

func NewPeraturanService(repository *repositories.Repository) *PeraturanService {
	return &PeraturanService{repository: repository}
}

func (s *PeraturanService) ListAktif(ctx context.Context) ([]models.Peraturan, error) {
	return s.repository.ListPeraturanAktif(ctx)
}

func (s *PeraturanService) ListSemua(ctx context.Context) ([]models.Peraturan, error) {
	return s.repository.ListPeraturan(ctx)
}

func (s *PeraturanService) Create(ctx context.Context, peraturan models.Peraturan) (models.Peraturan, error) {
	peraturan, err := normalizePeraturan(peraturan)
	if err != nil {
		return models.Peraturan{}, err
	}
	if peraturan.Status == "" {
		peraturan.Status = "aktif"
	}
	if err := s.repository.CreatePeraturan(ctx, &peraturan); err != nil {
		return models.Peraturan{}, err
	}
	return peraturan, nil
}

func (s *PeraturanService) Update(ctx context.Context, id int64, peraturan models.Peraturan) (models.Peraturan, error) {
	if id < 1 {
		return models.Peraturan{}, ErrPeraturanTidakValid
	}
	current, err := s.repository.GetPeraturanByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Peraturan{}, ErrPeraturanTidakAda
	}
	if err != nil {
		return models.Peraturan{}, err
	}
	peraturan, err = normalizePeraturan(peraturan)
	if err != nil {
		return models.Peraturan{}, err
	}
	if peraturan.Status == "" {
		peraturan.Status = current.Status
	}
	if isSandalRule(current.Isi) && (!isSandalRule(peraturan.Isi) || peraturan.Status != "aktif") {
		return models.Peraturan{}, ErrPeraturanUtama
	}
	peraturan.ID = id
	if err := s.repository.UpdatePeraturan(ctx, peraturan); err != nil {
		return models.Peraturan{}, err
	}
	return peraturan, nil
}

func normalizePeraturan(peraturan models.Peraturan) (models.Peraturan, error) {
	peraturan.Isi = strings.TrimSpace(peraturan.Isi)
	peraturan.Status = strings.ToLower(strings.TrimSpace(peraturan.Status))
	if peraturan.Isi == "" || utf8.RuneCountInString(peraturan.Isi) > 1000 {
		return models.Peraturan{}, ErrPeraturanTidakValid
	}
	if peraturan.Status != "" && peraturan.Status != "aktif" && peraturan.Status != "nonaktif" {
		return models.Peraturan{}, ErrPeraturanTidakValid
	}
	return peraturan, nil
}

func isSandalRule(text string) bool {
	text = strings.ToLower(text)
	return strings.Contains(text, "sandal") && strings.Contains(text, "gym")
}

package services

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/repositories"
)

var (
	ErrPelanggaranTidakValid = errors.New("data pelanggaran tidak valid")
	ErrAturanTidakAktif      = errors.New("peraturan tidak aktif")
)

type PelanggaranService struct {
	repository *repositories.Repository
}

func NewPelanggaranService(repository *repositories.Repository) *PelanggaranService {
	return &PelanggaranService{repository: repository}
}

func (s *PelanggaranService) List(ctx context.Context) ([]models.Pelanggaran, error) {
	return s.repository.ListPelanggaran(ctx)
}

func (s *PelanggaranService) Create(ctx context.Context, userID int64, request models.PelanggaranRequest) (models.Pelanggaran, error) {
	request.Catatan = strings.TrimSpace(request.Catatan)
	if userID < 1 || request.IDAnggota < 1 || request.IDPeraturan < 1 ||
		utf8.RuneCountInString(request.Catatan) > 1000 {
		return models.Pelanggaran{}, ErrPelanggaranTidakValid
	}
	if _, err := s.repository.GetAnggotaByID(ctx, request.IDAnggota); err != nil {
		return models.Pelanggaran{}, err
	}
	peraturan, err := s.repository.GetPeraturanByID(ctx, request.IDPeraturan)
	if err != nil {
		return models.Pelanggaran{}, err
	}
	if peraturan.Status != "aktif" {
		return models.Pelanggaran{}, ErrAturanTidakAktif
	}

	var catatan *string
	if request.Catatan != "" {
		catatan = &request.Catatan
	}
	pelanggaran := models.Pelanggaran{
		IDAnggota:   request.IDAnggota,
		IDPeraturan: request.IDPeraturan,
		IDPengguna:  userID,
		Tanggal:     dateOnlyUTC(time.Now()),
		Catatan:     catatan,
	}
	if err := s.repository.CreatePelanggaran(ctx, &pelanggaran); err != nil {
		return models.Pelanggaran{}, err
	}
	return pelanggaran, nil
}

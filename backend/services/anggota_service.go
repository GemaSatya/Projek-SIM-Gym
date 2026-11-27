package services

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
)

var ErrInvalidAnggotaStatus = errors.New("filter status anggota tidak valid")
var ErrAnggotaTidakAktif = errors.New("anggota tidak memiliki keanggotaan aktif")

type AnggotaRepository interface {
	ListAnggota(context.Context, string) ([]models.AnggotaListItem, error)
	GetAnggotaByID(context.Context, int64) (models.Anggota, error)
	GetKeanggotaanTerbaru(context.Context, int64) (models.Keanggotaan, error)
	ListPembayaranByAnggota(context.Context, int64) ([]models.Pembayaran, error)
	ListKunjunganByAnggota(context.Context, int64) ([]models.Kunjungan, error)
	ListPelanggaranByAnggota(context.Context, int64) ([]models.Pelanggaran, error)
	CreateKunjungan(context.Context, *models.Kunjungan) error
}

type AnggotaService struct {
	repository AnggotaRepository
}

func NewAnggotaService(repository AnggotaRepository) *AnggotaService {
	return &AnggotaService{repository: repository}
}

func (s *AnggotaService) List(ctx context.Context, search, statusFilter string) ([]models.AnggotaListItem, error) {
	statusFilter = strings.TrimSpace(statusFilter)
	if !validAnggotaStatus(statusFilter) {
		return nil, ErrInvalidAnggotaStatus
	}

	items, err := s.repository.ListAnggota(ctx, search)
	if err != nil {
		return nil, err
	}

	today := time.Now()
	filtered := make([]models.AnggotaListItem, 0, len(items))
	for _, item := range items {
		var tanggalBerakhir *time.Time
		if item.KeanggotaanTerbaru != nil {
			tanggalBerakhir = &item.KeanggotaanTerbaru.TanggalBerakhir
		}
		item.Status, item.HariTersisa = statusKeanggotaan(tanggalBerakhir, today)
		if statusFilter == "" || statusFilter == "semua" || item.Status == statusFilter {
			filtered = append(filtered, item)
		}
	}
	return filtered, nil
}

func (s *AnggotaService) GetByID(ctx context.Context, id int64) (models.AnggotaDetail, error) {
	anggota, keanggotaan, status, hariTersisa, err := s.getAnggotaAndStatus(ctx, id)
	if err != nil {
		return models.AnggotaDetail{}, err
	}

	pembayaran, err := s.repository.ListPembayaranByAnggota(ctx, id)
	if err != nil {
		return models.AnggotaDetail{}, err
	}
	kunjungan, err := s.repository.ListKunjunganByAnggota(ctx, id)
	if err != nil {
		return models.AnggotaDetail{}, err
	}
	pelanggaran, err := s.repository.ListPelanggaranByAnggota(ctx, id)
	if err != nil {
		return models.AnggotaDetail{}, err
	}

	return models.AnggotaDetail{
		Anggota:            anggota,
		KeanggotaanTerbaru: keanggotaan,
		Status:             status,
		HariTersisa:        hariTersisa,
		RiwayatPembayaran:  pembayaran,
		RiwayatKunjungan:   kunjungan,
		RiwayatPelanggaran: pelanggaran,
	}, nil
}

func (s *AnggotaService) GetStatus(ctx context.Context, id int64) (models.AnggotaStatus, error) {
	_, keanggotaan, status, hariTersisa, err := s.getAnggotaAndStatus(ctx, id)
	if err != nil {
		return models.AnggotaStatus{}, err
	}
	return models.AnggotaStatus{
		IDAnggota:          id,
		Status:             status,
		HariTersisa:        hariTersisa,
		KeanggotaanTerbaru: keanggotaan,
	}, nil
}

func (s *AnggotaService) CatatKunjungan(ctx context.Context, idAnggota, idPengguna int64) (int64, error) {
	_, _, status, _, err := s.getAnggotaAndStatus(ctx, idAnggota)
	if err != nil {
		return 0, err
	}
	if status != "aktif" && status != "segera_berakhir" {
		return 0, ErrAnggotaTidakAktif
	}

	kunjungan := models.Kunjungan{
		IDAnggota:        idAnggota,
		IDPengguna:       idPengguna,
		StatusSaatDatang: "aktif",
	}
	if err := s.repository.CreateKunjungan(ctx, &kunjungan); err != nil {
		return 0, err
	}
	return kunjungan.ID, nil
}

func (s *AnggotaService) getAnggotaAndStatus(ctx context.Context, id int64) (models.Anggota, *models.Keanggotaan, string, *int, error) {
	anggota, err := s.repository.GetAnggotaByID(ctx, id)
	if err != nil {
		return models.Anggota{}, nil, "", nil, err
	}

	keanggotaan, err := s.repository.GetKeanggotaanTerbaru(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		status, hariTersisa := statusKeanggotaan(nil, time.Now())
		return anggota, nil, status, hariTersisa, nil
	}
	if err != nil {
		return models.Anggota{}, nil, "", nil, err
	}

	status, hariTersisa := statusKeanggotaan(&keanggotaan.TanggalBerakhir, time.Now())
	return anggota, &keanggotaan, status, hariTersisa, nil
}

func validAnggotaStatus(status string) bool {
	switch status {
	case "", "semua", "aktif", "segera_berakhir", "berakhir", "belum_terdaftar":
		return true
	default:
		return false
	}
}

func statusKeanggotaan(tanggalBerakhir *time.Time, today time.Time) (string, *int) {
	if tanggalBerakhir == nil {
		return "belum_terdaftar", nil
	}

	endDate := dateOnlyUTC(*tanggalBerakhir)
	currentDate := dateOnlyUTC(today)
	days := int(endDate.Sub(currentDate).Hours() / 24)
	if days < 0 {
		return "berakhir", &days
	}
	if days <= 7 {
		return "segera_berakhir", &days
	}
	return "aktif", &days
}

func dateOnlyUTC(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}

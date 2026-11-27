package services

import (
	"context"
	"database/sql"
	"errors"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/repositories"
)

var ErrPengaturanTidakValid = errors.New("data pengaturan tidak valid")

type PengaturanService struct {
	db         *sql.DB
	repository *repositories.Repository
}

func NewPengaturanService(db *sql.DB) *PengaturanService {
	return &PengaturanService{
		db:         db,
		repository: repositories.New(db),
	}
}

func (s *PengaturanService) GetManagement(ctx context.Context) (models.PengaturanManajemen, error) {
	pengaturan, err := s.repository.ListPengaturan(ctx)
	if err != nil {
		return models.PengaturanManajemen{}, err
	}
	values := make(map[string]string, len(pengaturan))
	for _, item := range pengaturan {
		values[item.Kunci] = item.Nilai
	}
	dailyPrice, dailyPriceExists := values["harga_harian"]
	cash, cashExists := values["metode_tunai"]
	qris, qrisExists := values["metode_qris"]
	transfer, transferExists := values["metode_transfer"]
	if !dailyPriceExists || !cashExists || !qrisExists || !transferExists {
		return models.PengaturanManajemen{}, errors.New("pengaturan harga harian atau metode pembayaran belum tersedia")
	}
	if !validPaymentMethodSetting(cash) || !validPaymentMethodSetting(qris) || !validPaymentMethodSetting(transfer) {
		return models.PengaturanManajemen{}, errors.New("status metode pembayaran tidak valid di database")
	}
	paket, err := s.repository.GetPaketSatuBulanAktif(ctx)
	if err != nil {
		return models.PengaturanManajemen{}, err
	}
	return models.PengaturanManajemen{
		HargaPaket:     paket.Harga,
		HargaHarian:    dailyPrice,
		MetodeTunai:    cash == "aktif",
		MetodeQRIS:     qris == "aktif",
		MetodeTransfer: transfer == "aktif",
	}, nil
}

func (s *PengaturanService) Update(ctx context.Context, request models.PengaturanUpdateRequest) (models.PengaturanManajemen, error) {
	if request.MetodeTunai == nil || request.MetodeQRIS == nil || request.MetodeTransfer == nil {
		return models.PengaturanManajemen{}, ErrPengaturanTidakValid
	}
	if !*request.MetodeTunai && !*request.MetodeQRIS && !*request.MetodeTransfer {
		return models.PengaturanManajemen{}, ErrPengaturanTidakValid
	}
	packagePrice, err := parseMoneyCents(request.HargaPaket)
	if err != nil || packagePrice <= 0 || packagePrice > maxTransactionAmountCents {
		return models.PengaturanManajemen{}, ErrPengaturanTidakValid
	}
	dailyPrice, err := parseMoneyCents(request.HargaHarian)
	if err != nil || dailyPrice <= 0 || dailyPrice > maxTransactionAmountCents {
		return models.PengaturanManajemen{}, ErrPengaturanTidakValid
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.PengaturanManajemen{}, err
	}
	defer tx.Rollback()

	repository := repositories.New(tx)
	paket, err := repository.GetPaketSatuBulanAktif(ctx)
	if err != nil {
		return models.PengaturanManajemen{}, err
	}
	if err := repository.UpdateHargaPaket(ctx, paket.ID, formatMoneyCents(packagePrice)); err != nil {
		return models.PengaturanManajemen{}, err
	}
	settings := []models.Pengaturan{
		{Kunci: "harga_harian", Nilai: formatMoneyCents(dailyPrice)},
		{Kunci: "metode_tunai", Nilai: paymentMethodSetting(*request.MetodeTunai)},
		{Kunci: "metode_qris", Nilai: paymentMethodSetting(*request.MetodeQRIS)},
		{Kunci: "metode_transfer", Nilai: paymentMethodSetting(*request.MetodeTransfer)},
	}
	for _, setting := range settings {
		if err := repository.SetPengaturan(ctx, setting); err != nil {
			return models.PengaturanManajemen{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return models.PengaturanManajemen{}, err
	}
	return models.PengaturanManajemen{
		HargaPaket:     formatMoneyCents(packagePrice),
		HargaHarian:    formatMoneyCents(dailyPrice),
		MetodeTunai:    *request.MetodeTunai,
		MetodeQRIS:     *request.MetodeQRIS,
		MetodeTransfer: *request.MetodeTransfer,
	}, nil
}

func paymentMethodSetting(active bool) string {
	if active {
		return "aktif"
	}
	return "nonaktif"
}

func validPaymentMethodSetting(value string) bool {
	return value == "aktif" || value == "nonaktif"
}

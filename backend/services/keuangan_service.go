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
	ErrKeuanganTidakValid = errors.New("data transaksi keuangan tidak valid")
	ErrBulanTidakValid    = errors.New("bulan laporan tidak valid")
)

const maxTransactionAmountCents int64 = 999999999999

type KeuanganService struct {
	repository *repositories.Repository
}

func NewKeuanganService(repository *repositories.Repository) *KeuanganService {
	return &KeuanganService{repository: repository}
}

func (s *KeuanganService) ListByMonth(ctx context.Context, month string) (models.KeuanganResponse, error) {
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	start, err := time.Parse("2006-01", month)
	if err != nil || start.Format("2006-01") != month {
		return models.KeuanganResponse{}, ErrBulanTidakValid
	}
	start = time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, -1)
	transactions, err := s.repository.ListTransaksiKeuangan(ctx, start, end)
	if err != nil {
		return models.KeuanganResponse{}, err
	}

	var incomeCents, expenseCents int64
	for _, transaction := range transactions {
		amount, err := parseMoneyCents(transaction.Jumlah)
		if err != nil {
			return models.KeuanganResponse{}, err
		}
		switch transaction.Jenis {
		case "pemasukan":
			incomeCents += amount
		case "pengeluaran":
			expenseCents += amount
		}
	}
	return models.KeuanganResponse{
		Bulan:     month,
		Transaksi: transactions,
		Rekap: models.RekapKeuangan{
			Pemasukan:   formatMoneyCents(incomeCents),
			Pengeluaran: formatMoneyCents(expenseCents),
			Laba:        formatSignedMoneyCents(incomeCents - expenseCents),
		},
	}, nil
}

func (s *KeuanganService) CreateManual(ctx context.Context, userID int64, request models.TransaksiKeuanganRequest) (models.TransaksiKeuangan, error) {
	request.Jenis = strings.ToLower(strings.TrimSpace(request.Jenis))
	request.Kategori = strings.TrimSpace(request.Kategori)
	request.Keterangan = strings.TrimSpace(request.Keterangan)
	if userID < 1 || (request.Jenis != "pemasukan" && request.Jenis != "pengeluaran") ||
		request.Kategori == "" || utf8.RuneCountInString(request.Kategori) > 100 ||
		utf8.RuneCountInString(request.Keterangan) > 1000 {
		return models.TransaksiKeuangan{}, ErrKeuanganTidakValid
	}
	amountCents, err := parseMoneyCents(request.Jumlah)
	if err != nil || amountCents <= 0 || amountCents > maxTransactionAmountCents {
		return models.TransaksiKeuangan{}, ErrKeuanganTidakValid
	}
	tanggal := dateOnlyUTC(time.Now())
	if request.Tanggal != "" {
		tanggal, err = time.Parse("2006-01-02", request.Tanggal)
		if err != nil || tanggal.Format("2006-01-02") != request.Tanggal {
			return models.TransaksiKeuangan{}, ErrKeuanganTidakValid
		}
	}

	var keterangan *string
	if request.Keterangan != "" {
		keterangan = &request.Keterangan
	}
	transaction := models.TransaksiKeuangan{
		IDPengguna: userID,
		Jenis:      request.Jenis,
		Kategori:   request.Kategori,
		Jumlah:     formatMoneyCents(amountCents),
		Keterangan: keterangan,
		Tanggal:    tanggal,
		Otomatis:   false,
	}
	if err := s.repository.CreateTransaksiKeuangan(ctx, &transaction); err != nil {
		return models.TransaksiKeuangan{}, err
	}
	return transaction, nil
}

func formatSignedMoneyCents(value int64) string {
	if value < 0 {
		return "-" + formatMoneyCents(-value)
	}
	return formatMoneyCents(value)
}

package services

import (
	"context"
	"time"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/repositories"
)

type LaporanService struct {
	repository *repositories.Repository
}

func NewLaporanService(repository *repositories.Repository) *LaporanService {
	return &LaporanService{repository: repository}
}

func (s *LaporanService) GetReport(ctx context.Context, month string) (models.LaporanResponse, error) {
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	start, err := time.Parse("2006-01", month)
	if err != nil || start.Format("2006-01") != month {
		return models.LaporanResponse{}, ErrBulanTidakValid
	}
	start = time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, time.UTC)
	nextMonth := start.AddDate(0, 1, 0)
	referenceDate := nextMonth.AddDate(0, 0, -1)
	expiringThrough := referenceDate.AddDate(0, 0, 7)

	activeMembers, err := s.repository.CountAnggotaAktifPadaTanggal(ctx, referenceDate)
	if err != nil {
		return models.LaporanResponse{}, err
	}
	newMembers, err := s.repository.CountAnggotaBaruPeriode(ctx, start, nextMonth)
	if err != nil {
		return models.LaporanResponse{}, err
	}
	expiringMembers, err := s.repository.ListAnggotaSegeraBerakhir(ctx, referenceDate, expiringThrough)
	if err != nil {
		return models.LaporanResponse{}, err
	}
	for i := range expiringMembers {
		expiryDate := dateOnlyUTC(expiringMembers[i].TanggalBerakhir)
		expiringMembers[i].HariTersisa = int(expiryDate.Sub(referenceDate).Hours() / 24)
	}

	transactions, err := s.repository.ListTransaksiKeuangan(ctx, start, referenceDate)
	if err != nil {
		return models.LaporanResponse{}, err
	}
	weeklyIncome := make([]int64, 5)
	var incomeCents, expenseCents int64
	for _, transaction := range transactions {
		amount, err := parseMoneyCents(transaction.Jumlah)
		if err != nil {
			return models.LaporanResponse{}, err
		}
		switch transaction.Jenis {
		case "pemasukan":
			incomeCents += amount
			week := (transaction.Tanggal.Day() - 1) / 7
			weeklyIncome[week] += amount
		case "pengeluaran":
			expenseCents += amount
		}
	}

	chartStart := start.AddDate(0, -4, 0)
	monthlyCounts, err := s.repository.ListPendaftaranBulanan(ctx, chartStart, nextMonth)
	if err != nil {
		return models.LaporanResponse{}, err
	}
	countByMonth := make(map[string]int64, len(monthlyCounts))
	for _, item := range monthlyCounts {
		countByMonth[item.Bulan] = item.Jumlah
	}
	monthlyRegistrations := make([]models.LaporanPendaftaranBulanan, 0, 5)
	for offset := 0; offset < 5; offset++ {
		monthStart := chartStart.AddDate(0, offset, 0)
		monthLabel := monthStart.Format("2006-01")
		monthlyRegistrations = append(monthlyRegistrations, models.LaporanPendaftaranBulanan{
			Bulan:  monthLabel,
			Jumlah: countByMonth[monthLabel],
		})
	}

	weeklyData := make([]models.LaporanPemasukanMingguan, 0, len(weeklyIncome))
	for i, amount := range weeklyIncome {
		weeklyData = append(weeklyData, models.LaporanPemasukanMingguan{
			Minggu:    i + 1,
			Pemasukan: formatMoneyCents(amount),
		})
	}

	return models.LaporanResponse{
		Bulan:            month,
		TanggalReferensi: referenceDate,
		KPI: models.LaporanKPI{
			AnggotaAktif:   activeMembers,
			AnggotaBaru:    newMembers,
			SegeraBerakhir: int64(len(expiringMembers)),
			Pemasukan:      formatMoneyCents(incomeCents),
			Pengeluaran:    formatMoneyCents(expenseCents),
			Laba:           formatSignedMoneyCents(incomeCents - expenseCents),
		},
		PemasukanMingguan:     weeklyData,
		PendaftaranBulanan:    monthlyRegistrations,
		AnggotaSegeraBerakhir: expiringMembers,
	}, nil
}

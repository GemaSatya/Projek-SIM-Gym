package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
	"github.com/GemaSatya/ProjectSimGym/backend/repositories"
)

type PembayaranService struct {
	db *sql.DB
}

func NewPembayaranService(db *sql.DB) *PembayaranService {
	return &PembayaranService{db: db}
}

func (s *PembayaranService) ListPaketAktif(ctx context.Context) ([]models.Paket, error) {
	return repositories.New(s.db).ListPaketAktif(ctx)
}

func (s *PembayaranService) ListPromosiAktif(ctx context.Context) ([]models.Promosi, error) {
	promotions, err := repositories.New(s.db).ListPromosiAktif(ctx, time.Now())
	if err != nil {
		return nil, err
	}
	for i := range promotions {
		promotions[i].Potongan = formatMoneyCents(promotionDiscountCents)
	}
	return promotions, nil
}

func (s *PembayaranService) GetPengaturan(ctx context.Context) (map[string]string, error) {
	items, err := repositories.New(s.db).ListPengaturan(ctx)
	if err != nil {
		return nil, err
	}
	settings := make(map[string]string, len(items))
	for _, item := range items {
		settings[item.Kunci] = item.Nilai
	}
	return settings, nil
}

func (s *PembayaranService) Daftarkan(ctx context.Context, userID int64, request models.PendaftaranRequest) (models.PendaftaranResult, error) {
	nama := validateMemberName(request.Nama)
	phone, err := normalizeAndValidatePhone(request.NoTelepon)
	if nama == "" || err != nil || request.IDPaket < 1 || userID < 1 {
		return models.PendaftaranResult{}, ErrPendaftaranTidakValid
	}
	tanggalMulai, err := time.Parse("2006-01-02", request.TanggalMulai)
	if err != nil {
		return models.PendaftaranResult{}, ErrPendaftaranTidakValid
	}
	if request.IDPromosi != nil && *request.IDPromosi < 1 {
		return models.PendaftaranResult{}, ErrPendaftaranTidakValid
	}
	metode, err := normalizePaymentMethod(request.Metode)
	if err != nil {
		return models.PendaftaranResult{}, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.PendaftaranResult{}, fmt.Errorf("memulai transaksi pendaftaran: %w", err)
	}
	defer tx.Rollback()

	repository := repositories.New(tx)
	duplicate, err := repository.AnggotaExistsByNoTelepon(ctx, phone)
	if err != nil {
		return models.PendaftaranResult{}, fmt.Errorf("memeriksa nomor telepon anggota: %w", err)
	}
	if duplicate {
		return models.PendaftaranResult{}, ErrTeleponSudahTerdaftar
	}

	paket, err := repository.GetPaketByID(ctx, request.IDPaket)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && paket.Status != "aktif") {
		return models.PendaftaranResult{}, ErrPaketTidakTersedia
	}
	if err != nil {
		return models.PendaftaranResult{}, fmt.Errorf("mengambil paket pendaftaran: %w", err)
	}
	if paket.DurasiBulan < 1 {
		return models.PendaftaranResult{}, ErrPaketTidakTersedia
	}
	methodActive, err := isPaymentMethodActive(ctx, repository, metode)
	if err != nil {
		return models.PendaftaranResult{}, fmt.Errorf("mengambil pengaturan pembayaran: %w", err)
	}
	if !methodActive {
		return models.PendaftaranResult{}, ErrMetodeTidakTersedia
	}

	hargaCents, err := parseMoneyCents(paket.Harga)
	if err != nil || hargaCents <= 0 {
		return models.PendaftaranResult{}, fmt.Errorf("harga paket %d tidak valid", paket.ID)
	}

	var promosi *models.Promosi
	if request.IDPromosi != nil {
		promosi, err = getActivePromotion(ctx, repository, *request.IDPromosi)
		if errors.Is(err, ErrPromosiTidakTersedia) {
			return models.PendaftaranResult{}, err
		}
		if err != nil {
			return models.PendaftaranResult{}, fmt.Errorf("mengambil promosi aktif: %w", err)
		}
	}

	potonganCents := int64(0)
	var idPromosi *int64
	if promosi != nil {
		potonganCents = promotionDiscountCents
		if potonganCents > hargaCents {
			potonganCents = hargaCents
		}
		promosiID := promosi.ID
		idPromosi = &promosiID
	}
	totalCents := hargaCents - potonganCents

	now := time.Now()
	tanggalDaftar := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	tanggalAkhir := tanggalBerakhir(tanggalMulai, paket.DurasiBulan)

	anggota := models.Anggota{
		Nama:          nama,
		NoTelepon:     phone,
		TanggalDaftar: tanggalDaftar,
	}
	if err := repository.CreateAnggota(ctx, &anggota); err != nil {
		return models.PendaftaranResult{}, fmt.Errorf("menyimpan anggota: %w", err)
	}
	anggota, err = repository.GetAnggotaByID(ctx, anggota.ID)
	if err != nil {
		return models.PendaftaranResult{}, fmt.Errorf("membaca anggota yang baru disimpan: %w", err)
	}

	keanggotaan := models.Keanggotaan{
		IDAnggota:       anggota.ID,
		IDPaket:         paket.ID,
		TanggalMulai:    tanggalMulai,
		TanggalBerakhir: tanggalAkhir,
	}
	if err := repository.CreateKeanggotaan(ctx, &keanggotaan); err != nil {
		return models.PendaftaranResult{}, fmt.Errorf("menyimpan keanggotaan: %w", err)
	}
	idKeanggotaan := keanggotaan.ID

	pembayaran := models.Pembayaran{
		IDAnggota:     anggota.ID,
		IDKeanggotaan: &idKeanggotaan,
		IDPromosi:     idPromosi,
		IDPengguna:    userID,
		Jenis:         "pendaftaran",
		Metode:        metode,
		HargaDasar:    formatMoneyCents(hargaCents),
		TotalPotongan: formatMoneyCents(potonganCents),
		TotalBayar:    formatMoneyCents(totalCents),
	}
	if err := repository.CreatePembayaran(ctx, &pembayaran); err != nil {
		return models.PendaftaranResult{}, fmt.Errorf("menyimpan pembayaran: %w", err)
	}

	paymentID := pembayaran.ID
	keterangan := "Pembayaran pendaftaran anggota " + anggota.Nama
	transaksi := models.TransaksiKeuangan{
		IDPembayaran: &paymentID,
		IDPengguna:   userID,
		Jenis:        "pemasukan",
		Kategori:     "Pendaftaran",
		Jumlah:       formatMoneyCents(totalCents),
		Keterangan:   &keterangan,
		Tanggal:      tanggalDaftar,
		Otomatis:     true,
	}
	if err := repository.CreateTransaksiKeuangan(ctx, &transaksi); err != nil {
		return models.PendaftaranResult{}, fmt.Errorf("menyimpan pemasukan pendaftaran: %w", err)
	}

	kunjungan := models.Kunjungan{
		IDAnggota:        anggota.ID,
		IDPengguna:       userID,
		StatusSaatDatang: "aktif",
	}
	if err := repository.CreateKunjungan(ctx, &kunjungan); err != nil {
		return models.PendaftaranResult{}, fmt.Errorf("menyimpan kunjungan pertama: %w", err)
	}

	paymentDetail, err := repository.GetPembayaranByID(ctx, pembayaran.ID)
	if err != nil {
		return models.PendaftaranResult{}, fmt.Errorf("membaca pembayaran yang baru disimpan: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return models.PendaftaranResult{}, fmt.Errorf("menyelesaikan transaksi pendaftaran: %w", err)
	}

	return models.PendaftaranResult{
		Anggota:     anggota,
		Keanggotaan: keanggotaan,
		Pembayaran:  paymentDetail,
		IDKunjungan: kunjungan.ID,
	}, nil
}

func (s *PembayaranService) ListPembayaran(ctx context.Context) ([]models.PembayaranDetail, error) {
	return repositories.New(s.db).ListPembayaran(ctx)
}

func (s *PembayaranService) GetPembayaran(ctx context.Context, id int64) (models.PembayaranDetail, error) {
	return repositories.New(s.db).GetPembayaranByID(ctx, id)
}

func (s *PembayaranService) Perpanjang(ctx context.Context, idAnggota, userID int64, request models.PerpanjanganRequest) (models.PerpanjanganResult, error) {
	if idAnggota < 1 || userID < 1 || request.IDPaket < 1 {
		return models.PerpanjanganResult{}, ErrPendaftaranTidakValid
	}
	if request.IDPromosi != nil && *request.IDPromosi < 1 {
		return models.PerpanjanganResult{}, ErrPendaftaranTidakValid
	}
	metode, err := normalizePaymentMethod(request.Metode)
	if err != nil {
		return models.PerpanjanganResult{}, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.PerpanjanganResult{}, fmt.Errorf("memulai transaksi perpanjangan: %w", err)
	}
	defer tx.Rollback()

	repository := repositories.New(tx)
	anggota, err := repository.GetAnggotaByID(ctx, idAnggota)
	if err != nil {
		return models.PerpanjanganResult{}, err
	}
	keanggotaanTerbaru, err := repository.GetKeanggotaanTerbaru(ctx, idAnggota)
	if errors.Is(err, sql.ErrNoRows) {
		return models.PerpanjanganResult{}, ErrBelumAdaKeanggotaan
	}
	if err != nil {
		return models.PerpanjanganResult{}, fmt.Errorf("mengambil keanggotaan terbaru: %w", err)
	}

	paket, err := repository.GetPaketByID(ctx, request.IDPaket)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && paket.Status != "aktif") {
		return models.PerpanjanganResult{}, ErrPaketTidakTersedia
	}
	if err != nil {
		return models.PerpanjanganResult{}, fmt.Errorf("mengambil paket perpanjangan: %w", err)
	}
	if paket.DurasiBulan < 1 {
		return models.PerpanjanganResult{}, ErrPaketTidakTersedia
	}

	methodActive, err := isPaymentMethodActive(ctx, repository, metode)
	if err != nil {
		return models.PerpanjanganResult{}, fmt.Errorf("mengambil pengaturan pembayaran: %w", err)
	}
	if !methodActive {
		return models.PerpanjanganResult{}, ErrMetodeTidakTersedia
	}

	hargaCents, err := parseMoneyCents(paket.Harga)
	if err != nil || hargaCents <= 0 {
		return models.PerpanjanganResult{}, fmt.Errorf("harga paket %d tidak valid", paket.ID)
	}

	var promosi *models.Promosi
	if request.IDPromosi != nil {
		promosi, err = getActivePromotion(ctx, repository, *request.IDPromosi)
		if errors.Is(err, ErrPromosiTidakTersedia) {
			return models.PerpanjanganResult{}, err
		}
		if err != nil {
			return models.PerpanjanganResult{}, fmt.Errorf("mengambil promosi aktif: %w", err)
		}
	}

	potonganCents := int64(0)
	var idPromosi *int64
	if promosi != nil {
		potonganCents = promotionDiscountCents
		if potonganCents > hargaCents {
			potonganCents = hargaCents
		}
		promosiID := promosi.ID
		idPromosi = &promosiID
	}

	now := time.Now()
	tanggalMulai := dateOnlyUTC(now)
	statusTerbaru, _ := statusKeanggotaan(&keanggotaanTerbaru.TanggalBerakhir, now)
	if statusTerbaru != "berakhir" {
		tanggalMulai = dateOnlyUTC(keanggotaanTerbaru.TanggalBerakhir)
	}
	keanggotaan := models.Keanggotaan{
		IDAnggota:       anggota.ID,
		IDPaket:         paket.ID,
		TanggalMulai:    tanggalMulai,
		TanggalBerakhir: tanggalBerakhir(tanggalMulai, paket.DurasiBulan),
	}
	if err := repository.CreateKeanggotaan(ctx, &keanggotaan); err != nil {
		return models.PerpanjanganResult{}, fmt.Errorf("menyimpan keanggotaan baru: %w", err)
	}

	totalCents := hargaCents - potonganCents
	idKeanggotaan := keanggotaan.ID
	pembayaran := models.Pembayaran{
		IDAnggota:     anggota.ID,
		IDKeanggotaan: &idKeanggotaan,
		IDPromosi:     idPromosi,
		IDPengguna:    userID,
		Jenis:         "perpanjangan",
		Metode:        metode,
		HargaDasar:    formatMoneyCents(hargaCents),
		TotalPotongan: formatMoneyCents(potonganCents),
		TotalBayar:    formatMoneyCents(totalCents),
	}
	if err := repository.CreatePembayaran(ctx, &pembayaran); err != nil {
		return models.PerpanjanganResult{}, fmt.Errorf("menyimpan pembayaran perpanjangan: %w", err)
	}

	paymentID := pembayaran.ID
	keterangan := "Perpanjangan - " + anggota.Nama + " (" + strings.ToUpper(metode) + ")"
	transaksi := models.TransaksiKeuangan{
		IDPembayaran: &paymentID,
		IDPengguna:   userID,
		Jenis:        "pemasukan",
		Kategori:     "Perpanjangan Anggota",
		Jumlah:       formatMoneyCents(totalCents),
		Keterangan:   &keterangan,
		Tanggal:      dateOnlyUTC(now),
		Otomatis:     true,
	}
	if err := repository.CreateTransaksiKeuangan(ctx, &transaksi); err != nil {
		return models.PerpanjanganResult{}, fmt.Errorf("menyimpan pemasukan perpanjangan: %w", err)
	}

	kunjungan := models.Kunjungan{
		IDAnggota:        anggota.ID,
		IDPengguna:       userID,
		StatusSaatDatang: "aktif",
	}
	if err := repository.CreateKunjungan(ctx, &kunjungan); err != nil {
		return models.PerpanjanganResult{}, fmt.Errorf("menyimpan kunjungan perpanjangan: %w", err)
	}

	paymentDetail, err := repository.GetPembayaranByID(ctx, pembayaran.ID)
	if err != nil {
		return models.PerpanjanganResult{}, fmt.Errorf("membaca pembayaran perpanjangan: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return models.PerpanjanganResult{}, fmt.Errorf("menyelesaikan transaksi perpanjangan: %w", err)
	}

	return models.PerpanjanganResult{
		Keanggotaan: keanggotaan,
		Pembayaran:  paymentDetail,
		IDKunjungan: kunjungan.ID,
	}, nil
}

func (s *PembayaranService) BayarHarian(ctx context.Context, idAnggota, userID int64, request models.PembayaranHarianRequest) (models.PembayaranHarianResult, error) {
	if idAnggota < 1 || userID < 1 {
		return models.PembayaranHarianResult{}, ErrPendaftaranTidakValid
	}
	metode, err := normalizePaymentMethod(request.Metode)
	if err != nil {
		return models.PembayaranHarianResult{}, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.PembayaranHarianResult{}, fmt.Errorf("memulai transaksi pembayaran harian: %w", err)
	}
	defer tx.Rollback()

	repository := repositories.New(tx)
	anggota, err := repository.GetAnggotaByID(ctx, idAnggota)
	if err != nil {
		return models.PembayaranHarianResult{}, err
	}
	keanggotaan, err := repository.GetKeanggotaanTerbaru(ctx, idAnggota)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return models.PembayaranHarianResult{}, fmt.Errorf("mengambil keanggotaan untuk pembayaran harian: %w", err)
	}
	if err == nil {
		status, _ := statusKeanggotaan(&keanggotaan.TanggalBerakhir, time.Now())
		if status != "berakhir" {
			return models.PembayaranHarianResult{}, ErrAnggotaMasihAktif
		}
	}

	hargaHarian, err := dailyPriceCents(ctx, repository)
	if err != nil {
		return models.PembayaranHarianResult{}, fmt.Errorf("mengambil harga harian: %w", err)
	}
	methodActive, err := isPaymentMethodActive(ctx, repository, metode)
	if err != nil {
		return models.PembayaranHarianResult{}, fmt.Errorf("mengambil pengaturan metode pembayaran: %w", err)
	}
	if !methodActive {
		return models.PembayaranHarianResult{}, ErrMetodeTidakTersedia
	}

	result, err := createDailyPayment(ctx, repository, anggota, userID, metode, hargaHarian)
	if err != nil {
		return models.PembayaranHarianResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return models.PembayaranHarianResult{}, fmt.Errorf("menyelesaikan transaksi pembayaran harian: %w", err)
	}
	return result, nil
}

func (s *PembayaranService) DaftarHarian(ctx context.Context, userID int64, request models.PendaftaranHarianRequest) (models.PembayaranHarianResult, error) {
	nama := validateMemberName(request.Nama)
	phone, err := normalizeAndValidatePhone(request.NoTelepon)
	if nama == "" || err != nil || userID < 1 {
		return models.PembayaranHarianResult{}, ErrPendaftaranTidakValid
	}
	metode, err := normalizePaymentMethod(request.Metode)
	if err != nil {
		return models.PembayaranHarianResult{}, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.PembayaranHarianResult{}, fmt.Errorf("memulai transaksi pendaftaran kunjungan harian: %w", err)
	}
	defer tx.Rollback()

	repository := repositories.New(tx)
	anggota, err := repository.GetAnggotaByNoTelepon(ctx, phone)
	existingMember := err == nil
	if errors.Is(err, sql.ErrNoRows) {
		now := time.Now()
		anggota = models.Anggota{
			Nama:          nama,
			NoTelepon:     phone,
			TanggalDaftar: dateOnlyUTC(now),
		}
		if err := repository.CreateAnggota(ctx, &anggota); err != nil {
			return models.PembayaranHarianResult{}, fmt.Errorf("menyimpan data pengunjung harian: %w", err)
		}
		anggota, err = repository.GetAnggotaByID(ctx, anggota.ID)
	}
	if err != nil {
		return models.PembayaranHarianResult{}, fmt.Errorf("mengambil data pengunjung harian: %w", err)
	}
	if existingMember {
		keanggotaan, membershipErr := repository.GetKeanggotaanTerbaru(ctx, anggota.ID)
		if membershipErr != nil && !errors.Is(membershipErr, sql.ErrNoRows) {
			return models.PembayaranHarianResult{}, fmt.Errorf("memeriksa status keanggotaan pengunjung: %w", membershipErr)
		}
		if membershipErr == nil {
			status, _ := statusKeanggotaan(&keanggotaan.TanggalBerakhir, time.Now())
			if status != "berakhir" {
				return models.PembayaranHarianResult{}, ErrAnggotaMasihAktif
			}
		}
	}

	hargaHarian, err := dailyPriceCents(ctx, repository)
	if err != nil {
		return models.PembayaranHarianResult{}, fmt.Errorf("mengambil harga harian: %w", err)
	}
	methodActive, err := isPaymentMethodActive(ctx, repository, metode)
	if err != nil {
		return models.PembayaranHarianResult{}, fmt.Errorf("mengambil pengaturan metode pembayaran: %w", err)
	}
	if !methodActive {
		return models.PembayaranHarianResult{}, ErrMetodeTidakTersedia
	}

	result, err := createDailyPayment(ctx, repository, anggota, userID, metode, hargaHarian)
	if err != nil {
		return models.PembayaranHarianResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return models.PembayaranHarianResult{}, fmt.Errorf("menyelesaikan transaksi pendaftaran harian: %w", err)
	}
	return result, nil
}

func isPaymentMethodActive(ctx context.Context, repository *repositories.Repository, method string) (bool, error) {
	settings, err := repository.ListPengaturan(ctx)
	if err != nil {
		return false, err
	}
	for _, setting := range settings {
		if setting.Kunci == "metode_"+method {
			return strings.EqualFold(setting.Nilai, "aktif"), nil
		}
	}
	return false, nil
}

func getActivePromotion(ctx context.Context, repository *repositories.Repository, id int64) (*models.Promosi, error) {
	promotions, err := repository.ListPromosiAktif(ctx, time.Now())
	if err != nil {
		return nil, err
	}
	for i := range promotions {
		if promotions[i].ID == id {
			return &promotions[i], nil
		}
	}
	return nil, ErrPromosiTidakTersedia
}

func dailyPriceCents(ctx context.Context, repository *repositories.Repository) (int64, error) {
	setting, err := repository.GetPengaturan(ctx, "harga_harian")
	if err != nil {
		return 0, err
	}
	price, err := parseMoneyCents(setting.Nilai)
	if err != nil || price <= 0 {
		return 0, errors.New("harga harian pada pengaturan tidak valid")
	}
	return price, nil
}

func createDailyPayment(
	ctx context.Context,
	repository *repositories.Repository,
	anggota models.Anggota,
	userID int64,
	metode string,
	hargaCents int64,
) (models.PembayaranHarianResult, error) {
	pembayaran := models.Pembayaran{
		IDAnggota:     anggota.ID,
		IDPengguna:    userID,
		Jenis:         "harian",
		Metode:        metode,
		HargaDasar:    formatMoneyCents(hargaCents),
		TotalPotongan: formatMoneyCents(0),
		TotalBayar:    formatMoneyCents(hargaCents),
	}
	if err := repository.CreatePembayaran(ctx, &pembayaran); err != nil {
		return models.PembayaranHarianResult{}, fmt.Errorf("menyimpan pembayaran harian: %w", err)
	}

	paymentID := pembayaran.ID
	keterangan := "Pembayaran harian - " + anggota.Nama + " (" + strings.ToUpper(metode) + ")"
	transaksi := models.TransaksiKeuangan{
		IDPembayaran: &paymentID,
		IDPengguna:   userID,
		Jenis:        "pemasukan",
		Kategori:     "Harian Anggota",
		Jumlah:       formatMoneyCents(hargaCents),
		Keterangan:   &keterangan,
		Tanggal:      dateOnlyUTC(time.Now()),
		Otomatis:     true,
	}
	if err := repository.CreateTransaksiKeuangan(ctx, &transaksi); err != nil {
		return models.PembayaranHarianResult{}, fmt.Errorf("menyimpan pemasukan pembayaran harian: %w", err)
	}

	kunjungan := models.Kunjungan{
		IDAnggota:        anggota.ID,
		IDPengguna:       userID,
		StatusSaatDatang: "bayar_harian",
	}
	if err := repository.CreateKunjungan(ctx, &kunjungan); err != nil {
		return models.PembayaranHarianResult{}, fmt.Errorf("mencatat kunjungan harian: %w", err)
	}

	paymentDetail, err := repository.GetPembayaranByID(ctx, pembayaran.ID)
	if err != nil {
		return models.PembayaranHarianResult{}, fmt.Errorf("membaca pembayaran harian yang baru disimpan: %w", err)
	}
	return models.PembayaranHarianResult{
		Anggota:     anggota,
		Pembayaran:  paymentDetail,
		IDKunjungan: kunjungan.ID,
	}, nil
}

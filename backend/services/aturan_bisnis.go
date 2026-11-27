package services

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const promotionDiscountCents int64 = 1000000

var (
	ErrPendaftaranTidakValid = errors.New("data pendaftaran tidak valid")
	ErrTeleponSudahTerdaftar = errors.New("nomor telepon sudah terdaftar")
	ErrPaketTidakTersedia    = errors.New("paket tidak tersedia")
	ErrPromosiTidakTersedia  = errors.New("promosi tidak tersedia")
	ErrMetodeTidakTersedia   = errors.New("metode pembayaran tidak tersedia")
	ErrBelumAdaKeanggotaan   = errors.New("anggota belum memiliki keanggotaan")
	ErrAnggotaMasihAktif     = errors.New("anggota masih memiliki keanggotaan aktif")
)

var nomorTeleponPattern = regexp.MustCompile(`^(\+62|0)[0-9]{8,13}$`)

func normalizeAndValidatePhone(value string) (string, error) {
	value = strings.NewReplacer(" ", "", "-", "").Replace(strings.TrimSpace(value))
	if !nomorTeleponPattern.MatchString(value) {
		return "", ErrPendaftaranTidakValid
	}
	return value, nil
}

func normalizePaymentMethod(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if value != "tunai" && value != "qris" && value != "transfer" {
		return "", ErrMetodeTidakTersedia
	}
	return value, nil
}

func tanggalBerakhir(tanggalMulai time.Time, durasiBulan int) time.Time {
	target := time.Date(
		tanggalMulai.Year(),
		tanggalMulai.Month()+time.Month(durasiBulan),
		1,
		0, 0, 0, 0,
		tanggalMulai.Location(),
	)
	hariTerakhir := time.Date(target.Year(), target.Month()+1, 0, 0, 0, 0, 0, target.Location()).Day()
	hariMulai := tanggalMulai.Day()
	if hariMulai > hariTerakhir {
		hariMulai = hariTerakhir
	}
	return time.Date(target.Year(), target.Month(), hariMulai, 0, 0, 0, 0, target.Location())
}

func parseMoneyCents(value string) (int64, error) {
	value = strings.TrimSpace(value)
	parts := strings.Split(value, ".")
	if len(parts) > 2 || parts[0] == "" {
		return 0, errors.New("format nominal tidak valid")
	}
	for _, digit := range parts[0] {
		if digit < '0' || digit > '9' {
			return 0, errors.New("format nominal tidak valid")
		}
	}

	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, err
	}
	fraction := "00"
	if len(parts) == 2 {
		if len(parts[1]) > 2 {
			return 0, errors.New("nominal hanya mendukung dua angka desimal")
		}
		for _, digit := range parts[1] {
			if digit < '0' || digit > '9' {
				return 0, errors.New("format nominal tidak valid")
			}
		}
		fraction = parts[1] + strings.Repeat("0", 2-len(parts[1]))
	}
	decimal, err := strconv.ParseInt(fraction, 10, 64)
	if err != nil {
		return 0, err
	}
	const maxInt64 = int64(1<<63 - 1)
	if whole > (maxInt64-decimal)/100 {
		return 0, errors.New("nominal terlalu besar")
	}
	return whole*100 + decimal, nil
}

func formatMoneyCents(value int64) string {
	return strconv.FormatInt(value/100, 10) + "." + twoDigits(value%100)
}

func twoDigits(value int64) string {
	if value < 10 {
		return "0" + strconv.FormatInt(value, 10)
	}
	return strconv.FormatInt(value, 10)
}

func validateMemberName(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || utf8.RuneCountInString(value) > 100 {
		return ""
	}
	return value
}

package repositories

import (
	"context"
	"time"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
)

func (r *Repository) CountAnggotaAktifPadaTanggal(ctx context.Context, tanggal time.Time) (int64, error) {
	var count int64
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM anggota AS a
		JOIN keanggotaan AS k
			ON k.id_keanggotaan = (
				SELECT k2.id_keanggotaan
				FROM keanggotaan AS k2
				WHERE k2.id_anggota = a.id_anggota
					AND k2.tanggal_mulai <= ?
				ORDER BY k2.tanggal_mulai DESC, k2.id_keanggotaan DESC
				LIMIT 1
			)
		WHERE k.tanggal_berakhir >= ?
	`, tanggal.Format("2006-01-02"), tanggal.Format("2006-01-02")).Scan(&count)
	return count, err
}

func (r *Repository) CountAnggotaBaruPeriode(ctx context.Context, mulai, akhir time.Time) (int64, error) {
	var count int64
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM anggota AS a
		WHERE a.tanggal_daftar >= ? AND a.tanggal_daftar < ?
			AND EXISTS (
				SELECT 1
				FROM keanggotaan AS k
				WHERE k.id_anggota = a.id_anggota
			)
	`, mulai.Format("2006-01-02"), akhir.Format("2006-01-02")).Scan(&count)
	return count, err
}

func (r *Repository) ListAnggotaSegeraBerakhir(ctx context.Context, tanggal, batas time.Time) ([]models.LaporanAnggotaSegeraBerakhir, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT a.id_anggota, a.nama, a.no_telepon, k.tanggal_berakhir
		FROM anggota AS a
		JOIN keanggotaan AS k
			ON k.id_keanggotaan = (
				SELECT k2.id_keanggotaan
				FROM keanggotaan AS k2
				WHERE k2.id_anggota = a.id_anggota
					AND k2.tanggal_mulai <= ?
				ORDER BY k2.tanggal_mulai DESC, k2.id_keanggotaan DESC
				LIMIT 1
			)
		WHERE k.tanggal_berakhir >= ? AND k.tanggal_berakhir <= ?
		ORDER BY k.tanggal_berakhir, a.nama, a.id_anggota
	`, tanggal.Format("2006-01-02"), tanggal.Format("2006-01-02"), batas.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	anggota := make([]models.LaporanAnggotaSegeraBerakhir, 0)
	for rows.Next() {
		var item models.LaporanAnggotaSegeraBerakhir
		if err := rows.Scan(&item.IDAnggota, &item.Nama, &item.NoTelepon, &item.TanggalBerakhir); err != nil {
			return nil, err
		}
		anggota = append(anggota, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return anggota, nil
}

func (r *Repository) ListPendaftaranBulanan(ctx context.Context, mulai, akhir time.Time) ([]models.LaporanPendaftaranBulanan, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT DATE_FORMAT(a.tanggal_daftar, '%Y-%m') AS bulan, COUNT(*) AS jumlah
		FROM anggota AS a
		WHERE a.tanggal_daftar >= ? AND a.tanggal_daftar < ?
			AND EXISTS (
				SELECT 1
				FROM keanggotaan AS k
				WHERE k.id_anggota = a.id_anggota
			)
		GROUP BY DATE_FORMAT(a.tanggal_daftar, '%Y-%m')
		ORDER BY bulan
	`, mulai.Format("2006-01-02"), akhir.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pendaftaran := make([]models.LaporanPendaftaranBulanan, 0)
	for rows.Next() {
		var item models.LaporanPendaftaranBulanan
		if err := rows.Scan(&item.Bulan, &item.Jumlah); err != nil {
			return nil, err
		}
		pendaftaran = append(pendaftaran, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return pendaftaran, nil
}

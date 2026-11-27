package repositories

import (
	"context"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
)

func (r *Repository) GetKeanggotaanTerbaru(ctx context.Context, idAnggota int64) (models.Keanggotaan, error) {
	var keanggotaan models.Keanggotaan
	err := r.db.QueryRowContext(ctx, `
		SELECT id_keanggotaan, id_anggota, id_paket, tanggal_mulai, tanggal_berakhir
		FROM keanggotaan
		WHERE id_anggota = ?
		ORDER BY tanggal_mulai DESC, id_keanggotaan DESC
		LIMIT 1
	`, idAnggota).Scan(
		&keanggotaan.ID,
		&keanggotaan.IDAnggota,
		&keanggotaan.IDPaket,
		&keanggotaan.TanggalMulai,
		&keanggotaan.TanggalBerakhir,
	)
	return keanggotaan, err
}

func (r *Repository) CreateKeanggotaan(ctx context.Context, keanggotaan *models.Keanggotaan) error {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO keanggotaan (id_anggota, id_paket, tanggal_mulai, tanggal_berakhir)
		VALUES (?, ?, ?, ?)
	`, keanggotaan.IDAnggota, keanggotaan.IDPaket, keanggotaan.TanggalMulai, keanggotaan.TanggalBerakhir)
	if err != nil {
		return err
	}
	keanggotaan.ID, err = result.LastInsertId()
	return err
}

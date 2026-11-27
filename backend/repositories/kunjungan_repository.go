package repositories

import (
	"context"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
)

func (r *Repository) ListKunjunganByAnggota(ctx context.Context, idAnggota int64) ([]models.Kunjungan, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id_kunjungan, id_anggota, id_pengguna, waktu_datang, status_saat_datang
		FROM kunjungan
		WHERE id_anggota = ?
		ORDER BY waktu_datang DESC, id_kunjungan DESC
	`, idAnggota)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	kunjunganList := make([]models.Kunjungan, 0)
	for rows.Next() {
		var kunjungan models.Kunjungan
		if err := rows.Scan(
			&kunjungan.ID,
			&kunjungan.IDAnggota,
			&kunjungan.IDPengguna,
			&kunjungan.WaktuDatang,
			&kunjungan.StatusSaatDatang,
		); err != nil {
			return nil, err
		}
		kunjunganList = append(kunjunganList, kunjungan)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return kunjunganList, nil
}

func (r *Repository) CreateKunjungan(ctx context.Context, kunjungan *models.Kunjungan) error {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO kunjungan (id_anggota, id_pengguna, status_saat_datang)
		VALUES (?, ?, ?)
	`, kunjungan.IDAnggota, kunjungan.IDPengguna, kunjungan.StatusSaatDatang)
	if err != nil {
		return err
	}
	kunjungan.ID, err = result.LastInsertId()
	return err
}

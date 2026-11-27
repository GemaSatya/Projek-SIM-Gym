package repositories

import (
	"context"
	"database/sql"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
)

func (r *Repository) ListPelanggaran(ctx context.Context) ([]models.Pelanggaran, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id_pelanggaran, id_anggota, id_peraturan, id_pengguna, tanggal, catatan
		FROM pelanggaran
		ORDER BY tanggal DESC, id_pelanggaran DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pelanggaranList := make([]models.Pelanggaran, 0)
	for rows.Next() {
		var pelanggaran models.Pelanggaran
		var catatan sql.NullString
		if err := rows.Scan(
			&pelanggaran.ID,
			&pelanggaran.IDAnggota,
			&pelanggaran.IDPeraturan,
			&pelanggaran.IDPengguna,
			&pelanggaran.Tanggal,
			&catatan,
		); err != nil {
			return nil, err
		}
		if catatan.Valid {
			pelanggaran.Catatan = &catatan.String
		}
		pelanggaranList = append(pelanggaranList, pelanggaran)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return pelanggaranList, nil
}

func (r *Repository) ListPelanggaranByAnggota(ctx context.Context, idAnggota int64) ([]models.Pelanggaran, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id_pelanggaran, id_anggota, id_peraturan, id_pengguna, tanggal, catatan
		FROM pelanggaran
		WHERE id_anggota = ?
		ORDER BY tanggal DESC, id_pelanggaran DESC
	`, idAnggota)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pelanggaranList := make([]models.Pelanggaran, 0)
	for rows.Next() {
		var pelanggaran models.Pelanggaran
		if err := rows.Scan(
			&pelanggaran.ID,
			&pelanggaran.IDAnggota,
			&pelanggaran.IDPeraturan,
			&pelanggaran.IDPengguna,
			&pelanggaran.Tanggal,
			&pelanggaran.Catatan,
		); err != nil {
			return nil, err
		}
		pelanggaranList = append(pelanggaranList, pelanggaran)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return pelanggaranList, nil
}

func (r *Repository) CreatePelanggaran(ctx context.Context, pelanggaran *models.Pelanggaran) error {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO pelanggaran (id_anggota, id_peraturan, id_pengguna, tanggal, catatan)
		VALUES (?, ?, ?, ?, ?)
	`,
		pelanggaran.IDAnggota,
		pelanggaran.IDPeraturan,
		pelanggaran.IDPengguna,
		pelanggaran.Tanggal,
		pelanggaran.Catatan,
	)
	if err != nil {
		return err
	}
	pelanggaran.ID, err = result.LastInsertId()
	return err
}

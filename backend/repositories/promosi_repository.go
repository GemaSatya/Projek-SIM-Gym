package repositories

import (
	"context"
	"time"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
)

func (r *Repository) ListPromosiAktif(ctx context.Context, padaTanggal time.Time) ([]models.Promosi, error) {
	tanggal := padaTanggal.Format("2006-01-02")
	rows, err := r.db.QueryContext(ctx, `
		SELECT id_promosi, nama_promosi, tanggal_mulai, tanggal_selesai, potongan, status
		FROM promosi
		WHERE status = ? AND tanggal_mulai <= ? AND tanggal_selesai >= ?
		ORDER BY tanggal_mulai, id_promosi
	`, "aktif", tanggal, tanggal)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	promosiList := make([]models.Promosi, 0)
	for rows.Next() {
		var promosi models.Promosi
		if err := rows.Scan(
			&promosi.ID,
			&promosi.Nama,
			&promosi.TanggalMulai,
			&promosi.TanggalSelesai,
			&promosi.Potongan,
			&promosi.Status,
		); err != nil {
			return nil, err
		}
		promosiList = append(promosiList, promosi)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return promosiList, nil
}

func (r *Repository) ListPromosi(ctx context.Context) ([]models.Promosi, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id_promosi, nama_promosi, tanggal_mulai, tanggal_selesai, potongan, status
		FROM promosi
		ORDER BY tanggal_mulai DESC, id_promosi DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	promosiList := make([]models.Promosi, 0)
	for rows.Next() {
		var promosi models.Promosi
		if err := rows.Scan(
			&promosi.ID,
			&promosi.Nama,
			&promosi.TanggalMulai,
			&promosi.TanggalSelesai,
			&promosi.Potongan,
			&promosi.Status,
		); err != nil {
			return nil, err
		}
		promosiList = append(promosiList, promosi)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return promosiList, nil
}

func (r *Repository) GetPromosiByID(ctx context.Context, id int64) (models.Promosi, error) {
	var promosi models.Promosi
	err := r.db.QueryRowContext(ctx, `
		SELECT id_promosi, nama_promosi, tanggal_mulai, tanggal_selesai, potongan, status
		FROM promosi
		WHERE id_promosi = ?
	`, id).Scan(
		&promosi.ID,
		&promosi.Nama,
		&promosi.TanggalMulai,
		&promosi.TanggalSelesai,
		&promosi.Potongan,
		&promosi.Status,
	)
	return promosi, err
}

func (r *Repository) CreatePromosi(ctx context.Context, promosi *models.Promosi) error {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO promosi (nama_promosi, tanggal_mulai, tanggal_selesai, potongan, status)
		VALUES (?, ?, ?, ?, ?)
	`, promosi.Nama, promosi.TanggalMulai, promosi.TanggalSelesai, promosi.Potongan, promosi.Status)
	if err != nil {
		return err
	}
	promosi.ID, err = result.LastInsertId()
	return err
}

func (r *Repository) UpdatePromosi(ctx context.Context, promosi models.Promosi) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE promosi
		SET nama_promosi = ?, tanggal_mulai = ?, tanggal_selesai = ?, potongan = ?, status = ?
		WHERE id_promosi = ?
	`, promosi.Nama, promosi.TanggalMulai, promosi.TanggalSelesai, promosi.Potongan, promosi.Status, promosi.ID)
	return err
}

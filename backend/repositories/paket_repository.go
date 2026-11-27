package repositories

import (
	"context"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
)

func (r *Repository) ListPaketAktif(ctx context.Context) ([]models.Paket, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id_paket, nama_paket, durasi_bulan, harga, status
		FROM paket
		WHERE status = ?
		ORDER BY nama_paket, id_paket
	`, "aktif")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	paketList := make([]models.Paket, 0)
	for rows.Next() {
		var paket models.Paket
		if err := rows.Scan(&paket.ID, &paket.Nama, &paket.DurasiBulan, &paket.Harga, &paket.Status); err != nil {
			return nil, err
		}
		paketList = append(paketList, paket)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return paketList, nil
}

func (r *Repository) GetPaketByID(ctx context.Context, id int64) (models.Paket, error) {
	var paket models.Paket
	err := r.db.QueryRowContext(ctx, `
		SELECT id_paket, nama_paket, durasi_bulan, harga, status
		FROM paket
		WHERE id_paket = ?
	`, id).Scan(&paket.ID, &paket.Nama, &paket.DurasiBulan, &paket.Harga, &paket.Status)
	return paket, err
}

func (r *Repository) GetPaketSatuBulanAktif(ctx context.Context) (models.Paket, error) {
	var paket models.Paket
	err := r.db.QueryRowContext(ctx, `
		SELECT id_paket, nama_paket, durasi_bulan, harga, status
		FROM paket
		WHERE durasi_bulan = 1 AND status = 'aktif'
		ORDER BY id_paket
		LIMIT 1
	`).Scan(&paket.ID, &paket.Nama, &paket.DurasiBulan, &paket.Harga, &paket.Status)
	return paket, err
}

func (r *Repository) CreatePaket(ctx context.Context, paket *models.Paket) error {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO paket (nama_paket, durasi_bulan, harga, status)
		VALUES (?, ?, ?, ?)
	`, paket.Nama, paket.DurasiBulan, paket.Harga, paket.Status)
	if err != nil {
		return err
	}
	paket.ID, err = result.LastInsertId()
	return err
}

func (r *Repository) UpdateHargaPaket(ctx context.Context, id int64, harga string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE paket
		SET harga = ?
		WHERE id_paket = ? AND durasi_bulan = 1 AND status = 'aktif'
	`, harga, id)
	return err
}

func (r *Repository) UpdatePaket(ctx context.Context, paket models.Paket) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE paket
		SET nama_paket = ?, durasi_bulan = ?, harga = ?, status = ?
		WHERE id_paket = ?
	`, paket.Nama, paket.DurasiBulan, paket.Harga, paket.Status, paket.ID)
	return err
}

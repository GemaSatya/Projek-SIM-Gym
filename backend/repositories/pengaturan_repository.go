package repositories

import (
	"context"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
)

func (r *Repository) ListPengaturan(ctx context.Context) ([]models.Pengaturan, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT kunci, nilai, updated_at
		FROM pengaturan
		ORDER BY kunci
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pengaturanList := make([]models.Pengaturan, 0)
	for rows.Next() {
		var pengaturan models.Pengaturan
		if err := rows.Scan(&pengaturan.Kunci, &pengaturan.Nilai, &pengaturan.UpdatedAt); err != nil {
			return nil, err
		}
		pengaturanList = append(pengaturanList, pengaturan)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return pengaturanList, nil
}

func (r *Repository) GetPengaturan(ctx context.Context, kunci string) (models.Pengaturan, error) {
	var pengaturan models.Pengaturan
	err := r.db.QueryRowContext(ctx, `
		SELECT kunci, nilai, updated_at
		FROM pengaturan
		WHERE kunci = ?
	`, kunci).Scan(&pengaturan.Kunci, &pengaturan.Nilai, &pengaturan.UpdatedAt)
	return pengaturan, err
}

func (r *Repository) SetPengaturan(ctx context.Context, pengaturan models.Pengaturan) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO pengaturan (kunci, nilai)
		VALUES (?, ?)
		ON DUPLICATE KEY UPDATE nilai = VALUES(nilai)
	`, pengaturan.Kunci, pengaturan.Nilai)
	return err
}

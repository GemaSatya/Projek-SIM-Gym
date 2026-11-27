package repositories

import (
	"context"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
)

func (r *Repository) ListPeraturanAktif(ctx context.Context) ([]models.Peraturan, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id_peraturan, isi, status
		FROM peraturan
		WHERE status = ?
		ORDER BY id_peraturan
	`, "aktif")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	peraturanList := make([]models.Peraturan, 0)
	for rows.Next() {
		var peraturan models.Peraturan
		if err := rows.Scan(&peraturan.ID, &peraturan.Isi, &peraturan.Status); err != nil {
			return nil, err
		}
		peraturanList = append(peraturanList, peraturan)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return peraturanList, nil
}

func (r *Repository) ListPeraturan(ctx context.Context) ([]models.Peraturan, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id_peraturan, isi, status
		FROM peraturan
		ORDER BY id_peraturan
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	peraturanList := make([]models.Peraturan, 0)
	for rows.Next() {
		var peraturan models.Peraturan
		if err := rows.Scan(&peraturan.ID, &peraturan.Isi, &peraturan.Status); err != nil {
			return nil, err
		}
		peraturanList = append(peraturanList, peraturan)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return peraturanList, nil
}

func (r *Repository) GetPeraturanByID(ctx context.Context, id int64) (models.Peraturan, error) {
	var peraturan models.Peraturan
	err := r.db.QueryRowContext(ctx, `
		SELECT id_peraturan, isi, status
		FROM peraturan
		WHERE id_peraturan = ?
	`, id).Scan(&peraturan.ID, &peraturan.Isi, &peraturan.Status)
	return peraturan, err
}

func (r *Repository) CreatePeraturan(ctx context.Context, peraturan *models.Peraturan) error {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO peraturan (isi, status)
		VALUES (?, ?)
	`, peraturan.Isi, peraturan.Status)
	if err != nil {
		return err
	}
	peraturan.ID, err = result.LastInsertId()
	return err
}

func (r *Repository) UpdatePeraturan(ctx context.Context, peraturan models.Peraturan) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE peraturan
		SET isi = ?, status = ?
		WHERE id_peraturan = ?
	`, peraturan.Isi, peraturan.Status, peraturan.ID)
	return err
}

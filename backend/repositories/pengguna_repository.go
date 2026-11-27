package repositories

import (
	"context"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
)

func (r *Repository) ListPengguna(ctx context.Context) ([]models.Pengguna, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id_pengguna, nama, username, peran, status, created_at
		FROM pengguna
		ORDER BY nama, id_pengguna
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	penggunaList := make([]models.Pengguna, 0)
	for rows.Next() {
		var pengguna models.Pengguna
		if err := rows.Scan(
			&pengguna.ID,
			&pengguna.Nama,
			&pengguna.Username,
			&pengguna.Peran,
			&pengguna.Status,
			&pengguna.CreatedAt,
		); err != nil {
			return nil, err
		}
		penggunaList = append(penggunaList, pengguna)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return penggunaList, nil
}

func (r *Repository) GetPenggunaByUsername(ctx context.Context, username string) (models.Pengguna, error) {
	var pengguna models.Pengguna
	err := r.db.QueryRowContext(ctx, `
		SELECT id_pengguna, nama, username, password_hash, peran, status, created_at
		FROM pengguna
		WHERE username = ?
	`, username).Scan(
		&pengguna.ID,
		&pengguna.Nama,
		&pengguna.Username,
		&pengguna.PasswordHash,
		&pengguna.Peran,
		&pengguna.Status,
		&pengguna.CreatedAt,
	)
	return pengguna, err
}

func (r *Repository) GetPenggunaByID(ctx context.Context, id int64) (models.Pengguna, error) {
	var pengguna models.Pengguna
	err := r.db.QueryRowContext(ctx, `
		SELECT id_pengguna, nama, username, peran, status, created_at
		FROM pengguna
		WHERE id_pengguna = ?
	`, id).Scan(
		&pengguna.ID,
		&pengguna.Nama,
		&pengguna.Username,
		&pengguna.Peran,
		&pengguna.Status,
		&pengguna.CreatedAt,
	)
	return pengguna, err
}

func (r *Repository) CountPenggunaPemilikAktif(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM pengguna
		WHERE peran = 'pemilik' AND status = 'aktif'
	`).Scan(&count)
	return count, err
}

func (r *Repository) CreatePengguna(ctx context.Context, pengguna *models.Pengguna) error {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO pengguna (nama, username, password_hash, peran, status)
		VALUES (?, ?, ?, ?, ?)
	`, pengguna.Nama, pengguna.Username, pengguna.PasswordHash, pengguna.Peran, pengguna.Status)
	if err != nil {
		return err
	}
	pengguna.ID, err = result.LastInsertId()
	return err
}

func (r *Repository) UpdatePengguna(ctx context.Context, pengguna models.Pengguna) error {
	var err error
	if pengguna.PasswordHash == "" {
		_, err = r.db.ExecContext(ctx, `
			UPDATE pengguna
			SET nama = ?, username = ?, peran = ?, status = ?
			WHERE id_pengguna = ?
		`, pengguna.Nama, pengguna.Username, pengguna.Peran, pengguna.Status, pengguna.ID)
	} else {
		_, err = r.db.ExecContext(ctx, `
			UPDATE pengguna
			SET nama = ?, username = ?, password_hash = ?, peran = ?, status = ?
			WHERE id_pengguna = ?
		`, pengguna.Nama, pengguna.Username, pengguna.PasswordHash, pengguna.Peran, pengguna.Status, pengguna.ID)
	}
	return err
}

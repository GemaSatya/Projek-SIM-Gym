package repositories

import (
	"context"
	"encoding/json"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
)

func (r *Repository) ListAlatAktif(ctx context.Context) ([]models.Alat, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id_alat, nama_alat, otot_target, cara_penggunaan, status
		FROM alat
		WHERE status = ?
		ORDER BY nama_alat, id_alat
	`, "aktif")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	alatList := make([]models.Alat, 0)
	for rows.Next() {
		var alat models.Alat
		var caraPenggunaan []byte
		if err := rows.Scan(&alat.ID, &alat.Nama, &alat.OtotTarget, &caraPenggunaan, &alat.Status); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(caraPenggunaan, &alat.CaraPenggunaan); err != nil {
			return nil, err
		}
		alatList = append(alatList, alat)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return alatList, nil
}

func (r *Repository) ListAlat(ctx context.Context) ([]models.Alat, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id_alat, nama_alat, otot_target, cara_penggunaan, status
		FROM alat
		ORDER BY nama_alat, id_alat
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	alatList := make([]models.Alat, 0)
	for rows.Next() {
		var alat models.Alat
		var caraPenggunaan []byte
		if err := rows.Scan(&alat.ID, &alat.Nama, &alat.OtotTarget, &caraPenggunaan, &alat.Status); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(caraPenggunaan, &alat.CaraPenggunaan); err != nil {
			return nil, err
		}
		alatList = append(alatList, alat)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return alatList, nil
}

func (r *Repository) GetAlatByID(ctx context.Context, id int64) (models.Alat, error) {
	var alat models.Alat
	var caraPenggunaan []byte
	err := r.db.QueryRowContext(ctx, `
		SELECT id_alat, nama_alat, otot_target, cara_penggunaan, status
		FROM alat
		WHERE id_alat = ?
	`, id).Scan(&alat.ID, &alat.Nama, &alat.OtotTarget, &caraPenggunaan, &alat.Status)
	if err != nil {
		return models.Alat{}, err
	}
	if err := json.Unmarshal(caraPenggunaan, &alat.CaraPenggunaan); err != nil {
		return models.Alat{}, err
	}
	return alat, nil
}

func (r *Repository) CreateAlat(ctx context.Context, alat *models.Alat) error {
	caraPenggunaan, err := json.Marshal(alat.CaraPenggunaan)
	if err != nil {
		return err
	}
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO alat (nama_alat, otot_target, cara_penggunaan, status)
		VALUES (?, ?, ?, ?)
	`, alat.Nama, alat.OtotTarget, caraPenggunaan, alat.Status)
	if err != nil {
		return err
	}
	alat.ID, err = result.LastInsertId()
	return err
}

func (r *Repository) UpdateAlat(ctx context.Context, alat models.Alat) error {
	caraPenggunaan, err := json.Marshal(alat.CaraPenggunaan)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `
		UPDATE alat
		SET nama_alat = ?, otot_target = ?, cara_penggunaan = ?, status = ?
		WHERE id_alat = ?
	`, alat.Nama, alat.OtotTarget, caraPenggunaan, alat.Status, alat.ID)
	return err
}

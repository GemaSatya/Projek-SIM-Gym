package repositories

import (
	"context"
	"database/sql"
	"strings"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
)

func (r *Repository) ListAnggota(ctx context.Context, search string) ([]models.AnggotaListItem, error) {
	query := `
		SELECT
			a.id_anggota, a.nama, a.no_telepon, a.tanggal_daftar, a.created_at,
			k.id_keanggotaan, k.id_paket, p.nama_paket, k.tanggal_mulai, k.tanggal_berakhir
		FROM anggota AS a
		LEFT JOIN keanggotaan AS k
			ON k.id_keanggotaan = (
				SELECT k2.id_keanggotaan
				FROM keanggotaan AS k2
				WHERE k2.id_anggota = a.id_anggota
				ORDER BY k2.tanggal_mulai DESC, k2.id_keanggotaan DESC
				LIMIT 1
			)
		LEFT JOIN paket AS p ON p.id_paket = k.id_paket
	`
	args := []any{}
	if search = strings.TrimSpace(search); search != "" {
		query += ` WHERE a.nama LIKE ? OR a.no_telepon LIKE ?`
		term := "%" + search + "%"
		args = append(args, term, term)
	}
	query += ` ORDER BY a.nama, a.id_anggota`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	anggotaList := make([]models.AnggotaListItem, 0)
	for rows.Next() {
		var item models.AnggotaListItem
		var idKeanggotaan, idPaket sql.NullInt64
		var namaPaket sql.NullString
		var tanggalMulai, tanggalBerakhir sql.NullTime
		if err := rows.Scan(
			&item.ID,
			&item.Nama,
			&item.NoTelepon,
			&item.TanggalDaftar,
			&item.CreatedAt,
			&idKeanggotaan,
			&idPaket,
			&namaPaket,
			&tanggalMulai,
			&tanggalBerakhir,
		); err != nil {
			return nil, err
		}
		if idKeanggotaan.Valid {
			item.KeanggotaanTerbaru = &models.KeanggotaanRingkas{
				ID:              idKeanggotaan.Int64,
				IDPaket:         idPaket.Int64,
				NamaPaket:       namaPaket.String,
				TanggalMulai:    tanggalMulai.Time,
				TanggalBerakhir: tanggalBerakhir.Time,
			}
		}
		anggotaList = append(anggotaList, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return anggotaList, nil
}

func (r *Repository) GetAnggotaByID(ctx context.Context, id int64) (models.Anggota, error) {
	var anggota models.Anggota
	err := r.db.QueryRowContext(ctx, `
		SELECT id_anggota, nama, no_telepon, tanggal_daftar, created_at
		FROM anggota
		WHERE id_anggota = ?
	`, id).Scan(
		&anggota.ID,
		&anggota.Nama,
		&anggota.NoTelepon,
		&anggota.TanggalDaftar,
		&anggota.CreatedAt,
	)
	return anggota, err
}

func (r *Repository) AnggotaExistsByNoTelepon(ctx context.Context, noTelepon string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM anggota
			WHERE no_telepon = ?
		)
	`, noTelepon).Scan(&exists)
	return exists, err
}

func (r *Repository) GetAnggotaByNoTelepon(ctx context.Context, noTelepon string) (models.Anggota, error) {
	var anggota models.Anggota
	err := r.db.QueryRowContext(ctx, `
		SELECT id_anggota, nama, no_telepon, tanggal_daftar, created_at
		FROM anggota
		WHERE no_telepon = ?
		ORDER BY id_anggota DESC
		LIMIT 1
	`, noTelepon).Scan(
		&anggota.ID,
		&anggota.Nama,
		&anggota.NoTelepon,
		&anggota.TanggalDaftar,
		&anggota.CreatedAt,
	)
	return anggota, err
}

func (r *Repository) CreateAnggota(ctx context.Context, anggota *models.Anggota) error {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO anggota (nama, no_telepon, tanggal_daftar)
		VALUES (?, ?, ?)
	`, anggota.Nama, anggota.NoTelepon, anggota.TanggalDaftar)
	if err != nil {
		return err
	}
	anggota.ID, err = result.LastInsertId()
	return err
}

func (r *Repository) UpdateAnggota(ctx context.Context, anggota models.Anggota) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE anggota
		SET nama = ?, no_telepon = ?, tanggal_daftar = ?
		WHERE id_anggota = ?
	`, anggota.Nama, anggota.NoTelepon, anggota.TanggalDaftar, anggota.ID)
	return err
}

package repositories

import (
	"context"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
)

func (r *Repository) ListPembayaran(ctx context.Context) ([]models.PembayaranDetail, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT p.id_pembayaran, p.id_anggota, p.id_keanggotaan, p.id_promosi, p.id_pengguna,
			p.jenis, p.metode, p.harga_dasar, p.total_potongan, p.total_bayar, p.waktu_bayar,
			a.nama
		FROM pembayaran AS p
		INNER JOIN anggota AS a ON a.id_anggota = p.id_anggota
		ORDER BY p.waktu_bayar DESC, p.id_pembayaran DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pembayaranList := make([]models.PembayaranDetail, 0)
	for rows.Next() {
		var pembayaran models.PembayaranDetail
		if err := scanPembayaranDetail(rows, &pembayaran); err != nil {
			return nil, err
		}
		pembayaranList = append(pembayaranList, pembayaran)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return pembayaranList, nil
}

func (r *Repository) GetPembayaranByID(ctx context.Context, id int64) (models.PembayaranDetail, error) {
	var pembayaran models.PembayaranDetail
	err := scanPembayaranDetail(r.db.QueryRowContext(ctx, `
		SELECT p.id_pembayaran, p.id_anggota, p.id_keanggotaan, p.id_promosi, p.id_pengguna,
			p.jenis, p.metode, p.harga_dasar, p.total_potongan, p.total_bayar, p.waktu_bayar,
			a.nama
		FROM pembayaran AS p
		INNER JOIN anggota AS a ON a.id_anggota = p.id_anggota
		WHERE p.id_pembayaran = ?
	`, id), &pembayaran)
	return pembayaran, err
}

func (r *Repository) ListPembayaranByAnggota(ctx context.Context, idAnggota int64) ([]models.Pembayaran, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id_pembayaran, id_anggota, id_keanggotaan, id_promosi, id_pengguna,
			jenis, metode, harga_dasar, total_potongan, total_bayar, waktu_bayar
		FROM pembayaran
		WHERE id_anggota = ?
		ORDER BY waktu_bayar DESC, id_pembayaran DESC
	`, idAnggota)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pembayaranList := make([]models.Pembayaran, 0)
	for rows.Next() {
		var pembayaran models.Pembayaran
		if err := rows.Scan(
			&pembayaran.ID,
			&pembayaran.IDAnggota,
			&pembayaran.IDKeanggotaan,
			&pembayaran.IDPromosi,
			&pembayaran.IDPengguna,
			&pembayaran.Jenis,
			&pembayaran.Metode,
			&pembayaran.HargaDasar,
			&pembayaran.TotalPotongan,
			&pembayaran.TotalBayar,
			&pembayaran.WaktuBayar,
		); err != nil {
			return nil, err
		}
		pembayaranList = append(pembayaranList, pembayaran)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return pembayaranList, nil
}

type pembayaranDetailScanner interface {
	Scan(...any) error
}

func scanPembayaranDetail(scanner pembayaranDetailScanner, pembayaran *models.PembayaranDetail) error {
	return scanner.Scan(
		&pembayaran.ID,
		&pembayaran.IDAnggota,
		&pembayaran.IDKeanggotaan,
		&pembayaran.IDPromosi,
		&pembayaran.IDPengguna,
		&pembayaran.Jenis,
		&pembayaran.Metode,
		&pembayaran.HargaDasar,
		&pembayaran.TotalPotongan,
		&pembayaran.TotalBayar,
		&pembayaran.WaktuBayar,
		&pembayaran.NamaAnggota,
	)
}

func (r *Repository) CreatePembayaran(ctx context.Context, pembayaran *models.Pembayaran) error {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO pembayaran (
			id_anggota, id_keanggotaan, id_promosi, id_pengguna,
			jenis, metode, harga_dasar, total_potongan, total_bayar
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		pembayaran.IDAnggota,
		pembayaran.IDKeanggotaan,
		pembayaran.IDPromosi,
		pembayaran.IDPengguna,
		pembayaran.Jenis,
		pembayaran.Metode,
		pembayaran.HargaDasar,
		pembayaran.TotalPotongan,
		pembayaran.TotalBayar,
	)
	if err != nil {
		return err
	}
	pembayaran.ID, err = result.LastInsertId()
	return err
}

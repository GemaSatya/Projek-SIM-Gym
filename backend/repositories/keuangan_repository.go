package repositories

import (
	"context"
	"time"

	"github.com/GemaSatya/ProjectSimGym/backend/models"
)

func (r *Repository) ListTransaksiKeuangan(ctx context.Context, tanggalMulai, tanggalSelesai time.Time) ([]models.TransaksiKeuangan, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id_transaksi, id_pembayaran, id_pengguna, jenis, kategori,
			jumlah, keterangan, tanggal, otomatis
		FROM transaksi_keuangan
		WHERE tanggal >= ? AND tanggal <= ?
		ORDER BY tanggal DESC, id_transaksi DESC
	`, tanggalMulai.Format("2006-01-02"), tanggalSelesai.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	transaksiList := make([]models.TransaksiKeuangan, 0)
	for rows.Next() {
		var transaksi models.TransaksiKeuangan
		if err := rows.Scan(
			&transaksi.ID,
			&transaksi.IDPembayaran,
			&transaksi.IDPengguna,
			&transaksi.Jenis,
			&transaksi.Kategori,
			&transaksi.Jumlah,
			&transaksi.Keterangan,
			&transaksi.Tanggal,
			&transaksi.Otomatis,
		); err != nil {
			return nil, err
		}
		transaksiList = append(transaksiList, transaksi)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return transaksiList, nil
}

func (r *Repository) CreateTransaksiKeuangan(ctx context.Context, transaksi *models.TransaksiKeuangan) error {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO transaksi_keuangan (
			id_pembayaran, id_pengguna, jenis, kategori, jumlah, keterangan, tanggal, otomatis
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`,
		transaksi.IDPembayaran,
		transaksi.IDPengguna,
		transaksi.Jenis,
		transaksi.Kategori,
		transaksi.Jumlah,
		transaksi.Keterangan,
		transaksi.Tanggal,
		transaksi.Otomatis,
	)
	if err != nil {
		return err
	}
	transaksi.ID, err = result.LastInsertId()
	return err
}

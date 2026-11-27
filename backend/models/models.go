package models

import "time"

type Pengguna struct {
	ID           int64     `json:"id_pengguna"`
	Nama         string    `json:"nama"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	Peran        string    `json:"peran"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type PenggunaCreateRequest struct {
	Nama     string `json:"nama"`
	Username string `json:"username"`
	Password string `json:"password"`
	Peran    string `json:"peran"`
}

type PenggunaUpdateRequest struct {
	Nama     string `json:"nama"`
	Username string `json:"username"`
	Password string `json:"password"`
	Peran    string `json:"peran"`
	Status   string `json:"status"`
}

type PengaturanManajemen struct {
	HargaPaket     string `json:"harga_paket"`
	HargaHarian    string `json:"harga_harian"`
	MetodeTunai    bool   `json:"metode_tunai"`
	MetodeQRIS     bool   `json:"metode_qris"`
	MetodeTransfer bool   `json:"metode_transfer"`
}

type PengaturanUpdateRequest struct {
	HargaPaket     string `json:"harga_paket"`
	HargaHarian    string `json:"harga_harian"`
	MetodeTunai    *bool  `json:"metode_tunai"`
	MetodeQRIS     *bool  `json:"metode_qris"`
	MetodeTransfer *bool  `json:"metode_transfer"`
}

type Anggota struct {
	ID            int64     `json:"id_anggota"`
	Nama          string    `json:"nama"`
	NoTelepon     string    `json:"no_telepon"`
	TanggalDaftar time.Time `json:"tanggal_daftar"`
	CreatedAt     time.Time `json:"created_at"`
}

type AnggotaListItem struct {
	Anggota
	KeanggotaanTerbaru *KeanggotaanRingkas `json:"keanggotaan_terbaru,omitempty"`
	Status             string              `json:"status"`
	HariTersisa        *int                `json:"hari_tersisa,omitempty"`
}

type AnggotaDetail struct {
	Anggota
	KeanggotaanTerbaru *Keanggotaan  `json:"keanggotaan_terbaru,omitempty"`
	Status             string        `json:"status"`
	HariTersisa        *int          `json:"hari_tersisa,omitempty"`
	RiwayatPembayaran  []Pembayaran  `json:"riwayat_pembayaran"`
	RiwayatKunjungan   []Kunjungan   `json:"riwayat_kunjungan"`
	RiwayatPelanggaran []Pelanggaran `json:"riwayat_pelanggaran"`
}

type AnggotaStatus struct {
	IDAnggota          int64        `json:"id_anggota"`
	Status             string       `json:"status"`
	HariTersisa        *int         `json:"hari_tersisa,omitempty"`
	KeanggotaanTerbaru *Keanggotaan `json:"keanggotaan_terbaru,omitempty"`
}

type KeanggotaanRingkas struct {
	ID              int64     `json:"id_keanggotaan"`
	IDPaket         int64     `json:"id_paket"`
	NamaPaket       string    `json:"nama_paket"`
	TanggalMulai    time.Time `json:"tanggal_mulai"`
	TanggalBerakhir time.Time `json:"tanggal_berakhir"`
}

type Paket struct {
	ID          int64  `json:"id_paket"`
	Nama        string `json:"nama_paket"`
	DurasiBulan int    `json:"durasi_bulan"`
	Harga       string `json:"harga"`
	Status      string `json:"status"`
}

type Keanggotaan struct {
	ID              int64     `json:"id_keanggotaan"`
	IDAnggota       int64     `json:"id_anggota"`
	IDPaket         int64     `json:"id_paket"`
	TanggalMulai    time.Time `json:"tanggal_mulai"`
	TanggalBerakhir time.Time `json:"tanggal_berakhir"`
}

type Promosi struct {
	ID             int64     `json:"id_promosi"`
	Nama           string    `json:"nama_promosi"`
	TanggalMulai   time.Time `json:"tanggal_mulai"`
	TanggalSelesai time.Time `json:"tanggal_selesai"`
	Potongan       string    `json:"potongan"`
	Status         string    `json:"status"`
}

type PromosiRequest struct {
	Nama           string `json:"nama_promosi"`
	TanggalMulai   string `json:"tanggal_mulai"`
	TanggalSelesai string `json:"tanggal_selesai"`
	Status         string `json:"status"`
}

type Pembayaran struct {
	ID            int64     `json:"id_pembayaran"`
	IDAnggota     int64     `json:"id_anggota"`
	IDKeanggotaan *int64    `json:"id_keanggotaan,omitempty"`
	IDPromosi     *int64    `json:"id_promosi,omitempty"`
	IDPengguna    int64     `json:"id_pengguna"`
	Jenis         string    `json:"jenis"`
	Metode        string    `json:"metode"`
	HargaDasar    string    `json:"harga_dasar"`
	TotalPotongan string    `json:"total_potongan"`
	TotalBayar    string    `json:"total_bayar"`
	WaktuBayar    time.Time `json:"waktu_bayar"`
}

type PembayaranDetail struct {
	Pembayaran
	NamaAnggota string `json:"nama_anggota"`
}

type PendaftaranRequest struct {
	Nama         string `json:"nama"`
	NoTelepon    string `json:"no_telepon"`
	IDPaket      int64  `json:"id_paket"`
	TanggalMulai string `json:"tanggal_mulai"`
	IDPromosi    *int64 `json:"id_promosi"`
	Metode       string `json:"metode"`
}

type PendaftaranResult struct {
	Anggota     Anggota          `json:"anggota"`
	Keanggotaan Keanggotaan      `json:"keanggotaan"`
	Pembayaran  PembayaranDetail `json:"pembayaran"`
	IDKunjungan int64            `json:"id_kunjungan"`
}

type PerpanjanganRequest struct {
	IDPaket   int64  `json:"id_paket"`
	IDPromosi *int64 `json:"id_promosi"`
	Metode    string `json:"metode"`
}

type PerpanjanganResult struct {
	Keanggotaan Keanggotaan      `json:"keanggotaan"`
	Pembayaran  PembayaranDetail `json:"pembayaran"`
	IDKunjungan int64            `json:"id_kunjungan"`
}

type PembayaranHarianRequest struct {
	Metode string `json:"metode"`
}

type PendaftaranHarianRequest struct {
	Nama      string `json:"nama"`
	NoTelepon string `json:"no_telepon"`
	Metode    string `json:"metode"`
}

type PembayaranHarianResult struct {
	Anggota     Anggota          `json:"anggota"`
	Pembayaran  PembayaranDetail `json:"pembayaran"`
	IDKunjungan int64            `json:"id_kunjungan"`
}

type TransaksiKeuangan struct {
	ID           int64     `json:"id_transaksi"`
	IDPembayaran *int64    `json:"id_pembayaran,omitempty"`
	IDPengguna   int64     `json:"id_pengguna"`
	Jenis        string    `json:"jenis"`
	Kategori     string    `json:"kategori"`
	Jumlah       string    `json:"jumlah"`
	Keterangan   *string   `json:"keterangan,omitempty"`
	Tanggal      time.Time `json:"tanggal"`
	Otomatis     bool      `json:"otomatis"`
}

type TransaksiKeuanganRequest struct {
	Jenis      string `json:"jenis"`
	Kategori   string `json:"kategori"`
	Jumlah     string `json:"jumlah"`
	Keterangan string `json:"keterangan"`
	Tanggal    string `json:"tanggal"`
}

type RekapKeuangan struct {
	Pemasukan   string `json:"pemasukan"`
	Pengeluaran string `json:"pengeluaran"`
	Laba        string `json:"laba"`
}

type KeuanganResponse struct {
	Bulan     string              `json:"bulan"`
	Transaksi []TransaksiKeuangan `json:"transaksi"`
	Rekap     RekapKeuangan       `json:"rekap"`
}

type LaporanResponse struct {
	Bulan                 string                         `json:"bulan"`
	TanggalReferensi      time.Time                      `json:"tanggal_referensi"`
	KPI                   LaporanKPI                     `json:"kpi"`
	PemasukanMingguan     []LaporanPemasukanMingguan     `json:"pemasukan_mingguan"`
	PendaftaranBulanan    []LaporanPendaftaranBulanan    `json:"pendaftaran_bulanan"`
	AnggotaSegeraBerakhir []LaporanAnggotaSegeraBerakhir `json:"anggota_segera_berakhir"`
}

type LaporanKPI struct {
	AnggotaAktif   int64  `json:"anggota_aktif"`
	AnggotaBaru    int64  `json:"anggota_baru"`
	SegeraBerakhir int64  `json:"segera_berakhir"`
	Pemasukan      string `json:"pemasukan"`
	Pengeluaran    string `json:"pengeluaran"`
	Laba           string `json:"laba"`
}

type LaporanPemasukanMingguan struct {
	Minggu    int    `json:"minggu"`
	Pemasukan string `json:"pemasukan"`
}

type LaporanPendaftaranBulanan struct {
	Bulan  string `json:"bulan"`
	Jumlah int64  `json:"jumlah"`
}

type LaporanAnggotaSegeraBerakhir struct {
	IDAnggota       int64     `json:"id_anggota"`
	Nama            string    `json:"nama"`
	NoTelepon       string    `json:"no_telepon"`
	TanggalBerakhir time.Time `json:"tanggal_berakhir"`
	HariTersisa     int       `json:"hari_tersisa"`
}

type Kunjungan struct {
	ID               int64     `json:"id_kunjungan"`
	IDAnggota        int64     `json:"id_anggota"`
	IDPengguna       int64     `json:"id_pengguna"`
	WaktuDatang      time.Time `json:"waktu_datang"`
	StatusSaatDatang string    `json:"status_saat_datang"`
}

type Peraturan struct {
	ID     int64  `json:"id_peraturan"`
	Isi    string `json:"isi"`
	Status string `json:"status"`
}

type Pelanggaran struct {
	ID          int64     `json:"id_pelanggaran"`
	IDAnggota   int64     `json:"id_anggota"`
	IDPeraturan int64     `json:"id_peraturan"`
	IDPengguna  int64     `json:"id_pengguna"`
	Tanggal     time.Time `json:"tanggal"`
	Catatan     *string   `json:"catatan,omitempty"`
}

type PelanggaranRequest struct {
	IDAnggota   int64  `json:"id_anggota"`
	IDPeraturan int64  `json:"id_peraturan"`
	Catatan     string `json:"catatan"`
}

type Alat struct {
	ID             int64    `json:"id_alat"`
	Nama           string   `json:"nama_alat"`
	OtotTarget     string   `json:"otot_target"`
	CaraPenggunaan []string `json:"cara_penggunaan"`
	Status         string   `json:"status"`
}

type Pengaturan struct {
	Kunci     string    `json:"kunci"`
	Nilai     string    `json:"nilai"`
	UpdatedAt time.Time `json:"updated_at"`
}

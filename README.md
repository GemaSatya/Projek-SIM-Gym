Sistem Informasi Manajemen untuk operasional satu lokasi Dewa Gym. Aplikasi menghubungkan frontend HTML/JavaScript dengan REST API Go dan database MySQL untuk mengelola anggota, keanggotaan, pembayaran, kunjungan, keuangan, peraturan, dan pengguna.

## Fitur

- Login dan pembatasan akses berdasarkan peran `petugas` dan `pemilik`.
- Pendaftaran anggota dan pengunjung harian, pencatatan pembayaran, kunjungan, serta bukti pembayaran.
- Pencarian anggota, pemeriksaan status keanggotaan, dan perpanjangan.
- Pengelolaan peraturan gym, panduan alat, serta pencatatan pelanggaran.
- Buku transaksi, ringkasan keuangan, dan pengelolaan promosi.
- Dasbor pemilik dengan filter periode, ringkasan KPI, grafik, daftar anggota yang segera berakhir, dan ekspor CSV.
- Pengelolaan pengguna serta pengaturan harga paket, harga harian, dan metode pembayaran.
- Halaman publik untuk membaca peraturan dan panduan alat aktif tanpa login.

## Teknologi

- **Backend:** Go, `net/http` `ServeMux`, REST API JSON.
- **Database:** MySQL melalui `database/sql` dan `go-sql-driver/mysql`.
- **Frontend:** HTML dan JavaScript tanpa bundler; halaman dilayani melalui web server statis seperti VS Code Live Server.
- **Autentikasi:** sesi berbasis cookie `HttpOnly`, hash kata sandi bcrypt, dan middleware autentikasi/peran.

## Struktur proyek

```text
.
├── backend/
│   ├── cmd/createuser/       # Membuat akun awal dengan password bcrypt
│   ├── config/               # Koneksi MySQL dan pemuatan environment
│   ├── database/schema.sql   # Skema dan data awal MySQL
│   ├── handlers/             # Handler HTTP dan JSON
│   ├── middleware/           # Autentikasi, peran, dan CORS
│   ├── models/               # Struktur request/response dan data
│   ├── repositories/         # Query database
│   ├── services/             # Aturan bisnis dan proses aplikasi
│   ├── main.go               # Inisialisasi server dan route API
│   └── README.md             # Dokumentasi teknis backend dan endpoint
├── frontend/
│   ├── assets/js/            # JavaScript autentikasi dan utilitas
│   └── .../code.html         # Halaman-halaman aplikasi
├── go.mod
├── roadmap_backend_integrasi_frontend_sim_dewa_gym.md
├── instruksi_backend_sim_dewa_gym_golang_mysql.md
└── prompt_frontend_sim_dewa_gym_golang_mysql.md
```

### Halaman frontend

| Halaman                                             | Fungsi                                                         |
| --------------------------------------------------- | -------------------------------------------------------------- |
| `frontend/login_sim_dewa_gym/code.html`             | Login                                                          |
| `frontend/daftar_detail_anggota/code.html`          | Pencarian, daftar, dan detail anggota                          |
| `frontend/cek_status_anggota/code.html`             | Status anggota, kunjungan, pembayaran harian, dan perpanjangan |
| `frontend/pendaftaran_anggota_baru/code.html`       | Pendaftaran member atau pengunjung harian                      |
| `frontend/riwayat_bukti_pembayaran/code.html`       | Riwayat dan bukti pembayaran                                   |
| `frontend/peraturan_panduan_alat/code.html`         | Peraturan, panduan alat, dan pelanggaran                       |
| `frontend/panduan_publik_gym_tanpa_login/code.html` | Peraturan dan panduan alat untuk publik                        |
| `frontend/buku_keuangan_promosi/code.html`          | Keuangan dan promosi (pemilik)                                 |
| `frontend/dasbor_laporan_pemilik/code.html`         | Dasbor dan laporan (pemilik)                                   |
| `frontend/pengguna_pengaturan/code.html`            | Akun dan pengaturan sistem (pemilik)                           |

## Persiapan

Siapkan:

- Go sesuai versi yang ditentukan di [`go.mod`](go.mod).
- MySQL yang berjalan secara lokal.
- VS Code dengan ekstensi Live Server, atau web server statis lain untuk frontend.

### 1. Buat dan konfigurasi database

Jalankan [`backend/database/schema.sql`](backend/database/schema.sql) pada MySQL Workbench, phpMyAdmin, atau klien MySQL. Skrip membuat database `sim_dewa_gym`, tabel, dan data awal paket, harga harian, metode pembayaran, peraturan, serta panduan alat.

Salin berkas contoh konfigurasi dari PowerShell di direktori root:

```powershell
Copy-Item backend\.env.example backend\.env
```

Isi `backend\.env` dengan konfigurasi lokal. Jangan membagikan atau meng-commit berkas `.env` maupun kredensial database.

| Variabel           | Fungsi                                       | Default                                       |
| ------------------ | -------------------------------------------- | --------------------------------------------- |
| `DB_HOST`          | Host MySQL                                   | `localhost`                                   |
| `DB_PORT`          | Port MySQL                                   | `3306`                                        |
| `DB_USER`          | Pengguna MySQL (wajib)                       | —                                             |
| `DB_PASSWORD`      | Kata sandi MySQL                             | kosong                                        |
| `DB_NAME`          | Nama database (wajib)                        | —                                             |
| `SERVER_PORT`      | Port backend                                 | `8080`                                        |
| `FRONTEND_ORIGINS` | Daftar origin frontend, dipisahkan koma      | `http://localhost:5500,http://127.0.0.1:5500` |
| `COOKIE_SECURE`    | Aktifkan atribut cookie `Secure` untuk HTTPS | `false`                                       |

Backend memeriksa konfigurasi environment dan `.env` di direktori kerja, `backend\.env`, atau direktori induk.

### 2. Buat akun pemilik pertama

Tidak ada akun demo dengan kata sandi bawaan. Buat akun awal dari direktori root proyek:

```powershell
go run ./backend/cmd/createuser -nama "Nama Pemilik" -username pemilik -peran pemilik
```

Masukkan kata sandi dan konfirmasinya saat diminta. Kata sandi tidak ditampilkan dan disimpan sebagai hash bcrypt. Setelah akun pemilik dibuat, akun petugas tambahan dapat dibuat dari halaman **Pengguna & Pengaturan**.

### 3. Jalankan backend

Jalankan dari direktori root proyek:

```powershell
go mod tidy
go run ./backend
```

Server berjalan pada `http://localhost:8080` secara default. Periksa koneksi backend dan database di:

```text
http://localhost:8080/api/health
```

Respons sukses berisi status server dan database. Jika MySQL tidak tersedia, endpoint mengembalikan HTTP `503`.

> Jalankan `go run ./backend` dari root proyek. Menjalankan `go run main.go` dari root tidak bekerja karena `main.go` berada di dalam folder `backend`.

### 4. Jalankan frontend

Di VS Code, buka folder proyek dan gunakan **Open with Live Server** pada `frontend/login_sim_dewa_gym/code.html`. Dengan port default Live Server, halaman login tersedia di:

```text
http://localhost:5500/frontend/login_sim_dewa_gym/code.html
```

Jangan membuka halaman dengan skema `file://`; halaman privat membutuhkan sesi dan koneksi HTTP ke backend. Jika frontend berjalan pada origin atau port lain, sesuaikan `FRONTEND_ORIGINS` dan mulai ulang backend.

Login menggunakan username dan kata sandi yang dibuat sebelumnya. Halaman internal memeriksa sesi melalui backend; menu frontend bukan pengganti pemeriksaan peran di API.

## Peran dan akses

- **Petugas:** operasional anggota, kunjungan, pendaftaran, pembayaran, dan pelanggaran sesuai route yang memerlukan login.
- **Pemilik:** fitur petugas serta akses keuangan, promosi, laporan, manajemen pengguna, pengaturan, dan pengelolaan peraturan/panduan alat.
- **Publik:** hanya dapat membaca peraturan dan panduan alat aktif melalui endpoint publik.

Endpoint manajemen khusus pemilik tetap dilindungi middleware backend meskipun halaman frontend juga membatasi akses. Sesi disimpan di memori server, menggunakan cookie `HttpOnly` dan `SameSite=Lax`, berlaku hingga 12 jam, dan hilang saat backend dimulai ulang. Perubahan akun akan mencabut sesi akun tersebut.

Untuk HTTPS, atur `COOKIE_SECURE=true`. Jangan menggunakan pengaturan development default sebagai konfigurasi produksi tanpa meninjau TLS, origin CORS, penyimpanan sesi, dan pengelolaan rahasia.

## Ringkasan API

Semua endpoint memakai prefix `/api` dan bertukar data JSON. Akses berikut merangkum route utama; dokumentasi endpoint lebih rinci dan contoh request tersedia di [`backend/README.md`](backend/README.md).

| Akses      | Endpoint                                                                                                   | Kegunaan                                       |
| ---------- | ---------------------------------------------------------------------------------------------------------- | ---------------------------------------------- |
| Publik     | `GET /api/health`                                                                                          | Status server dan koneksi database             |
| Publik     | `POST /api/login`, `POST /api/logout`                                                                      | Login dan logout                               |
| Sesi login | `GET /api/session`                                                                                         | Informasi pengguna aktif                       |
| Sesi login | `GET /api/anggota`, `GET /api/anggota/{id}`, `GET /api/anggota/{id}/status`                                | Daftar, detail, dan status anggota             |
| Sesi login | `POST /api/anggota`, `POST /api/anggota/harian`                                                            | Pendaftaran member dan pengunjung harian       |
| Sesi login | `POST /api/anggota/{id}/kunjungan`, `POST /api/anggota/{id}/harian`, `POST /api/anggota/{id}/perpanjangan` | Kunjungan, pembayaran harian, dan perpanjangan |
| Sesi login | `GET /api/paket`, `GET /api/promosi`, `GET /api/pengaturan/pembayaran`                                     | Data untuk proses pendaftaran/pembayaran       |
| Sesi login | `GET /api/pembayaran`, `GET /api/pembayaran/{id}`                                                          | Riwayat dan detail pembayaran                  |
| Sesi login | `GET /api/pelanggaran`, `POST /api/pelanggaran`                                                            | Riwayat dan pencatatan pelanggaran             |
| Publik     | `GET /api/peraturan`, `GET /api/alat`                                                                      | Informasi aktif untuk publik                   |
| Pemilik    | `GET /api/admin/peraturan`, `POST/PUT /api/peraturan`                                                      | Pengelolaan peraturan                          |
| Pemilik    | `GET /api/admin/alat`, `POST/PUT /api/alat`                                                                | Pengelolaan panduan alat                       |
| Pemilik    | `GET/POST /api/keuangan`                                                                                   | Rekap transaksi dan pencatatan manual          |
| Pemilik    | `GET /api/promosi/manage`, `POST /api/promosi`, `PUT /api/promosi/{id}`                                    | Pengelolaan promosi                            |
| Pemilik    | `GET /api/laporan?bulan=YYYY-MM`                                                                           | Data dasbor dan laporan bulanan                |
| Pemilik    | `GET/POST /api/pengguna`, `PUT /api/pengguna/{id}`                                                         | Manajemen akun                                 |
| Pemilik    | `GET/PUT /api/pengaturan`                                                                                  | Harga dan metode pembayaran                    |

## Aturan bisnis utama

- Keanggotaan satu bulan dihitung berdasarkan bulan kalender; jika tanggal yang sama tidak ada, gunakan hari terakhir bulan tersebut.
- Status anggota dihitung dari keanggotaan terbaru dan tanggal berakhir, bukan disimpan sebagai status tetap.
- Pembayaran harian menggunakan nilai `harga_harian` pada tabel `pengaturan` (default skema Rp13.000), tidak membuat keanggotaan, dan tidak mendapat diskon promosi.
- Promosi memberi potongan tetap Rp10.000 untuk pendaftaran dan perpanjangan keanggotaan.
- Pembayaran dan pemasukan otomatis dicatat dalam transaksi database yang sama. Transaksi otomatis tidak diedit melalui form transaksi manual.
- Peraturan larangan memakai sandal di area gym harus tetap aktif.
- Laporan memakai akhir bulan yang dipilih sebagai tanggal referensi status anggota.
- Sedikitnya satu metode pembayaran harus aktif.

## Menjalankan pemeriksaan kode

Dari direktori root:

```powershell
go test ./...
go vet ./...
```

Tes integrasi repository ke MySQL bersifat opsional dan memerlukan database yang sudah dikonfigurasi:

```powershell
$env:RUN_DB_INTEGRATION_TESTS = "1"
go test ./backend/repositories -run TestReadRepositoriesAgainstMySQL -v
Remove-Item Env:\RUN_DB_INTEGRATION_TESTS
```

## Pemecahan masalah

- **`GetFileAttributesEx main.go` / file tidak ditemukan:** pastikan terminal berada di root proyek dan jalankan `go run ./backend`, bukan `go run main.go`.
- **Backend gagal terhubung ke MySQL:** pastikan service MySQL aktif, database sudah dibuat, lalu periksa `DB_USER`, `DB_PASSWORD`, `DB_HOST`, `DB_PORT`, dan `DB_NAME`.
- **`/api/health` mengembalikan `503`:** backend berjalan tetapi koneksi database gagal; periksa konfigurasi MySQL.
- **Frontend tidak dapat memanggil API:** pastikan backend hidup di port yang benar, buka frontend melalui Live Server, dan pastikan origin-nya tercantum di `FRONTEND_ORIGINS`.
- **HTTP `401`:** sesi tidak ada/kedaluwarsa; login kembali.
- **HTTP `403`:** akun sudah login tetapi tidak memiliki peran pemilik untuk endpoint tersebut.

## Batasan dan dokumen terkait

Aplikasi ditujukan untuk satu lokasi gym. QRIS dan transfer hanya dicatat sebagai metode pembayaran; aplikasi tidak menghubungkan payment gateway, memproses pembayaran daring, mengelola cicilan, atau mencatat tunggakan. Harga awal di `schema.sql` adalah nilai seed dan dapat diubah pemilik melalui halaman pengaturan.

- [`backend/README.md`](backend/README.md) — panduan menjalankan backend dan dokumentasi tahap integrasi.
- [`roadmap_backend_integrasi_frontend_sim_dewa_gym.md`](roadmap_backend_integrasi_frontend_sim_dewa_gym.md) — roadmap tahap pengembangan.
- [`instruksi_backend_sim_dewa_gym_golang_mysql.md`](instruksi_backend_sim_dewa_gym_golang_mysql.md) — rancangan dan aturan backend.
- [`prompt_frontend_sim_dewa_gym_golang_mysql.md`](prompt_frontend_sim_dewa_gym_golang_mysql.md) — konteks dan spesifikasi frontend.

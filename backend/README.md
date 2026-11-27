# Menjalankan Backend SIM Dewa Gym

## Persiapan MySQL

1. Pastikan server MySQL berjalan.
2. Jalankan `backend\database\schema.sql` pada server MySQL untuk membuat database dan tabel.
3. Salin `backend\.env.example` menjadi `backend\.env`, lalu isi kredensial MySQL lokal. Jangan membagikan atau meng-commit `backend\.env`.

Contoh perintah di PowerShell:

```powershell
Copy-Item backend\.env.example backend\.env
```

## Menjalankan server

Jalankan perintah dari direktori utama proyek:

```powershell
go mod tidy
go run ./backend
```

Server membaca konfigurasi dari environment atau `.env` di direktori aktif (juga memeriksa `backend\.env`) dan menggunakan port `8080` secara default. Pastikan nilai `DB_USER` dan `DB_NAME` diatur; `DB_HOST` dan `DB_PORT` secara default adalah `localhost` dan `3306`.

Periksa koneksi melalui `http://localhost:8080/api/health`. Respons sukses menampilkan status server dan database; jika MySQL tidak tersedia, endpoint mengembalikan HTTP 503 tanpa membocorkan kredensial.

## Model dan repository

Model tabel berada di `backend\models\models.go`; query database berada di `backend\repositories`. Repository menerima `*sql.DB` atau `*sql.Tx`, dan seluruh input query menggunakan parameter SQL. Nilai `DECIMAL` direpresentasikan sebagai string agar presisi uang tetap terjaga; hash password tidak disertakan dalam JSON.

Pengujian repository terhadap MySQL bersifat opsional dan hanya menjalankan query baca:

```powershell
$env:RUN_DB_INTEGRATION_TESTS = "1"
go test ./backend/repositories -run TestReadRepositoriesAgainstMySQL -v
Remove-Item Env:\RUN_DB_INTEGRATION_TESTS
```

## Login dan autentikasi

Buat akun petugas atau pemilik melalui terminal. Kata sandi diminta tanpa ditampilkan dan disimpan sebagai hash bcrypt:

```powershell
go run ./backend/cmd/createuser -nama "Nama Petugas" -username petugas -peran petugas
```

Jalankan server dengan `go run ./backend`, lalu gunakan endpoint:

- `POST /api/login` dengan JSON `{"username":"petugas","password":"..."}`.
- `GET /api/session` untuk memeriksa sesi; endpoint ini memerlukan cookie.
- `POST /api/logout` untuk mengakhiri sesi.

Login mengirim cookie sesi `HttpOnly` dan `SameSite=Lax`; sesi berada di memori dan akan berakhir saat server restart atau setelah 12 jam. Saat pengembangan, buka frontend melalui web server lokal (misalnya VS Code Live Server) pada `http://localhost:5500`, bukan dengan membuka file HTML langsung. Atur `FRONTEND_ORIGINS` jika frontend berjalan pada origin lain. Untuk penggunaan HTTPS, atur `COOKIE_SECURE=true`.

## Tahap 4: pemeriksaan sesi dan peran

Halaman privat memeriksa `GET /api/session` saat dibuka. Tanpa sesi, browser kembali ke halaman login; pengguna petugas tidak dapat membuka halaman khusus pemilik dan tidak melihat tautan menu pemilik. Nama dan peran pada halaman privat diambil dari sesi backend. Logout mengirim `POST /api/logout`.

Uji middleware dan seluruh paket Go dari direktori utama:

```powershell
go test ./...
go vet ./...
```

Untuk menguji cookie API secara manual, jalankan backend terlebih dahulu. Ganti `PASSWORD` dengan kata sandi akun petugas yang sudah dibuat:

```powershell
curl.exe -i -c .\gym-cookies.txt -H "Content-Type: application/json" -d '{"username":"petugas","password":"PASSWORD"}' http://localhost:8080/api/login
curl.exe -i -b .\gym-cookies.txt http://localhost:8080/api/session
curl.exe -i -b .\gym-cookies.txt -X POST http://localhost:8080/api/logout
curl.exe -i -b .\gym-cookies.txt http://localhost:8080/api/session
Remove-Item .\gym-cookies.txt
```

Respons `GET /api/session` yang terakhir seharusnya `401` setelah logout. Untuk menguji tampilan peran, jalankan frontend melalui Live Server, login sebagai petugas, lalu buka langsung halaman `dasbor_laporan_pemilik`, `buku_keuangan_promosi`, atau `pengguna_pengaturan`; halaman harus menampilkan penolakan akses. Ulangi dengan akun pemilik untuk memastikan halaman dan tautan pemilik tersedia.

Saat ini API bisnis khusus pemilik belum dibuat. Karena itu, `RequireRole` sudah diuji untuk respons `401`, `403`, dan akses yang diizinkan, tetapi belum dipasang pada route bisnis; pasang middleware tersebut pada endpoint khusus pemilik saat endpoint itu ditambahkan. Pemeriksaan halaman di frontend adalah kontrol UX, bukan pengganti otorisasi backend.

## Tahap 5: daftar dan detail anggota

Halaman `frontend\daftar_detail_anggota\code.html` menggunakan API anggota dan memerlukan sesi login:

- `GET /api/anggota?search=...&status=...` mengambil daftar dan mendukung pencarian nama/telepon serta filter `aktif`, `segera_berakhir`, `berakhir`, atau `belum_terdaftar`.
- `GET /api/anggota/{id}` mengambil data anggota, status dari keanggotaan terbaru, riwayat pembayaran, kunjungan, dan pelanggaran.
- `GET /api/anggota/{id}/status` mengambil status dan keanggotaan terbaru untuk digunakan oleh halaman lain.

Status dihitung dari tanggal berakhir pada keanggotaan terbaru; status tidak disimpan sebagai kolom anggota. Jika anggota belum memiliki keanggotaan, statusnya `belum_terdaftar`.

## Tahap 6: cek status dan kunjungan

Halaman `frontend\cek_status_anggota\code.html` menggunakan endpoint yang memerlukan sesi:

- `GET /api/anggota?search=...` mencari berdasarkan nama atau nomor telepon.
- `GET /api/anggota/{id}/status` mengambil status, sisa hari, dan keanggotaan terbaru.
- `POST /api/anggota/{id}/kunjungan` mencatat kunjungan sebagai pengguna yang sedang login. Endpoint menolak anggota yang masa aktifnya sudah berakhir atau belum memiliki keanggotaan.

Status `segera_berakhir` tetap dianggap aktif untuk pencatatan kunjungan. Perpanjangan tersedia pada Tahap 9; pembayaran harian masih akan disambungkan pada Tahap 10.

## Tahap 7: pendaftaran anggota dan pembayaran

Semua endpoint berikut memerlukan sesi login:

- `GET /api/paket` mengambil paket yang berstatus aktif.
- `GET /api/promosi` mengambil promosi yang aktif pada tanggal hari ini.
- `GET /api/pengaturan/pembayaran` mengambil pengaturan operasional pendaftaran, termasuk status metode pembayaran (`metode_tunai`, `metode_qris`, dan `metode_transfer`).
- `POST /api/anggota` mendaftarkan anggota sekaligus membuat keanggotaan, pembayaran pendaftaran, pemasukan otomatis, dan kunjungan pertama.

Contoh body `POST /api/anggota`:

```json
{
  "nama": "Anggota Contoh",
  "no_telepon": "081234567890",
  "id_paket": 1,
  "tanggal_mulai": "2025-03-08",
  "id_promosi": null,
  "metode": "tunai"
}
```

`id_promosi` dapat berupa ID promosi aktif atau `null`. Nilai harga dan potongan dihitung ulang oleh backend dari database; ringkasan di browser hanya pratinjau. Penyimpanan pendaftaran menggunakan satu transaksi database, sehingga seluruh perubahan dibatalkan jika salah satu langkah gagal. Endpoint mengembalikan HTTP `201` dan data anggota, keanggotaan, pembayaran, serta ID kunjungan apabila berhasil.

Halaman `frontend\pendaftaran_anggota_baru\code.html` menggunakan endpoint tersebut dan hanya menampilkan bukti setelah menerima respons sukses dari backend.

## Tahap 8: riwayat dan bukti pembayaran

Semua endpoint berikut memerlukan sesi login:

- `GET /api/pembayaran` mengambil riwayat pembayaran dengan nama anggota.
- `GET /api/pembayaran/{id}` mengambil detail pembayaran untuk bukti yang dipilih.

Halaman `frontend\riwayat_bukti_pembayaran\code.html` memuat riwayat dan mengambil detail dari API saat bukti dipilih. Tombol cetak menggunakan bukti pembayaran yang sedang ditampilkan.

## Tahap 9: perpanjangan keanggotaan

`POST /api/anggota/{id}/perpanjangan` memerlukan sesi login dan menerima:

```json
{
  "id_paket": 1,
  "id_promosi": null,
  "metode": "tunai"
}
```

Backend memilih tanggal mulai secara otomatis: tanggal berakhir pada keanggotaan terbaru jika masih aktif, atau tanggal transaksi jika sudah berakhir. Harga dan promosi diverifikasi ulang terhadap database. Dalam satu transaksi, backend membuat keanggotaan baru, pembayaran bertipe `perpanjangan`, satu pemasukan otomatis, dan kunjungan berstatus `aktif`. Respons sukses (`201`) berisi keanggotaan, detail pembayaran, dan ID kunjungan.

Tombol **Perpanjang Paket** di halaman `frontend\cek_status_anggota\code.html` memuat paket, promosi, serta metode pembayaran aktif dari API. Ringkasan harga hanya pratinjau; backend menentukan nilai final dan modal menampilkan bukti setelah transaksi berhasil.

## Tahap 10: pembayaran dan kunjungan harian

Semua endpoint berikut memerlukan sesi login:

- `POST /api/anggota/{id}/harian` mencatat pembayaran harian untuk profil anggota yang masa aktifnya berakhir atau belum memiliki keanggotaan. Body: `{"metode":"tunai"}`.
- `POST /api/anggota/harian` mencatat pengunjung harian dari halaman pendaftaran. Body: `{"nama":"Pengunjung Contoh","no_telepon":"081234567890","metode":"tunai"}`. Jika nomor telepon sudah tercatat dan tidak memiliki keanggotaan aktif, profil tersebut digunakan kembali.

Pembayaran harian menggunakan nilai `harga_harian` di tabel `pengaturan`, tidak memakai promosi, tidak membuat keanggotaan, membuat satu pemasukan otomatis, dan mencatat kunjungan sebagai `bayar_harian`. Default pada `schema.sql` adalah Rp13.000. Untuk database yang sudah dibuat, jalankan sekali di MySQL:

```sql
INSERT INTO pengaturan (kunci, nilai) VALUES ('harga_harian', '13000')
ON DUPLICATE KEY UPDATE nilai = '13000';
```

Halaman cek status mengaktifkan **Bayar Harian** bagi anggota yang masa aktifnya berakhir maupun profil tanpa keanggotaan. Di halaman pendaftaran anggota, pilihan **Kunjungan Harian** mencatat pengunjung baru tanpa membuat keanggotaan member; biaya dan metode pembayaran dibaca dari pengaturan backend.

## Tahap 11: peraturan, panduan alat, dan pelanggaran

Konten publik hanya dapat membaca peraturan dan panduan alat yang aktif, tanpa login dan tanpa menerima data anggota:

- `GET /api/peraturan` mengambil daftar peraturan aktif.
- `GET /api/alat` mengambil panduan alat aktif.

Pemilik dapat mengelola peraturan dan panduan alat melalui `POST` dan `PUT` di `/api/peraturan` dan `/api/alat`. Daftar lengkap untuk pengelolaan tersedia di `GET /api/admin/peraturan` dan `GET /api/admin/alat`; semua endpoint pengelolaan tersebut dibatasi untuk peran pemilik. Peraturan larangan memakai sandal di gym harus tetap aktif.

Pencatatan dan riwayat pelanggaran memerlukan sesi login:

- `GET /api/pelanggaran` mengambil riwayat pelanggaran internal.
- `POST /api/pelanggaran` menerima `{"id_anggota":1,"id_peraturan":1,"catatan":"Memakai sandal di area gym"}`. Tanggal dan pengguna pencatat ditentukan backend; peraturan harus masih aktif.

Pada database yang sudah dibuat, jalankan SQL berikut untuk memastikan aturan utama tersedia dan aktif:

```sql
UPDATE peraturan
SET status = 'aktif'
WHERE LOWER(isi) LIKE '%sandal%' AND LOWER(isi) LIKE '%gym%';

INSERT INTO peraturan (isi, status)
SELECT 'Dilarang memakai sandal di area gym', 'aktif'
WHERE NOT EXISTS (
    SELECT 1 FROM peraturan
    WHERE LOWER(isi) LIKE '%sandal%' AND LOWER(isi) LIKE '%gym%'
);
```

Halaman internal `frontend\peraturan_panduan_alat\code.html` menghubungkan form pelanggaran dan pengelolaan pemilik ke API. Halaman publik `frontend\panduan_publik_gym_tanpa_login\code.html` hanya meminta endpoint GET publik.

## Tahap 12: buku keuangan dan promosi

Semua endpoint keuangan dan pengelolaan promosi berikut khusus untuk pemilik:

- `GET /api/keuangan?bulan=YYYY-MM` mengembalikan transaksi bulan tersebut beserta rekap pemasukan, pengeluaran, dan laba/rugi. Parameter bulan boleh dikosongkan untuk memakai bulan saat ini.
- `POST /api/keuangan` menambah transaksi manual. Contoh body: `{"jenis":"pengeluaran","kategori":"Listrik","jumlah":"150000","tanggal":"2026-11-27","keterangan":"Tagihan gym"}`. Tanggal boleh dikosongkan; pengguna pencatat berasal dari sesi login.
- `GET /api/promosi/manage` mengambil seluruh promosi untuk pengelolaan.
- `POST /api/promosi` menambah promosi dengan `nama_promosi`, `tanggal_mulai`, `tanggal_selesai`, dan `status`.
- `PUT /api/promosi/{id}` mengubah promosi atau mengaktifkan/nonaktifkannya melalui `status`.

`GET /api/promosi` tetap tersedia bagi proses pendaftaran dan hanya mengembalikan promosi aktif yang sedang berlaku. Setiap promosi selalu memberi potongan tetap Rp10.000 untuk pendaftaran dan perpanjangan; nilai potongan tidak diterima dari klien dan ditetapkan backend. Pembayaran harian tidak menggunakan promosi. Jika database lama memiliki nilai promosi berbeda, nilai pembayaran tetap Rp10.000; untuk menyelaraskan datanya, jalankan `UPDATE promosi SET potongan = 10000;` satu kali.

Pemasukan otomatis dari pembayaran anggota tetap dibuat oleh transaksi backend yang sama dengan pembayaran. Endpoint transaksi manual hanya menerima jenis, kategori, jumlah, tanggal, dan keterangan; tidak ada endpoint edit/hapus transaksi otomatis maupun pembuatan pemasukan pembayaran anggota dari frontend.

Halaman `frontend\buku_keuangan_promosi\code.html` menampilkan transaksi dan rekap per bulan, menandai transaksi otomatis/manual, menyediakan pencatatan transaksi manual, dan mengelola promosi termasuk pengaktifan serta penonaktifan.

## Tahap 13: dasbor dan laporan pemilik

`GET /api/laporan?bulan=YYYY-MM` hanya dapat diakses pemilik. Parameter `bulan` boleh dikosongkan untuk menggunakan bulan saat ini; format selain `YYYY-MM` ditolak. Respons menyediakan ringkasan KPI, pemasukan mingguan, pendaftaran member bulanan untuk lima bulan terakhir, serta daftar anggota yang masa keanggotaannya akan berakhir.

Status anggota aktif dan daftar yang segera berakhir dihitung pada hari terakhir bulan yang dipilih. Daftar segera berakhir mencakup tujuh hari setelah tanggal tersebut. Anggota baru dihitung dari tanggal pendaftaran profil yang memiliki keanggotaan; pengunjung harian tanpa keanggotaan tidak masuk hitungan. Grafik pemasukan mengelompokkan tanggal 1–7, 8–14, 15–21, 22–28, dan 29–akhir bulan. Laba merupakan pemasukan dikurangi pengeluaran bulan tersebut.

Halaman `frontend\dasbor_laporan_pemilik\code.html` mengambil data dari API saat dibuka dan saat periode berubah, menampilkan keadaan kosong, serta mengekspor laporan yang sedang dipilih ke CSV.

## Tahap 14: pengguna dan pengaturan

Endpoint berikut hanya dapat diakses pemilik:

- `GET /api/pengguna` mengambil nama, username, peran, status, dan waktu pembuatan akun. `password_hash` tidak pernah dikirim ke klien.
- `POST /api/pengguna` membuat akun dengan body `{"nama":"Nama Petugas","username":"petugas-baru","password":"kata-sandi-kuat","peran":"petugas"}`. Kata sandi minimal 8 byte dan disimpan sebagai hash bcrypt.
- `PUT /api/pengguna/{id}` memperbarui nama, username, peran, status (`aktif` atau `nonaktif`), serta kata sandi secara opsional. Kata sandi kosong mempertahankan kata sandi lama. Username harus unik; pemilik aktif terakhir tidak dapat dinonaktifkan atau diubah menjadi petugas. Sesi akun yang diperbarui dicabut agar perubahan peran/status berlaku pada login berikutnya.
- `GET /api/pengaturan` mengambil harga paket aktif berdurasi satu bulan, harga harian, dan status metode tunai, QRIS, serta transfer.
- `PUT /api/pengaturan` menyimpan seluruh pengaturan tarif dan metode pembayaran dalam satu transaksi. Contoh body: `{"harga_paket":"150000","harga_harian":"13000","metode_tunai":true,"metode_qris":true,"metode_transfer":false}`. Harga paket mengubah paket aktif satu bulan dengan ID terkecil; minimal satu metode pembayaran harus aktif.

`GET /api/pengaturan/pembayaran` tetap tersedia bagi pengguna yang sudah login untuk kebutuhan operasional pendaftaran; endpoint tersebut hanya mengembalikan pengaturan pembayaran dan bukan endpoint pengelolaan. Halaman `frontend\pengguna_pengaturan\code.html` menggunakan endpoint khusus pemilik untuk menampilkan dan mengubah tarif, status pembayaran, serta akun pengguna. Database lama tidak memerlukan perubahan skema untuk tahap ini.

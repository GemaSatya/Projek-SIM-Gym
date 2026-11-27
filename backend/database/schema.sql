
CREATE DATABASE IF NOT EXISTS sim_dewa_gym
CHARACTER SET utf8mb4
COLLATE utf8mb4_unicode_ci;

USE sim_dewa_gym;

-- =========================================
-- 1. TABEL PENGGUNA
-- =========================================

CREATE TABLE pengguna (
    id_pengguna INT AUTO_INCREMENT PRIMARY KEY,
    nama VARCHAR(100) NOT NULL,
    username VARCHAR(50) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    peran ENUM('petugas', 'pemilik') NOT NULL,
    status ENUM('aktif', 'nonaktif') DEFAULT 'aktif',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- =========================================
-- 2. TABEL ANGGOTA
-- =========================================

CREATE TABLE anggota (
    id_anggota INT AUTO_INCREMENT PRIMARY KEY,
    nama VARCHAR(100) NOT NULL,
    no_telepon VARCHAR(20) NOT NULL,
    tanggal_daftar DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_nama (nama),
    INDEX idx_telepon (no_telepon)
) ENGINE=InnoDB;

-- =========================================
-- 3. TABEL PAKET
-- =========================================

CREATE TABLE paket (
    id_paket INT AUTO_INCREMENT PRIMARY KEY,
    nama_paket VARCHAR(100) NOT NULL,
    durasi_bulan INT NOT NULL,
    harga DECIMAL(12,2) NOT NULL,
    status ENUM('aktif', 'nonaktif') DEFAULT 'aktif'
) ENGINE=InnoDB;

-- =========================================
-- 4. TABEL KEANGGOTAAN
-- =========================================

CREATE TABLE keanggotaan (
    id_keanggotaan INT AUTO_INCREMENT PRIMARY KEY,
    id_anggota INT NOT NULL,
    id_paket INT NOT NULL,
    tanggal_mulai DATE NOT NULL,
    tanggal_berakhir DATE NOT NULL,

    FOREIGN KEY (id_anggota)
        REFERENCES anggota(id_anggota),

    FOREIGN KEY (id_paket)
        REFERENCES paket(id_paket),

    INDEX idx_anggota (id_anggota),
    INDEX idx_tanggal_berakhir (tanggal_berakhir)
) ENGINE=InnoDB;

-- =========================================
-- 5. TABEL PROMOSI
-- =========================================

CREATE TABLE promosi (
    id_promosi INT AUTO_INCREMENT PRIMARY KEY,
    nama_promosi VARCHAR(150) NOT NULL,
    tanggal_mulai DATE NOT NULL,
    tanggal_selesai DATE NOT NULL,
    potongan DECIMAL(12,2) DEFAULT 10000,
    status ENUM('aktif', 'nonaktif') DEFAULT 'aktif'
) ENGINE=InnoDB;

-- =========================================
-- 6. TABEL PEMBAYARAN
-- =========================================

CREATE TABLE pembayaran (
    id_pembayaran INT AUTO_INCREMENT PRIMARY KEY,
    id_anggota INT NOT NULL,
    id_keanggotaan INT NULL,
    id_promosi INT NULL,
    id_pengguna INT NOT NULL,

    jenis ENUM(
        'pendaftaran',
        'perpanjangan',
        'harian'
    ) NOT NULL,

    metode ENUM(
        'tunai',
        'qris',
        'transfer'
    ) NOT NULL,

    harga_dasar DECIMAL(12,2) NOT NULL,
    total_potongan DECIMAL(12,2) DEFAULT 0,
    total_bayar DECIMAL(12,2) NOT NULL,
    waktu_bayar DATETIME DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (id_anggota)
        REFERENCES anggota(id_anggota),

    FOREIGN KEY (id_keanggotaan)
        REFERENCES keanggotaan(id_keanggotaan),

    FOREIGN KEY (id_promosi)
        REFERENCES promosi(id_promosi),

    FOREIGN KEY (id_pengguna)
        REFERENCES pengguna(id_pengguna),

    INDEX idx_waktu_bayar (waktu_bayar)
) ENGINE=InnoDB;

-- =========================================
-- 7. TABEL TRANSAKSI KEUANGAN
-- =========================================

CREATE TABLE transaksi_keuangan (
    id_transaksi INT AUTO_INCREMENT PRIMARY KEY,
    id_pembayaran INT NULL,
    id_pengguna INT NOT NULL,

    jenis ENUM(
        'pemasukan',
        'pengeluaran'
    ) NOT NULL,

    kategori VARCHAR(100) NOT NULL,
    jumlah DECIMAL(12,2) NOT NULL,
    keterangan TEXT,
    tanggal DATE NOT NULL,

    otomatis BOOLEAN DEFAULT FALSE,

    FOREIGN KEY (id_pembayaran)
        REFERENCES pembayaran(id_pembayaran),

    FOREIGN KEY (id_pengguna)
        REFERENCES pengguna(id_pengguna),

    UNIQUE KEY unique_pembayaran (id_pembayaran),
    INDEX idx_tanggal (tanggal)
) ENGINE=InnoDB;

-- =========================================
-- 8. TABEL KUNJUNGAN
-- =========================================

CREATE TABLE kunjungan (
    id_kunjungan INT AUTO_INCREMENT PRIMARY KEY,
    id_anggota INT NOT NULL,
    id_pengguna INT NOT NULL,
    waktu_datang DATETIME DEFAULT CURRENT_TIMESTAMP,

    status_saat_datang ENUM(
        'aktif',
        'bayar_harian',
        'berakhir'
    ) NOT NULL,

    FOREIGN KEY (id_anggota)
        REFERENCES anggota(id_anggota),

    FOREIGN KEY (id_pengguna)
        REFERENCES pengguna(id_pengguna),

    INDEX idx_waktu_datang (waktu_datang)
) ENGINE=InnoDB;

-- =========================================
-- 9. TABEL PERATURAN
-- =========================================

CREATE TABLE peraturan (
    id_peraturan INT AUTO_INCREMENT PRIMARY KEY,
    isi TEXT NOT NULL,
    status ENUM('aktif', 'nonaktif') DEFAULT 'aktif'
) ENGINE=InnoDB;

-- =========================================
-- 10. TABEL PELANGGARAN
-- =========================================

CREATE TABLE pelanggaran (
    id_pelanggaran INT AUTO_INCREMENT PRIMARY KEY,
    id_anggota INT NOT NULL,
    id_peraturan INT NOT NULL,
    id_pengguna INT NOT NULL,
    tanggal DATE NOT NULL,
    catatan TEXT,

    FOREIGN KEY (id_anggota)
        REFERENCES anggota(id_anggota),

    FOREIGN KEY (id_peraturan)
        REFERENCES peraturan(id_peraturan),

    FOREIGN KEY (id_pengguna)
        REFERENCES pengguna(id_pengguna)
) ENGINE=InnoDB;

-- =========================================
-- 11. TABEL ALAT
-- =========================================

CREATE TABLE alat (
    id_alat INT AUTO_INCREMENT PRIMARY KEY,
    nama_alat VARCHAR(100) NOT NULL,
    otot_target VARCHAR(100) NOT NULL,
    cara_penggunaan JSON NOT NULL,
    status ENUM('aktif', 'nonaktif') DEFAULT 'aktif'
) ENGINE=InnoDB;

-- =========================================
-- 12. TABEL PENGATURAN
-- =========================================

CREATE TABLE pengaturan (
    kunci VARCHAR(100) PRIMARY KEY,
    nilai VARCHAR(255) NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- =========================================
-- DATA AWAL: PAKET
-- =========================================

INSERT INTO paket (
    nama_paket,
    durasi_bulan,
    harga,
    status
) VALUES (
    'Paket Satu Bulan',
    1,
    150000,
    'aktif'
);

-- =========================================
-- DATA AWAL: PENGATURAN
-- =========================================

INSERT INTO pengaturan (kunci, nilai) VALUES
('harga_harian', '13000'),
('metode_tunai', 'aktif'),
('metode_qris', 'aktif'),
('metode_transfer', 'nonaktif');

-- =========================================
-- DATA AWAL: PERATURAN
-- =========================================

INSERT INTO peraturan (isi, status) VALUES
('Dilarang memakai sandal di area gym', 'aktif');

-- =========================================
-- DATA AWAL: PANDUAN ALAT
-- =========================================

INSERT INTO alat (
    nama_alat,
    otot_target,
    cara_penggunaan,
    status
) VALUES
(
    'Leg Press',
    'Paha',
    JSON_ARRAY(
        'Duduk pada mesin dan posisikan punggung pada sandaran.',
        'Letakkan kedua kaki pada papan pijakan.',
        'Dorong papan dengan kaki secara perlahan.',
        'Tekuk lutut secara terkontrol untuk kembali ke posisi awal.'
    ),
    'aktif'
),
(
    'Lat Pulldown',
    'Punggung',
    JSON_ARRAY(
        'Duduk pada mesin dan atur penahan paha.',
        'Pegang bar dengan kedua tangan.',
        'Tarik bar ke arah dada bagian atas.',
        'Kembalikan bar secara perlahan.'
    ),
    'aktif'
),
(
    'Chest Press',
    'Dada',
    JSON_ARRAY(
        'Duduk dengan punggung menempel pada sandaran.',
        'Pegang kedua handle mesin.',
        'Dorong handle ke depan secara perlahan.',
        'Kembalikan handle dengan terkontrol.'
    ),
    'aktif'
),
(
    'Shoulder Press',
    'Bahu',
    JSON_ARRAY(
        'Duduk dengan punggung menempel pada sandaran.',
        'Pegang handle pada posisi bahu.',
        'Dorong handle ke atas.',
        'Turunkan kembali secara perlahan.'
    ),
    'aktif'
),
(
    'Treadmill',
    'Kardio',
    JSON_ARRAY(
        'Berdiri pada sisi treadmill sebelum memulai.',
        'Nyalakan mesin dan mulai dengan kecepatan rendah.',
        'Naik ke treadmill dengan hati-hati.',
        'Sesuaikan kecepatan sesuai kemampuan.',
        'Turunkan kecepatan sebelum menghentikan mesin.'
    ),
    'aktif'
);

-- =========================================
-- SELESAI
-- =========================================

SELECT 'Database SIM Dewa Gym berhasil dibuat!' AS pesan;

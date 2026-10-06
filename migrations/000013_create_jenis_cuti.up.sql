-- ==========================================
-- Tabel: jenis_cuti
-- Master jenis cuti (6 jenis sesuai PP 11/2017)
-- ==========================================
CREATE TABLE jenis_cuti (
    id          SERIAL PRIMARY KEY,
    kode        VARCHAR(20)  NOT NULL UNIQUE,
    nama        VARCHAR(100) NOT NULL,
    keterangan  TEXT,
    is_active   BOOLEAN      NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- ==========================================
-- Tabel: jenis_cuti_kuota
-- Kuota default per kategori pegawai (PNS/PPPK/PJLP)
-- ==========================================
CREATE TABLE jenis_cuti_kuota (
    id                          SERIAL PRIMARY KEY,
    jenis_cuti_id               INT         NOT NULL REFERENCES jenis_cuti(id) ON DELETE CASCADE,
    kategori_pegawai            VARCHAR(10) NOT NULL,
    kuota_default               INT         NOT NULL DEFAULT 0,
    butuh_masa_kerja_min        INT         NOT NULL DEFAULT 0,
    menghanguskan_cuti_tahunan  BOOLEAN     NOT NULL DEFAULT false,
    created_at                  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                  TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT unique_kuota_kategori UNIQUE (jenis_cuti_id, kategori_pegawai),
    CONSTRAINT chk_kategori_pegawai CHECK (kategori_pegawai IN ('PNS', 'PPPK', 'PJLP'))
);

-- ==========================================
-- Seed: 6 jenis cuti
-- ==========================================
INSERT INTO jenis_cuti (kode, nama, keterangan) VALUES
    ('TAHUNAN',         'Cuti Tahunan',                   'Cuti tahunan pegawai'),
    ('BESAR',           'Cuti Besar',                     'Cuti besar setelah masa kerja minimal 5 tahun'),
    ('SAKIT',           'Cuti Sakit',                     'Cuti sakit dengan surat keterangan dokter'),
    ('MELAHIRKAN',      'Cuti Melahirkan',                'Cuti melahirkan untuk pegawai perempuan'),
    ('ALASAN_PENTING',  'Cuti Karena Alasan Penting',     'Cuti karena alasan mendesak (menikah, keluarga sakit, dll.)'),
    ('LUAR_TANGGUNGAN', 'Cuti Di Luar Tanggungan Negara', 'Cuti di luar tanggungan negara minimal 5 tahun masa kerja');

-- ==========================================
-- Seed: kuota per kategori
-- ==========================================
-- Cuti Tahunan
INSERT INTO jenis_cuti_kuota (jenis_cuti_id, kategori_pegawai, kuota_default, butuh_masa_kerja_min, menghanguskan_cuti_tahunan)
SELECT id, 'PNS',  12, 0, false FROM jenis_cuti WHERE kode = 'TAHUNAN'
UNION ALL
SELECT id, 'PPPK', 12, 0, false FROM jenis_cuti WHERE kode = 'TAHUNAN'
UNION ALL
SELECT id, 'PJLP', 10, 0, false FROM jenis_cuti WHERE kode = 'TAHUNAN';

-- Cuti Besar (hanya PNS/PPPK, butuh 5 tahun, menghanguskan cuti tahunan)
INSERT INTO jenis_cuti_kuota (jenis_cuti_id, kategori_pegawai, kuota_default, butuh_masa_kerja_min, menghanguskan_cuti_tahunan)
SELECT id, 'PNS',  90, 5, true FROM jenis_cuti WHERE kode = 'BESAR'
UNION ALL
SELECT id, 'PPPK', 90, 5, true FROM jenis_cuti WHERE kode = 'BESAR';

-- Cuti Sakit (semua kategori, kuota 0 = sesuai surat dokter)
INSERT INTO jenis_cuti_kuota (jenis_cuti_id, kategori_pegawai, kuota_default, butuh_masa_kerja_min, menghanguskan_cuti_tahunan)
SELECT id, 'PNS',  0, 0, false FROM jenis_cuti WHERE kode = 'SAKIT'
UNION ALL
SELECT id, 'PPPK', 0, 0, false FROM jenis_cuti WHERE kode = 'SAKIT'
UNION ALL
SELECT id, 'PJLP', 0, 0, false FROM jenis_cuti WHERE kode = 'SAKIT';

-- Cuti Melahirkan (semua kategori, 90 hari)
INSERT INTO jenis_cuti_kuota (jenis_cuti_id, kategori_pegawai, kuota_default, butuh_masa_kerja_min, menghanguskan_cuti_tahunan)
SELECT id, 'PNS',  90, 0, false FROM jenis_cuti WHERE kode = 'MELAHIRKAN'
UNION ALL
SELECT id, 'PPPK', 90, 0, false FROM jenis_cuti WHERE kode = 'MELAHIRKAN'
UNION ALL
SELECT id, 'PJLP', 90, 0, false FROM jenis_cuti WHERE kode = 'MELAHIRKAN';

-- Cuti Karena Alasan Penting (semua kategori, 30 hari)
INSERT INTO jenis_cuti_kuota (jenis_cuti_id, kategori_pegawai, kuota_default, butuh_masa_kerja_min, menghanguskan_cuti_tahunan)
SELECT id, 'PNS',  30, 0, false FROM jenis_cuti WHERE kode = 'ALASAN_PENTING'
UNION ALL
SELECT id, 'PPPK', 30, 0, false FROM jenis_cuti WHERE kode = 'ALASAN_PENTING'
UNION ALL
SELECT id, 'PJLP', 30, 0, false FROM jenis_cuti WHERE kode = 'ALASAN_PENTING';

-- Cuti Di Luar Tanggungan Negara (hanya PNS/PPPK, 1095 hari = 3 tahun, butuh 5 tahun masa kerja)
INSERT INTO jenis_cuti_kuota (jenis_cuti_id, kategori_pegawai, kuota_default, butuh_masa_kerja_min, menghanguskan_cuti_tahunan)
SELECT id, 'PNS',  1095, 5, false FROM jenis_cuti WHERE kode = 'LUAR_TANGGUNGAN'
UNION ALL
SELECT id, 'PPPK', 1095, 5, false FROM jenis_cuti WHERE kode = 'LUAR_TANGGUNGAN';
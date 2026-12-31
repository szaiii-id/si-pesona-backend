-- ==========================================
-- Fondasi Penomoran Surat: jenis_surat + nomor_surat
-- ==========================================
CREATE TABLE IF NOT EXISTS jenis_surat (
    id BIGSERIAL PRIMARY KEY,
    kode TEXT NOT NULL UNIQUE,
    nama_label TEXT NOT NULL,
    mode_penomoran TEXT NOT NULL DEFAULT 'auto'
        CHECK (mode_penomoran IN ('auto', 'manual')),
    nomor_awal INT NOT NULL DEFAULT 1 CHECK (nomor_awal >= 1),
    kode_klasifikasi_default TEXT NOT NULL DEFAULT '',
    kode_instansi_override TEXT NULL,
    format_template TEXT NOT NULL DEFAULT '{klasifikasi}/{urut}/{instansi}/{tahun}',
    aktif BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_by INT NULL REFERENCES users(id) ON DELETE SET NULL
);

INSERT INTO jenis_surat (kode, nama_label) VALUES
    ('spt', 'Surat Perintah Tugas'),
    ('sppd', 'Surat Perjalanan Dinas'),
    ('nota_dinas', 'Nota Dinas'),
    ('surat_keluar', 'Surat Keluar'),
    ('sk', 'Surat Keputusan'),
    ('order', 'Order')
ON CONFLICT (kode) DO NOTHING;

CREATE TABLE IF NOT EXISTS nomor_surat (
    id BIGSERIAL PRIMARY KEY,
    jenis_id BIGINT NOT NULL REFERENCES jenis_surat(id) ON DELETE RESTRICT,
    tahun INT NOT NULL CHECK (tahun BETWEEN 1900 AND 2200),
    nomor_urut INT NULL CHECK (nomor_urut IS NULL OR nomor_urut >= 1),
    nomor_sisipan TEXT NULL,
    kode_klasifikasi TEXT NOT NULL DEFAULT '',
    kode_instansi TEXT NOT NULL DEFAULT '',
    nomor_lengkap TEXT NOT NULL DEFAULT '',
    tanggal_surat DATE NOT NULL,
    perihal TEXT NOT NULL DEFAULT '',
    bidang_nama TEXT NOT NULL DEFAULT '',
    pengaju_pegawai_id INT NULL REFERENCES pegawai(id) ON DELETE SET NULL,
    pengaju_nama TEXT NOT NULL DEFAULT '',
    keterangan TEXT NOT NULL DEFAULT '',
    source_type TEXT NOT NULL DEFAULT 'standalone',
    source_id BIGINT NULL,
    status TEXT NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'terbit', 'batal')),
    alasan_batal TEXT NOT NULL DEFAULT '',
    lampiran_nama_asli TEXT NULL,
    lampiran_path TEXT NULL,
    lampiran_mime TEXT NULL,
    lampiran_ukuran BIGINT NULL,
    created_by INT NULL REFERENCES users(id) ON DELETE SET NULL,
    updated_by INT NULL REFERENCES users(id) ON DELETE SET NULL,
    deleted_by INT NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_nomor_surat_active_seq
    ON nomor_surat (jenis_id, tahun, nomor_urut, COALESCE(nomor_sisipan, ''))
    WHERE deleted_at IS NULL AND nomor_urut IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_nomor_surat_excel
    ON nomor_surat (jenis_id, tahun, tanggal_surat)
    WHERE deleted_at IS NULL;

ALTER TABLE pengaturan_instansi
    ADD COLUMN IF NOT EXISTS judul_sppd TEXT NOT NULL DEFAULT 'SPD',
    ADD COLUMN IF NOT EXISTS tampilkan_pangkat_pa_sppd BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS teks_perhatian_sppd TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS pa_label TEXT NOT NULL DEFAULT 'Pengguna Anggaran',
    ADD COLUMN IF NOT EXISTS ppk_label TEXT NOT NULL DEFAULT 'PPK-SKPD',
    ADD COLUMN IF NOT EXISTS bendahara_pegawai_id INT NULL REFERENCES pegawai(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS bendahara_nama TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS bendahara_nip TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS pptk_pegawai_id INT NULL REFERENCES pegawai(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS pptk_nama TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS pptk_nip TEXT NOT NULL DEFAULT '';

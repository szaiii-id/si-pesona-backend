-- ==========================================
-- Modul SPPD (Surat Perintah Perjalanan Dinas)
-- ==========================================
CREATE TABLE IF NOT EXISTS sppd (
    id BIGSERIAL PRIMARY KEY,
    nomor_surat_id BIGINT NOT NULL UNIQUE REFERENCES nomor_surat(id) ON DELETE RESTRICT,
    surat_tugas_id BIGINT NULL REFERENCES surat_tugas(id) ON DELETE SET NULL,
    pegawai_id INT NOT NULL REFERENCES pegawai(id) ON DELETE RESTRICT,
    pengaju_pegawai_id INT NULL REFERENCES pegawai(id) ON DELETE SET NULL,
    tahun_surat INT NOT NULL CHECK (tahun_surat BETWEEN 1900 AND 2200),
    lembar_ke TEXT NOT NULL DEFAULT '',
    tanggal_dikeluarkan DATE NOT NULL,
    tempat_dikeluarkan TEXT NOT NULL DEFAULT '',

    -- Snapshot pegawai
    pegawai_nama TEXT NOT NULL,
    pegawai_label_identitas TEXT NOT NULL DEFAULT 'NIP',
    pegawai_nomor_identitas TEXT NOT NULL,
    pegawai_pangkat_golongan TEXT NULL,
    pegawai_jabatan TEXT NOT NULL DEFAULT '',
    pegawai_satuan_kerja TEXT NOT NULL DEFAULT '',

    pengaju_nama TEXT NOT NULL DEFAULT '',
    pa_label TEXT NOT NULL DEFAULT 'Pengguna Anggaran',
    pemberi_perintah TEXT NOT NULL DEFAULT '',

    tingkat_biaya TEXT NOT NULL DEFAULT '',
    perihal TEXT NOT NULL DEFAULT '',
    maksud TEXT NOT NULL DEFAULT '',
    alat_angkut TEXT NOT NULL DEFAULT '',
    tempat_berangkat TEXT NOT NULL DEFAULT '',
    tempat_tujuan TEXT NOT NULL DEFAULT '',
    lokasi_tujuan_lengkap TEXT NOT NULL DEFAULT '',
    tanggal_berangkat DATE NOT NULL,
    tanggal_kembali DATE NOT NULL,
    lama_hari INT NOT NULL CHECK (lama_hari >= 1),
    pengikut JSONB NOT NULL DEFAULT '[]'::jsonb
        CHECK (jsonb_typeof(pengikut) = 'array'),

    pembebanan_skpd TEXT NOT NULL DEFAULT '',
    kode_sub_kegiatan TEXT NOT NULL DEFAULT '',
    nama_sub_kegiatan TEXT NOT NULL DEFAULT '',
    kode_rekening TEXT NOT NULL DEFAULT '',
    keterangan_lain TEXT NOT NULL DEFAULT '',

    -- Snapshot penandatangan PA
    penandatangan_label TEXT NOT NULL DEFAULT '',
    penandatangan_nama TEXT NOT NULL DEFAULT '',
    penandatangan_pangkat TEXT NULL,
    penandatangan_nip TEXT NOT NULL DEFAULT '',

    status TEXT NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'terbit', 'selesai', 'batal')),
    alasan_batal TEXT NOT NULL DEFAULT '',

    created_by INT NULL REFERENCES users(id) ON DELETE SET NULL,
    updated_by INT NULL REFERENCES users(id) ON DELETE SET NULL,
    deleted_by INT NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,

    CONSTRAINT chk_sppd_tanggal CHECK (tanggal_kembali >= tanggal_berangkat)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_sppd_spt_pegawai
    ON sppd (surat_tugas_id, pegawai_id)
    WHERE deleted_at IS NULL AND status <> 'batal' AND surat_tugas_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_sppd_pegawai_jadwal
    ON sppd (pegawai_id, tanggal_berangkat, tanggal_kembali)
    WHERE deleted_at IS NULL AND status <> 'batal';

CREATE INDEX IF NOT EXISTS idx_sppd_tahun_tanggal
    ON sppd (tahun_surat, tanggal_dikeluarkan)
    WHERE deleted_at IS NULL;

-- ==========================================
-- Tahap 4: Rincian Biaya, Bukti Riil, Kwitansi, Laporan PD
-- ==========================================
CREATE TABLE IF NOT EXISTS sppd_rincian_biaya (
    id BIGSERIAL PRIMARY KEY,
    sppd_id BIGINT NOT NULL UNIQUE REFERENCES sppd(id) ON DELETE RESTRICT,
    kwitansi_id BIGINT NULL,
    tanggal_lampiran DATE NOT NULL,
    total_biaya BIGINT NOT NULL DEFAULT 0 CHECK (total_biaya >= 0),
    uang_dibayar_semula BIGINT NOT NULL DEFAULT 0 CHECK (uang_dibayar_semula >= 0),
    sisa_kurang_lebih BIGINT NOT NULL DEFAULT 0,
    kota_tanda_terima TEXT NOT NULL DEFAULT '',
    tanggal_tanda_terima DATE NULL,

    bendahara_pegawai_id INT NULL REFERENCES pegawai(id) ON DELETE SET NULL,
    bendahara_nama TEXT NOT NULL DEFAULT '',
    bendahara_nip TEXT NOT NULL DEFAULT '',
    penerima_pegawai_id INT NULL REFERENCES pegawai(id) ON DELETE SET NULL,
    penerima_nama TEXT NOT NULL DEFAULT '',
    penerima_label_identitas TEXT NOT NULL DEFAULT 'NIP',
    penerima_nomor_identitas TEXT NOT NULL DEFAULT '',
    penerima_pangkat_golongan TEXT NULL,
    pa_label TEXT NOT NULL DEFAULT 'Pengguna Anggaran',
    pa_nama TEXT NOT NULL DEFAULT '',
    pa_pangkat_golongan TEXT NULL,
    pa_nip TEXT NOT NULL DEFAULT '',

    status TEXT NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'diajukan', 'disetujui', 'lunas')),
    catatan_revisi TEXT NOT NULL DEFAULT '',
    created_by INT NULL REFERENCES users(id) ON DELETE SET NULL,
    updated_by INT NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sppd_rincian_biaya_item (
    id BIGSERIAL PRIMARY KEY,
    rincian_biaya_id BIGINT NOT NULL REFERENCES sppd_rincian_biaya(id) ON DELETE CASCADE,
    urutan INT NOT NULL CHECK (urutan >= 1),
    uraian_biaya TEXT NOT NULL,
    qty NUMERIC(10,2) NOT NULL CHECK (qty > 0),
    satuan TEXT NOT NULL DEFAULT '',
    tarif_satuan BIGINT NOT NULL CHECK (tarif_satuan >= 0),
    jumlah BIGINT NOT NULL CHECK (jumlah >= 0),
    nilai_bukti_riil BIGINT NULL CHECK (nilai_bukti_riil IS NULL OR nilai_bukti_riil >= 0),
    keterangan TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_rincian_biaya_item_parent
    ON sppd_rincian_biaya_item (rincian_biaya_id, urutan);

CREATE TABLE IF NOT EXISTS bukti_perjalanan (
    id BIGSERIAL PRIMARY KEY,
    surat_tugas_id BIGINT NULL REFERENCES surat_tugas(id) ON DELETE SET NULL,
    keterangan_bukti TEXT NOT NULL,
    tanggal_bukti DATE NULL,
    nominal_bukti BIGINT NULL CHECK (nominal_bukti IS NULL OR nominal_bukti >= 0),
    nomor_referensi TEXT NOT NULL DEFAULT '',
    nama_asli TEXT NOT NULL,
    storage_path TEXT NOT NULL,
    mime_type TEXT NOT NULL,
    ukuran_bytes BIGINT NOT NULL CHECK (ukuran_bytes > 0),
    uploaded_by INT NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE TABLE IF NOT EXISTS bukti_perjalanan_sppd (
    bukti_id BIGINT NOT NULL REFERENCES bukti_perjalanan(id) ON DELETE CASCADE,
    sppd_id BIGINT NOT NULL REFERENCES sppd(id) ON DELETE CASCADE,
    rincian_biaya_item_id BIGINT NULL REFERENCES sppd_rincian_biaya_item(id) ON DELETE SET NULL,
    PRIMARY KEY (bukti_id, sppd_id)
);

CREATE INDEX IF NOT EXISTS idx_bukti_perjalanan_sppd_sppd
    ON bukti_perjalanan_sppd (sppd_id);

CREATE TABLE IF NOT EXISTS kwitansi (
    id BIGSERIAL PRIMARY KEY,
    tahun_anggaran INT NOT NULL CHECK (tahun_anggaran BETWEEN 1900 AND 2200),
    kode_rekening TEXT NOT NULL DEFAULT '',
    kode_sub_kegiatan TEXT NOT NULL DEFAULT '',
    nama_sub_kegiatan TEXT NOT NULL DEFAULT '',
    no_bku TEXT NOT NULL DEFAULT '',
    tanggal_bku DATE NULL,
    sudah_terima_dari TEXT NOT NULL DEFAULT '',
    keperluan TEXT NOT NULL DEFAULT '',
    jumlah_uang BIGINT NOT NULL DEFAULT 0 CHECK (jumlah_uang >= 0),
    ppn BIGINT NOT NULL DEFAULT 0 CHECK (ppn >= 0),
    sisa BIGINT NOT NULL DEFAULT 0 CHECK (sisa >= 0),
    pph BIGINT NOT NULL DEFAULT 0 CHECK (pph >= 0),
    jumlah_dibayarkan BIGINT NOT NULL DEFAULT 0 CHECK (jumlah_dibayarkan >= 0),
    kota_kwitansi TEXT NOT NULL DEFAULT '',
    tanggal_kwitansi DATE NULL,
    tanggal_lunas DATE NULL,

    bendahara_pegawai_id INT NULL REFERENCES pegawai(id) ON DELETE SET NULL,
    bendahara_nama TEXT NOT NULL DEFAULT '',
    bendahara_nip TEXT NOT NULL DEFAULT '',
    penerima_pegawai_id INT NULL REFERENCES pegawai(id) ON DELETE SET NULL,
    penerima_nama TEXT NOT NULL DEFAULT '',
    penerima_label_identitas TEXT NOT NULL DEFAULT 'NIP',
    penerima_nomor_identitas TEXT NOT NULL DEFAULT '',
    penerima_pangkat_golongan TEXT NULL,
    pa_label TEXT NOT NULL DEFAULT 'Pengguna Anggaran',
    pa_nama TEXT NOT NULL DEFAULT '',
    pa_pangkat_golongan TEXT NULL,
    pa_nip TEXT NOT NULL DEFAULT '',
    pptk_pegawai_id INT NULL REFERENCES pegawai(id) ON DELETE SET NULL,
    pptk_nama TEXT NOT NULL DEFAULT '',
    pptk_nip TEXT NOT NULL DEFAULT '',
    tampilkan_kotak_paraf_ppk BOOLEAN NOT NULL DEFAULT true,

    status TEXT NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'verifikasi_ppk', 'disetujui_pa', 'lunas', 'batal')),
    alasan_batal TEXT NOT NULL DEFAULT '',
    created_by INT NULL REFERENCES users(id) ON DELETE SET NULL,
    updated_by INT NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_kwitansi_tahun_status
    ON kwitansi (tahun_anggaran, status)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_sppd_rincian_biaya_kwitansi
    ON sppd_rincian_biaya (kwitansi_id)
    WHERE kwitansi_id IS NOT NULL;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'fk_sppd_rincian_biaya_kwitansi'
    ) THEN
        ALTER TABLE sppd_rincian_biaya
            ADD CONSTRAINT fk_sppd_rincian_biaya_kwitansi
            FOREIGN KEY (kwitansi_id) REFERENCES kwitansi(id) ON DELETE SET NULL;
    END IF;
END $$;

CREATE TABLE IF NOT EXISTS laporan_pd (
    id BIGSERIAL PRIMARY KEY,
    surat_tugas_id BIGINT NOT NULL UNIQUE REFERENCES surat_tugas(id) ON DELETE CASCADE,
    dasar_items JSONB NOT NULL DEFAULT '[]'::jsonb
        CHECK (jsonb_typeof(dasar_items) = 'array'),
    tanggal_tempat TEXT NOT NULL DEFAULT '',
    keperluan TEXT NOT NULL DEFAULT '',
    hasil_laporan TEXT NOT NULL DEFAULT '',
    tindak_lanjut TEXT NOT NULL DEFAULT '',
    penandatangan_peserta JSONB NOT NULL DEFAULT '[]'::jsonb
        CHECK (jsonb_typeof(penandatangan_peserta) = 'array'),
    created_by INT NULL REFERENCES users(id) ON DELETE SET NULL,
    updated_by INT NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS laporan_pd_foto (
    id BIGSERIAL PRIMARY KEY,
    laporan_pd_id BIGINT NOT NULL REFERENCES laporan_pd(id) ON DELETE CASCADE,
    urutan INT NOT NULL DEFAULT 1,
    keterangan_foto TEXT NOT NULL DEFAULT '',
    storage_path TEXT NOT NULL,
    mime_type TEXT NOT NULL,
    ukuran_bytes BIGINT NOT NULL CHECK (ukuran_bytes > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_laporan_pd_foto_parent
    ON laporan_pd_foto (laporan_pd_id, urutan, id);

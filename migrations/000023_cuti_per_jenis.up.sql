ALTER TABLE pengajuan_cuti
    ADD COLUMN data_tambahan       JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN form_schema_version INT   NOT NULL DEFAULT 1,
    ADD COLUMN durasi_nilai        INT   NOT NULL DEFAULT 0,
    ADD COLUMN satuan_durasi       VARCHAR(20) NOT NULL DEFAULT '';

UPDATE pengajuan_cuti
SET durasi_nilai = jumlah_hari_kerja,
    satuan_durasi = 'hari_kerja'
WHERE durasi_nilai = 0 AND satuan_durasi = '';

CREATE TABLE pengajuan_cuti_lampiran (
    id                BIGSERIAL PRIMARY KEY,
    pengajuan_cuti_id INT NOT NULL REFERENCES pengajuan_cuti(id) ON DELETE CASCADE,
    kategori          VARCHAR(40) NOT NULL,
    nama_asli         VARCHAR(255) NOT NULL,
    path              TEXT NOT NULL,
    mime_type         VARCHAR(100) NOT NULL,
    ukuran            BIGINT NOT NULL,
    created_by        INT REFERENCES users(id) ON DELETE SET NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_pengajuan_cuti_lampiran_pengajuan ON pengajuan_cuti_lampiran(pengajuan_cuti_id);
CREATE INDEX idx_pengajuan_cuti_lampiran_kategori ON pengajuan_cuti_lampiran(kategori);

COMMENT ON TABLE pengajuan_cuti_lampiran IS 'Lampiran file pengajuan cuti (PDF/JPG/PNG maks 5 MB).';

ALTER TABLE surat_tugas
    ADD COLUMN kode_klasifikasi_spt VARCHAR(100) NOT NULL DEFAULT '',
    ADD COLUMN pengaju_pegawai_id INT NULL REFERENCES pegawai(id) ON DELETE SET NULL,
    ADD COLUMN pengaju_nip VARCHAR(50) NOT NULL DEFAULT '';

UPDATE surat_tugas
SET kode_klasifikasi_spt = split_part(nomor_surat, '/', 1)
WHERE nomor_surat IS NOT NULL
  AND nomor_surat <> ''
  AND nomor_surat LIKE '%/%/%/%';

CREATE INDEX idx_surat_tugas_pengaju_pegawai
    ON surat_tugas (pengaju_pegawai_id)
    WHERE deleted_at IS NULL AND pengaju_pegawai_id IS NOT NULL;

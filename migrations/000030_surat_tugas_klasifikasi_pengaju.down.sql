DROP INDEX IF EXISTS idx_surat_tugas_pengaju_pegawai;

ALTER TABLE surat_tugas
    DROP COLUMN IF EXISTS kode_klasifikasi_spt,
    DROP COLUMN IF EXISTS pengaju_pegawai_id,
    DROP COLUMN IF EXISTS pengaju_nip;

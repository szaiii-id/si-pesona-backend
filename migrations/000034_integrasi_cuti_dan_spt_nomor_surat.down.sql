-- ==========================================
-- Rollback integrasi pengajuan_cuti dan surat_tugas ke nomor_surat
-- ==========================================
DROP INDEX IF EXISTS uq_pengajuan_cuti_nomor_surat_id;
DROP INDEX IF EXISTS uq_surat_tugas_nomor_surat_id;

ALTER TABLE pengajuan_cuti DROP COLUMN IF EXISTS nomor_surat_id;
ALTER TABLE surat_tugas DROP COLUMN IF EXISTS nomor_surat_id;

DELETE FROM nomor_surat
WHERE source_type IN ('pengajuan_cuti', 'surat_tugas');

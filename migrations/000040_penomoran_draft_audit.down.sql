DROP TABLE IF EXISTS audit_nomor_surat;
DROP TABLE IF EXISTS audit_dokumen;

ALTER TABLE pengajuan_cuti
    DROP CONSTRAINT IF EXISTS chk_status;
ALTER TABLE pengajuan_cuti
    ADD CONSTRAINT chk_status CHECK (status IN ('aktif', 'dibatalkan'));
UPDATE pengajuan_cuti SET status = 'dibatalkan' WHERE status = 'draft';
ALTER TABLE pengajuan_cuti
    DROP COLUMN IF EXISTS published_by,
    DROP COLUMN IF EXISTS published_at,
    DROP COLUMN IF EXISTS alasan_audit,
    DROP COLUMN IF EXISTS catatan_revisi,
    DROP COLUMN IF EXISTS submitted_by,
    DROP COLUMN IF EXISTS submitted_at,
    DROP COLUMN IF EXISTS alasan_batal;
ALTER TABLE pengajuan_cuti ALTER COLUMN nomor_surat_keluar SET DEFAULT '';
UPDATE pengajuan_cuti SET nomor_surat_keluar = '' WHERE nomor_surat_keluar IS NULL;
ALTER TABLE pengajuan_cuti ALTER COLUMN nomor_surat_keluar SET NOT NULL;

ALTER TABLE sppd DROP CONSTRAINT IF EXISTS chk_sppd_nomor_saat_terbit;
ALTER TABLE sppd
    DROP COLUMN IF EXISTS kode_instansi,
    DROP COLUMN IF EXISTS kode_klasifikasi,
    DROP COLUMN IF EXISTS published_by,
    DROP COLUMN IF EXISTS published_at,
    DROP COLUMN IF EXISTS alasan_audit,
    DROP COLUMN IF EXISTS catatan_revisi,
    DROP COLUMN IF EXISTS submitted_by,
    DROP COLUMN IF EXISTS submitted_at;

ALTER TABLE surat_tugas DROP CONSTRAINT IF EXISTS chk_surat_tugas_status;
ALTER TABLE surat_tugas
    DROP COLUMN IF EXISTS published_by,
    DROP COLUMN IF EXISTS published_at,
    DROP COLUMN IF EXISTS alasan_audit,
    DROP COLUMN IF EXISTS catatan_revisi,
    DROP COLUMN IF EXISTS submitted_by,
    DROP COLUMN IF EXISTS submitted_at,
    DROP COLUMN IF EXISTS alasan_batal,
    DROP COLUMN IF EXISTS status;

DROP INDEX IF EXISTS uq_nomor_surat_source_active;
ALTER TABLE nomor_surat DROP CONSTRAINT IF EXISTS chk_nomor_surat_audit_reason;
ALTER TABLE nomor_surat
    DROP COLUMN IF EXISTS is_susulan,
    DROP COLUMN IF EXISTS is_backdate,
    DROP COLUMN IF EXISTS published_by,
    DROP COLUMN IF EXISTS published_at,
    DROP COLUMN IF EXISTS alasan_audit,
    DROP COLUMN IF EXISTS catatan_revisi,
    DROP COLUMN IF EXISTS submitted_by,
    DROP COLUMN IF EXISTS submitted_at,
    ADD COLUMN IF NOT EXISTS nomor_sisipan TEXT NULL;
DROP INDEX IF EXISTS uq_nomor_surat_active_seq;
CREATE UNIQUE INDEX uq_nomor_surat_active_seq
    ON nomor_surat (jenis_id, tahun, nomor_urut, COALESCE(nomor_sisipan, ''))
    WHERE deleted_at IS NULL AND nomor_urut IS NOT NULL;

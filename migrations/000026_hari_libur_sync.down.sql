DROP TABLE IF EXISTS hari_libur_sync_log;

DROP INDEX IF EXISTS idx_hari_libur_tahun_tanggal;
DROP INDEX IF EXISTS idx_hari_libur_sumber;
DROP INDEX IF EXISTS idx_hari_libur_aktif_tanggal;

ALTER TABLE hari_libur DROP CONSTRAINT IF EXISTS chk_hari_libur_sumber;
ALTER TABLE hari_libur
    DROP COLUMN IF EXISTS updated_by,
    DROP COLUMN IF EXISTS is_aktif,
    DROP COLUMN IF EXISTS sumber;

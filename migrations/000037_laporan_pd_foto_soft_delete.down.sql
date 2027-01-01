DROP INDEX IF EXISTS idx_laporan_pd_foto_aktif;

ALTER TABLE laporan_pd_foto
    DROP COLUMN IF EXISTS deleted_at;

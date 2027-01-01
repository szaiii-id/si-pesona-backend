-- Soft delete foto laporan PD agar file dan riwayat arsip SPJ tetap tersimpan.
-- Tidak ada unique constraint pada (laporan_pd_id, urutan), sehingga tidak perlu
-- konversi unique constraint ke partial unique index.
ALTER TABLE laporan_pd_foto
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ NULL;

CREATE INDEX IF NOT EXISTS idx_laporan_pd_foto_aktif
    ON laporan_pd_foto (laporan_pd_id, urutan, id)
    WHERE deleted_at IS NULL;

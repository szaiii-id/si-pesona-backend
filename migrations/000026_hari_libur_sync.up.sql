ALTER TABLE hari_libur
    ADD COLUMN sumber VARCHAR(16) NOT NULL DEFAULT 'manual',
    ADD COLUMN is_aktif BOOLEAN NOT NULL DEFAULT true,
    ADD COLUMN updated_by INT NULL REFERENCES users(id) ON DELETE SET NULL;

ALTER TABLE hari_libur
    ADD CONSTRAINT chk_hari_libur_sumber CHECK (sumber IN ('sync', 'manual'));

CREATE INDEX idx_hari_libur_aktif_tanggal ON hari_libur(tanggal) WHERE is_aktif = true;
CREATE INDEX idx_hari_libur_sumber ON hari_libur(sumber);
CREATE INDEX idx_hari_libur_tahun_tanggal ON hari_libur((EXTRACT(YEAR FROM tanggal)));

CREATE TABLE hari_libur_sync_log (
    id                        BIGSERIAL PRIMARY KEY,
    status                    VARCHAR(16) NOT NULL,
    sumber_url                TEXT NOT NULL DEFAULT '',
    tahun_target              JSONB NOT NULL DEFAULT '[]'::jsonb,
    jumlah_baru               INT NOT NULL DEFAULT 0,
    jumlah_diperbarui         INT NOT NULL DEFAULT 0,
    jumlah_dinonaktifkan      INT NOT NULL DEFAULT 0,
    jumlah_dilewati_manual    INT NOT NULL DEFAULT 0,
    pesan_error               TEXT,
    dijalankan_oleh           INT NULL REFERENCES users(id) ON DELETE SET NULL,
    started_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at               TIMESTAMPTZ,
    CONSTRAINT chk_hari_libur_sync_status CHECK (status IN ('success', 'failed', 'disabled'))
);

CREATE INDEX idx_hari_libur_sync_log_started ON hari_libur_sync_log(started_at DESC);

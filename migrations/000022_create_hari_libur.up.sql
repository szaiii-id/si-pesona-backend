CREATE TABLE hari_libur (
    id          BIGSERIAL PRIMARY KEY,
    tanggal     DATE NOT NULL UNIQUE,
    nama        VARCHAR(150) NOT NULL,
    jenis       VARCHAR(30) NOT NULL DEFAULT 'nasional',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_hari_libur_jenis CHECK (jenis IN ('nasional', 'cuti_bersama'))
);

CREATE INDEX idx_hari_libur_tanggal ON hari_libur(tanggal);

COMMENT ON TABLE hari_libur IS 'Master hari libur nasional dan cuti bersama untuk perhitungan hari kerja cuti.';

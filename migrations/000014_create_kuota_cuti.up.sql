-- ==========================================
-- Tabel: kuota_cuti
-- Tracking kuota cuti per pegawai per tahun per jenis cuti
-- ==========================================
CREATE TABLE kuota_cuti (
    id                SERIAL PRIMARY KEY,
    pegawai_id        INT         NOT NULL REFERENCES pegawai(id) ON DELETE CASCADE,
    jenis_cuti_id     INT         NOT NULL REFERENCES jenis_cuti(id) ON DELETE CASCADE,
    tahun             INT         NOT NULL,

    -- Kuota
    kuota_awal        INT         NOT NULL DEFAULT 0,
    carry_over_n1     INT         NOT NULL DEFAULT 0,
    carry_over_n2     INT         NOT NULL DEFAULT 0,
    terpakai          INT         NOT NULL DEFAULT 0,

    -- Flag override manual
    is_manual_override BOOLEAN    NOT NULL DEFAULT false,

    -- Audit
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- Constraint
    CONSTRAINT unique_kuota UNIQUE (pegawai_id, jenis_cuti_id, tahun),
    CONSTRAINT chk_kuota_awal CHECK (kuota_awal >= 0),
    CONSTRAINT chk_carry_over_n1 CHECK (carry_over_n1 >= 0),
    CONSTRAINT chk_carry_over_n2 CHECK (carry_over_n2 >= 0),
    CONSTRAINT chk_terpakai CHECK (terpakai >= 0),
    CONSTRAINT chk_tahun CHECK (tahun BETWEEN 2000 AND 2100)
);

-- Index untuk performa
CREATE INDEX idx_kuota_pegawai_tahun ON kuota_cuti(pegawai_id, tahun);
CREATE INDEX idx_kuota_tahun ON kuota_cuti(tahun);
CREATE INDEX idx_kuota_jenis_cuti ON kuota_cuti(jenis_cuti_id);

-- ==========================================
-- Seed: auto-create kuota untuk semua pegawai existing
-- Tahun 2026
-- ==========================================
INSERT INTO kuota_cuti (pegawai_id, jenis_cuti_id, tahun, kuota_awal)
SELECT
    p.id AS pegawai_id,
    jc.id AS jenis_cuti_id,
    2026 AS tahun,
    COALESCE(jck.kuota_default, 0) AS kuota_awal
FROM pegawai p
CROSS JOIN jenis_cuti jc
LEFT JOIN jenis_cuti_kuota jck
    ON jck.jenis_cuti_id = jc.id
    AND jck.kategori_pegawai = CASE
        -- Tentukan kategori pegawai dari golongan aktif
        WHEN EXISTS (
            SELECT 1 FROM riwayat_golongan rg
            JOIN golongan g ON g.id = rg.golongan_id
            WHERE rg.pegawai_id = p.id
              AND rg.is_active = true
              AND g.kategori = 'PJLP'
        ) THEN 'PJLP'
        WHEN EXISTS (
            SELECT 1 FROM riwayat_golongan rg
            JOIN golongan g ON g.id = rg.golongan_id
            WHERE rg.pegawai_id = p.id
              AND rg.is_active = true
              AND g.kategori = 'PPPK'
        ) THEN 'PPPK'
        ELSE 'PNS'
    END
WHERE p.deleted_at IS NULL
ON CONFLICT (pegawai_id, jenis_cuti_id, tahun) DO NOTHING;
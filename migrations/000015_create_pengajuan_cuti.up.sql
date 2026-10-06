-- ==========================================
-- Tabel: pengajuan_cuti
-- Transaksi pengajuan cuti pegawai
-- ==========================================
CREATE TABLE pengajuan_cuti (
    id                    SERIAL PRIMARY KEY,
    pegawai_id            INT         NOT NULL REFERENCES pegawai(id) ON DELETE RESTRICT,
    jenis_cuti_id         INT         NOT NULL REFERENCES jenis_cuti(id) ON DELETE RESTRICT,

    -- Detail cuti
    alasan                TEXT        NOT NULL,
    tanggal_mulai         DATE        NOT NULL,
    tanggal_selesai       DATE        NOT NULL,
    jumlah_hari_kerja     INT         NOT NULL,

    -- Alamat selama cuti
    alamat_selama_cuti    TEXT,
    telepon_selama_cuti   VARCHAR(20),

    -- Surat
    nomor_urut_surat      VARCHAR(20),
    tanggal_surat         DATE        NOT NULL DEFAULT CURRENT_DATE,

    -- ==========================================
    -- Snapshot kuota saat pengajuan dibuat
    -- (supaya laporan lama tetap akurat walaupun kuota berubah)
    -- ==========================================
    -- Sisa MURNI per tahun (kuota - terpakai, tanpa carry)
    sisa_n2               INT         NOT NULL DEFAULT 0,
    sisa_n1               INT         NOT NULL DEFAULT 0,
    sisa_n                INT         NOT NULL DEFAULT 0,

    -- Carry over yang dibawa ke tahun N
    -- ⚠️ Max carry (6) diatur di SERVICE, bukan DB
    --    supaya kalau aturan berubah, tidak perlu migration
    carry_n2              INT         NOT NULL DEFAULT 0,
    carry_n1              INT         NOT NULL DEFAULT 0,

    -- Rumus total tersedia di tahun N, mis: "12 + 6 + 6 - 4 = 20"
    sisa_n_rumus          VARCHAR(50) NOT NULL DEFAULT '',

    -- Status
    status                VARCHAR(20) NOT NULL DEFAULT 'aktif',

    -- Audit
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by            INT         REFERENCES users(id) ON DELETE SET NULL,
    deleted_at            TIMESTAMPTZ,
    deleted_by            INT         REFERENCES users(id) ON DELETE SET NULL,

    -- ==========================================
    -- Constraint
    -- ==========================================
    CONSTRAINT chk_tanggal_cuti CHECK (tanggal_selesai >= tanggal_mulai),
    CONSTRAINT chk_jumlah_hari CHECK (jumlah_hari_kerja > 0),
    CONSTRAINT chk_status CHECK (status IN ('aktif', 'dibatalkan')),

    -- Sisa murni tidak boleh negatif
    CONSTRAINT chk_sisa_kuota CHECK (
        sisa_n2 >= 0 AND sisa_n1 >= 0 AND sisa_n >= 0
    )

    -- ⚠️ TIDAK ADA constraint carry max 6
    --    Aturan max carry diatur di service (business logic)
);

-- ==========================================
-- Komentar kolom (documentation)
-- ==========================================
COMMENT ON COLUMN pengajuan_cuti.sisa_n2      IS 'Sisa murni N-2 (kuota_N2 − terpakai_N2)';
COMMENT ON COLUMN pengajuan_cuti.sisa_n1      IS 'Sisa murni N-1 (kuota_N1 − terpakai_N1)';
COMMENT ON COLUMN pengajuan_cuti.sisa_n       IS 'Sisa murni N (kuota_N − terpakai_N)';
COMMENT ON COLUMN pengajuan_cuti.carry_n2     IS 'Carry dari N-2 ke N (max diatur di service)';
COMMENT ON COLUMN pengajuan_cuti.carry_n1     IS 'Carry dari N-1 ke N (max diatur di service)';
COMMENT ON COLUMN pengajuan_cuti.sisa_n_rumus IS 'Rumus total tersedia di N, mis: 12 + 6 + 6 - 4 = 20';

-- ==========================================
-- Index untuk performa
-- ==========================================
CREATE INDEX idx_pengajuan_pegawai ON pengajuan_cuti(pegawai_id);
CREATE INDEX idx_pengajuan_jenis_cuti ON pengajuan_cuti(jenis_cuti_id);
CREATE INDEX idx_pengajuan_tanggal_mulai ON pengajuan_cuti(tanggal_mulai);
CREATE INDEX idx_pengajuan_tanggal_selesai ON pengajuan_cuti(tanggal_selesai);
CREATE INDEX idx_pengajuan_status ON pengajuan_cuti(status);
CREATE INDEX idx_pengajuan_deleted_at ON pengajuan_cuti(deleted_at);

-- ==========================================
-- Tabel: pengajuan_cuti_libur
-- Tanggal libur per pengajuan (weekend + libur nasional)
-- ==========================================
CREATE TABLE pengajuan_cuti_libur (
    id                    SERIAL PRIMARY KEY,
    pengajuan_cuti_id     INT         NOT NULL REFERENCES pengajuan_cuti(id) ON DELETE CASCADE,
    tanggal               DATE        NOT NULL,
    keterangan            VARCHAR(100),
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT unique_pengajuan_libur UNIQUE (pengajuan_cuti_id, tanggal)
);

-- Index untuk performa
CREATE INDEX idx_pengajuan_libur_cuti ON pengajuan_cuti_libur(pengajuan_cuti_id);
CREATE INDEX idx_pengajuan_libur_tanggal ON pengajuan_cuti_libur(tanggal);
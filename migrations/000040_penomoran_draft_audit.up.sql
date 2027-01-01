-- ==========================================
-- Standarisasi penomoran:
-- - hapus nomor_sisipan
-- - draft tanpa nomor, publish mengunci nomor
-- - audit internal backdate/susulan
-- - lifecycle draft untuk SPT, SPPD, cuti
-- ==========================================

-- Preflight: hentikan migrasi bila ada data yang belum aman diproses.
DO $$
DECLARE
    v_count BIGINT;
    v_sample TEXT;
BEGIN
    SELECT COUNT(*) INTO v_count FROM nomor_surat WHERE COALESCE(TRIM(nomor_sisipan), '') <> '';
    IF v_count > 0 THEN
        SELECT string_agg(id::text, ', ' ORDER BY id) INTO v_sample
        FROM (SELECT id FROM nomor_surat WHERE COALESCE(TRIM(nomor_sisipan), '') <> '' ORDER BY id LIMIT 10) s;
        RAISE EXCEPTION 'Preflight gagal: % baris nomor_surat memiliki nomor_sisipan (sample id: %)', v_count, v_sample;
    END IF;

    SELECT COUNT(*) INTO v_count
    FROM (
        SELECT source_type, source_id
        FROM nomor_surat
        WHERE deleted_at IS NULL
          AND source_type <> 'standalone'
          AND source_id IS NOT NULL
        GROUP BY source_type, source_id
        HAVING COUNT(*) > 1
    ) d;
    IF v_count > 0 THEN
        RAISE EXCEPTION 'Preflight gagal: ada % pasangan (source_type, source_id) duplikat pada nomor_surat', v_count;
    END IF;

    SELECT COUNT(*) INTO v_count
    FROM nomor_surat
    WHERE tahun <> EXTRACT(YEAR FROM tanggal_surat)::int;
    IF v_count > 0 THEN
        SELECT string_agg(id::text, ', ' ORDER BY id) INTO v_sample
        FROM (SELECT id FROM nomor_surat WHERE tahun <> EXTRACT(YEAR FROM tanggal_surat)::int ORDER BY id LIMIT 10) s;
        RAISE EXCEPTION 'Preflight gagal: % baris nomor_surat tahunnya tidak sama dengan YEAR(tanggal_surat) (sample id: %)', v_count, v_sample;
    END IF;

    SELECT COUNT(*) INTO v_count
    FROM sppd
    WHERE status = 'draft' AND nomor_surat_id IS NOT NULL;
    IF v_count > 0 THEN
        SELECT string_agg(id::text, ', ' ORDER BY id) INTO v_sample
        FROM (SELECT id FROM sppd WHERE status = 'draft' AND nomor_surat_id IS NOT NULL ORDER BY id LIMIT 10) s;
        RAISE EXCEPTION 'Preflight gagal: % SPPD draft masih memiliki nomor_surat_id (sample id: %)', v_count, v_sample;
    END IF;
END $$;

-- ---------- nomor_surat ----------
DROP INDEX IF EXISTS uq_nomor_surat_active_seq;
ALTER TABLE nomor_surat DROP COLUMN IF EXISTS nomor_sisipan;

CREATE UNIQUE INDEX uq_nomor_surat_active_seq
    ON nomor_surat (jenis_id, tahun, nomor_urut)
    WHERE deleted_at IS NULL AND nomor_urut IS NOT NULL;

ALTER TABLE nomor_surat
    ADD COLUMN IF NOT EXISTS submitted_at TIMESTAMPTZ NULL,
    ADD COLUMN IF NOT EXISTS submitted_by INT NULL REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS catatan_revisi TEXT NULL,
    ADD COLUMN IF NOT EXISTS alasan_audit TEXT NULL,
    ADD COLUMN IF NOT EXISTS published_at TIMESTAMPTZ NULL,
    ADD COLUMN IF NOT EXISTS published_by INT NULL REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS is_backdate BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS is_susulan BOOLEAN NOT NULL DEFAULT FALSE;

UPDATE nomor_surat
SET published_at = COALESCE(published_at, created_at, NOW()),
    published_by = COALESCE(published_by, created_by)
WHERE status IN ('terbit', 'batal')
  AND published_at IS NULL;

ALTER TABLE nomor_surat
    DROP CONSTRAINT IF EXISTS chk_nomor_surat_audit_reason;
ALTER TABLE nomor_surat
    ADD CONSTRAINT chk_nomor_surat_audit_reason
    CHECK ((NOT is_backdate AND NOT is_susulan)
        OR NULLIF(BTRIM(COALESCE(alasan_audit, '')), '') IS NOT NULL);

CREATE UNIQUE INDEX IF NOT EXISTS uq_nomor_surat_source_active
    ON nomor_surat (source_type, source_id)
    WHERE deleted_at IS NULL
      AND source_type <> 'standalone'
      AND source_id IS NOT NULL;

-- ---------- surat_tugas ----------
ALTER TABLE surat_tugas
    ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'draft',
    ADD COLUMN IF NOT EXISTS alasan_batal TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS submitted_at TIMESTAMPTZ NULL,
    ADD COLUMN IF NOT EXISTS submitted_by INT NULL REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS catatan_revisi TEXT NULL,
    ADD COLUMN IF NOT EXISTS alasan_audit TEXT NULL,
    ADD COLUMN IF NOT EXISTS published_at TIMESTAMPTZ NULL,
    ADD COLUMN IF NOT EXISTS published_by INT NULL REFERENCES users(id) ON DELETE SET NULL;

ALTER TABLE surat_tugas DROP CONSTRAINT IF EXISTS chk_surat_tugas_status;
ALTER TABLE surat_tugas
    ADD CONSTRAINT chk_surat_tugas_status
    CHECK (status IN ('draft', 'terbit', 'batal'));

UPDATE surat_tugas
SET status = 'terbit',
    published_at = COALESCE(published_at, created_at, NOW()),
    published_by = COALESCE(published_by, created_by)
WHERE status = 'draft'
  AND (nomor_surat_id IS NOT NULL OR nomor_urut IS NOT NULL OR COALESCE(BTRIM(nomor_surat), '') <> '')
  AND deleted_at IS NULL;

-- Index unik lama sudah memakai partial WHERE nomor_* IS NOT NULL sehingga
-- banyak draft dengan NULL tetap aman.

-- ---------- sppd ----------
ALTER TABLE sppd
    ADD COLUMN IF NOT EXISTS kode_klasifikasi TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS kode_instansi TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS submitted_at TIMESTAMPTZ NULL,
    ADD COLUMN IF NOT EXISTS submitted_by INT NULL REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS catatan_revisi TEXT NULL,
    ADD COLUMN IF NOT EXISTS alasan_audit TEXT NULL,
    ADD COLUMN IF NOT EXISTS published_at TIMESTAMPTZ NULL,
    ADD COLUMN IF NOT EXISTS published_by INT NULL REFERENCES users(id) ON DELETE SET NULL;

ALTER TABLE sppd ALTER COLUMN nomor_surat_id DROP NOT NULL;

UPDATE sppd s
SET kode_klasifikasi = n.kode_klasifikasi,
    kode_instansi = n.kode_instansi
FROM nomor_surat n
WHERE n.id = s.nomor_surat_id
  AND (COALESCE(s.kode_klasifikasi, '') = '' OR COALESCE(s.kode_instansi, '') = '');

UPDATE sppd
SET published_at = COALESCE(published_at, created_at, NOW()),
    published_by = COALESCE(published_by, created_by)
WHERE status IN ('terbit', 'selesai', 'batal')
  AND nomor_surat_id IS NOT NULL
  AND published_at IS NULL;

ALTER TABLE sppd DROP CONSTRAINT IF EXISTS chk_sppd_nomor_saat_terbit;
ALTER TABLE sppd
    ADD CONSTRAINT chk_sppd_nomor_saat_terbit
    CHECK (status NOT IN ('terbit', 'selesai') OR nomor_surat_id IS NOT NULL);

-- ---------- pengajuan_cuti ----------
ALTER TABLE pengajuan_cuti
    ADD COLUMN IF NOT EXISTS alasan_batal TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS submitted_at TIMESTAMPTZ NULL,
    ADD COLUMN IF NOT EXISTS submitted_by INT NULL REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS catatan_revisi TEXT NULL,
    ADD COLUMN IF NOT EXISTS alasan_audit TEXT NULL,
    ADD COLUMN IF NOT EXISTS published_at TIMESTAMPTZ NULL,
    ADD COLUMN IF NOT EXISTS published_by INT NULL REFERENCES users(id) ON DELETE SET NULL;

ALTER TABLE pengajuan_cuti ALTER COLUMN nomor_surat_keluar DROP NOT NULL;
ALTER TABLE pengajuan_cuti ALTER COLUMN nomor_surat_keluar DROP DEFAULT;

ALTER TABLE pengajuan_cuti DROP CONSTRAINT IF EXISTS chk_status;
ALTER TABLE pengajuan_cuti
    ADD CONSTRAINT chk_status
    CHECK (status IN ('draft', 'aktif', 'dibatalkan'));

UPDATE pengajuan_cuti
SET published_at = COALESCE(published_at, created_at, NOW()),
    published_by = COALESCE(published_by, created_by)
WHERE status = 'aktif'
  AND nomor_surat_id IS NOT NULL
  AND published_at IS NULL;

-- ---------- audit append-only ----------
CREATE TABLE IF NOT EXISTS audit_dokumen (
    id BIGSERIAL PRIMARY KEY,
    source_type TEXT NOT NULL,
    source_id BIGINT NOT NULL,
    nomor_surat_id BIGINT NULL REFERENCES nomor_surat(id) ON DELETE SET NULL,
    aksi TEXT NOT NULL,
    actor_id INT NULL REFERENCES users(id) ON DELETE SET NULL,
    server_time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    alasan TEXT NULL,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb
);

CREATE INDEX IF NOT EXISTS idx_audit_dokumen_source
    ON audit_dokumen (source_type, source_id, server_time DESC);

CREATE TABLE IF NOT EXISTS audit_nomor_surat (
    id BIGSERIAL PRIMARY KEY,
    nomor_surat_id BIGINT NOT NULL REFERENCES nomor_surat(id) ON DELETE CASCADE,
    aksi TEXT NOT NULL,
    actor_id INT NULL REFERENCES users(id) ON DELETE SET NULL,
    server_time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    alasan TEXT NULL,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb
);

CREATE INDEX IF NOT EXISTS idx_audit_nomor_surat_parent
    ON audit_nomor_surat (nomor_surat_id, server_time DESC);

-- Bersihkan placeholder sisipan pada template yang mungkin pernah dikonfigurasi.
UPDATE jenis_surat
SET format_template = TRIM(BOTH '/' FROM REPLACE(REPLACE(format_template, '/{sisipan}', ''), '{sisipan}', ''))
WHERE format_template LIKE '%{sisipan}%';

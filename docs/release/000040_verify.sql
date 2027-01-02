-- ============================================================================
-- Verifikasi pasca-up migration 000040_penomoran_draft_audit
-- ============================================================================
-- Jalankan setelah `migrate goto 40` pada salinan DB produksi.
--
-- PERINGATAN ROLLBACK:
-- 000040.down.sql akan men-drop tabel audit_dokumen dan audit_nomor_surat,
-- men-drop kolom alasan_audit/catatan_revisi, mengubah pengajuan_cuti.status
-- 'draft' -> 'dibatalkan', serta membiarkan sppd.nomor_surat_id tetap nullable.
-- Setelah trafik v40 masuk, rollback produksi HARUS melalui restore backup,
-- bukan `migrate goto 39`. Siklus `up -> down -> up` hanya aman pada clone
-- pra-deploy yang belum menerima data draft cuti/audit baru.
-- ============================================================================

-- Ringkasan verifikasi. Ekspektasi:
--   schema_version = 40, dirty = false
--   kolom_sisipan_tersisa = 0, tabel_audit = 2
--   index_kunci = 2, constraint_kunci = 4
--   sppd_nomor_nullable = 1, cuti_nomor_nullable = 1
--   seluruh kolom published_at_kosong*/spt_*/sppd_*/template_* = 0
SELECT
  (SELECT version FROM schema_migrations LIMIT 1) AS schema_version,
  (SELECT dirty   FROM schema_migrations LIMIT 1) AS dirty,

  (SELECT COUNT(*) FROM information_schema.columns
    WHERE table_schema = 'public' AND table_name = 'nomor_surat'
      AND column_name = 'nomor_sisipan') AS kolom_sisipan_tersisa,

  (SELECT COUNT(*) FROM information_schema.tables
    WHERE table_schema = 'public'
      AND table_name IN ('audit_dokumen', 'audit_nomor_surat')) AS tabel_audit,

  (SELECT COUNT(*) FROM pg_indexes
    WHERE schemaname = 'public'
      AND indexname IN ('uq_nomor_surat_active_seq', 'uq_nomor_surat_source_active')) AS index_kunci,

  (SELECT COUNT(*) FROM pg_constraint
    WHERE (conrelid = 'nomor_surat'::regclass    AND conname = 'chk_nomor_surat_audit_reason')
       OR (conrelid = 'surat_tugas'::regclass    AND conname = 'chk_surat_tugas_status')
       OR (conrelid = 'sppd'::regclass           AND conname = 'chk_sppd_nomor_saat_terbit')
       OR (conrelid = 'pengajuan_cuti'::regclass AND conname = 'chk_status')) AS constraint_kunci,

  (SELECT COUNT(*) FROM information_schema.columns
    WHERE table_schema = 'public' AND table_name = 'sppd'
      AND column_name = 'nomor_surat_id' AND is_nullable = 'YES') AS sppd_nomor_nullable,

  (SELECT COUNT(*) FROM information_schema.columns
    WHERE table_schema = 'public' AND table_name = 'pengajuan_cuti'
      AND column_name = 'nomor_surat_keluar' AND is_nullable = 'YES') AS cuti_nomor_nullable,

  (SELECT COUNT(*) FROM nomor_surat
    WHERE status IN ('terbit', 'batal') AND published_at IS NULL) AS published_at_kosong_nomor_surat,

  (SELECT COUNT(*) FROM surat_tugas
    WHERE status = 'terbit' AND published_at IS NULL) AS published_at_kosong_surat_tugas,

  (SELECT COUNT(*) FROM sppd
    WHERE status IN ('terbit', 'selesai') AND published_at IS NULL) AS published_at_kosong_sppd,

  (SELECT COUNT(*) FROM surat_tugas
    WHERE deleted_at IS NULL AND status = 'draft'
      AND (nomor_surat_id IS NOT NULL
           OR nomor_urut IS NOT NULL
           OR COALESCE(BTRIM(nomor_surat), '') <> '')) AS spt_draft_bernomor,

  (SELECT COUNT(*) FROM sppd
    WHERE status IN ('terbit', 'selesai') AND nomor_surat_id IS NULL) AS sppd_terbit_tanpa_nomor,

  (SELECT COUNT(*) FROM sppd
    WHERE nomor_surat_id IS NOT NULL
      AND (COALESCE(BTRIM(kode_klasifikasi), '') = ''
           OR COALESCE(BTRIM(kode_instansi), '') = '')) AS sppd_backfill_kosong,

  (SELECT COUNT(*) FROM jenis_surat
    WHERE format_template LIKE '%{sisipan}%') AS template_sisipan_tersisa;

-- Harus tepat 2 baris.
SELECT indexname, indexdef
FROM pg_indexes
WHERE schemaname = 'public'
  AND indexname IN ('uq_nomor_surat_active_seq', 'uq_nomor_surat_source_active')
ORDER BY indexname;

-- Harus tepat 4 baris.
SELECT conrelid::regclass AS tabel, conname, pg_get_constraintdef(oid) AS definisi
FROM pg_constraint
WHERE (conrelid = 'nomor_surat'::regclass    AND conname = 'chk_nomor_surat_audit_reason')
   OR (conrelid = 'surat_tugas'::regclass    AND conname = 'chk_surat_tugas_status')
   OR (conrelid = 'sppd'::regclass           AND conname = 'chk_sppd_nomor_saat_terbit')
   OR (conrelid = 'pengajuan_cuti'::regclass AND conname = 'chk_status')
ORDER BY 1, 2;

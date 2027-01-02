-- ============================================================================
-- Preflight migration 000040_penomoran_draft_audit
-- ============================================================================
-- Jalankan pada SALINAN DB produksi yang masih berada di schema version 39.
-- File ini read-only dan hanya melaporkan kesiapan migrasi.
--
-- PERINGATAN ROLLBACK:
-- 000040.down.sql akan men-drop tabel audit_dokumen dan audit_nomor_surat,
-- men-drop kolom alasan_audit/catatan_revisi, mengubah pengajuan_cuti.status
-- 'draft' -> 'dibatalkan', serta membiarkan sppd.nomor_surat_id tetap nullable.
-- Setelah trafik v40 masuk, rollback produksi HARUS melalui restore backup,
-- bukan `migrate goto 39`. Siklus `up -> down -> up` hanya aman pada clone
-- pra-deploy yang belum menerima data draft cuti/audit baru.
-- ============================================================================

-- Ringkasan gate preflight. Nilai `siap_migrasi = true` berarti seluruh cek lolos.
WITH c AS (
  SELECT
    (SELECT COUNT(*) FROM nomor_surat
      WHERE COALESCE(BTRIM(nomor_sisipan), '') <> '') AS sisipan_nonempty,

    (SELECT COUNT(*) FROM (
       SELECT 1
       FROM nomor_surat
       WHERE deleted_at IS NULL
         AND source_type <> 'standalone'
         AND source_id IS NOT NULL
       GROUP BY source_type, source_id
       HAVING COUNT(*) > 1
     ) d) AS dup_source,

    (SELECT COUNT(*) FROM nomor_surat
      WHERE tanggal_surat IS NULL
         OR tahun <> EXTRACT(YEAR FROM tanggal_surat)::int) AS tahun_mismatch,

    (SELECT COUNT(*) FROM sppd
      WHERE status = 'draft' AND nomor_surat_id IS NOT NULL) AS sppd_draft_bernomor,

    (SELECT COUNT(*) FROM sppd
      WHERE status IN ('terbit', 'selesai') AND nomor_surat_id IS NULL) AS sppd_terbit_tanpa_nomor,

    -- Pengaman tambahan: index unik baru tidak lagi memakai nomor_sisipan.
    (SELECT COUNT(*) FROM (
       SELECT 1
       FROM nomor_surat
       WHERE deleted_at IS NULL AND nomor_urut IS NOT NULL
       GROUP BY jenis_id, tahun, nomor_urut
       HAVING COUNT(*) > 1
     ) d) AS dup_seq,

    (SELECT COUNT(*) FROM pengajuan_cuti
      WHERE status NOT IN ('aktif', 'dibatalkan')) AS cuti_status_anomali,

    (SELECT COUNT(*) FROM pengajuan_cuti pc
      LEFT JOIN nomor_surat ns ON ns.id = pc.nomor_surat_id
      WHERE pc.nomor_surat_id IS NOT NULL
        AND (ns.id IS NULL
             OR ns.source_type <> 'pengajuan_cuti'
             OR ns.source_id IS DISTINCT FROM pc.id::bigint
             OR (pc.deleted_at IS NULL AND ns.deleted_at IS NOT NULL))) AS cuti_link_anomali
)
SELECT
  (SELECT version FROM schema_migrations LIMIT 1) AS schema_version,
  (SELECT dirty   FROM schema_migrations LIMIT 1) AS dirty,
  sisipan_nonempty,
  dup_source,
  tahun_mismatch,
  sppd_draft_bernomor,
  sppd_terbit_tanpa_nomor,
  dup_seq,
  cuti_status_anomali,
  cuti_link_anomali,
  (
    (SELECT version FROM schema_migrations LIMIT 1) = 39
    AND NOT COALESCE((SELECT dirty FROM schema_migrations LIMIT 1), true)
    AND sisipan_nonempty = 0
    AND dup_source = 0
    AND tahun_mismatch = 0
    AND sppd_draft_bernomor = 0
    AND sppd_terbit_tanpa_nomor = 0
    AND dup_seq = 0
    AND cuti_status_anomali = 0
    AND cuti_link_anomali = 0
  ) AS siap_migrasi
FROM c;

-- Detail baris yang gagal. Hasil harus 0 baris saat `siap_migrasi = true`.
SELECT 'nomor_sisipan' AS cek, id::text AS ref, nomor_lengkap AS info
FROM nomor_surat
WHERE COALESCE(BTRIM(nomor_sisipan), '') <> ''

UNION ALL
SELECT 'dup_source', source_type || ':' || source_id, COUNT(*)::text
FROM nomor_surat
WHERE deleted_at IS NULL
  AND source_type <> 'standalone'
  AND source_id IS NOT NULL
GROUP BY source_type, source_id
HAVING COUNT(*) > 1

UNION ALL
SELECT 'tahun_mismatch', id::text,
       CASE
         WHEN tanggal_surat IS NULL THEN 'tanggal_surat=NULL, tahun=' || tahun
         ELSE tahun || ' vs ' || EXTRACT(YEAR FROM tanggal_surat)::int
       END
FROM nomor_surat
WHERE tanggal_surat IS NULL
   OR tahun <> EXTRACT(YEAR FROM tanggal_surat)::int

UNION ALL
SELECT 'sppd_draft_bernomor', id::text, 'nomor_surat_id=' || nomor_surat_id
FROM sppd
WHERE status = 'draft' AND nomor_surat_id IS NOT NULL

UNION ALL
SELECT 'sppd_terbit_tanpa_nomor', id::text,
       'status=' || status || ', nomor_surat_id=NULL'
FROM sppd
WHERE status IN ('terbit', 'selesai') AND nomor_surat_id IS NULL

UNION ALL
SELECT 'dup_seq', jenis_id || '/' || tahun || '/' || nomor_urut, COUNT(*)::text
FROM nomor_surat
WHERE deleted_at IS NULL AND nomor_urut IS NOT NULL
GROUP BY jenis_id, tahun, nomor_urut
HAVING COUNT(*) > 1

UNION ALL
SELECT 'cuti_status_anomali', id::text, status
FROM pengajuan_cuti
WHERE status NOT IN ('aktif', 'dibatalkan')

UNION ALL
SELECT 'cuti_link_anomali', pc.id::text,
       'nomor_surat_id=' || pc.nomor_surat_id
       || ', found=' || COALESCE(ns.source_type || ':' || COALESCE(ns.source_id::text, 'NULL'), 'MISSING')
       || CASE WHEN pc.deleted_at IS NULL AND ns.deleted_at IS NOT NULL THEN ' (ns_deleted)' ELSE '' END
FROM pengajuan_cuti pc
LEFT JOIN nomor_surat ns ON ns.id = pc.nomor_surat_id
WHERE pc.nomor_surat_id IS NOT NULL
  AND (ns.id IS NULL
       OR ns.source_type <> 'pengajuan_cuti'
       OR ns.source_id IS DISTINCT FROM pc.id::bigint
       OR (pc.deleted_at IS NULL AND ns.deleted_at IS NOT NULL));

-- Inventaris pengajuan_cuti historis (pastikan status hanya aktif/dibatalkan
-- sebelum siklus down/up di clone).
SELECT
  status,
  COUNT(*) AS jumlah,
  COUNT(*) FILTER (WHERE deleted_at IS NULL) AS belum_dihapus,
  COUNT(*) FILTER (WHERE nomor_surat_id IS NULL) AS tanpa_nomor_surat_id,
  COUNT(*) FILTER (WHERE COALESCE(BTRIM(nomor_surat_keluar), '') = '') AS nomor_keluar_kosong
FROM pengajuan_cuti
GROUP BY status
ORDER BY status;

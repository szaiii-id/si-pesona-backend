-- ============================================================================
-- Fingerprint data historis untuk uji migrasi 000040_penomoran_draft_audit
-- ============================================================================
-- Jalankan query read-only ini pada salinan DB sebelum migrasi, setelah `up`,
-- setelah `down`, dan setelah `up` kedua. Ketiga fingerprint harus identik.
--
-- PERINGATAN ROLLBACK:
-- 000040.down.sql akan men-drop tabel audit_dokumen dan audit_nomor_surat,
-- men-drop kolom alasan_audit/catatan_revisi, mengubah pengajuan_cuti.status
-- 'draft' -> 'dibatalkan', serta membiarkan sppd.nomor_surat_id tetap nullable.
-- Setelah trafik v40 masuk, rollback produksi HARUS melalui restore backup,
-- bukan `migrate goto 39`. Siklus `up -> down -> up` hanya aman pada clone
-- pra-deploy yang belum menerima data draft cuti/audit baru.
-- ============================================================================

WITH ns AS (
  SELECT id, jenis_id, tahun, nomor_urut, nomor_lengkap, status,
         source_type, source_id, deleted_at IS NOT NULL AS deleted
  FROM nomor_surat
  ORDER BY id
),
st AS (
  SELECT id, nomor_surat, nomor_urut, tahun_surat, nomor_surat_id,
         deleted_at IS NOT NULL AS deleted
  FROM surat_tugas
  ORDER BY id
),
pc AS (
  SELECT id, status, nomor_surat_keluar, tahun_surat, nomor_surat_id,
         deleted_at IS NOT NULL AS deleted
  FROM pengajuan_cuti
  ORDER BY id
),
sp AS (
  SELECT id, status, nomor_surat_id, tanggal_dikeluarkan,
         deleted_at IS NOT NULL AS deleted
  FROM sppd
  ORDER BY id
)
SELECT 'nomor_surat' AS objek, COUNT(*) AS jumlah,
       COALESCE(md5(string_agg(row_to_json(ns)::text, E'\n' ORDER BY ns.id)), '-') AS fingerprint
FROM ns
UNION ALL
SELECT 'surat_tugas', COUNT(*),
       COALESCE(md5(string_agg(row_to_json(st)::text, E'\n' ORDER BY st.id)), '-')
FROM st
UNION ALL
SELECT 'pengajuan_cuti', COUNT(*),
       COALESCE(md5(string_agg(row_to_json(pc)::text, E'\n' ORDER BY pc.id)), '-')
FROM pc
UNION ALL
SELECT 'sppd', COUNT(*),
       COALESCE(md5(string_agg(row_to_json(sp)::text, E'\n' ORDER BY sp.id)), '-')
FROM sp;

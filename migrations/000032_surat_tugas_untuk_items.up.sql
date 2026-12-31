-- ==========================================
-- Uraian "Untuk" SPT mendukung beberapa poin.
-- Kolom legacy `untuk` dipertahankan sebagai ringkasan/kompatibilitas.
-- ==========================================
ALTER TABLE surat_tugas
    ADD COLUMN untuk_items JSONB NOT NULL DEFAULT '[]'::jsonb;

UPDATE surat_tugas
SET untuk_items = jsonb_build_array(TRIM(untuk))
WHERE untuk IS NOT NULL
  AND BTRIM(untuk) <> '';

ALTER TABLE surat_tugas
    ADD CONSTRAINT chk_surat_tugas_untuk_items_array
        CHECK (jsonb_typeof(untuk_items) = 'array');

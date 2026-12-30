-- Kembalikan Sekretariat menjadi root (kondisi sebelum perbaikan).
UPDATE satuan_kerja s
SET parent_id = NULL,
    updated_at = NOW()
FROM satuan_kerja d
WHERE s.nama_satuan_kerja = 'Sekretariat'
  AND s.deleted_at IS NULL
  AND d.nama_satuan_kerja = 'Dinas Pariwisata'
  AND d.deleted_at IS NULL
  AND s.parent_id = d.id;

-- Memperbaiki hierarki Sekretariat yang seharusnya berada di bawah Dinas Pariwisata.
UPDATE satuan_kerja s
SET parent_id = d.id,
    updated_at = NOW()
FROM satuan_kerja d
WHERE s.nama_satuan_kerja = 'Sekretariat'
  AND s.deleted_at IS NULL
  AND d.nama_satuan_kerja = 'Dinas Pariwisata'
  AND d.deleted_at IS NULL
  AND s.id <> d.id;

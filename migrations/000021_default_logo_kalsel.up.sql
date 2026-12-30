-- Gunakan logo resmi Provinsi Kalimantan Selatan sebagai logo default kop surat.
UPDATE pengaturan_instansi
SET logo_path = 'default-kalsel.png',
    logo_mime = 'image/png',
    logo_updated_at = COALESCE(logo_updated_at, NOW()),
    updated_at = NOW()
WHERE id = 1
  AND (logo_path IS NULL OR logo_path = '');

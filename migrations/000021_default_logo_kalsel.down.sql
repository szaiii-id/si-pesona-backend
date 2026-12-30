UPDATE pengaturan_instansi
SET logo_path = '',
    logo_mime = '',
    logo_updated_at = NULL,
    updated_at = NOW()
WHERE id = 1
  AND logo_path = 'default-kalsel.png';

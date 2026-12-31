-- Tujuan formulir cuti dinamis per instansi.
ALTER TABLE pengaturan_instansi
    ADD COLUMN formulir_kepada      TEXT NOT NULL DEFAULT '',
    ADD COLUMN formulir_cq          TEXT NOT NULL DEFAULT '',
    ADD COLUMN formulir_kota_tujuan TEXT NOT NULL DEFAULT '';

-- Backfill hanya untuk instalasi Dispar Kalsel yang sudah ada agar dokumen aktif tetap sama.
UPDATE pengaturan_instansi
SET formulir_kepada = 'Yth. GUBERNUR KALIMANTAN SELATAN',
    formulir_cq = 'Cq. Kepala BKD Prov. Kalsel',
    formulir_kota_tujuan = 'Banjarbaru'
WHERE id = 1
  AND pemprov = 'PEMERINTAH PROVINSI KALIMANTAN SELATAN'
  AND dinas = 'DINAS PARIWISATA'
  AND formulir_kepada = ''
  AND formulir_cq = ''
  AND formulir_kota_tujuan = '';

-- Default untuk instalasi baru netral; baris lama tidak diubah.
ALTER TABLE pengaturan_instansi
    ALTER COLUMN pejabat_atas_jabatan SET DEFAULT '';

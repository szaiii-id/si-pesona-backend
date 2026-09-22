-- ==========================================
-- SEED DATA UNTUK E2E TEST
-- Dijalankan SETELAH migrasi di CI
-- ==========================================

-- Jenis (referensi untuk dropdown jabatan)
INSERT INTO jenis (nama_jenis) VALUES
    ('Struktural'),
    ('Fungsional')
ON CONFLICT (nama_jenis) DO NOTHING;

-- Eselon (referensi untuk dropdown jabatan)
INSERT INTO eselon (nama_eselon) VALUES
    ('Eselon I.a'),
    ('Eselon II.a'),
    ('Eselon III.a'),
    ('Eselon IV.a')
ON CONFLICT (nama_eselon) DO NOTHING;
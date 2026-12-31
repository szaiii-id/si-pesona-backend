ALTER TABLE pengaturan_instansi
    DROP COLUMN IF EXISTS formulir_kepada,
    DROP COLUMN IF EXISTS formulir_cq,
    DROP COLUMN IF EXISTS formulir_kota_tujuan;

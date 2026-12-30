ALTER TABLE pengaturan_instansi
    DROP COLUMN IF EXISTS pejabat_atas_jabatan,
    DROP COLUMN IF EXISTS pejabat_atas_nama,
    DROP COLUMN IF EXISTS pejabat_atas_nip;

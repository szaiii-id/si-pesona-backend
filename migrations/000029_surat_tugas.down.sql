DROP TABLE IF EXISTS surat_tugas_peserta;
DROP TABLE IF EXISTS surat_tugas;

ALTER TABLE pengaturan_instansi
    DROP COLUMN IF EXISTS kode_klasifikasi_spt,
    DROP COLUMN IF EXISTS spt_nomor_awal,
    DROP COLUMN IF EXISTS spt_ditetapkan_di,
    DROP COLUMN IF EXISTS spt_penandatangan_label,
    DROP COLUMN IF EXISTS spt_penandatangan_nama,
    DROP COLUMN IF EXISTS spt_penandatangan_pangkat,
    DROP COLUMN IF EXISTS spt_penandatangan_nip;

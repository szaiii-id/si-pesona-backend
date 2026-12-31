ALTER TABLE pengaturan_instansi
    DROP COLUMN IF EXISTS judul_sppd,
    DROP COLUMN IF EXISTS tampilkan_pangkat_pa_sppd,
    DROP COLUMN IF EXISTS teks_perhatian_sppd,
    DROP COLUMN IF EXISTS pa_label,
    DROP COLUMN IF EXISTS ppk_label,
    DROP COLUMN IF EXISTS bendahara_pegawai_id,
    DROP COLUMN IF EXISTS bendahara_nama,
    DROP COLUMN IF EXISTS bendahara_nip,
    DROP COLUMN IF EXISTS pptk_pegawai_id,
    DROP COLUMN IF EXISTS pptk_nama,
    DROP COLUMN IF EXISTS pptk_nip;

DROP INDEX IF EXISTS idx_nomor_surat_excel;
DROP INDEX IF EXISTS uq_nomor_surat_active_seq;
DROP TABLE IF EXISTS nomor_surat;
DROP TABLE IF EXISTS jenis_surat;

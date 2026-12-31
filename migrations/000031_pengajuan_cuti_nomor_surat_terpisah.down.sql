ALTER TABLE pengajuan_cuti
    ADD COLUMN nomor_urut_surat VARCHAR(20);

UPDATE pengajuan_cuti
SET nomor_urut_surat = LEFT(nomor_surat_keluar, 20);

ALTER TABLE pengajuan_cuti
    DROP CONSTRAINT IF EXISTS chk_pengajuan_cuti_tahun_surat,
    DROP COLUMN IF EXISTS kode_klasifikasi_surat,
    DROP COLUMN IF EXISTS nomor_surat_keluar,
    DROP COLUMN IF EXISTS nama_instansi,
    DROP COLUMN IF EXISTS tahun_surat;

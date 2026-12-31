-- ==========================================
-- Nomor surat cuti disimpan terpisah:
-- kode klasifikasi, nomor surat keluar, nama instansi (snapshot), tahun surat.
--
-- CATATAN SEMENTARA (arsitektur):
-- Ini adalah jembatan sementara khusus cuti. Nantinya seluruh surat keluar
-- lintas modul akan memakai satu tabel pusat `surat_keluar`; pengajuan_cuti
-- akan merujuk surat_keluar_id dan data komponen nomor dipindahkan ke sana.
-- ==========================================
ALTER TABLE pengajuan_cuti
    ADD COLUMN kode_klasifikasi_surat VARCHAR(100) NOT NULL DEFAULT '',
    ADD COLUMN nomor_surat_keluar VARCHAR(50) NOT NULL DEFAULT '',
    ADD COLUMN nama_instansi VARCHAR(100) NOT NULL DEFAULT '',
    ADD COLUMN tahun_surat INT;

-- Backfill data lama dari kolom nomor_urut_surat, tanggal_surat, dan pengaturan instansi.
UPDATE pengajuan_cuti
SET nomor_surat_keluar = TRIM(COALESCE(nomor_urut_surat, '')),
    tahun_surat = EXTRACT(YEAR FROM tanggal_surat)::INT;

UPDATE pengajuan_cuti
SET kode_klasifikasi_surat = COALESCE(
        (SELECT TRIM(kode_klasifikasi_surat) FROM pengaturan_instansi WHERE id = 1),
        ''
    ),
    nama_instansi = UPPER(TRIM(COALESCE(
        (SELECT kode_instansi_surat FROM pengaturan_instansi WHERE id = 1),
        ''
    )));

ALTER TABLE pengajuan_cuti
    ALTER COLUMN tahun_surat SET NOT NULL,
    ADD CONSTRAINT chk_pengajuan_cuti_tahun_surat
        CHECK (tahun_surat BETWEEN 1900 AND 2200);

ALTER TABLE pengajuan_cuti
    DROP COLUMN nomor_urut_surat;

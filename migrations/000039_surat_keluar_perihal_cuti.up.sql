-- Perihal surat izin cuti tidak lagi memuat nama pegawai.
UPDATE nomor_surat
SET perihal = 'Surat Izin Cuti',
    updated_at = NOW()
WHERE source_type = 'pengajuan_cuti'
  AND deleted_at IS NULL
  AND perihal LIKE 'Surat Izin Cuti - %';

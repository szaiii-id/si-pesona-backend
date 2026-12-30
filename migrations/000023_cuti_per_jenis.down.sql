DROP TABLE IF EXISTS pengajuan_cuti_lampiran;

ALTER TABLE pengajuan_cuti
    DROP COLUMN IF EXISTS data_tambahan,
    DROP COLUMN IF EXISTS form_schema_version,
    DROP COLUMN IF EXISTS durasi_nilai,
    DROP COLUMN IF EXISTS satuan_durasi;

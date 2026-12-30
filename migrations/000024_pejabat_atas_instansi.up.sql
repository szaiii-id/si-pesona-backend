-- Konfigurasi pejabat eksternal/atas untuk penandatangan pengajuan cuti Kepala Dinas.
ALTER TABLE pengaturan_instansi
    ADD COLUMN pejabat_atas_jabatan TEXT NOT NULL DEFAULT 'Gubernur Kalimantan Selatan / Sekretaris Daerah',
    ADD COLUMN pejabat_atas_nama    TEXT NOT NULL DEFAULT '',
    ADD COLUMN pejabat_atas_nip     TEXT NOT NULL DEFAULT '';

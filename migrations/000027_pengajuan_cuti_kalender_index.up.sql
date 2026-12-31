CREATE INDEX idx_pengajuan_cuti_tanggal_overlap
    ON pengajuan_cuti (tanggal_mulai, tanggal_selesai)
    WHERE deleted_at IS NULL;

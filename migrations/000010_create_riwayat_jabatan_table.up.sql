CREATE TABLE riwayat_jabatan (
    id SERIAL PRIMARY KEY,
    pegawai_id INT NOT NULL REFERENCES pegawai(id) ON DELETE CASCADE,
    jabatan_id INT NOT NULL REFERENCES jabatan(id) ON DELETE RESTRICT,
    satuan_kerja_id INT NOT NULL REFERENCES satuan_kerja(id) ON DELETE RESTRICT,
    tmt_jabatan DATE NOT NULL,
    nomor_sk VARCHAR(100),
    is_active BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()  

);

CREATE INDEX idx_riwayat_jabatan_pegawai_id ON riwayat_jabatan(pegawai_id);
CREATE INDEX idx_riwayat_jabatan_is_active ON riwayat_jabatan(pegawai_id, is_active);
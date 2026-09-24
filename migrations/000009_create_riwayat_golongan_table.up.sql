CREATE TABLE riwayat_golongan (
    id SERIAL PRIMARY KEY,
    pegawai_id INT NOT NULL REFERENCES pegawai(id) ON DELETE CASCADE,
    golongan_id INT NOT NULL REFERENCES golongan(id) ON DELETE RESTRICT,
    tmt_golongan DATE NOT NULL,
    nomor_sk VARCHAR(100),
    is_active BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()  
);

CREATE INDEX idx_riwayat_golongan_pegawai_id ON riwayat_golongan(pegawai_id);
CREATE INDEX idx_riwayat_golongan_is_active ON riwayat_golongan(pegawai_id, is_active);
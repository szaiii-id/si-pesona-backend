CREATE TABLE audit_nip (
    id          SERIAL PRIMARY KEY,
    pegawai_id  INT NOT NULL REFERENCES pegawai(id) ON DELETE CASCADE,
    nip_lama    VARCHAR(30) NOT NULL,
    nip_baru    VARCHAR(30) NOT NULL,
    alasan      TEXT NOT NULL,
    diubah_oleh INT NOT NULL REFERENCES users(id),
    created_at  TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_nip_pegawai_id ON audit_nip(pegawai_id);
CREATE INDEX idx_audit_nip_created_at ON audit_nip(created_at DESC);
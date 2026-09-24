CREATE TABLE pegawai (
    id SERIAL PRIMARY KEY,
    user_id INT UNIQUE REFERENCES users(id) ON DELETE SET NULL,
    status_pegawai_id INT NOT NULL REFERENCES status_pegawai(id) ON DELETE RESTRICT,
    gelar_depan VARCHAR(50),
    nama VARCHAR(150) NOT NULL,
    gelar_belakang VARCHAR(50),
    nama_panggilan VARCHAR(50),
    pendidikan_akhir VARCHAR(50),
    avatar_url TEXT,
    tgl_berhenti DATE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_pegawai_user_id ON pegawai(user_id);
CREATE INDEX idx_pegawai_status_pegawai_id ON pegawai(status_pegawai_id);
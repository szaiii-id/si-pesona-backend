CREATE TABLE pegawai (
    id SERIAL PRIMARY KEY,
    
    -- Identitas utama
    nip VARCHAR(30) NOT NULL,
    nama VARCHAR(150) NOT NULL,
    gelar_depan VARCHAR(50),
    gelar_belakang VARCHAR(50),
    nama_panggilan VARCHAR(50),
    
    -- Status kepegawaian
    status_pegawai_id INT NOT NULL REFERENCES status_pegawai(id) ON DELETE RESTRICT,
    
    -- Pendidikan & profil
    pendidikan_akhir VARCHAR(50),
    avatar_url TEXT,
    
    -- Tanggal berhenti (pensiun/mutasi)
    tgl_berhenti DATE,
    
    -- Audit trail
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    created_by INT,
    updated_by INT,
    
    -- Soft delete
    deleted_at TIMESTAMP,
    deleted_by INT,
    
    -- Constraint
    CONSTRAINT check_nip_format CHECK (nip ~ '^[0-9]+$'),
    CONSTRAINT check_nama_length CHECK (LENGTH(nama) >= 2)
);

-- Partial unique index (hanya untuk yang belum deleted)
CREATE UNIQUE INDEX unique_pegawai_nip 
    ON pegawai(nip) 
    WHERE deleted_at IS NULL;

-- Index untuk performa
CREATE INDEX idx_pegawai_status_pegawai_id ON pegawai(status_pegawai_id);
CREATE INDEX idx_pegawai_deleted_at ON pegawai(deleted_at);
CREATE INDEX idx_pegawai_nama ON pegawai(nama);
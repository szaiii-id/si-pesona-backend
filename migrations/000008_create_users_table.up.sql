CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    
    -- Relasi ke pegawai (WAJIB)
    pegawai_id INT NOT NULL REFERENCES pegawai(id) ON DELETE CASCADE,
    
    -- Autentikasi
    password VARCHAR(255) NOT NULL,
    role VARCHAR(30) NOT NULL DEFAULT 'pegawai',
    is_active BOOLEAN NOT NULL DEFAULT true,
    
    -- Password management
    must_change_password BOOLEAN NOT NULL DEFAULT true,
    last_login_at TIMESTAMP,
    
    -- Audit trail
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    created_by INT,
    updated_by INT,
    
    -- Soft delete
    deleted_at TIMESTAMP,
    deleted_by INT,
    
    -- Constraint — sudah include 'operator'
    CONSTRAINT check_role CHECK (role IN ('admin', 'operator', 'pegawai', 'pimpinan'))
);

-- Partial unique index: 1 pegawai = 1 user aktif
CREATE UNIQUE INDEX unique_users_pegawai_id 
    ON users(pegawai_id) 
    WHERE deleted_at IS NULL;

-- Index untuk performa
CREATE INDEX idx_users_role ON users(role);
CREATE INDEX idx_users_is_active ON users(is_active);
CREATE INDEX idx_users_deleted_at ON users(deleted_at);
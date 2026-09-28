CREATE TABLE audit_user (
    id              SERIAL PRIMARY KEY,
    
    -- User yang diubah
    user_id         INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    
    -- Jenis aksi
    action          VARCHAR(50) NOT NULL,
    
    -- Field yang diubah (null untuk create/delete)
    field_changed   VARCHAR(50),
    
    -- Nilai lama & baru (text, bisa null)
    old_value       TEXT,
    new_value       TEXT,
    
    -- Siapa yang mengubah
    changed_by      INT REFERENCES users(id),
    changed_at      TIMESTAMP NOT NULL DEFAULT NOW(),
    
    -- Catatan tambahan (opsional)
    notes           TEXT,
    
    -- Constraint action
    CONSTRAINT check_audit_user_action CHECK (
        action IN (
            'create',
            'update_role',
            'update_status',
            'reset_password',
            'delete',
            'activate',
            'deactivate'
        )
    )
);

-- Index untuk query audit log
CREATE INDEX idx_audit_user_user_id ON audit_user(user_id);
CREATE INDEX idx_audit_user_changed_at ON audit_user(changed_at DESC);
CREATE INDEX idx_audit_user_changed_by ON audit_user(changed_by);
CREATE INDEX idx_audit_user_action ON audit_user(action);
CREATE TABLE satuan_kerja (
    id                  BIGSERIAL PRIMARY KEY,
    nama_satuan_kerja   VARCHAR(255) NOT NULL,
    alias               VARCHAR(50),
    parent_id           BIGINT REFERENCES satuan_kerja(id) ON DELETE SET NULL,
    created_at          TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at          TIMESTAMP,
    
    CONSTRAINT check_satuan_kerja_no_self_parent
        CHECK (parent_id IS NULL OR parent_id != id)
);

-- Unique nama (partial — hanya yang belum deleted)
CREATE UNIQUE INDEX unique_satuan_kerja_nama 
    ON satuan_kerja(nama_satuan_kerja) 
    WHERE deleted_at IS NULL;

-- Unique alias (partial — hanya yang belum deleted & alias tidak kosong)
CREATE UNIQUE INDEX unique_satuan_kerja_alias 
    ON satuan_kerja(alias) 
    WHERE deleted_at IS NULL AND alias IS NOT NULL AND alias != '';

-- Index untuk performa
CREATE INDEX idx_satuan_kerja_parent_id 
    ON satuan_kerja(parent_id) 
    WHERE deleted_at IS NULL;

CREATE INDEX idx_satuan_kerja_nama 
    ON satuan_kerja(nama_satuan_kerja);

CREATE INDEX idx_satuan_kerja_alias 
    ON satuan_kerja(alias);
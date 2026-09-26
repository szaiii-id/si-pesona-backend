CREATE TABLE satuan_kerja (
    id                  BIGSERIAL PRIMARY KEY,
    nama_satuan_kerja   VARCHAR(255) NOT NULL UNIQUE,
    alias               VARCHAR(50),                    
    created_at          TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX unique_satuan_kerja_alias 
    ON satuan_kerja(alias) 
    WHERE alias IS NOT NULL AND alias != '';

CREATE INDEX idx_satuan_kerja_nama ON satuan_kerja(nama_satuan_kerja);
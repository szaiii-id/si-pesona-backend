CREATE TABLE status_pegawai (
    id SERIAL PRIMARY KEY,
    nama_status VARCHAR(100) NOT NULL UNIQUE
);
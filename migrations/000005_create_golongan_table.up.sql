CREATE TABLE golongan (
    id SERIAL PRIMARY KEY,
    kategori VARCHAR(20) NOT NULL,
    kode_ruang VARCHAR(20) NOT NULL,
    nama_pangkat VARCHAR(150),
    keterangan TEXT
);

ALTER TABLE golongan
ADD CONSTRAINT unique_golongan_combo UNIQUE (kategori, kode_ruang);
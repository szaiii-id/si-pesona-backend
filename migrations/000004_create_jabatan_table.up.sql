CREATE TABLE jabatan (
    id SERIAL PRIMARY KEY,
    nama_jabatan VARCHAR(150) NOT NULL,
    jenis_id INT NOT NULL REFERENCES jenis(id) ON DELETE RESTRICT,
    eselon_id INT NOT NULL REFERENCES eselon(id) ON DELETE RESTRICT
);


ALTER TABLE jabatan 
ADD CONSTRAINT unique_jabatan_combo UNIQUE (nama_jabatan, jenis_id, eselon_id);
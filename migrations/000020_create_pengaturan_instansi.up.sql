CREATE TABLE pengaturan_instansi (
    id SMALLINT PRIMARY KEY CHECK (id = 1),
    pemprov TEXT NOT NULL DEFAULT '',
    dinas TEXT NOT NULL DEFAULT '',
    alamat TEXT NOT NULL DEFAULT '',
    telepon TEXT NOT NULL DEFAULT '',
    website TEXT NOT NULL DEFAULT '',
    email TEXT NOT NULL DEFAULT '',
    kota TEXT NOT NULL DEFAULT '',
    kode_klasifikasi_surat TEXT NOT NULL DEFAULT '',
    kode_instansi_surat TEXT NOT NULL DEFAULT '',
    logo_path TEXT NOT NULL DEFAULT '',
    logo_mime TEXT NOT NULL DEFAULT '',
    logo_updated_at TIMESTAMPTZ,
    updated_by INT REFERENCES users(id) ON DELETE SET NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO pengaturan_instansi (
    id, pemprov, dinas, alamat, telepon, website, email, kota,
    kode_klasifikasi_surat, kode_instansi_surat
) VALUES (
    1,
    'PEMERINTAH PROVINSI KALIMANTAN SELATAN',
    'DINAS PARIWISATA',
    'Jalan Jend. Ahmad Yani KM 7,5 Kertak Hanyar Kab. Banjar 70654',
    '(0511) 6795599',
    'http://dispar.kalselprov.go.id',
    'disparkalselprov@gmail.com',
    'Kertak Hanyar',
    '800.1.11.4',
    'Dispar'
) ON CONFLICT (id) DO NOTHING;

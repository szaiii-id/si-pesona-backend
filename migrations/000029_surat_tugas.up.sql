ALTER TABLE pengaturan_instansi
    ADD COLUMN kode_klasifikasi_spt TEXT NOT NULL DEFAULT '',
    ADD COLUMN spt_nomor_awal INT NULL CHECK (spt_nomor_awal IS NULL OR spt_nomor_awal >= 1),
    ADD COLUMN spt_ditetapkan_di TEXT NOT NULL DEFAULT '',
    ADD COLUMN spt_penandatangan_label TEXT NOT NULL DEFAULT '',
    ADD COLUMN spt_penandatangan_nama TEXT NOT NULL DEFAULT '',
    ADD COLUMN spt_penandatangan_pangkat TEXT NOT NULL DEFAULT '',
    ADD COLUMN spt_penandatangan_nip TEXT NOT NULL DEFAULT '';

CREATE TABLE surat_tugas (
    id BIGSERIAL PRIMARY KEY,
    tahun_surat INT NOT NULL,
    nomor_urut INT NULL CHECK (nomor_urut IS NULL OR nomor_urut >= 1),
    nomor_surat TEXT NULL,
    tanggal_surat DATE NOT NULL,
    perihal VARCHAR(255) NOT NULL,
    dasar JSONB NOT NULL DEFAULT '[]'::jsonb,
    untuk TEXT NOT NULL,
    tujuan_daerah VARCHAR(150) NOT NULL,
    tempat_tujuan TEXT NOT NULL,
    tanggal_mulai DATE NOT NULL,
    tanggal_selesai DATE NOT NULL,
    pengaju_nama VARCHAR(200) NULL,
    ditetapkan_di VARCHAR(200) NOT NULL DEFAULT '',
    penandatangan_label VARCHAR(200) NOT NULL DEFAULT '',
    penandatangan_nama VARCHAR(200) NOT NULL DEFAULT '',
    penandatangan_pangkat VARCHAR(200) NULL,
    penandatangan_nip VARCHAR(100) NOT NULL DEFAULT '',
    paraf_hierarki JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_by INT NULL REFERENCES users(id) ON DELETE SET NULL,
    updated_by INT NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    deleted_by INT NULL REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT chk_surat_tugas_tanggal CHECK (tanggal_selesai >= tanggal_mulai),
    CONSTRAINT chk_surat_tugas_dasar_array CHECK (jsonb_typeof(dasar) = 'array'),
    CONSTRAINT chk_surat_tugas_paraf_array CHECK (jsonb_typeof(paraf_hierarki) = 'array')
);

CREATE UNIQUE INDEX uq_surat_tugas_nomor_surat_tahun
    ON surat_tugas (tahun_surat, nomor_surat)
    WHERE deleted_at IS NULL AND nomor_surat IS NOT NULL AND nomor_surat <> '';
CREATE UNIQUE INDEX uq_surat_tugas_nomor_urut_tahun
    ON surat_tugas (tahun_surat, nomor_urut)
    WHERE deleted_at IS NULL AND nomor_urut IS NOT NULL;
CREATE INDEX idx_surat_tugas_tanggal_surat
    ON surat_tugas (tanggal_surat DESC, id DESC)
    WHERE deleted_at IS NULL;
CREATE INDEX idx_surat_tugas_tahun
    ON surat_tugas (tahun_surat, nomor_urut)
    WHERE deleted_at IS NULL;

CREATE TABLE surat_tugas_peserta (
    id BIGSERIAL PRIMARY KEY,
    surat_tugas_id BIGINT NOT NULL REFERENCES surat_tugas(id) ON DELETE CASCADE,
    pegawai_id INT NULL REFERENCES pegawai(id) ON DELETE SET NULL,
    nama VARCHAR(200) NOT NULL,
    nip VARCHAR(50) NOT NULL,
    jabatan VARCHAR(255) NOT NULL DEFAULT '',
    pangkat_golongan VARCHAR(200) NULL,
    urutan INT NOT NULL CHECK (urutan >= 1),
    CONSTRAINT uq_surat_tugas_peserta_urutan UNIQUE (surat_tugas_id, urutan)
);

CREATE INDEX idx_surat_tugas_peserta_pegawai
    ON surat_tugas_peserta (pegawai_id, surat_tugas_id);
CREATE INDEX idx_surat_tugas_peserta_parent
    ON surat_tugas_peserta (surat_tugas_id, urutan);

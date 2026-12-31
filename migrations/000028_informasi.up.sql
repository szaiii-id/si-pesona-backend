CREATE TABLE informasi (
    id          BIGSERIAL PRIMARY KEY,
    kategori    VARCHAR(20) NOT NULL,
    judul       VARCHAR(200) NOT NULL,
    deskripsi   TEXT NOT NULL DEFAULT '',
    catatan     TEXT,
    created_by  INT NULL REFERENCES users(id) ON DELETE SET NULL,
    updated_by  INT NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ NULL,
    deleted_by  INT NULL REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT chk_informasi_kategori CHECK (kategori IN ('pengumuman', 'perpustakaan'))
);

CREATE INDEX idx_informasi_kategori_created
    ON informasi (kategori, created_at DESC, id DESC)
    WHERE deleted_at IS NULL;
CREATE INDEX idx_informasi_created
    ON informasi (created_at DESC, id DESC)
    WHERE deleted_at IS NULL;

CREATE TABLE lampiran_informasi (
    id            BIGSERIAL PRIMARY KEY,
    informasi_id  BIGINT NOT NULL REFERENCES informasi(id) ON DELETE CASCADE,
    nama_asli     VARCHAR(255) NOT NULL,
    path          TEXT NOT NULL,
    mime_type     VARCHAR(120) NOT NULL,
    ukuran        BIGINT NOT NULL CHECK (ukuran > 0),
    created_by    INT NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_lampiran_informasi_parent
    ON lampiran_informasi (informasi_id);

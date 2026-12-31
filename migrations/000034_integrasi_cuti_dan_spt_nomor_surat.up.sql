-- ==========================================
-- Integrasi pengajuan_cuti dan surat_tugas ke nomor_surat
-- ==========================================
ALTER TABLE pengajuan_cuti
    ADD COLUMN IF NOT EXISTS nomor_surat_id BIGINT NULL REFERENCES nomor_surat(id) ON DELETE SET NULL;

ALTER TABLE surat_tugas
    ADD COLUMN IF NOT EXISTS nomor_surat_id BIGINT NULL REFERENCES nomor_surat(id) ON DELETE SET NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_pengajuan_cuti_nomor_surat_id
    ON pengajuan_cuti (nomor_surat_id)
    WHERE nomor_surat_id IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_surat_tugas_nomor_surat_id
    ON surat_tugas (nomor_surat_id)
    WHERE nomor_surat_id IS NOT NULL;

-- Backfill SPT lama yang belum terhapus ke buku nomor surat jenis 'spt'.
DO $$
DECLARE
    r RECORD;
    v_jenis_id BIGINT;
    v_kode_instansi TEXT := '';
    v_ns_id BIGINT;
    v_status TEXT;
    v_tahun INT;
BEGIN
    SELECT id INTO v_jenis_id FROM jenis_surat WHERE kode = 'spt' LIMIT 1;
    IF v_jenis_id IS NULL THEN
        RETURN;
    END IF;

    SELECT COALESCE(BTRIM(kode_instansi_surat), '')
    INTO v_kode_instansi
    FROM pengaturan_instansi
    WHERE id = 1;
    v_kode_instansi := COALESCE(v_kode_instansi, '');

    FOR r IN
        SELECT *
        FROM surat_tugas
        WHERE deleted_at IS NULL
          AND nomor_surat_id IS NULL
        ORDER BY id ASC
    LOOP
        SELECT id INTO v_ns_id
        FROM nomor_surat
        WHERE source_type = 'surat_tugas'
          AND source_id = r.id
          AND deleted_at IS NULL
        ORDER BY id ASC
        LIMIT 1;

        IF v_ns_id IS NULL THEN
            v_tahun := r.tahun_surat;
            IF v_tahun IS NULL OR v_tahun < 1900 OR v_tahun > 2200 THEN
                v_tahun := EXTRACT(YEAR FROM r.tanggal_surat)::INT;
            END IF;
            v_status := CASE
                WHEN r.nomor_urut IS NOT NULL OR COALESCE(BTRIM(r.nomor_surat), '') <> '' THEN 'terbit'
                ELSE 'draft'
            END;

            INSERT INTO nomor_surat (
                jenis_id, tahun, nomor_urut, nomor_sisipan,
                kode_klasifikasi, kode_instansi, nomor_lengkap, tanggal_surat,
                perihal, bidang_nama, pengaju_pegawai_id, pengaju_nama, keterangan,
                source_type, source_id, status, alasan_batal,
                created_by, updated_by
            ) VALUES (
                v_jenis_id, v_tahun, r.nomor_urut, NULL,
                COALESCE(BTRIM(r.kode_klasifikasi_spt), ''), v_kode_instansi,
                COALESCE(r.nomor_surat, ''), r.tanggal_surat,
                COALESCE(r.perihal, ''), '', r.pengaju_pegawai_id,
                COALESCE(r.pengaju_nama, ''), '',
                'surat_tugas', r.id, v_status, '',
                r.created_by, COALESCE(r.updated_by, r.created_by)
            )
            RETURNING id INTO v_ns_id;
        END IF;

        UPDATE surat_tugas SET nomor_surat_id = v_ns_id WHERE id = r.id;
    END LOOP;
END $$;

-- Backfill pengajuan cuti lama yang belum terhapus ke buku nomor surat jenis 'surat_keluar'.
DO $$
DECLARE
    r RECORD;
    v_jenis_id BIGINT;
    v_ns_id BIGINT;
    v_raw TEXT;
    v_tahun INT;
    v_urut INT;
    v_urut_kandidat INT;
    v_nomor_lengkap TEXT;
    v_status TEXT;
    v_perihal TEXT;
    v_nama TEXT;
    v_kode_klasifikasi TEXT;
    v_nama_instansi TEXT;
BEGIN
    SELECT id INTO v_jenis_id FROM jenis_surat WHERE kode = 'surat_keluar' LIMIT 1;
    IF v_jenis_id IS NULL THEN
        RETURN;
    END IF;

    FOR r IN
        SELECT pc.*, p.nama AS nama_pegawai
        FROM pengajuan_cuti pc
        LEFT JOIN pegawai p ON p.id = pc.pegawai_id
        WHERE pc.deleted_at IS NULL
          AND pc.nomor_surat_id IS NULL
        ORDER BY pc.id ASC
    LOOP
        SELECT id INTO v_ns_id
        FROM nomor_surat
        WHERE source_type = 'pengajuan_cuti'
          AND source_id = r.id
          AND deleted_at IS NULL
        ORDER BY id ASC
        LIMIT 1;

        IF v_ns_id IS NULL THEN
            v_tahun := r.tahun_surat;
            IF v_tahun IS NULL OR v_tahun < 1900 OR v_tahun > 2200 THEN
                v_tahun := EXTRACT(YEAR FROM r.tanggal_surat)::INT;
            END IF;

            v_raw := BTRIM(COALESCE(r.nomor_surat_keluar, ''));
            v_kode_klasifikasi := BTRIM(COALESCE(r.kode_klasifikasi_surat, ''));
            v_nama_instansi := BTRIM(COALESCE(r.nama_instansi, ''));
            v_urut := NULL;
            v_nomor_lengkap := '';

            IF v_raw <> '' THEN
                IF v_raw ~ '^[0-9]+$' AND LENGTH(v_raw) <= 9 AND v_raw::BIGINT <= 2147483647 THEN
                    v_urut_kandidat := v_raw::INT;
                    IF NOT EXISTS (
                        SELECT 1
                        FROM nomor_surat n
                        WHERE n.jenis_id = v_jenis_id
                          AND n.tahun = v_tahun
                          AND n.nomor_urut = v_urut_kandidat
                          AND COALESCE(n.nomor_sisipan, '') = ''
                          AND n.deleted_at IS NULL
                    ) THEN
                        v_urut := v_urut_kandidat;
                    END IF;

                    v_nomor_lengkap := array_to_string(ARRAY_REMOVE(ARRAY[
                        NULLIF(v_kode_klasifikasi, ''),
                        v_raw,
                        NULLIF(UPPER(v_nama_instansi), ''),
                        v_tahun::TEXT
                    ], ''), '/');
                ELSE
                    v_nomor_lengkap := v_raw;
                END IF;
            END IF;

            v_status := CASE WHEN r.status = 'dibatalkan' THEN 'batal' ELSE 'terbit' END;
            v_nama := BTRIM(COALESCE(r.nama_pegawai, ''));
            v_perihal := CASE
                WHEN v_nama <> '' THEN 'Surat Izin Cuti - ' || v_nama
                ELSE 'Surat Izin Cuti'
            END;

            INSERT INTO nomor_surat (
                jenis_id, tahun, nomor_urut, nomor_sisipan,
                kode_klasifikasi, kode_instansi, nomor_lengkap, tanggal_surat,
                perihal, bidang_nama, pengaju_pegawai_id, pengaju_nama, keterangan,
                source_type, source_id, status, alasan_batal,
                created_by, updated_by
            ) VALUES (
                v_jenis_id, v_tahun, v_urut, NULL,
                v_kode_klasifikasi, v_nama_instansi, v_nomor_lengkap, r.tanggal_surat,
                v_perihal, '', r.pegawai_id, v_nama, '',
                'pengajuan_cuti', r.id, v_status,
                CASE WHEN v_status = 'batal' THEN 'Pengajuan cuti dibatalkan' ELSE '' END,
                r.created_by, r.created_by
            )
            RETURNING id INTO v_ns_id;
        END IF;

        UPDATE pengajuan_cuti SET nomor_surat_id = v_ns_id WHERE id = r.id;
    END LOOP;
END $$;

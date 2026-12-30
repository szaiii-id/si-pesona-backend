-- Menyelaraskan nama, alias, dan hierarki Sub Bagian PKA & UMPEG.
-- Keduanya berada di bawah Sekretariat.
DO $$
DECLARE
    v_old_name TEXT := 'Sub Bagian Perencanaan, Keuangan dan Aset';
    v_new_name TEXT := 'Sub Bagian Perencanaan, Keuangan, dan Aset';
    v_old_id BIGINT;
    v_new_id BIGINT;
    v_sek_id BIGINT;
BEGIN
    -- Hindari bentrok unique alias jika alias sudah dipakai baris lain.
    UPDATE satuan_kerja
    SET alias = NULL, updated_at = NOW()
    WHERE deleted_at IS NULL
      AND alias IN ('PKA', 'UMPEG')
      AND nama_satuan_kerja NOT IN (v_new_name, 'Sub Bagian Umum dan Kepegawaian');

    SELECT id INTO v_old_id
    FROM satuan_kerja
    WHERE nama_satuan_kerja = v_old_name AND deleted_at IS NULL
    ORDER BY id LIMIT 1;

    SELECT id INTO v_new_id
    FROM satuan_kerja
    WHERE nama_satuan_kerja = v_new_name AND deleted_at IS NULL
    ORDER BY id LIMIT 1;

    IF v_old_id IS NOT NULL AND v_new_id IS NULL THEN
        UPDATE satuan_kerja
        SET nama_satuan_kerja = v_new_name, updated_at = NOW()
        WHERE id = v_old_id;
        v_new_id := v_old_id;
    ELSIF v_old_id IS NOT NULL AND v_new_id IS NOT NULL AND v_old_id <> v_new_id THEN
        -- Gabungkan duplikat: pindahkan referensi ke baris kanonik lalu soft-delete baris lama.
        UPDATE riwayat_jabatan SET satuan_kerja_id = v_new_id WHERE satuan_kerja_id = v_old_id;
        UPDATE satuan_kerja SET parent_id = v_new_id WHERE parent_id = v_old_id;
        UPDATE satuan_kerja
        SET deleted_at = NOW(), alias = NULL, updated_at = NOW()
        WHERE id = v_old_id;
    END IF;

    SELECT id INTO v_sek_id
    FROM satuan_kerja
    WHERE nama_satuan_kerja = 'Sekretariat' AND deleted_at IS NULL
    ORDER BY id LIMIT 1;

    IF v_new_id IS NOT NULL THEN
        UPDATE satuan_kerja
        SET parent_id = COALESCE(v_sek_id, parent_id),
            alias = 'PKA',
            updated_at = NOW()
        WHERE id = v_new_id;
    END IF;

    UPDATE satuan_kerja
    SET parent_id = COALESCE(v_sek_id, parent_id),
        alias = 'UMPEG',
        updated_at = NOW()
    WHERE nama_satuan_kerja = 'Sub Bagian Umum dan Kepegawaian'
      AND deleted_at IS NULL;
END $$;

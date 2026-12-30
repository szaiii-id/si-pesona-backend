DO $$
DECLARE
    v_old_name TEXT := 'Sub Bagian Perencanaan, Keuangan dan Aset';
    v_new_name TEXT := 'Sub Bagian Perencanaan, Keuangan, dan Aset';
    v_new_id BIGINT;
    v_old_id BIGINT;
BEGIN
    UPDATE satuan_kerja
    SET alias = NULL, updated_at = NOW()
    WHERE deleted_at IS NULL
      AND alias IN ('PKA', 'UMPEG')
      AND nama_satuan_kerja IN (v_new_name, 'Sub Bagian Umum dan Kepegawaian');

    SELECT id INTO v_new_id
    FROM satuan_kerja
    WHERE nama_satuan_kerja = v_new_name AND deleted_at IS NULL
    ORDER BY id LIMIT 1;

    SELECT id INTO v_old_id
    FROM satuan_kerja
    WHERE nama_satuan_kerja = v_old_name AND deleted_at IS NULL
    ORDER BY id LIMIT 1;

    IF v_new_id IS NOT NULL AND v_old_id IS NULL THEN
        UPDATE satuan_kerja
        SET nama_satuan_kerja = v_old_name, alias = 'SUBBAG-RENKEU', updated_at = NOW()
        WHERE id = v_new_id;
    END IF;

    UPDATE satuan_kerja
    SET alias = 'SUBBAG-UMUM', updated_at = NOW()
    WHERE nama_satuan_kerja = 'Sub Bagian Umum dan Kepegawaian'
      AND deleted_at IS NULL;
END $$;

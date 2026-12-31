ALTER TABLE surat_tugas
    DROP CONSTRAINT IF EXISTS chk_surat_tugas_untuk_items_array,
    DROP COLUMN IF EXISTS untuk_items;

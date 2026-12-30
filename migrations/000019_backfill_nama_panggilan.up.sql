-- Backfill nama panggilan untuk pegawai yang belum memilikinya.
-- Aturan disamakan dengan NamaPanggilanOtomatis di seeder.
DO $$
DECLARE
    r RECORD;
    v TEXT;
BEGIN
    FOR r IN
        SELECT id, nama
        FROM pegawai
        WHERE deleted_at IS NULL
          AND COALESCE(BTRIM(nama_panggilan), '') = ''
    LOOP
        v := BTRIM(SPLIT_PART(r.nama, ',', 1));
        v := REGEXP_REPLACE(v, '^(Dr\.|Drs\.|Dra\.|Ir\.|H\.|Hj\.|R\.|St\.?|Gusti)\s+', '', 'i');
        v := REGEXP_REPLACE(v, '^[A-Za-z]\.?\s+', '', 'i');
        v := REGEXP_REPLACE(v, '^(Muhammad|Mohammad)\s+', '', 'i');
        v := BTRIM(SPLIT_PART(BTRIM(v), ' ', 1));
        IF v <> '' THEN
            UPDATE pegawai
            SET nama_panggilan = v, updated_at = NOW()
            WHERE id = r.id;
        END IF;
    END LOOP;
END $$;

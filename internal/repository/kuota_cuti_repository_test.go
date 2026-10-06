package repository

import (
	"context"
	"strconv"
	"testing"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

// ==========================================
// HELPER — SETUP DATA
// ==========================================
//
// Setup: 1 pegawai + 1 jenis cuti + 1 status.
// Return: pegawaiID, jenisCutiID.
func setupKuotaCutiForeignKey(t *testing.T) (pegawaiID, jenisCutiID int) {
	ctx := context.Background()

	// Truncate
	_, err := testDB.Exec(ctx, `
		TRUNCATE TABLE kuota_cuti RESTART IDENTITY CASCADE;
		TRUNCATE TABLE pengajuan_cuti RESTART IDENTITY CASCADE;
		TRUNCATE TABLE riwayat_jabatan, riwayat_golongan RESTART IDENTITY CASCADE;
		TRUNCATE TABLE pegawai RESTART IDENTITY CASCADE;
		TRUNCATE TABLE jenis_cuti RESTART IDENTITY CASCADE;
		TRUNCATE TABLE status_pegawai RESTART IDENTITY CASCADE;
		TRUNCATE TABLE golongan RESTART IDENTITY CASCADE;
		TRUNCATE TABLE satuan_kerja RESTART IDENTITY CASCADE;
		TRUNCATE TABLE jenis RESTART IDENTITY CASCADE;
		TRUNCATE TABLE eselon RESTART IDENTITY CASCADE;
		TRUNCATE TABLE jabatan RESTART IDENTITY CASCADE;
	`)
	require.NoError(t, err, "Gagal truncate")

	// Seed status
	_, err = testDB.Exec(ctx, `
		INSERT INTO status_pegawai (id, nama_status) VALUES (1, 'Aktif')
		ON CONFLICT (id) DO NOTHING
	`)
	require.NoError(t, err)

	// Seed golongan
	_, err = testDB.Exec(ctx, `
		INSERT INTO golongan (id, kategori, kode_ruang, nama_pangkat)
		VALUES (1, 'PNS', 'III/a', 'Penata Muda')
		ON CONFLICT (id) DO NOTHING
	`)
	require.NoError(t, err)

	// Seed satker
	_, err = testDB.Exec(ctx, `
		INSERT INTO satuan_kerja (id, nama_satuan_kerja)
		VALUES (1, 'Dinas Test')
		ON CONFLICT (id) DO NOTHING
	`)
	require.NoError(t, err)

	// Seed jenis & eselon untuk jabatan
	_, err = testDB.Exec(ctx, `
		INSERT INTO jenis (id, nama_jenis) VALUES (1, 'Struktural')
		ON CONFLICT (id) DO NOTHING;
		INSERT INTO eselon (id, nama_eselon, tingkat) VALUES (1, 'JPT Pratama', 1)
		ON CONFLICT (id) DO NOTHING;
		INSERT INTO jabatan (id, nama_jabatan, jenis_id, eselon_id)
		VALUES (1, 'Kepala Dinas', 1, 1)
		ON CONFLICT (id) DO NOTHING
	`)
	require.NoError(t, err)

	// Seed pegawai
	_, err = testDB.Exec(ctx, `
		INSERT INTO pegawai (id, nip, nama, status_pegawai_id)
		VALUES (1, '199001012020011001', 'Pegawai Test', 1)
		ON CONFLICT (id) DO NOTHING
	`)
	require.NoError(t, err)

	// Seed jenis cuti
	_, err = testDB.Exec(ctx, `
		INSERT INTO jenis_cuti (id, kode, nama, is_active)
		VALUES (1, 'TAHUNAN', 'Cuti Tahunan', true)
		ON CONFLICT (id) DO NOTHING
	`)
	require.NoError(t, err)

	return 1, 1
}

// ==========================================
// FIND BY ID
// ==========================================
func TestKuotaCutiRepository_FindByID(t *testing.T) {
	repo := NewKuotaCutiRepository(testDB)
	ctx := context.Background()
	pegawaiID, jenisCutiID := setupKuotaCutiForeignKey(t)

	// Seed kuota
	_, err := testDB.Exec(ctx, `
		INSERT INTO kuota_cuti (pegawai_id, jenis_cuti_id, tahun, kuota_awal, terpakai)
		VALUES ($1, $2, 2026, 12, 3)
	`, pegawaiID, jenisCutiID)
	require.NoError(t, err)

	t.Run("Happy Path - Ditemukan", func(t *testing.T) {
		result, err := repo.FindByID(ctx, 1)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 1, result.PegawaiID)
		require.Equal(t, 2026, result.Tahun)
		require.Equal(t, 12, result.KuotaAwal)
		require.Equal(t, 3, result.Terpakai)
	})

	t.Run("Negative Path - Tidak ditemukan", func(t *testing.T) {
		result, err := repo.FindByID(ctx, 9999)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})

	t.Run("Boundary - ID nol", func(t *testing.T) {
		result, err := repo.FindByID(ctx, 0)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})
}

// ==========================================
// FIND BY PEGAWAI + JENIS + TAHUN
// ==========================================
func TestKuotaCutiRepository_FindByPegawaiJenisTahun(t *testing.T) {
	repo := NewKuotaCutiRepository(testDB)
	ctx := context.Background()
	pegawaiID, jenisCutiID := setupKuotaCutiForeignKey(t)

	// Seed 3 kuota (2024, 2025, 2026)
	for _, thn := range []int{2024, 2025, 2026} {
		_, err := testDB.Exec(ctx, `
			INSERT INTO kuota_cuti (pegawai_id, jenis_cuti_id, tahun, kuota_awal, carry_over_n1, carry_over_n2, terpakai)
			VALUES ($1, $2, $3, 12, 0, 0, $4)
		`, pegawaiID, jenisCutiID, thn, thn-2020)
		require.NoError(t, err)
	}

	t.Run("Happy Path - 2024", func(t *testing.T) {
		result, err := repo.FindByPegawaiJenisTahun(ctx, pegawaiID, jenisCutiID, 2024)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 2024, result.Tahun)
		require.Equal(t, 4, result.Terpakai)
	})

	t.Run("Happy Path - 2026", func(t *testing.T) {
		result, err := repo.FindByPegawaiJenisTahun(ctx, pegawaiID, jenisCutiID, 2026)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, 2026, result.Tahun)
		require.Equal(t, 6, result.Terpakai)
	})

	t.Run("Negative Path - Tahun tidak ada", func(t *testing.T) {
		result, err := repo.FindByPegawaiJenisTahun(ctx, pegawaiID, jenisCutiID, 2099)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})

	t.Run("Negative Path - Pegawai tidak ada", func(t *testing.T) {
		result, err := repo.FindByPegawaiJenisTahun(ctx, 9999, jenisCutiID, 2026)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})
}

// ==========================================
// FIND ALL
// ==========================================
func TestKuotaCutiRepository_FindAll(t *testing.T) {
	repo := NewKuotaCutiRepository(testDB)
	ctx := context.Background()
	pegawaiID, jenisCutiID := setupKuotaCutiForeignKey(t)

	// Seed 5 kuota
	for i := 0; i < 5; i++ {
		_, err := testDB.Exec(ctx, `
			INSERT INTO kuota_cuti (pegawai_id, jenis_cuti_id, tahun, kuota_awal, terpakai)
			VALUES ($1, $2, $3, 12, $4)
		`, pegawaiID, jenisCutiID, 2022+i, i)
		require.NoError(t, err)
	}

	t.Run("Happy Path - Tanpa filter", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, KuotaCutiFilter{})

		require.NoError(t, err)
		require.Len(t, list, 5)
		require.Equal(t, 5, total)
	})

	t.Run("Filter by tahun", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, KuotaCutiFilter{Tahun: 2024})

		require.NoError(t, err)
		require.Len(t, list, 1)
		require.Equal(t, 1, total)
		require.Equal(t, 2024, list[0].Tahun)
	})

	t.Run("Filter by pegawai_id", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, KuotaCutiFilter{PegawaiID: pegawaiID})

		require.NoError(t, err)
		require.Len(t, list, 5)
		require.Equal(t, 5, total)
	})

	t.Run("Filter by search (nama pegawai)", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, KuotaCutiFilter{Search: "Pegawai"})

		require.NoError(t, err)
		require.Len(t, list, 5)
		require.Equal(t, 5, total)
	})

	t.Run("Pagination - Limit 2", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, KuotaCutiFilter{Limit: 2, Offset: 0})

		require.NoError(t, err)
		require.Len(t, list, 2)
		require.Equal(t, 5, total)
	})

	t.Run("Pagination - Halaman 2", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, KuotaCutiFilter{Limit: 2, Offset: 2})

		require.NoError(t, err)
		require.Len(t, list, 2)
		require.Equal(t, 5, total)
	})

	t.Run("Boundary - Limit 0 (default 10)", func(t *testing.T) {
		list, _, err := repo.FindAll(ctx, KuotaCutiFilter{})

		require.NoError(t, err)
		require.Len(t, list, 5)
	})

	t.Run("Boundary - Offset negatif (default 0)", func(t *testing.T) {
		list, _, err := repo.FindAll(ctx, KuotaCutiFilter{Offset: -1})

		require.NoError(t, err)
		require.Len(t, list, 5)
	})
}

// ==========================================
// UPDATE (override manual)
// ==========================================
func TestKuotaCutiRepository_Update(t *testing.T) {
	repo := NewKuotaCutiRepository(testDB)
	ctx := context.Background()
	pegawaiID, jenisCutiID := setupKuotaCutiForeignKey(t)

	// Seed kuota
	_, err := testDB.Exec(ctx, `
		INSERT INTO kuota_cuti (pegawai_id, jenis_cuti_id, tahun, kuota_awal, terpakai)
		VALUES ($1, $2, 2026, 12, 3)
	`, pegawaiID, jenisCutiID)
	require.NoError(t, err)

	t.Run("Happy Path - Update berhasil + set override", func(t *testing.T) {
		kuota := &entity.KuotaCuti{
			ID:          1,
			KuotaAwal:   15,
			CarryOverN1: 5,
			CarryOverN2: 3,
			Terpakai:    8,
		}

		err := repo.Update(ctx, kuota)
		require.NoError(t, err)

		// Verify
		updated, err := repo.FindByID(ctx, 1)
		require.NoError(t, err)
		require.Equal(t, 15, updated.KuotaAwal)
		require.Equal(t, 5, updated.CarryOverN1)
		require.Equal(t, 3, updated.CarryOverN2)
		require.Equal(t, 8, updated.Terpakai)
		require.True(t, updated.IsManualOverride, "harus set is_manual_override = true")
	})

	t.Run("Negative Path - ID tidak ada", func(t *testing.T) {
		fake := &entity.KuotaCuti{
			ID:        9999,
			KuotaAwal: 12,
		}

		err := repo.Update(ctx, fake)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})
}

// ==========================================
// CREATE BATCH (upsert)
// ==========================================
func TestKuotaCutiRepository_CreateBatch(t *testing.T) {
	repo := NewKuotaCutiRepository(testDB)
	ctx := context.Background()
	pegawaiID, jenisCutiID := setupKuotaCutiForeignKey(t)

	t.Run("Happy Path - Insert batch 3 kuota", func(t *testing.T) {
		list := []*entity.KuotaCuti{
			{PegawaiID: pegawaiID, JenisCutiID: jenisCutiID, Tahun: 2024, KuotaAwal: 12, Terpakai: 3},
			{PegawaiID: pegawaiID, JenisCutiID: jenisCutiID, Tahun: 2025, KuotaAwal: 12, Terpakai: 5},
			{PegawaiID: pegawaiID, JenisCutiID: jenisCutiID, Tahun: 2026, KuotaAwal: 12, Terpakai: 0},
		}

		err := repo.CreateBatch(ctx, list)
		require.NoError(t, err)

		// Verify
		var count int
		testDB.QueryRow(ctx, `SELECT COUNT(*) FROM kuota_cuti`).Scan(&count)
		require.Equal(t, 3, count)
	})

	t.Run("Idempotent - Import ulang update nilai (DO UPDATE)", func(t *testing.T) {
		// Import #2 — file sama
		list := []*entity.KuotaCuti{
			{PegawaiID: pegawaiID, JenisCutiID: jenisCutiID, Tahun: 2024, KuotaAwal: 10, Terpakai: 7},
			{PegawaiID: pegawaiID, JenisCutiID: jenisCutiID, Tahun: 2025, KuotaAwal: 10, Terpakai: 5},
			{PegawaiID: pegawaiID, JenisCutiID: jenisCutiID, Tahun: 2026, KuotaAwal: 10, Terpakai: 2},
		}

		err := repo.CreateBatch(ctx, list)
		require.NoError(t, err)

		// Verify: nilai berubah (2024 terpakai 7)
		k, err := repo.FindByPegawaiJenisTahun(ctx, pegawaiID, jenisCutiID, 2024)
		require.NoError(t, err)
		require.Equal(t, 10, k.KuotaAwal)
		require.Equal(t, 7, k.Terpakai)

		// Verify: jumlah tetap 3 (tidak duplikat)
		var count int
		testDB.QueryRow(ctx, `SELECT COUNT(*) FROM kuota_cuti`).Scan(&count)
		require.Equal(t, 3, count)
	})

	t.Run("Edge Case - Slice kosong (no-op)", func(t *testing.T) {
		err := repo.CreateBatch(ctx, []*entity.KuotaCuti{})
		require.NoError(t, err)
	})

	t.Run("Edge Case - Slice nil (no-op)", func(t *testing.T) {
		err := repo.CreateBatch(ctx, nil)
		require.NoError(t, err)
	})

	t.Run("Negative Path - FK pegawai tidak ada", func(t *testing.T) {
		list := []*entity.KuotaCuti{
			{PegawaiID: 9999, JenisCutiID: jenisCutiID, Tahun: 2030, KuotaAwal: 12},
		}

		err := repo.CreateBatch(ctx, list)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23503", pgErr.Code)
	})
}

// ==========================================
// INCREMENT TERPAKAI
// ==========================================
func TestKuotaCutiRepository_IncrementTerpakai(t *testing.T) {
	repo := NewKuotaCutiRepository(testDB)
	ctx := context.Background()
	pegawaiID, jenisCutiID := setupKuotaCutiForeignKey(t)

	// Seed
	_, err := testDB.Exec(ctx, `
		INSERT INTO kuota_cuti (pegawai_id, jenis_cuti_id, tahun, kuota_awal, terpakai)
		VALUES ($1, $2, 2026, 12, 3)
	`, pegawaiID, jenisCutiID)
	require.NoError(t, err)

	t.Run("Happy Path - Increment +5", func(t *testing.T) {
		err := repo.IncrementTerpakai(ctx, pegawaiID, jenisCutiID, 2026, 5)
		require.NoError(t, err)

		k, err := repo.FindByPegawaiJenisTahun(ctx, pegawaiID, jenisCutiID, 2026)
		require.NoError(t, err)
		require.Equal(t, 8, k.Terpakai)
	})

	t.Run("Negative Path - Record tidak ada", func(t *testing.T) {
		err := repo.IncrementTerpakai(ctx, pegawaiID, jenisCutiID, 2099, 5)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})
}

// ==========================================
// DECREMENT TERPAKAI
// ==========================================
func TestKuotaCutiRepository_DecrementTerpakai(t *testing.T) {
	repo := NewKuotaCutiRepository(testDB)
	ctx := context.Background()
	pegawaiID, jenisCutiID := setupKuotaCutiForeignKey(t)

	// Seed
	_, err := testDB.Exec(ctx, `
		INSERT INTO kuota_cuti (pegawai_id, jenis_cuti_id, tahun, kuota_awal, terpakai)
		VALUES ($1, $2, 2026, 12, 8)
	`, pegawaiID, jenisCutiID)
	require.NoError(t, err)

	t.Run("Happy Path - Decrement -3", func(t *testing.T) {
		err := repo.DecrementTerpakai(ctx, pegawaiID, jenisCutiID, 2026, 3)
		require.NoError(t, err)

		k, err := repo.FindByPegawaiJenisTahun(ctx, pegawaiID, jenisCutiID, 2026)
		require.NoError(t, err)
		require.Equal(t, 5, k.Terpakai)
	})

	t.Run("Boundary - Decrement lebih besar (GREATEST 0)", func(t *testing.T) {
		err := repo.DecrementTerpakai(ctx, pegawaiID, jenisCutiID, 2026, 100)
		require.NoError(t, err)

		k, err := repo.FindByPegawaiJenisTahun(ctx, pegawaiID, jenisCutiID, 2026)
		require.NoError(t, err)
		require.Equal(t, 0, k.Terpakai, "harus clamp ke 0")
	})

	t.Run("Negative Path - Record tidak ada", func(t *testing.T) {
		err := repo.DecrementTerpakai(ctx, pegawaiID, jenisCutiID, 2099, 5)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})
}

// ==========================================
// FIND BY PEGAWAI + TAHUN
// ==========================================
func TestKuotaCutiRepository_FindByPegawaiTahun(t *testing.T) {
	repo := NewKuotaCutiRepository(testDB)
	ctx := context.Background()
	pegawaiID, _ := setupKuotaCutiForeignKey(t) // ✅ ganti jadi _

	// Seed 2 jenis cuti (id 1 & 2)
	_, err := testDB.Exec(ctx, `
		INSERT INTO jenis_cuti (id, kode, nama, is_active)
		VALUES (2, 'SAKIT', 'Cuti Sakit', true)
		ON CONFLICT (id) DO NOTHING
	`)
	require.NoError(t, err)

	// Seed kuota: 2 jenis cuti untuk tahun 2026
	for _, jcID := range []int{1, 2} {
		_, err := testDB.Exec(ctx, `
			INSERT INTO kuota_cuti (pegawai_id, jenis_cuti_id, tahun, kuota_awal)
			VALUES ($1, $2, 2026, 12)
		`, pegawaiID, jcID)
		require.NoError(t, err)
	}

	t.Run("Happy Path - 2 jenis cuti", func(t *testing.T) {
		list, err := repo.FindByPegawaiTahun(ctx, pegawaiID, 2026)

		require.NoError(t, err)
		require.Len(t, list, 2)
		require.Equal(t, 1, list[0].JenisCutiID)
		require.Equal(t, 2, list[1].JenisCutiID)
	})

	t.Run("Edge Case - Tidak ada data", func(t *testing.T) {
		list, err := repo.FindByPegawaiTahun(ctx, pegawaiID, 2099)

		require.NoError(t, err)
		require.Empty(t, list)
	})

	t.Run("Negative Path - Pegawai tidak ada", func(t *testing.T) {
		list, err := repo.FindByPegawaiTahun(ctx, 9999, 2026)

		require.NoError(t, err)
		require.Empty(t, list)
	})
}

// ==========================================
// CONCURRENCY — INCREMENT PARALEL
// ==========================================
func TestKuotaCutiRepository_ConcurrencyIncrement(t *testing.T) {
	repo := NewKuotaCutiRepository(testDB)
	ctx := context.Background()
	pegawaiID, jenisCutiID := setupKuotaCutiForeignKey(t)

	// Seed
	_, err := testDB.Exec(ctx, `
		INSERT INTO kuota_cuti (pegawai_id, jenis_cuti_id, tahun, kuota_awal, terpakai)
		VALUES ($1, $2, 2026, 100, 0)
	`, pegawaiID, jenisCutiID)
	require.NoError(t, err)

	t.Run("Concurrency - 10 increment paralel (+1 each)", func(t *testing.T) {
		const goroutines = 10
		done := make(chan error, goroutines)

		for i := 0; i < goroutines; i++ {
			go func() {
				done <- repo.IncrementTerpakai(ctx, pegawaiID, jenisCutiID, 2026, 1)
			}()
		}

		for i := 0; i < goroutines; i++ {
			err := <-done
			require.NoError(t, err)
		}

		// Verify: terpakai = 10 (tidak ada race)
		k, err := repo.FindByPegawaiJenisTahun(ctx, pegawaiID, jenisCutiID, 2026)
		require.NoError(t, err)
		require.Equal(t, 10, k.Terpakai, "harus 10 — tidak boleh race")
	})
}

// ==========================================
// HELPER: strconv untuk suppress unused
// ==========================================
var _ = strconv.Itoa

package repository

import (
	"context"
	"strconv"
	"sync"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

// ==========================================
// HELPER
// ==========================================
func cleanRiwayatGolonganTable(t *testing.T) {
	ctx := context.Background()
	_, err := testDB.Exec(ctx, "TRUNCATE TABLE riwayat_golongan RESTART IDENTITY CASCADE")
	require.NoError(t, err, "Gagal membersihkan tabel riwayat_golongan")
}

// setupRiwayatGolonganMaster memastikan master tersedia:
// status_pegawai, 1 pegawai, jenis, eselon, jabatan, satuan_kerja, golongan.
func setupRiwayatGolonganMaster(t *testing.T) (pegawaiID, golonganID int) {
	ctx := context.Background()

	// Truncate master (CASCADE akan hapus riwayat juga)
	_, err := testDB.Exec(ctx, `
		TRUNCATE TABLE riwayat_jabatan, riwayat_golongan, pegawai RESTART IDENTITY CASCADE;
		TRUNCATE TABLE golongan RESTART IDENTITY CASCADE;
		TRUNCATE TABLE status_pegawai RESTART IDENTITY CASCADE;
	`)
	require.NoError(t, err, "Gagal truncate master")

	// Seed status_pegawai
	_, err = testDB.Exec(ctx, `
		INSERT INTO status_pegawai (id, nama_status) VALUES (1, 'Aktif')
		ON CONFLICT (id) DO NOTHING;
	`)
	require.NoError(t, err)

	// Seed golongan
	_, err = testDB.Exec(ctx, `
		INSERT INTO golongan (id, kategori, kode_ruang, nama_pangkat) VALUES
			(1, 'PNS', 'III/a', 'Penata Muda'),
			(2, 'PNS', 'III/b', 'Penata Muda Tingkat I'),
			(3, 'PNS', 'IV/a', 'Pembina')
		ON CONFLICT (id) DO NOTHING;
	`)
	require.NoError(t, err)

	// ✅ FIXED: NIP wajib diisi (NOT NULL + check_nip_format = ^[0-9]+$)
	err = testDB.QueryRow(ctx, `
		INSERT INTO pegawai (nip, status_pegawai_id, nama)
		VALUES ($1, 1, 'Pegawai Test')
		RETURNING id
	`, "199001012020019001").Scan(&pegawaiID)
	require.NoError(t, err)

	return pegawaiID, 1
}

// ==========================================
// CREATE
// ==========================================

func TestRiwayatGolonganRepository_Create(t *testing.T) {
	cleanRiwayatGolonganTable(t)
	repo := NewRiwayatGolonganRepository(testDB)
	ctx := context.Background()
	pegawaiID, golID1 := setupRiwayatGolonganMaster(t)

	t.Run("Happy Path - Berhasil menyimpan riwayat", func(t *testing.T) {
		rg := &entity.RiwayatGolongan{
			PegawaiID:   pegawaiID,
			GolonganID:  golID1,
			TMTGolongan: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			NomorSK:     "800/SK/2026",
			IsActive:    true,
		}

		err := repo.Create(ctx, rg)

		require.NoError(t, err)
		require.Greater(t, rg.ID, 0)
		require.False(t, rg.CreatedAt.IsZero())
	})

	t.Run("Negative Path - FK pegawai tidak ada (23503)", func(t *testing.T) {
		rg := &entity.RiwayatGolongan{
			PegawaiID:   99999,
			GolonganID:  golID1,
			TMTGolongan: time.Now(),
			IsActive:    true,
		}

		err := repo.Create(ctx, rg)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23503", pgErr.Code, "harus FK violation")
	})

	t.Run("Negative Path - FK golongan tidak ada (23503)", func(t *testing.T) {
		rg := &entity.RiwayatGolongan{
			PegawaiID:   pegawaiID,
			GolonganID:  99999,
			TMTGolongan: time.Now(),
			IsActive:    true,
		}

		err := repo.Create(ctx, rg)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23503", pgErr.Code)
	})

	t.Run("Boundary Value - NomorSK kosong (nullable)", func(t *testing.T) {
		rg := &entity.RiwayatGolongan{
			PegawaiID:   pegawaiID,
			GolonganID:  golID1,
			TMTGolongan: time.Now(),
			NomorSK:     "",
			IsActive:    false,
		}

		err := repo.Create(ctx, rg)
		require.NoError(t, err)
	})

	t.Run("Boundary Value - NomorSK 300 karakter (over max)", func(t *testing.T) {
		longSK := make([]byte, 300)
		for i := range longSK {
			longSK[i] = 'A'
		}
		rg := &entity.RiwayatGolongan{
			PegawaiID:   pegawaiID,
			GolonganID:  golID1,
			TMTGolongan: time.Now(),
			NomorSK:     string(longSK),
			IsActive:    false,
		}

		err := repo.Create(ctx, rg)
		require.Error(t, err, "VARCHAR(100) harus tolak >100 karakter")
	})
}

// ==========================================
// FIND BY ID
// ==========================================

func TestRiwayatGolonganRepository_FindByID(t *testing.T) {
	cleanRiwayatGolonganTable(t)
	repo := NewRiwayatGolonganRepository(testDB)
	ctx := context.Background()
	pegawaiID, golID1 := setupRiwayatGolonganMaster(t)

	rg := &entity.RiwayatGolongan{
		PegawaiID:   pegawaiID,
		GolonganID:  golID1,
		TMTGolongan: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		NomorSK:     "800/SK/2026",
		IsActive:    true,
	}
	repo.Create(ctx, rg)

	t.Run("Happy Path - Ditemukan + join golongan", func(t *testing.T) {
		result, err := repo.FindByID(ctx, rg.ID)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, pegawaiID, result.PegawaiID)
		require.Equal(t, golID1, result.GolonganID)
		require.Equal(t, "PNS", result.GolonganKategori)
		require.Equal(t, "III/a", result.GolonganKodeRuang)
		require.Equal(t, "Penata Muda", result.GolonganPangkat)
		require.True(t, result.IsActive)
	})

	t.Run("Negative Path - Tidak ditemukan", func(t *testing.T) {
		result, err := repo.FindByID(ctx, 9999)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})

	t.Run("Boundary Value - ID nol", func(t *testing.T) {
		result, err := repo.FindByID(ctx, 0)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})

	t.Run("Boundary Value - ID negatif", func(t *testing.T) {
		result, err := repo.FindByID(ctx, -1)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})
}

// ==========================================
// FIND BY PEGAWAI ID
// ==========================================

func TestRiwayatGolonganRepository_FindByPegawaiID(t *testing.T) {
	cleanRiwayatGolonganTable(t)
	repo := NewRiwayatGolonganRepository(testDB)
	ctx := context.Background()
	pegawaiID, _ := setupRiwayatGolonganMaster(t)

	t.Run("Happy Path - Urut: aktif dulu, lalu TMT DESC", func(t *testing.T) {
		// Insert 3 riwayat
		rg1 := &entity.RiwayatGolongan{
			PegawaiID:   pegawaiID,
			GolonganID:  1,
			TMTGolongan: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
			IsActive:    false,
		}
		rg2 := &entity.RiwayatGolongan{
			PegawaiID:   pegawaiID,
			GolonganID:  2,
			TMTGolongan: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
			IsActive:    false,
		}
		rg3 := &entity.RiwayatGolongan{
			PegawaiID:   pegawaiID,
			GolonganID:  3,
			TMTGolongan: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			IsActive:    true,
		}
		repo.Create(ctx, rg1)
		repo.Create(ctx, rg2)
		repo.Create(ctx, rg3)

		results, err := repo.FindByPegawaiID(ctx, pegawaiID)

		require.NoError(t, err)
		require.Len(t, results, 3)

		// Yang aktif di depan
		require.True(t, results[0].IsActive)
		require.Equal(t, 3, results[0].GolonganID)

		// Sisanya urut TMT DESC
		require.False(t, results[1].IsActive)
		require.Equal(t, 2, results[1].GolonganID)
		require.False(t, results[2].IsActive)
		require.Equal(t, 1, results[2].GolonganID)
	})

	t.Run("Edge Case - Pegawai tanpa riwayat", func(t *testing.T) {
		cleanRiwayatGolonganTable(t)
		pegawaiID2, _ := setupRiwayatGolonganMaster(t)

		results, err := repo.FindByPegawaiID(ctx, pegawaiID2)
		require.NoError(t, err)
		require.Empty(t, results)
	})

	t.Run("Edge Case - Pegawai ID tidak ada", func(t *testing.T) {
		results, err := repo.FindByPegawaiID(ctx, 99999)
		require.NoError(t, err)
		require.Empty(t, results)
	})
}

// ==========================================
// UPDATE
// ==========================================

func TestRiwayatGolonganRepository_Update(t *testing.T) {
	cleanRiwayatGolonganTable(t)
	repo := NewRiwayatGolonganRepository(testDB)
	ctx := context.Background()
	pegawaiID, _ := setupRiwayatGolonganMaster(t)

	t.Run("Happy Path - Update berhasil", func(t *testing.T) {
		rg := &entity.RiwayatGolongan{
			PegawaiID:   pegawaiID,
			GolonganID:  1,
			TMTGolongan: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			NomorSK:     "SK-Lama",
			IsActive:    false,
		}
		repo.Create(ctx, rg)

		// Update
		rg.GolonganID = 2
		rg.NomorSK = "SK-Baru"
		rg.IsActive = true

		err := repo.Update(ctx, rg)
		require.NoError(t, err)

		// Verifikasi
		updated, _ := repo.FindByID(ctx, rg.ID)
		require.Equal(t, 2, updated.GolonganID)
		require.Equal(t, "SK-Baru", updated.NomorSK)
		require.True(t, updated.IsActive)
	})

	t.Run("Negative Path - Update ID tidak ada", func(t *testing.T) {
		fake := &entity.RiwayatGolongan{
			ID:          9999,
			PegawaiID:   pegawaiID,
			GolonganID:  1,
			TMTGolongan: time.Now(),
			IsActive:    true,
		}

		err := repo.Update(ctx, fake)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Negative Path - FK golongan tidak valid (23503)", func(t *testing.T) {
		rg := &entity.RiwayatGolongan{
			PegawaiID:   pegawaiID,
			GolonganID:  1,
			TMTGolongan: time.Now(),
			IsActive:    false,
		}
		repo.Create(ctx, rg)

		rg.GolonganID = 99999
		err := repo.Update(ctx, rg)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23503", pgErr.Code)
	})
}

// ==========================================
// DELETE
// ==========================================

func TestRiwayatGolonganRepository_Delete(t *testing.T) {
	cleanRiwayatGolonganTable(t)
	repo := NewRiwayatGolonganRepository(testDB)
	ctx := context.Background()
	pegawaiID, _ := setupRiwayatGolonganMaster(t)

	t.Run("Happy Path - Delete berhasil", func(t *testing.T) {
		rg := &entity.RiwayatGolongan{
			PegawaiID:   pegawaiID,
			GolonganID:  1,
			TMTGolongan: time.Now(),
			IsActive:    false,
		}
		repo.Create(ctx, rg)

		err := repo.Delete(ctx, rg.ID)
		require.NoError(t, err)

		result, errFind := repo.FindByID(ctx, rg.ID)
		require.Error(t, errFind)
		require.Equal(t, pgx.ErrNoRows, errFind)
		require.Nil(t, result)
	})

	t.Run("Negative Path - Delete ID tidak ada", func(t *testing.T) {
		err := repo.Delete(ctx, 9999)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Idempotency - Delete dua kali", func(t *testing.T) {
		rg := &entity.RiwayatGolongan{
			PegawaiID:   pegawaiID,
			GolonganID:  1,
			TMTGolongan: time.Now(),
			IsActive:    false,
		}
		repo.Create(ctx, rg)

		err1 := repo.Delete(ctx, rg.ID)
		require.NoError(t, err1)

		err2 := repo.Delete(ctx, rg.ID)
		require.Equal(t, pgx.ErrNoRows, err2)
	})

	t.Run("Boundary Value - Delete ID negatif", func(t *testing.T) {
		err := repo.Delete(ctx, -1)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Boundary Value - Delete ID nol", func(t *testing.T) {
		err := repo.Delete(ctx, 0)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})
}

// ==========================================
// DEACTIVATE ALL BY PEGAWAI ID
// ==========================================

func TestRiwayatGolonganRepository_DeactivateAllByPegawaiID(t *testing.T) {
	cleanRiwayatGolonganTable(t)
	repo := NewRiwayatGolonganRepository(testDB)
	ctx := context.Background()
	pegawaiID, _ := setupRiwayatGolonganMaster(t)

	t.Run("Happy Path - Semua riwayat aktif jadi non-aktif", func(t *testing.T) {
		// Insert 3 riwayat aktif (skenario salah/kotor)
		for i := 1; i <= 3; i++ {
			rg := &entity.RiwayatGolongan{
				PegawaiID:   pegawaiID,
				GolonganID:  i,
				TMTGolongan: time.Now(),
				IsActive:    true,
			}
			repo.Create(ctx, rg)
		}

		// Deactivate semua
		err := repo.DeactivateAllByPegawaiID(ctx, pegawaiID)
		require.NoError(t, err)

		// Verifikasi
		results, _ := repo.FindByPegawaiID(ctx, pegawaiID)
		for _, rg := range results {
			require.False(t, rg.IsActive, "semua riwayat harus non-aktif")
		}
	})

	t.Run("Edge Case - Tidak ada riwayat aktif (no-op)", func(t *testing.T) {
		cleanRiwayatGolonganTable(t)
		pegawaiID2, _ := setupRiwayatGolonganMaster(t)

		err := repo.DeactivateAllByPegawaiID(ctx, pegawaiID2)
		require.NoError(t, err, "tidak boleh error kalau tidak ada riwayat")
	})

	t.Run("Edge Case - Pegawai ID tidak ada (no-op)", func(t *testing.T) {
		err := repo.DeactivateAllByPegawaiID(ctx, 99999)
		require.NoError(t, err, "tidak boleh error kalau pegawai tidak ada")
	})

	t.Run("Idempotent - Deactivate dua kali aman", func(t *testing.T) {
		cleanRiwayatGolonganTable(t)
		pID, _ := setupRiwayatGolonganMaster(t)

		rg := &entity.RiwayatGolongan{
			PegawaiID:   pID,
			GolonganID:  1,
			TMTGolongan: time.Now(),
			IsActive:    true,
		}
		repo.Create(ctx, rg)

		err1 := repo.DeactivateAllByPegawaiID(ctx, pID)
		require.NoError(t, err1)

		err2 := repo.DeactivateAllByPegawaiID(ctx, pID)
		require.NoError(t, err2, "deactivate kedua harus tetap sukses")
	})
}

// ==========================================
// SINGLE ACTIVE LOGIC
// ==========================================

func TestRiwayatGolonganRepository_SingleActiveLogic(t *testing.T) {
	cleanRiwayatGolonganTable(t)
	repo := NewRiwayatGolonganRepository(testDB)
	ctx := context.Background()
	pegawaiID, _ := setupRiwayatGolonganMaster(t)

	t.Run("State Transition - Naik pangkat 3x", func(t *testing.T) {
		// Riwayat 1: III/a aktif
		rg1 := &entity.RiwayatGolongan{
			PegawaiID:   pegawaiID,
			GolonganID:  1,
			TMTGolongan: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
			IsActive:    true,
		}
		repo.Create(ctx, rg1)

		// Riwayat 2: III/b, deactivate yang lama dulu
		repo.DeactivateAllByPegawaiID(ctx, pegawaiID)
		rg2 := &entity.RiwayatGolongan{
			PegawaiID:   pegawaiID,
			GolonganID:  2,
			TMTGolongan: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
			IsActive:    true,
		}
		repo.Create(ctx, rg2)

		// Riwayat 3: IV/a
		repo.DeactivateAllByPegawaiID(ctx, pegawaiID)
		rg3 := &entity.RiwayatGolongan{
			PegawaiID:   pegawaiID,
			GolonganID:  3,
			TMTGolongan: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			IsActive:    true,
		}
		repo.Create(ctx, rg3)

		// Verifikasi: hanya 1 yang aktif, dan itu yang terbaru
		results, _ := repo.FindByPegawaiID(ctx, pegawaiID)
		require.Len(t, results, 3)

		activeCount := 0
		for _, rg := range results {
			if rg.IsActive {
				activeCount++
				require.Equal(t, 3, rg.GolonganID, "yang aktif harus IV/a")
			}
		}
		require.Equal(t, 1, activeCount, "hanya boleh 1 riwayat aktif")
	})
}

// ==========================================
// CONCURRENCY
// ==========================================

func TestRiwayatGolonganRepository_Concurrency(t *testing.T) {
	cleanRiwayatGolonganTable(t)
	repo := NewRiwayatGolonganRepository(testDB)
	ctx := context.Background()
	pegawaiID, _ := setupRiwayatGolonganMaster(t)

	t.Run("Concurrency - Insert 10 riwayat paralel", func(t *testing.T) {
		const goroutines = 10
		var wg sync.WaitGroup
		errs := make([]error, goroutines)

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				rg := &entity.RiwayatGolongan{
					PegawaiID:   pegawaiID,
					GolonganID:  1,
					TMTGolongan: time.Date(2020+idx, 1, 1, 0, 0, 0, 0, time.UTC),
					NomorSK:     "SK-" + strconv.Itoa(idx),
					IsActive:    false,
				}
				errs[idx] = repo.Create(ctx, rg)
			}(i)
		}
		wg.Wait()

		for i, err := range errs {
			require.NoError(t, err, "goroutine %d gagal", i)
		}

		results, _ := repo.FindByPegawaiID(ctx, pegawaiID)
		require.Len(t, results, goroutines)
	})

	t.Run("Concurrency - Deactivate & Create bersamaan", func(t *testing.T) {
		cleanRiwayatGolonganTable(t)
		pID, _ := setupRiwayatGolonganMaster(t)

		// Seed 1 riwayat aktif
		rg := &entity.RiwayatGolongan{
			PegawaiID:   pID,
			GolonganID:  1,
			TMTGolongan: time.Now(),
			IsActive:    true,
		}
		repo.Create(ctx, rg)

		var wg sync.WaitGroup
		wg.Add(2)

		go func() {
			defer wg.Done()
			repo.DeactivateAllByPegawaiID(ctx, pID)
		}()

		go func() {
			defer wg.Done()
			newRG := &entity.RiwayatGolongan{
				PegawaiID:   pID,
				GolonganID:  2,
				TMTGolongan: time.Now(),
				IsActive:    true,
			}
			repo.Create(ctx, newRG)
		}()

		wg.Wait()

		// Verifikasi: tidak boleh ada crash, hasil bisa bervariasi
		results, err := repo.FindByPegawaiID(ctx, pID)
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(results), 2)
	})
}

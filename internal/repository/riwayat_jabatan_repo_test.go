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
func cleanRiwayatJabatanTable(t *testing.T) {
	ctx := context.Background()
	_, err := testDB.Exec(ctx, "TRUNCATE TABLE riwayat_jabatan RESTART IDENTITY CASCADE")
	require.NoError(t, err, "Gagal membersihkan tabel riwayat_jabatan")
}

// setupRiwayatJabatanMaster memastikan master tersedia:
// status_pegawai, 1 pegawai, jenis, eselon, jabatan, satuan_kerja.
// Return: pegawaiID, jabatanID, satkerID1, satkerID2.
func setupRiwayatJabatanMaster(t *testing.T) (pegawaiID, jabatanID, satkerID1, satkerID2 int) {
	ctx := context.Background()

	// Truncate master
	_, err := testDB.Exec(ctx, `
		TRUNCATE TABLE riwayat_jabatan, riwayat_golongan, pegawai RESTART IDENTITY CASCADE;
		TRUNCATE TABLE jabatan RESTART IDENTITY CASCADE;
		TRUNCATE TABLE jenis RESTART IDENTITY CASCADE;
		TRUNCATE TABLE eselon RESTART IDENTITY CASCADE;
		TRUNCATE TABLE satuan_kerja RESTART IDENTITY CASCADE;
		TRUNCATE TABLE status_pegawai RESTART IDENTITY CASCADE;
	`)
	require.NoError(t, err, "Gagal truncate master")

	// Seed status_pegawai
	_, err = testDB.Exec(ctx, `
		INSERT INTO status_pegawai (id, nama_status) VALUES (1, 'Aktif');
		INSERT INTO jenis (id, nama_jenis) VALUES (1, 'Struktural');
		INSERT INTO eselon (id, nama_eselon) VALUES (1, 'JPT Pratama');
		INSERT INTO jabatan (id, nama_jabatan, jenis_id, eselon_id) VALUES
			(1, 'Kepala Dinas', 1, 1),
			(2, 'Sekretaris', 1, 1);
		INSERT INTO satuan_kerja (id, nama_satuan_kerja) VALUES
			(1, 'Dinas Pendidikan'),
			(2, 'Dinas Kesehatan');
	`)
	require.NoError(t, err)

	// Seed pegawai
	err = testDB.QueryRow(ctx, `
		INSERT INTO pegawai (status_pegawai_id, nama)
		VALUES (1, 'Pegawai Test')
		RETURNING id
	`).Scan(&pegawaiID)
	require.NoError(t, err)

	return pegawaiID, 1, 1, 2
}

// ==========================================
// CREATE
// ==========================================

func TestRiwayatJabatanRepository_Create(t *testing.T) {
	cleanRiwayatJabatanTable(t)
	repo := NewRiwayatJabatanRepository(testDB)
	ctx := context.Background()
	pegawaiID, jabID, satkerID1, _ := setupRiwayatJabatanMaster(t)

	t.Run("Happy Path - Berhasil menyimpan riwayat", func(t *testing.T) {
		rj := &entity.RiwayatJabatan{
			PegawaiID:     pegawaiID,
			JabatanID:     jabID,
			SatuanKerjaID: satkerID1,
			TMTJabatan:    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			NomorSK:       "800/SK/2026",
			IsActive:      true,
		}

		err := repo.Create(ctx, rj)

		require.NoError(t, err)
		require.Greater(t, rj.ID, 0)
		require.False(t, rj.CreatedAt.IsZero())
	})

	t.Run("Negative Path - FK pegawai tidak ada (23503)", func(t *testing.T) {
		rj := &entity.RiwayatJabatan{
			PegawaiID:     99999,
			JabatanID:     jabID,
			SatuanKerjaID: satkerID1,
			TMTJabatan:    time.Now(),
			IsActive:      true,
		}

		err := repo.Create(ctx, rj)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23503", pgErr.Code, "harus FK violation")
	})

	t.Run("Negative Path - FK jabatan tidak ada (23503)", func(t *testing.T) {
		rj := &entity.RiwayatJabatan{
			PegawaiID:     pegawaiID,
			JabatanID:     99999,
			SatuanKerjaID: satkerID1,
			TMTJabatan:    time.Now(),
			IsActive:      true,
		}

		err := repo.Create(ctx, rj)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23503", pgErr.Code)
	})

	t.Run("Negative Path - FK satuan_kerja tidak ada (23503)", func(t *testing.T) {
		rj := &entity.RiwayatJabatan{
			PegawaiID:     pegawaiID,
			JabatanID:     jabID,
			SatuanKerjaID: 99999,
			TMTJabatan:    time.Now(),
			IsActive:      true,
		}

		err := repo.Create(ctx, rj)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23503", pgErr.Code)
	})

	t.Run("Boundary Value - NomorSK kosong (nullable)", func(t *testing.T) {
		rj := &entity.RiwayatJabatan{
			PegawaiID:     pegawaiID,
			JabatanID:     jabID,
			SatuanKerjaID: satkerID1,
			TMTJabatan:    time.Now(),
			NomorSK:       "",
			IsActive:      false,
		}

		err := repo.Create(ctx, rj)
		require.NoError(t, err)
	})
}

// ==========================================
// FIND BY ID
// ==========================================

func TestRiwayatJabatanRepository_FindByID(t *testing.T) {
	cleanRiwayatJabatanTable(t)
	repo := NewRiwayatJabatanRepository(testDB)
	ctx := context.Background()
	pegawaiID, jabID, satkerID1, _ := setupRiwayatJabatanMaster(t)

	rj := &entity.RiwayatJabatan{
		PegawaiID:     pegawaiID,
		JabatanID:     jabID,
		SatuanKerjaID: satkerID1,
		TMTJabatan:    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		NomorSK:       "800/SK/2026",
		IsActive:      true,
	}
	repo.Create(ctx, rj)

	t.Run("Happy Path - Ditemukan + join jabatan & satker", func(t *testing.T) {
		result, err := repo.FindByID(ctx, rj.ID)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, pegawaiID, result.PegawaiID)
		require.Equal(t, jabID, result.JabatanID)
		require.Equal(t, satkerID1, result.SatuanKerjaID)
		require.Equal(t, "Kepala Dinas", result.JabatanNama)
		require.Equal(t, "Dinas Pendidikan", result.SatuanKerjaNama)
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

func TestRiwayatJabatanRepository_FindByPegawaiID(t *testing.T) {
	cleanRiwayatJabatanTable(t)
	repo := NewRiwayatJabatanRepository(testDB)
	ctx := context.Background()
	pegawaiID, jabID, satkerID1, satkerID2 := setupRiwayatJabatanMaster(t)

	t.Run("Happy Path - Urut: aktif dulu, lalu TMT DESC", func(t *testing.T) {
		// Insert 3 riwayat
		rj1 := &entity.RiwayatJabatan{
			PegawaiID:     pegawaiID,
			JabatanID:     jabID,
			SatuanKerjaID: satkerID1,
			TMTJabatan:    time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
			IsActive:      false,
		}
		rj2 := &entity.RiwayatJabatan{
			PegawaiID:     pegawaiID,
			JabatanID:     jabID,
			SatuanKerjaID: satkerID2,
			TMTJabatan:    time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
			IsActive:      false,
		}
		rj3 := &entity.RiwayatJabatan{
			PegawaiID:     pegawaiID,
			JabatanID:     jabID,
			SatuanKerjaID: satkerID1,
			TMTJabatan:    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			IsActive:      true,
		}
		repo.Create(ctx, rj1)
		repo.Create(ctx, rj2)
		repo.Create(ctx, rj3)

		results, err := repo.FindByPegawaiID(ctx, pegawaiID)

		require.NoError(t, err)
		require.Len(t, results, 3)

		// Yang aktif di depan
		require.True(t, results[0].IsActive)
		require.Equal(t, satkerID1, results[0].SatuanKerjaID)

		// Sisanya urut TMT DESC
		require.False(t, results[1].IsActive)
		require.Equal(t, satkerID2, results[1].SatuanKerjaID)
		require.False(t, results[2].IsActive)
	})

	t.Run("Edge Case - Pegawai tanpa riwayat", func(t *testing.T) {
		cleanRiwayatJabatanTable(t)
		pegawaiID2, _, _, _ := setupRiwayatJabatanMaster(t)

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

func TestRiwayatJabatanRepository_Update(t *testing.T) {
	cleanRiwayatJabatanTable(t)
	repo := NewRiwayatJabatanRepository(testDB)
	ctx := context.Background()
	pegawaiID, jabID, satkerID1, satkerID2 := setupRiwayatJabatanMaster(t)

	t.Run("Happy Path - Update berhasil", func(t *testing.T) {
		rj := &entity.RiwayatJabatan{
			PegawaiID:     pegawaiID,
			JabatanID:     jabID,
			SatuanKerjaID: satkerID1,
			TMTJabatan:    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			NomorSK:       "SK-Lama",
			IsActive:      false,
		}
		repo.Create(ctx, rj)

		// Update: pindah satker & aktifkan
		rj.SatuanKerjaID = satkerID2
		rj.NomorSK = "SK-Baru"
		rj.IsActive = true

		err := repo.Update(ctx, rj)
		require.NoError(t, err)

		// Verifikasi
		updated, _ := repo.FindByID(ctx, rj.ID)
		require.Equal(t, satkerID2, updated.SatuanKerjaID)
		require.Equal(t, "SK-Baru", updated.NomorSK)
		require.True(t, updated.IsActive)
		require.Equal(t, "Dinas Kesehatan", updated.SatuanKerjaNama)
	})

	t.Run("Negative Path - Update ID tidak ada", func(t *testing.T) {
		fake := &entity.RiwayatJabatan{
			ID:            9999,
			PegawaiID:     pegawaiID,
			JabatanID:     jabID,
			SatuanKerjaID: satkerID1,
			TMTJabatan:    time.Now(),
			IsActive:      true,
		}

		err := repo.Update(ctx, fake)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Negative Path - FK jabatan tidak valid (23503)", func(t *testing.T) {
		rj := &entity.RiwayatJabatan{
			PegawaiID:     pegawaiID,
			JabatanID:     jabID,
			SatuanKerjaID: satkerID1,
			TMTJabatan:    time.Now(),
			IsActive:      false,
		}
		repo.Create(ctx, rj)

		rj.JabatanID = 99999
		err := repo.Update(ctx, rj)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23503", pgErr.Code)
	})

	t.Run("Negative Path - FK satuan_kerja tidak valid (23503)", func(t *testing.T) {
		rj := &entity.RiwayatJabatan{
			PegawaiID:     pegawaiID,
			JabatanID:     jabID,
			SatuanKerjaID: satkerID1,
			TMTJabatan:    time.Now(),
			IsActive:      false,
		}
		repo.Create(ctx, rj)

		rj.SatuanKerjaID = 99999
		err := repo.Update(ctx, rj)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23503", pgErr.Code)
	})
}

// ==========================================
// DELETE
// ==========================================

func TestRiwayatJabatanRepository_Delete(t *testing.T) {
	cleanRiwayatJabatanTable(t)
	repo := NewRiwayatJabatanRepository(testDB)
	ctx := context.Background()
	pegawaiID, jabID, satkerID1, _ := setupRiwayatJabatanMaster(t)

	t.Run("Happy Path - Delete berhasil", func(t *testing.T) {
		rj := &entity.RiwayatJabatan{
			PegawaiID:     pegawaiID,
			JabatanID:     jabID,
			SatuanKerjaID: satkerID1,
			TMTJabatan:    time.Now(),
			IsActive:      false,
		}
		repo.Create(ctx, rj)

		err := repo.Delete(ctx, rj.ID)
		require.NoError(t, err)

		result, errFind := repo.FindByID(ctx, rj.ID)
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
		rj := &entity.RiwayatJabatan{
			PegawaiID:     pegawaiID,
			JabatanID:     jabID,
			SatuanKerjaID: satkerID1,
			TMTJabatan:    time.Now(),
			IsActive:      false,
		}
		repo.Create(ctx, rj)

		err1 := repo.Delete(ctx, rj.ID)
		require.NoError(t, err1)

		err2 := repo.Delete(ctx, rj.ID)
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

func TestRiwayatJabatanRepository_DeactivateAllByPegawaiID(t *testing.T) {
	cleanRiwayatJabatanTable(t)
	repo := NewRiwayatJabatanRepository(testDB)
	ctx := context.Background()
	pegawaiID, jabID, satkerID1, satkerID2 := setupRiwayatJabatanMaster(t)

	t.Run("Happy Path - Semua riwayat aktif jadi non-aktif", func(t *testing.T) {
		// Insert 3 riwayat aktif (skenario kotor)
		for i, skID := range []int{satkerID1, satkerID2, satkerID1} {
			rj := &entity.RiwayatJabatan{
				PegawaiID:     pegawaiID,
				JabatanID:     jabID,
				SatuanKerjaID: skID,
				TMTJabatan:    time.Now(),
				NomorSK:       "SK-" + strconv.Itoa(i),
				IsActive:      true,
			}
			repo.Create(ctx, rj)
		}

		// Deactivate semua
		err := repo.DeactivateAllByPegawaiID(ctx, pegawaiID)
		require.NoError(t, err)

		// Verifikasi
		results, _ := repo.FindByPegawaiID(ctx, pegawaiID)
		for _, rj := range results {
			require.False(t, rj.IsActive, "semua riwayat harus non-aktif")
		}
	})

	t.Run("Edge Case - Tidak ada riwayat aktif (no-op)", func(t *testing.T) {
		cleanRiwayatJabatanTable(t)
		pegawaiID2, _, _, _ := setupRiwayatJabatanMaster(t)

		err := repo.DeactivateAllByPegawaiID(ctx, pegawaiID2)
		require.NoError(t, err, "tidak boleh error kalau tidak ada riwayat")
	})

	t.Run("Edge Case - Pegawai ID tidak ada (no-op)", func(t *testing.T) {
		err := repo.DeactivateAllByPegawaiID(ctx, 99999)
		require.NoError(t, err, "tidak boleh error kalau pegawai tidak ada")
	})

	t.Run("Idempotent - Deactivate dua kali aman", func(t *testing.T) {
		cleanRiwayatJabatanTable(t)
		pID, jID, sID, _ := setupRiwayatJabatanMaster(t)

		rj := &entity.RiwayatJabatan{
			PegawaiID:     pID,
			JabatanID:     jID,
			SatuanKerjaID: sID,
			TMTJabatan:    time.Now(),
			IsActive:      true,
		}
		repo.Create(ctx, rj)

		err1 := repo.DeactivateAllByPegawaiID(ctx, pID)
		require.NoError(t, err1)

		err2 := repo.DeactivateAllByPegawaiID(ctx, pID)
		require.NoError(t, err2, "deactivate kedua harus tetap sukses")
	})
}

// ==========================================
// SINGLE ACTIVE LOGIC
// ==========================================

func TestRiwayatJabatanRepository_SingleActiveLogic(t *testing.T) {
	cleanRiwayatJabatanTable(t)
	repo := NewRiwayatJabatanRepository(testDB)
	ctx := context.Background()
	pegawaiID, jabID, satkerID1, satkerID2 := setupRiwayatJabatanMaster(t)

	t.Run("State Transition - Mutasi jabatan 3x", func(t *testing.T) {
		// Riwayat 1: Staf di Dinas Pendidikan
		rj1 := &entity.RiwayatJabatan{
			PegawaiID:     pegawaiID,
			JabatanID:     jabID,
			SatuanKerjaID: satkerID1,
			TMTJabatan:    time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
			IsActive:      true,
		}
		repo.Create(ctx, rj1)

		// Riwayat 2: Pindah ke Dinas Kesehatan
		repo.DeactivateAllByPegawaiID(ctx, pegawaiID)
		rj2 := &entity.RiwayatJabatan{
			PegawaiID:     pegawaiID,
			JabatanID:     jabID,
			SatuanKerjaID: satkerID2,
			TMTJabatan:    time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
			IsActive:      true,
		}
		repo.Create(ctx, rj2)

		// Riwayat 3: Kembali ke Dinas Pendidikan
		repo.DeactivateAllByPegawaiID(ctx, pegawaiID)
		rj3 := &entity.RiwayatJabatan{
			PegawaiID:     pegawaiID,
			JabatanID:     jabID,
			SatuanKerjaID: satkerID1,
			TMTJabatan:    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			IsActive:      true,
		}
		repo.Create(ctx, rj3)

		// Verifikasi: hanya 1 yang aktif
		results, _ := repo.FindByPegawaiID(ctx, pegawaiID)
		require.Len(t, results, 3)

		activeCount := 0
		for _, rj := range results {
			if rj.IsActive {
				activeCount++
				require.Equal(t, satkerID1, rj.SatuanKerjaID)
				require.Equal(t, 2026, rj.TMTJabatan.Year(), "yang aktif harus yang terbaru")
			}
		}
		require.Equal(t, 1, activeCount, "hanya boleh 1 riwayat aktif")
	})
}

// ==========================================
// CONCURRENCY
// ==========================================

func TestRiwayatJabatanRepository_Concurrency(t *testing.T) {
	cleanRiwayatJabatanTable(t)
	repo := NewRiwayatJabatanRepository(testDB)
	ctx := context.Background()
	pegawaiID, jabID, satkerID1, _ := setupRiwayatJabatanMaster(t)

	t.Run("Concurrency - Insert 10 riwayat paralel", func(t *testing.T) {
		const goroutines = 10
		var wg sync.WaitGroup
		errs := make([]error, goroutines)

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				rj := &entity.RiwayatJabatan{
					PegawaiID:     pegawaiID,
					JabatanID:     jabID,
					SatuanKerjaID: satkerID1,
					TMTJabatan:    time.Date(2020+idx, 1, 1, 0, 0, 0, 0, time.UTC),
					NomorSK:       "SK-" + strconv.Itoa(idx),
					IsActive:      false,
				}
				errs[idx] = repo.Create(ctx, rj)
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
		cleanRiwayatJabatanTable(t)
		pID, jID, sID, _ := setupRiwayatJabatanMaster(t)

		// Seed 1 riwayat aktif
		rj := &entity.RiwayatJabatan{
			PegawaiID:     pID,
			JabatanID:     jID,
			SatuanKerjaID: sID,
			TMTJabatan:    time.Now(),
			IsActive:      true,
		}
		repo.Create(ctx, rj)

		var wg sync.WaitGroup
		wg.Add(2)

		go func() {
			defer wg.Done()
			repo.DeactivateAllByPegawaiID(ctx, pID)
		}()

		go func() {
			defer wg.Done()
			newRJ := &entity.RiwayatJabatan{
				PegawaiID:     pID,
				JabatanID:     jID,
				SatuanKerjaID: sID,
				TMTJabatan:    time.Now(),
				IsActive:      true,
			}
			repo.Create(ctx, newRJ)
		}()

		wg.Wait()

		// Verifikasi: tidak crash, hasil bervariasi
		results, err := repo.FindByPegawaiID(ctx, pID)
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(results), 2)
	})
}

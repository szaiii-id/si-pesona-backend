package repository

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"testing"

	"si-pesona-backend/internal/entity" // Sesuaikan dengan module Anda

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

// cleanEselonTable adalah fungsi utilitas untuk memastikan tabel eselon selalu kosong
// sebelum sebuah test dijalankan. Ini menjamin "Test Isolation".
func cleanEselonTable(t *testing.T) {
	_, err := testDB.Exec(context.Background(), "TRUNCATE TABLE eselon RESTART IDENTITY CASCADE")
	require.NoError(t, err, "Gagal membersihkan tabel eselon")
}

// ==========================================
// CREATE
// ==========================================

func TestEselonRepository_Create(t *testing.T) {
	cleanEselonTable(t)
	repo := NewEselonRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Berhasil menyimpan data", func(t *testing.T) {
		eselon := &entity.Eselon{
			NamaEselon: "Eselon I.a",
		}

		err := repo.Create(ctx, eselon)

		// Memastikan tidak ada error saat insert
		require.NoError(t, err)
		// Memastikan ID terisi dari RETURNING id PostgreSQL
		require.Greater(t, eselon.ID, 0)
	})

	t.Run("Negative Path - Error duplikat data (Unique Constraint)", func(t *testing.T) {
		// Insert data pertama
		eselon1 := &entity.Eselon{NamaEselon: "Eselon II.a"}
		err1 := repo.Create(ctx, eselon1)
		require.NoError(t, err1)

		// Insert data kedua dengan nama yang sama persis
		eselon2 := &entity.Eselon{NamaEselon: "Eselon II.a"}
		err2 := repo.Create(ctx, eselon2)

		// Harus menghasilkan error dari PostgreSQL (Duplikat)
		require.Error(t, err2)
	})

	t.Run("Boundary Value - Nama eselon sangat panjang (300 karakter)", func(t *testing.T) {
		longName := strings.Repeat("A", 300)
		eselon := &entity.Eselon{NamaEselon: longName}

		err := repo.Create(ctx, eselon)

		// Assertion ini tergantung skema DB Anda.
		// - Kalau kolom VARCHAR(255) → harus error.
		// - Kalau kolom TEXT → harus sukses.
		// Sesuaikan dengan skema migrasi Anda.
		require.Error(t, err) // asumsi VARCHAR(255)
	})

	t.Run("Boundary Value - Nama eselon kosong (string empty)", func(t *testing.T) {
		eselon := &entity.Eselon{NamaEselon: ""}

		err := repo.Create(ctx, eselon)

		// Assertion ini tergantung skema DB Anda.
		// - Kalau kolom NOT NULL + CHECK (nama <> '') → harus error.
		// - Kalau kolom hanya NOT NULL → harus sukses.
		// Sesuaikan dengan skema migrasi Anda.
		// Contoh di bawah: asumsi ada CHECK constraint.
		// require.Error(t, err)

		// Kalau skema Anda tidak punya CHECK, ubah jadi:
		require.NoError(t, err)
	})

	t.Run("Equivalence - Nama dengan karakter unicode", func(t *testing.T) {
		eselon := &entity.Eselon{NamaEselon: "Eselon 日本語"}
		err := repo.Create(ctx, eselon)
		require.NoError(t, err)
		require.Equal(t, "Eselon 日本語", eselon.NamaEselon)
	})

	t.Run("Equivalence - Nama dengan simbol", func(t *testing.T) {
		eselon := &entity.Eselon{NamaEselon: "Eselon @#$%"}
		err := repo.Create(ctx, eselon)
		require.NoError(t, err)
	})

	t.Run("Equivalence - Nama dengan leading/trailing space", func(t *testing.T) {
		eselon := &entity.Eselon{NamaEselon: "  Eselon Spasi  "}
		err := repo.Create(ctx, eselon)
		require.NoError(t, err)
		// Repository tidak trim; trim dilakukan di service.
		require.Equal(t, "  Eselon Spasi  ", eselon.NamaEselon)
	})
}

// ==========================================
// FIND BY ID
// ==========================================

func TestEselonRepository_FindByID(t *testing.T) {
	cleanEselonTable(t)
	repo := NewEselonRepository(testDB)
	ctx := context.Background()

	// Setup data awal
	eselon := &entity.Eselon{NamaEselon: "Eselon III.a"}
	repo.Create(ctx, eselon)

	t.Run("Happy Path - Data ditemukan", func(t *testing.T) {
		result, err := repo.FindByID(ctx, eselon.ID)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, eselon.NamaEselon, result.NamaEselon)
	})

	t.Run("Negative Path - Data tidak ditemukan (Error Handling)", func(t *testing.T) {
		// Menggunakan ID sembarang yang belum pernah di-insert
		result, err := repo.FindByID(ctx, 9999)

		require.Error(t, err)
		// Memastikan error yang dikembalikan benar-benar pgx.ErrNoRows
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})

	t.Run("Boundary Value - ID negatif", func(t *testing.T) {
		result, err := repo.FindByID(ctx, -1)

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
}

// ==========================================
// FIND ALL
// ==========================================

func TestEselonRepository_FindAll(t *testing.T) {
	cleanEselonTable(t)
	repo := NewEselonRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Mengembalikan list berurutan berdasarkan ID (ASC)", func(t *testing.T) {
		// Insert 2 data
		repo.Create(ctx, &entity.Eselon{NamaEselon: "Eselon I"})
		repo.Create(ctx, &entity.Eselon{NamaEselon: "Eselon II"})

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Len(t, results, 2)

		// Memastikan hasil terurut berdasarkan ID (karena kuerinya ORDER BY id ASC)
		require.Equal(t, "Eselon I", results[0].NamaEselon)
		require.Equal(t, "Eselon II", results[1].NamaEselon)
	})

	t.Run("Edge Case - Database kosong, return nil/empty", func(t *testing.T) {
		cleanEselonTable(t)

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Empty(t, results)
	})

	t.Run("Edge Case - Banyak data (1000 row)", func(t *testing.T) {
		cleanEselonTable(t)

		// Setiap iterasi menggunakan nama yang UNIK untuk menghindari
		// pelanggaran UNIQUE constraint pada kolom nama_eselon.
		for i := 0; i < 1000; i++ {
			err := repo.Create(ctx, &entity.Eselon{
				NamaEselon: "Eselon Bulk " + strconv.Itoa(i),
			})
			require.NoError(t, err)
		}

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Len(t, results, 1000)

		// Verifikasi urutan ASC
		for i := 1; i < len(results); i++ {
			require.Less(t, results[i-1].ID, results[i].ID)
		}
	})
}

// ==========================================
// UPDATE
// ==========================================

func TestEselonRepository_Update(t *testing.T) {
	cleanEselonTable(t)
	repo := NewEselonRepository(testDB)
	ctx := context.Background()

	// Setup data awal
	eselon := &entity.Eselon{NamaEselon: "Eselon IV.a"}
	repo.Create(ctx, eselon)

	t.Run("Happy Path - State Transition Update Berhasil", func(t *testing.T) {
		eselon.NamaEselon = "Eselon III.b"
		err := repo.Update(ctx, eselon)
		require.NoError(t, err)

		// Verifikasi Data Integrity: Tarik ulang dari DB untuk memastikan benar-benar berubah
		updatedEselon, _ := repo.FindByID(ctx, eselon.ID)
		require.Equal(t, "Eselon III.b", updatedEselon.NamaEselon)
	})

	t.Run("Negative Path - Update ID yang tidak ada", func(t *testing.T) {
		fakeEselon := &entity.Eselon{ID: 9999, NamaEselon: "Fiktif"}
		err := repo.Update(ctx, fakeEselon)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Boundary Value - Update ke nama yang sudah dipakai (Unique Constraint)", func(t *testing.T) {
		cleanEselonTable(t)

		// Insert 2 data
		e1 := &entity.Eselon{NamaEselon: "Eselon A"}
		e2 := &entity.Eselon{NamaEselon: "Eselon B"}
		repo.Create(ctx, e1)
		repo.Create(ctx, e2)

		// Update e2 → nama yang sama dengan e1
		e2.NamaEselon = "Eselon A"
		err := repo.Update(ctx, e2)

		require.Error(t, err) // unique constraint
	})
}

// ==========================================
// DELETE
// ==========================================

func TestEselonRepository_Delete(t *testing.T) {
	cleanEselonTable(t)
	repo := NewEselonRepository(testDB)
	ctx := context.Background()

	eselon := &entity.Eselon{NamaEselon: "Eselon IV.b"}
	repo.Create(ctx, eselon)

	t.Run("Happy Path - Data berhasil dihapus", func(t *testing.T) {
		err := repo.Delete(ctx, eselon.ID)
		require.NoError(t, err)

		// Verifikasi Data Integrity: Tarik ulang, pastikan sudah hilang (ErrNoRows)
		result, errFind := repo.FindByID(ctx, eselon.ID)
		require.Error(t, errFind)
		require.Equal(t, pgx.ErrNoRows, errFind)
		require.Nil(t, result)
	})

	t.Run("Negative Path - Hapus ID yang tidak ada", func(t *testing.T) {
		err := repo.Delete(ctx, 9999)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Idempotency - Delete dua kali", func(t *testing.T) {
		cleanEselonTable(t)

		eselonIdem := &entity.Eselon{NamaEselon: "Eselon Idempotent"}
		repo.Create(ctx, eselonIdem)

		// Delete pertama: sukses
		err1 := repo.Delete(ctx, eselonIdem.ID)
		require.NoError(t, err1)

		// Delete kedua: ErrNoRows (karena sudah tidak ada)
		err2 := repo.Delete(ctx, eselonIdem.ID)
		require.Equal(t, pgx.ErrNoRows, err2)
	})

	t.Run("Boundary Value - Hapus ID negatif", func(t *testing.T) {
		err := repo.Delete(ctx, -1)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Boundary Value - Hapus ID nol", func(t *testing.T) {
		err := repo.Delete(ctx, 0)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})
}

// ==========================================
// CONCURRENCY / RACE CONDITION
// ==========================================

func TestEselonRepository_Concurrency(t *testing.T) {
	cleanEselonTable(t)
	repo := NewEselonRepository(testDB)
	ctx := context.Background()

	t.Run("Concurrency - Dua goroutine insert nama sama", func(t *testing.T) {
		cleanEselonTable(t)

		const goroutines = 5
		var wg sync.WaitGroup
		errs := make([]error, goroutines)

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				eselon := &entity.Eselon{NamaEselon: "Eselon Race"}
				errs[idx] = repo.Create(ctx, eselon)
			}(i)
		}
		wg.Wait()

		// Hitung sukses vs gagal
		successCount := 0
		for _, err := range errs {
			if err == nil {
				successCount++
			}
		}

		// Hanya 1 yang boleh sukses, sisanya harus error unique constraint
		require.Equal(t, 1, successCount, "hanya 1 goroutine yang boleh sukses insert")
	})

	t.Run("Concurrency - Delete & FindByID bersamaan", func(t *testing.T) {
		cleanEselonTable(t)

		eselon := &entity.Eselon{NamaEselon: "Eselon Concurrent"}
		repo.Create(ctx, eselon)

		var wg sync.WaitGroup
		wg.Add(2)

		var deleteErr error
		var findErr error

		go func() {
			defer wg.Done()
			deleteErr = repo.Delete(ctx, eselon.ID)
		}()

		go func() {
			defer wg.Done()
			_, findErr = repo.FindByID(ctx, eselon.ID)
		}()

		wg.Wait()

		// Delete harus sukses
		require.NoError(t, deleteErr)
		// FindByID bisa sukses (kalau keburu baca) atau ErrNoRows (kalau keburu delete) — keduanya valid
		if findErr != nil {
			require.Equal(t, pgx.ErrNoRows, findErr)
		}
	})
}

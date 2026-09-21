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

// cleanJenisTable adalah fungsi utilitas untuk memastikan tabel jenis selalu kosong
// sebelum sebuah test dijalankan. Ini menjamin "Test Isolation".
func cleanJenisTable(t *testing.T) {
	_, err := testDB.Exec(context.Background(), "TRUNCATE TABLE jenis RESTART IDENTITY CASCADE")
	require.NoError(t, err, "Gagal membersihkan tabel jenis")
}

// ==========================================
// CREATE
// ==========================================

func TestJenisRepository_Create(t *testing.T) {
	cleanJenisTable(t)
	repo := NewJenisRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Berhasil menyimpan data", func(t *testing.T) {
		jenis := &entity.Jenis{
			NamaJenis: "Struktural",
		}

		err := repo.Create(ctx, jenis)

		// Memastikan tidak ada error saat insert
		require.NoError(t, err)
		// Memastikan ID terisi dari RETURNING id PostgreSQL
		require.Greater(t, jenis.ID, 0)
	})

	t.Run("Negative Path - Error duplikat data (Unique Constraint)", func(t *testing.T) {
		// Insert data pertama
		jenis1 := &entity.Jenis{NamaJenis: "JFT"}
		err1 := repo.Create(ctx, jenis1)
		require.NoError(t, err1)

		// Insert data kedua dengan nama yang sama persis
		jenis2 := &entity.Jenis{NamaJenis: "JFT"}
		err2 := repo.Create(ctx, jenis2)

		// Harus menghasilkan error dari PostgreSQL (Duplikat)
		require.Error(t, err2)
	})

	t.Run("Boundary Value - Nama jenis sangat panjang (300 karakter)", func(t *testing.T) {
		longName := strings.Repeat("A", 300)
		jenis := &entity.Jenis{NamaJenis: longName}

		err := repo.Create(ctx, jenis)

		// Assertion ini tergantung skema DB Anda.
		// - Kalau kolom VARCHAR(255) → harus error.
		// - Kalau kolom TEXT → harus sukses.
		// Sesuaikan dengan skema migrasi Anda.
		require.Error(t, err) // asumsi VARCHAR(255)
	})

	t.Run("Boundary Value - Nama jenis kosong (string empty)", func(t *testing.T) {
		jenis := &entity.Jenis{NamaJenis: ""}

		err := repo.Create(ctx, jenis)

		// Assertion ini tergantung skema DB Anda.
		// - Kalau kolom NOT NULL + CHECK (nama <> '') → harus error.
		// - Kalau kolom hanya NOT NULL → harus sukses.
		// Sesuaikan dengan skema migrasi Anda.
		require.NoError(t, err)
	})

	t.Run("Equivalence - Nama dengan karakter unicode", func(t *testing.T) {
		jenis := &entity.Jenis{NamaJenis: "Jenis 日本語"}
		err := repo.Create(ctx, jenis)
		require.NoError(t, err)
		require.Equal(t, "Jenis 日本語", jenis.NamaJenis)
	})

	t.Run("Equivalence - Nama dengan simbol", func(t *testing.T) {
		jenis := &entity.Jenis{NamaJenis: "Jenis @#$%"}
		err := repo.Create(ctx, jenis)
		require.NoError(t, err)
	})

	t.Run("Equivalence - Nama dengan leading/trailing space", func(t *testing.T) {
		jenis := &entity.Jenis{NamaJenis: "  Jenis Spasi  "}
		err := repo.Create(ctx, jenis)
		require.NoError(t, err)
		// Repository tidak trim; trim dilakukan di service.
		require.Equal(t, "  Jenis Spasi  ", jenis.NamaJenis)
	})
}

// ==========================================
// FIND BY ID
// ==========================================

func TestJenisRepository_FindByID(t *testing.T) {
	cleanJenisTable(t)
	repo := NewJenisRepository(testDB)
	ctx := context.Background()

	// Setup data awal
	jenis := &entity.Jenis{NamaJenis: "JFU"}
	repo.Create(ctx, jenis)

	t.Run("Happy Path - Data ditemukan", func(t *testing.T) {
		result, err := repo.FindByID(ctx, jenis.ID)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, jenis.NamaJenis, result.NamaJenis)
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

func TestJenisRepository_FindAll(t *testing.T) {
	cleanJenisTable(t)
	repo := NewJenisRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Mengembalikan list berurutan berdasarkan ID (ASC)", func(t *testing.T) {
		// Insert 2 data
		repo.Create(ctx, &entity.Jenis{NamaJenis: "Struktural"})
		repo.Create(ctx, &entity.Jenis{NamaJenis: "JFT"})

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Len(t, results, 2)

		// Memastikan hasil terurut berdasarkan ID (karena kuerinya ORDER BY id ASC)
		require.Equal(t, "Struktural", results[0].NamaJenis)
		require.Equal(t, "JFT", results[1].NamaJenis)
	})

	t.Run("Edge Case - Database kosong, return nil/empty", func(t *testing.T) {
		cleanJenisTable(t)

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Empty(t, results)
	})

	t.Run("Edge Case - Banyak data (1000 row)", func(t *testing.T) {
		cleanJenisTable(t)

		// Setiap iterasi menggunakan nama yang UNIK untuk menghindari
		// pelanggaran UNIQUE constraint pada kolom nama_jenis.
		for i := 0; i < 1000; i++ {
			err := repo.Create(ctx, &entity.Jenis{
				NamaJenis: "Jenis Bulk " + strconv.Itoa(i),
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

func TestJenisRepository_Update(t *testing.T) {
	cleanJenisTable(t)
	repo := NewJenisRepository(testDB)
	ctx := context.Background()

	// Setup data awal
	jenis := &entity.Jenis{NamaJenis: "Honorer"}
	repo.Create(ctx, jenis)

	t.Run("Happy Path - State Transition Update Berhasil", func(t *testing.T) {
		jenis.NamaJenis = "PPPK"
		err := repo.Update(ctx, jenis)
		require.NoError(t, err)

		// Verifikasi Data Integrity: Tarik ulang dari DB untuk memastikan benar-benar berubah
		updatedJenis, _ := repo.FindByID(ctx, jenis.ID)
		require.Equal(t, "PPPK", updatedJenis.NamaJenis)
	})

	t.Run("Negative Path - Update ID yang tidak ada", func(t *testing.T) {
		fakeJenis := &entity.Jenis{ID: 9999, NamaJenis: "Fiktif"}
		err := repo.Update(ctx, fakeJenis)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Boundary Value - Update ke nama yang sudah dipakai (Unique Constraint)", func(t *testing.T) {
		cleanJenisTable(t)

		// Insert 2 data
		j1 := &entity.Jenis{NamaJenis: "Jenis A"}
		j2 := &entity.Jenis{NamaJenis: "Jenis B"}
		repo.Create(ctx, j1)
		repo.Create(ctx, j2)

		// Update j2 → nama yang sama dengan j1
		j2.NamaJenis = "Jenis A"
		err := repo.Update(ctx, j2)

		require.Error(t, err) // unique constraint
	})
}

// ==========================================
// DELETE
// ==========================================

func TestJenisRepository_Delete(t *testing.T) {
	cleanJenisTable(t)
	repo := NewJenisRepository(testDB)
	ctx := context.Background()

	jenis := &entity.Jenis{NamaJenis: "Tenaga Kontrak"}
	repo.Create(ctx, jenis)

	t.Run("Happy Path - Data berhasil dihapus", func(t *testing.T) {
		err := repo.Delete(ctx, jenis.ID)
		require.NoError(t, err)

		// Verifikasi Data Integrity: Tarik ulang, pastikan sudah hilang (ErrNoRows)
		result, errFind := repo.FindByID(ctx, jenis.ID)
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
		cleanJenisTable(t)

		jenisIdem := &entity.Jenis{NamaJenis: "Jenis Idempotent"}
		repo.Create(ctx, jenisIdem)

		// Delete pertama: sukses
		err1 := repo.Delete(ctx, jenisIdem.ID)
		require.NoError(t, err1)

		// Delete kedua: ErrNoRows (karena sudah tidak ada)
		err2 := repo.Delete(ctx, jenisIdem.ID)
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

func TestJenisRepository_Concurrency(t *testing.T) {
	cleanJenisTable(t)
	repo := NewJenisRepository(testDB)
	ctx := context.Background()

	t.Run("Concurrency - Dua goroutine insert nama sama", func(t *testing.T) {
		cleanJenisTable(t)

		const goroutines = 5
		var wg sync.WaitGroup
		errs := make([]error, goroutines)

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				jenis := &entity.Jenis{NamaJenis: "Jenis Race"}
				errs[idx] = repo.Create(ctx, jenis)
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
		cleanJenisTable(t)

		jenis := &entity.Jenis{NamaJenis: "Jenis Concurrent"}
		repo.Create(ctx, jenis)

		var wg sync.WaitGroup
		wg.Add(2)

		var deleteErr error
		var findErr error

		go func() {
			defer wg.Done()
			deleteErr = repo.Delete(ctx, jenis.ID)
		}()

		go func() {
			defer wg.Done()
			_, findErr = repo.FindByID(ctx, jenis.ID)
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

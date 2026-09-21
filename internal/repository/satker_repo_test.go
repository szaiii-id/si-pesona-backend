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

// cleanSatkerTable adalah fungsi utilitas untuk memastikan tabel satuan_kerja selalu kosong
// sebelum sebuah test dijalankan. Ini menjamin "Test Isolation".
func cleanSatkerTable(t *testing.T) {
	_, err := testDB.Exec(context.Background(), "TRUNCATE TABLE satuan_kerja RESTART IDENTITY CASCADE")
	require.NoError(t, err, "Gagal membersihkan tabel satuan_kerja")
}

// ==========================================
// CREATE
// ==========================================

func TestSatkerRepository_Create(t *testing.T) {
	cleanSatkerTable(t)
	repo := NewSatkerRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Berhasil menyimpan data", func(t *testing.T) {
		satker := &entity.SatuanKerja{
			NamaSatuanKerja: "Dinas Kesehatan",
		}

		err := repo.Create(ctx, satker)

		// Memastikan tidak ada error saat insert
		require.NoError(t, err)
		// Memastikan ID terisi dari RETURNING id PostgreSQL
		require.Greater(t, satker.ID, int64(0))
	})

	t.Run("Negative Path - Error duplikat data (Unique Constraint)", func(t *testing.T) {
		// Insert data pertama
		satker1 := &entity.SatuanKerja{NamaSatuanKerja: "Dinas Pendidikan"}
		err1 := repo.Create(ctx, satker1)
		require.NoError(t, err1)

		// Insert data kedua dengan nama yang sama persis
		satker2 := &entity.SatuanKerja{NamaSatuanKerja: "Dinas Pendidikan"}
		err2 := repo.Create(ctx, satker2)

		// Harus menghasilkan error dari PostgreSQL (Duplikat)
		require.Error(t, err2)
	})

	t.Run("Boundary Value - Nama satker sangat panjang (300 karakter)", func(t *testing.T) {
		longName := strings.Repeat("A", 300)
		satker := &entity.SatuanKerja{NamaSatuanKerja: longName}

		err := repo.Create(ctx, satker)

		// Assertion ini tergantung skema DB Anda.
		// - Kalau kolom VARCHAR(255) → harus error.
		// - Kalau kolom TEXT → harus sukses.
		// Sesuaikan dengan skema migrasi Anda.
		require.Error(t, err) // asumsi VARCHAR(255)
	})

	t.Run("Boundary Value - Nama satker kosong (string empty)", func(t *testing.T) {
		satker := &entity.SatuanKerja{NamaSatuanKerja: ""}

		err := repo.Create(ctx, satker)

		// Assertion ini tergantung skema DB Anda.
		// - Kalau kolom NOT NULL + CHECK (nama <> '') → harus error.
		// - Kalau kolom hanya NOT NULL → harus sukses.
		// Sesuaikan dengan skema migrasi Anda.
		require.NoError(t, err)
	})

	t.Run("Equivalence - Nama dengan karakter unicode", func(t *testing.T) {
		satker := &entity.SatuanKerja{NamaSatuanKerja: "Dinas 日本語"}
		err := repo.Create(ctx, satker)
		require.NoError(t, err)
		require.Equal(t, "Dinas 日本語", satker.NamaSatuanKerja)
	})

	t.Run("Equivalence - Nama dengan simbol", func(t *testing.T) {
		satker := &entity.SatuanKerja{NamaSatuanKerja: "Dinas @#$%"}
		err := repo.Create(ctx, satker)
		require.NoError(t, err)
	})

	t.Run("Equivalence - Nama dengan leading/trailing space", func(t *testing.T) {
		satker := &entity.SatuanKerja{NamaSatuanKerja: "  Dinas Spasi  "}
		err := repo.Create(ctx, satker)
		require.NoError(t, err)
		// Repository tidak trim; trim dilakukan di service.
		require.Equal(t, "  Dinas Spasi  ", satker.NamaSatuanKerja)
	})
}

// ==========================================
// FIND BY ID
// ==========================================

func TestSatkerRepository_FindByID(t *testing.T) {
	cleanSatkerTable(t)
	repo := NewSatkerRepository(testDB)
	ctx := context.Background()

	// Setup data awal
	satker := &entity.SatuanKerja{NamaSatuanKerja: "Dinas Sosial"}
	repo.Create(ctx, satker)

	t.Run("Happy Path - Data ditemukan", func(t *testing.T) {
		result, err := repo.FindByID(ctx, satker.ID)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, satker.NamaSatuanKerja, result.NamaSatuanKerja)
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

func TestSatkerRepository_FindAll(t *testing.T) {
	cleanSatkerTable(t)
	repo := NewSatkerRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Mengembalikan list berurutan berdasarkan nama (ASC)", func(t *testing.T) {
		// Insert 2 data dengan urutan acak
		repo.Create(ctx, &entity.SatuanKerja{NamaSatuanKerja: "Zebra Dept"})
		repo.Create(ctx, &entity.SatuanKerja{NamaSatuanKerja: "Alpha Dept"})

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Len(t, results, 2)
		// Memastikan hasil terurut berdasarkan nama (Alpha duluan, lalu Zebra)
		require.Equal(t, "Alpha Dept", results[0].NamaSatuanKerja)
		require.Equal(t, "Zebra Dept", results[1].NamaSatuanKerja)
	})

	t.Run("Edge Case - Database kosong, return nil/empty", func(t *testing.T) {
		cleanSatkerTable(t)

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Empty(t, results)
	})

	t.Run("Edge Case - Banyak data (1000 row)", func(t *testing.T) {
		cleanSatkerTable(t)

		// Setiap iterasi menggunakan nama yang UNIK untuk menghindari
		// pelanggaran UNIQUE constraint pada kolom nama_satuan_kerja.
		for i := 0; i < 1000; i++ {
			err := repo.Create(ctx, &entity.SatuanKerja{
				NamaSatuanKerja: "Satker Bulk " + strconv.Itoa(i),
			})
			require.NoError(t, err)
		}

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Len(t, results, 1000)

		// Verifikasi urutan ASC berdasarkan nama
		for i := 1; i < len(results); i++ {
			require.LessOrEqual(t,
				results[i-1].NamaSatuanKerja,
				results[i].NamaSatuanKerja,
			)
		}
	})
}

// ==========================================
// UPDATE
// ==========================================

func TestSatkerRepository_Update(t *testing.T) {
	cleanSatkerTable(t)
	repo := NewSatkerRepository(testDB)
	ctx := context.Background()

	// Setup data awal
	satker := &entity.SatuanKerja{NamaSatuanKerja: "Dinas Pariwisata"}
	repo.Create(ctx, satker)

	t.Run("Happy Path - State Transition Update Berhasil", func(t *testing.T) {
		satker.NamaSatuanKerja = "Dinas Pariwisata & Budaya"
		err := repo.Update(ctx, satker)
		require.NoError(t, err)

		// Verifikasi Data Integrity: Tarik ulang dari DB untuk memastikan benar-benar berubah
		updatedSatker, _ := repo.FindByID(ctx, satker.ID)
		require.Equal(t, "Dinas Pariwisata & Budaya", updatedSatker.NamaSatuanKerja)
	})

	t.Run("Negative Path - Update ID yang tidak ada", func(t *testing.T) {
		fakeSatker := &entity.SatuanKerja{ID: 9999, NamaSatuanKerja: "Dinas Fiktif"}
		err := repo.Update(ctx, fakeSatker)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Boundary Value - Update ke nama yang sudah dipakai (Unique Constraint)", func(t *testing.T) {
		cleanSatkerTable(t)

		// Insert 2 data
		s1 := &entity.SatuanKerja{NamaSatuanKerja: "Dinas A"}
		s2 := &entity.SatuanKerja{NamaSatuanKerja: "Dinas B"}
		repo.Create(ctx, s1)
		repo.Create(ctx, s2)

		// Update s2 → nama yang sama dengan s1
		s2.NamaSatuanKerja = "Dinas A"
		err := repo.Update(ctx, s2)

		require.Error(t, err) // unique constraint
	})
}

// ==========================================
// DELETE
// ==========================================

func TestSatkerRepository_Delete(t *testing.T) {
	cleanSatkerTable(t)
	repo := NewSatkerRepository(testDB)
	ctx := context.Background()

	satker := &entity.SatuanKerja{NamaSatuanKerja: "Dinas Perhubungan"}
	repo.Create(ctx, satker)

	t.Run("Happy Path - Data berhasil dihapus", func(t *testing.T) {
		err := repo.Delete(ctx, satker.ID)
		require.NoError(t, err)

		// Verifikasi Data Integrity: Tarik ulang, pastikan sudah hilang (ErrNoRows)
		result, errFind := repo.FindByID(ctx, satker.ID)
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
		cleanSatkerTable(t)

		satkerIdem := &entity.SatuanKerja{NamaSatuanKerja: "Satker Idempotent"}
		repo.Create(ctx, satkerIdem)

		// Delete pertama: sukses
		err1 := repo.Delete(ctx, satkerIdem.ID)
		require.NoError(t, err1)

		// Delete kedua: ErrNoRows (karena sudah tidak ada)
		err2 := repo.Delete(ctx, satkerIdem.ID)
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

func TestSatkerRepository_Concurrency(t *testing.T) {
	cleanSatkerTable(t)
	repo := NewSatkerRepository(testDB)
	ctx := context.Background()

	t.Run("Concurrency - Dua goroutine insert nama sama", func(t *testing.T) {
		cleanSatkerTable(t)

		const goroutines = 5
		var wg sync.WaitGroup
		errs := make([]error, goroutines)

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				satker := &entity.SatuanKerja{NamaSatuanKerja: "Satker Race"}
				errs[idx] = repo.Create(ctx, satker)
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
		cleanSatkerTable(t)

		satker := &entity.SatuanKerja{NamaSatuanKerja: "Satker Concurrent"}
		repo.Create(ctx, satker)

		var wg sync.WaitGroup
		wg.Add(2)

		var deleteErr error
		var findErr error

		go func() {
			defer wg.Done()
			deleteErr = repo.Delete(ctx, satker.ID)
		}()

		go func() {
			defer wg.Done()
			_, findErr = repo.FindByID(ctx, satker.ID)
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

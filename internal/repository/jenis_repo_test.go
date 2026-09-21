package repository

import (
	"context"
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
}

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
}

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
}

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
}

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
}

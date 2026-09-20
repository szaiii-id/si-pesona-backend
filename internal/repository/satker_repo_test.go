package repository

import (
	"context"
	"testing"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

// cleanTable adalah fungsi utilitas untuk memastikan tabel selalu kosong
// sebelum sebuah test dijalankan. Ini menjamin "Test Isolation".
func cleanTable(t *testing.T) {
	_, err := testDB.Exec(context.Background(), "TRUNCATE TABLE satuan_kerja RESTART IDENTITY CASCADE")
	require.NoError(t, err, "Gagal membersihkan tabel satuan_kerja")
}

func TestSatkerRepository_Create(t *testing.T) {
	cleanTable(t)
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

		// Harus menghasilkan error dari PostgreSQL
		require.Error(t, err2)
	})
}

func TestSatkerRepository_FindByID(t *testing.T) {
	cleanTable(t)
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
}

func TestSatkerRepository_FindAll(t *testing.T) {
	cleanTable(t)
	repo := NewSatkerRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Mengembalikan list berurutan (ASC)", func(t *testing.T) {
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
}

func TestSatkerRepository_Update(t *testing.T) {
	cleanTable(t)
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
}

func TestSatkerRepository_Delete(t *testing.T) {
	cleanTable(t)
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
}

package repository

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"testing"

	"si-pesona-backend/internal/entity"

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

		require.NoError(t, err)
		require.Greater(t, satker.ID, int64(0))
	})

	t.Run("Happy Path - Berhasil menyimpan dengan alias", func(t *testing.T) {
		satker := &entity.SatuanKerja{
			NamaSatuanKerja: "Sub Bagian Umum dan Kepegawaian",
			Alias:           "Unpeg",
		}

		err := repo.Create(ctx, satker)

		require.NoError(t, err)
		require.Greater(t, satker.ID, int64(0))

		// Verify: alias tersimpan benar
		result, err := repo.FindByID(ctx, satker.ID)
		require.NoError(t, err)
		require.Equal(t, "Unpeg", result.Alias)
	})

	t.Run("Happy Path - Alias kosong disimpan sebagai NULL", func(t *testing.T) {
		satker := &entity.SatuanKerja{
			NamaSatuanKerja: "Dinas Tanpa Alias",
			Alias:           "",
		}

		err := repo.Create(ctx, satker)
		require.NoError(t, err)

		// Verify: alias di DB = '' (COALESCE)
		result, err := repo.FindByID(ctx, satker.ID)
		require.NoError(t, err)
		require.Equal(t, "", result.Alias)
	})

	t.Run("Negative Path - Error duplikat data (Unique Constraint)", func(t *testing.T) {
		cleanSatkerTable(t)

		satker1 := &entity.SatuanKerja{NamaSatuanKerja: "Dinas Pendidikan"}
		err1 := repo.Create(ctx, satker1)
		require.NoError(t, err1)

		satker2 := &entity.SatuanKerja{NamaSatuanKerja: "Dinas Pendidikan"}
		err2 := repo.Create(ctx, satker2)

		require.Error(t, err2)
	})

	t.Run("Negative Path - Alias duplikat (Unique Constraint)", func(t *testing.T) {
		cleanSatkerTable(t)

		s1 := &entity.SatuanKerja{
			NamaSatuanKerja: "Dinas A",
			Alias:           "DA",
		}
		err1 := repo.Create(ctx, s1)
		require.NoError(t, err1)

		s2 := &entity.SatuanKerja{
			NamaSatuanKerja: "Dinas B",
			Alias:           "DA",
		}
		err2 := repo.Create(ctx, s2)
		require.Error(t, err2)
	})

	t.Run("Boundary Value - Nama satker sangat panjang (300 karakter)", func(t *testing.T) {
		longName := strings.Repeat("A", 300)
		satker := &entity.SatuanKerja{NamaSatuanKerja: longName}

		err := repo.Create(ctx, satker)

		require.Error(t, err)
	})

	t.Run("Boundary Value - Nama satker kosong (string empty)", func(t *testing.T) {
		satker := &entity.SatuanKerja{NamaSatuanKerja: ""}

		err := repo.Create(ctx, satker)

		require.NoError(t, err)
	})

	t.Run("Boundary Value - Alias sangat panjang (100 karakter)", func(t *testing.T) {
		longAlias := strings.Repeat("X", 100)
		satker := &entity.SatuanKerja{
			NamaSatuanKerja: "Dinas Alias Panjang",
			Alias:           longAlias,
		}

		err := repo.Create(ctx, satker)

		// Asumsi VARCHAR(50) → error
		require.Error(t, err)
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

	t.Run("Equivalence - Alias dengan leading/trailing space", func(t *testing.T) {
		satker := &entity.SatuanKerja{
			NamaSatuanKerja: "Dinas Alias Spasi",
			Alias:           "  DAS  ",
		}
		err := repo.Create(ctx, satker)
		require.NoError(t, err)

		// Repository tidak trim; trim dilakukan di service.
		result, _ := repo.FindByID(ctx, satker.ID)
		require.Equal(t, "  DAS  ", result.Alias)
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

	t.Run("Happy Path - Data dengan alias ditemukan", func(t *testing.T) {
		cleanSatkerTable(t)

		s := &entity.SatuanKerja{
			NamaSatuanKerja: "Dinas Pariwisata",
			Alias:           "Disparda",
		}
		repo.Create(ctx, s)

		result, err := repo.FindByID(ctx, s.ID)

		require.NoError(t, err)
		require.Equal(t, "Disparda", result.Alias)
	})

	t.Run("Negative Path - Data tidak ditemukan (Error Handling)", func(t *testing.T) {
		result, err := repo.FindByID(ctx, 9999)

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
		repo.Create(ctx, &entity.SatuanKerja{NamaSatuanKerja: "Zebra Dept"})
		repo.Create(ctx, &entity.SatuanKerja{NamaSatuanKerja: "Alpha Dept"})

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Len(t, results, 2)
		require.Equal(t, "Alpha Dept", results[0].NamaSatuanKerja)
		require.Equal(t, "Zebra Dept", results[1].NamaSatuanKerja)
	})

	t.Run("Happy Path - List dengan alias", func(t *testing.T) {
		cleanSatkerTable(t)

		repo.Create(ctx, &entity.SatuanKerja{
			NamaSatuanKerja: "Dinas A",
			Alias:           "DA",
		})
		repo.Create(ctx, &entity.SatuanKerja{
			NamaSatuanKerja: "Dinas B",
			Alias:           "",
		})

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Len(t, results, 2)

		var dinasA, dinasB *entity.SatuanKerja
		for _, r := range results {
			if r.NamaSatuanKerja == "Dinas A" {
				dinasA = r
			}
			if r.NamaSatuanKerja == "Dinas B" {
				dinasB = r
			}
		}

		require.Equal(t, "DA", dinasA.Alias)
		require.Equal(t, "", dinasB.Alias)
	})

	t.Run("Edge Case - Database kosong, return nil/empty", func(t *testing.T) {
		cleanSatkerTable(t)

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Empty(t, results)
	})

	t.Run("Edge Case - Banyak data (1000 row)", func(t *testing.T) {
		cleanSatkerTable(t)

		for i := 0; i < 1000; i++ {
			err := repo.Create(ctx, &entity.SatuanKerja{
				NamaSatuanKerja: "Satker Bulk " + strconv.Itoa(i),
			})
			require.NoError(t, err)
		}

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Len(t, results, 1000)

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

	satker := &entity.SatuanKerja{NamaSatuanKerja: "Dinas Pariwisata"}
	repo.Create(ctx, satker)

	t.Run("Happy Path - State Transition Update Berhasil", func(t *testing.T) {
		satker.NamaSatuanKerja = "Dinas Pariwisata & Budaya"
		err := repo.Update(ctx, satker)
		require.NoError(t, err)

		updatedSatker, _ := repo.FindByID(ctx, satker.ID)
		require.Equal(t, "Dinas Pariwisata & Budaya", updatedSatker.NamaSatuanKerja)
	})

	t.Run("Happy Path - Update alias berhasil", func(t *testing.T) {
		cleanSatkerTable(t)

		s := &entity.SatuanKerja{
			NamaSatuanKerja: "Dinas C",
			Alias:           "DC",
		}
		repo.Create(ctx, s)

		s.Alias = "DC-New"
		err := repo.Update(ctx, s)
		require.NoError(t, err)

		updated, _ := repo.FindByID(ctx, s.ID)
		require.Equal(t, "DC-New", updated.Alias)
	})

	t.Run("Happy Path - Update alias ke kosong (NULL)", func(t *testing.T) {
		cleanSatkerTable(t)

		s := &entity.SatuanKerja{
			NamaSatuanKerja: "Dinas D",
			Alias:           "DD",
		}
		repo.Create(ctx, s)

		s.Alias = ""
		err := repo.Update(ctx, s)
		require.NoError(t, err)

		updated, _ := repo.FindByID(ctx, s.ID)
		require.Equal(t, "", updated.Alias)
	})

	t.Run("Negative Path - Update ID yang tidak ada", func(t *testing.T) {
		fakeSatker := &entity.SatuanKerja{ID: 9999, NamaSatuanKerja: "Dinas Fiktif"}
		err := repo.Update(ctx, fakeSatker)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Boundary Value - Update ke nama yang sudah dipakai (Unique Constraint)", func(t *testing.T) {
		cleanSatkerTable(t)

		s1 := &entity.SatuanKerja{NamaSatuanKerja: "Dinas A"}
		s2 := &entity.SatuanKerja{NamaSatuanKerja: "Dinas B"}
		repo.Create(ctx, s1)
		repo.Create(ctx, s2)

		s2.NamaSatuanKerja = "Dinas A"
		err := repo.Update(ctx, s2)

		require.Error(t, err)
	})

	t.Run("Boundary Value - Update ke alias yang sudah dipakai (Unique Constraint)", func(t *testing.T) {
		cleanSatkerTable(t)

		s1 := &entity.SatuanKerja{NamaSatuanKerja: "Dinas A", Alias: "DA"}
		s2 := &entity.SatuanKerja{NamaSatuanKerja: "Dinas B", Alias: "DB"}
		repo.Create(ctx, s1)
		repo.Create(ctx, s2)

		s2.Alias = "DA"
		err := repo.Update(ctx, s2)

		require.Error(t, err)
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

		err1 := repo.Delete(ctx, satkerIdem.ID)
		require.NoError(t, err1)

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

		successCount := 0
		for _, err := range errs {
			if err == nil {
				successCount++
			}
		}

		require.Equal(t, 1, successCount, "hanya 1 goroutine yang boleh sukses insert")
	})

	t.Run("Concurrency - Dua goroutine insert alias sama", func(t *testing.T) {
		cleanSatkerTable(t)

		const goroutines = 5
		var wg sync.WaitGroup
		errs := make([]error, goroutines)

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				satker := &entity.SatuanKerja{
					NamaSatuanKerja: "Satker Alias Race " + strconv.Itoa(idx),
					Alias:           "RACE",
				}
				errs[idx] = repo.Create(ctx, satker)
			}(i)
		}
		wg.Wait()

		successCount := 0
		for _, err := range errs {
			if err == nil {
				successCount++
			}
		}

		require.Equal(t, 1, successCount, "hanya 1 goroutine yang boleh sukses insert alias")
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

		require.NoError(t, deleteErr)
		if findErr != nil {
			require.Equal(t, pgx.ErrNoRows, findErr)
		}
	})
}

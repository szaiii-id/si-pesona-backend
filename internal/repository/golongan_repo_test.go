package repository

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"testing"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

// ==========================================
// HELPER
// ==========================================

// cleanGolonganTable memastikan tabel golongan kosong sebelum test.
// Karena golongan belum jadi FK di tabel lain, CASCADE aman dipakai.
func cleanGolonganTable(t *testing.T) {
	_, err := testDB.Exec(context.Background(),
		"TRUNCATE TABLE golongan RESTART IDENTITY CASCADE")
	require.NoError(t, err, "Gagal membersihkan tabel golongan")
}

// ==========================================
// CREATE
// ==========================================

func TestGolonganRepository_Create(t *testing.T) {
	cleanGolonganTable(t)
	repo := NewGolonganRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Berhasil menyimpan data PNS lengkap", func(t *testing.T) {
		g := &entity.Golongan{
			Kategori:    "PNS",
			KodeRuang:   "III/a",
			NamaPangkat: "Penata Muda",
			Keterangan:  "",
		}

		err := repo.Create(ctx, g)

		require.NoError(t, err)
		require.Greater(t, g.ID, 0)
	})

	t.Run("Happy Path - Berhasil menyimpan data PPPK tanpa keterangan", func(t *testing.T) {
		g := &entity.Golongan{
			Kategori:    "PPPK",
			KodeRuang:   "IX",
			NamaPangkat: "Lulusan S1",
			Keterangan:  "",
		}

		err := repo.Create(ctx, g)

		require.NoError(t, err)
		require.Greater(t, g.ID, 0)
	})

	t.Run("Negative Path - Unique Constraint pada kombinasi kategori + kode_ruang (23505)", func(t *testing.T) {
		g1 := &entity.Golongan{Kategori: "PNS", KodeRuang: "IV/a", NamaPangkat: "Pembina", Keterangan: ""}
		err1 := repo.Create(ctx, g1)
		require.NoError(t, err1)

		g2 := &entity.Golongan{Kategori: "PNS", KodeRuang: "IV/a", NamaPangkat: "Pembina (Duplikat)", Keterangan: ""}
		err2 := repo.Create(ctx, g2)

		require.Error(t, err2)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err2, &pgErr)
		require.Equal(t, "23505", pgErr.Code, "Harus Unique Violation")
	})

	t.Run("Equivalence - Kategori sama, kode_ruang beda tetap boleh", func(t *testing.T) {
		g1 := &entity.Golongan{Kategori: "PNS", KodeRuang: "I/a", NamaPangkat: "Juru Muda", Keterangan: ""}
		g2 := &entity.Golongan{Kategori: "PNS", KodeRuang: "I/b", NamaPangkat: "Juru Muda Tingkat I", Keterangan: ""}

		err1 := repo.Create(ctx, g1)
		err2 := repo.Create(ctx, g2)

		require.NoError(t, err1)
		require.NoError(t, err2)
	})

	t.Run("Equivalence - Kode_ruang sama, kategori beda tetap boleh", func(t *testing.T) {
		g1 := &entity.Golongan{Kategori: "PNS", KodeRuang: "SAMA-KODE", NamaPangkat: "Pembina", Keterangan: ""}
		g2 := &entity.Golongan{Kategori: "PPPK", KodeRuang: "SAMA-KODE", NamaPangkat: "Lulusan S1", Keterangan: ""}

		err1 := repo.Create(ctx, g1)
		err2 := repo.Create(ctx, g2)

		require.NoError(t, err1)
		require.NoError(t, err2)
	})

	t.Run("Boundary Value - Nama pangkat 300 karakter", func(t *testing.T) {
		longName := strings.Repeat("A", 300)
		g := &entity.Golongan{
			Kategori:    "PNS",
			KodeRuang:   "LONG",
			NamaPangkat: longName,
			Keterangan:  "",
		}

		err := repo.Create(ctx, g)
		// VARCHAR(150) → error
		require.Error(t, err)
	})

	t.Run("Boundary Value - Nama pangkat kosong (VARCHAR nullable)", func(t *testing.T) {
		g := &entity.Golongan{
			Kategori:    "PNS",
			KodeRuang:   "EMPTY",
			NamaPangkat: "",
			Keterangan:  "",
		}

		err := repo.Create(ctx, g)
		// NamaPangkat VARCHAR(150) nullable → string kosong diterima
		require.NoError(t, err)
	})

	t.Run("Equivalence - Nama pangkat dengan unicode", func(t *testing.T) {
		g := &entity.Golongan{
			Kategori:    "PNS",
			KodeRuang:   "UNI",
			NamaPangkat: "Penata 日本語",
			Keterangan:  "",
		}

		err := repo.Create(ctx, g)
		require.NoError(t, err)
		require.Equal(t, "Penata 日本語", g.NamaPangkat)
	})

	t.Run("Equivalence - Keterangan panjang (TEXT)", func(t *testing.T) {
		longKet := strings.Repeat("Keterangan panjang. ", 500)
		g := &entity.Golongan{
			Kategori:    "PPPK",
			KodeRuang:   "TEXT",
			NamaPangkat: "Test TEXT",
			Keterangan:  longKet,
		}

		err := repo.Create(ctx, g)
		// TEXT → sukses meski panjang
		require.NoError(t, err)
	})

	t.Run("Equivalence - Kode_ruang dengan leading/trailing space", func(t *testing.T) {
		g := &entity.Golongan{
			Kategori:    "PNS",
			KodeRuang:   "  I/a  ",
			NamaPangkat: "Juru Muda",
			Keterangan:  "",
		}

		err := repo.Create(ctx, g)
		require.NoError(t, err)
		// Repository tidak trim
		require.Equal(t, "  I/a  ", g.KodeRuang)
	})
}

// ==========================================
// FIND BY ID
// ==========================================

func TestGolonganRepository_FindByID(t *testing.T) {
	cleanGolonganTable(t)
	repo := NewGolonganRepository(testDB)
	ctx := context.Background()

	// Setup data
	g := &entity.Golongan{Kategori: "PNS", KodeRuang: "III/c", NamaPangkat: "Penata", Keterangan: "Test"}
	repo.Create(ctx, g)

	t.Run("Happy Path - Data ditemukan", func(t *testing.T) {
		result, err := repo.FindByID(ctx, g.ID)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, "PNS", result.Kategori)
		require.Equal(t, "III/c", result.KodeRuang)
		require.Equal(t, "Penata", result.NamaPangkat)
		require.Equal(t, "Test", result.Keterangan)
	})

	t.Run("Negative Path - Data tidak ditemukan", func(t *testing.T) {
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

func TestGolonganRepository_FindAll(t *testing.T) {
	cleanGolonganTable(t)
	repo := NewGolonganRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Urut berdasarkan ID ASC", func(t *testing.T) {
		repo.Create(ctx, &entity.Golongan{Kategori: "PNS", KodeRuang: "I/a", NamaPangkat: "Juru Muda", Keterangan: ""})
		repo.Create(ctx, &entity.Golongan{Kategori: "PNS", KodeRuang: "I/b", NamaPangkat: "Juru Muda Tingkat I", Keterangan: ""})

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Len(t, results, 2)
		require.Equal(t, "I/a", results[0].KodeRuang)
		require.Equal(t, "I/b", results[1].KodeRuang)
	})

	t.Run("Edge Case - Database kosong", func(t *testing.T) {
		cleanGolonganTable(t)

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Empty(t, results)
	})

	t.Run("Edge Case - Banyak data (100 row)", func(t *testing.T) {
		cleanGolonganTable(t)

		for i := 0; i < 100; i++ {
			err := repo.Create(ctx, &entity.Golongan{
				Kategori:    "PNS",
				KodeRuang:   "BULK-" + strconv.Itoa(i),
				NamaPangkat: "Pangkat " + strconv.Itoa(i),
				Keterangan:  "",
			})
			require.NoError(t, err)
		}

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Len(t, results, 100)

		// Verifikasi urutan ASC
		for i := 1; i < len(results); i++ {
			require.Less(t, results[i-1].ID, results[i].ID)
		}
	})
}

// ==========================================
// UPDATE
// ==========================================

func TestGolonganRepository_Update(t *testing.T) {
	cleanGolonganTable(t)
	repo := NewGolonganRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - State Transition Update Berhasil", func(t *testing.T) {
		g := &entity.Golongan{Kategori: "PNS", KodeRuang: "III/a", NamaPangkat: "Penata Muda", Keterangan: ""}
		repo.Create(ctx, g)

		g.NamaPangkat = "Penata Muda (Revisi)"
		g.Keterangan = "Updated"

		err := repo.Update(ctx, g)
		require.NoError(t, err)

		// Verifikasi Data Integrity
		updated, _ := repo.FindByID(ctx, g.ID)
		require.Equal(t, "Penata Muda (Revisi)", updated.NamaPangkat)
		require.Equal(t, "Updated", updated.Keterangan)
	})

	t.Run("Negative Path - Update ID yang tidak ada", func(t *testing.T) {
		fake := &entity.Golongan{ID: 9999, Kategori: "PNS", KodeRuang: "XX", NamaPangkat: "Fiktif", Keterangan: ""}
		err := repo.Update(ctx, fake)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Boundary Value - Update ke kombinasi yang duplikat (Unique Constraint)", func(t *testing.T) {
		cleanGolonganTable(t)

		g1 := &entity.Golongan{Kategori: "PNS", KodeRuang: "IV/a", NamaPangkat: "Pembina", Keterangan: ""}
		g2 := &entity.Golongan{Kategori: "PNS", KodeRuang: "IV/b", NamaPangkat: "Pembina Tingkat I", Keterangan: ""}
		repo.Create(ctx, g1)
		repo.Create(ctx, g2)

		// Update g2 → kombinasi yang sama dengan g1
		g2.KodeRuang = "IV/a"
		err := repo.Update(ctx, g2)

		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23505", pgErr.Code)
	})
}

// ==========================================
// DELETE
// ==========================================

func TestGolonganRepository_Delete(t *testing.T) {
	cleanGolonganTable(t)
	repo := NewGolonganRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Data berhasil dihapus", func(t *testing.T) {
		g := &entity.Golongan{Kategori: "PNS", KodeRuang: "DEL", NamaPangkat: "Hapus Saja", Keterangan: ""}
		repo.Create(ctx, g)

		err := repo.Delete(ctx, g.ID)
		require.NoError(t, err)

		result, errFind := repo.FindByID(ctx, g.ID)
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
		g := &entity.Golongan{Kategori: "PNS", KodeRuang: "IDEM", NamaPangkat: "Idempotent", Keterangan: ""}
		repo.Create(ctx, g)

		err1 := repo.Delete(ctx, g.ID)
		require.NoError(t, err1)

		err2 := repo.Delete(ctx, g.ID)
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

func TestGolonganRepository_Concurrency(t *testing.T) {
	cleanGolonganTable(t)
	repo := NewGolonganRepository(testDB)
	ctx := context.Background()

	t.Run("Concurrency - Beberapa goroutine insert kombinasi sama", func(t *testing.T) {
		cleanGolonganTable(t)

		const goroutines = 5
		var wg sync.WaitGroup
		errs := make([]error, goroutines)

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				g := &entity.Golongan{
					Kategori:    "PNS",
					KodeRuang:   "RACE",
					NamaPangkat: "Race Condition",
					Keterangan:  "",
				}
				errs[idx] = repo.Create(ctx, g)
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

	t.Run("Concurrency - Insert banyak data unik paralel", func(t *testing.T) {
		cleanGolonganTable(t)

		const goroutines = 30
		var wg sync.WaitGroup
		errs := make([]error, goroutines)

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				g := &entity.Golongan{
					Kategori:    "PNS",
					KodeRuang:   "PAR-" + strconv.Itoa(idx),
					NamaPangkat: "Paralel " + strconv.Itoa(idx),
					Keterangan:  "",
				}
				errs[idx] = repo.Create(ctx, g)
			}(i)
		}
		wg.Wait()

		for i, err := range errs {
			require.NoError(t, err, "goroutine %d gagal", i)
		}

		results, err := repo.FindAll(ctx)
		require.NoError(t, err)
		require.Len(t, results, goroutines)
	})

	t.Run("Concurrency - Delete & FindByID bersamaan", func(t *testing.T) {
		cleanGolonganTable(t)

		g := &entity.Golongan{Kategori: "PNS", KodeRuang: "CONC", NamaPangkat: "Concurrent", Keterangan: ""}
		repo.Create(ctx, g)

		var wg sync.WaitGroup
		wg.Add(2)

		var deleteErr error
		var findErr error

		go func() {
			defer wg.Done()
			deleteErr = repo.Delete(ctx, g.ID)
		}()

		go func() {
			defer wg.Done()
			_, findErr = repo.FindByID(ctx, g.ID)
		}()

		wg.Wait()

		require.NoError(t, deleteErr)
		if findErr != nil {
			require.Equal(t, pgx.ErrNoRows, findErr)
		}
	})
}

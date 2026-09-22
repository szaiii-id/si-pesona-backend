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
func cleanStatusPegawaiTable(t *testing.T) {
	_, err := testDB.Exec(context.Background(),
		"TRUNCATE TABLE status_pegawai RESTART IDENTITY CASCADE")
	require.NoError(t, err, "Gagal membersihkan tabel status_pegawai")
}

// ==========================================
// CREATE
// ==========================================
func TestStatusPegawaiRepository_Create(t *testing.T) {
	cleanStatusPegawaiTable(t)
	repo := NewStatusPegawaiRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Berhasil menyimpan data", func(t *testing.T) {
		s := &entity.StatusPegawai{NamaStatus: "PNS"}

		err := repo.Create(ctx, s)

		require.NoError(t, err)
		require.Greater(t, s.ID, 0)
	})

	t.Run("Negative Path - Unique Constraint (23505)", func(t *testing.T) {
		s1 := &entity.StatusPegawai{NamaStatus: "PPPK"}
		err1 := repo.Create(ctx, s1)
		require.NoError(t, err1)

		s2 := &entity.StatusPegawai{NamaStatus: "PPPK"}
		err2 := repo.Create(ctx, s2)

		require.Error(t, err2)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err2, &pgErr)
		require.Equal(t, "23505", pgErr.Code, "Harus Unique Violation")
	})

	t.Run("Boundary Value - Nama status 300 karakter", func(t *testing.T) {
		longName := strings.Repeat("A", 300)
		s := &entity.StatusPegawai{NamaStatus: longName}

		err := repo.Create(ctx, s)
		// VARCHAR(100) → error
		require.Error(t, err)
	})

	t.Run("Boundary Value - Nama kosong (VARCHAR NOT NULL)", func(t *testing.T) {
		s := &entity.StatusPegawai{NamaStatus: ""}

		err := repo.Create(ctx, s)
		// NOT NULL saja, string kosong masih boleh
		require.NoError(t, err)
	})

	t.Run("Equivalence - Unicode", func(t *testing.T) {
		s := &entity.StatusPegawai{NamaStatus: "Status 日本語"}
		err := repo.Create(ctx, s)
		require.NoError(t, err)
		require.Equal(t, "Status 日本語", s.NamaStatus)
	})

	t.Run("Equivalence - Symbol", func(t *testing.T) {
		s := &entity.StatusPegawai{NamaStatus: "Status @#$%"}
		err := repo.Create(ctx, s)
		require.NoError(t, err)
	})

	t.Run("Equivalence - Leading/trailing space", func(t *testing.T) {
		s := &entity.StatusPegawai{NamaStatus: "  Status Spasi  "}
		err := repo.Create(ctx, s)
		require.NoError(t, err)
		// Repository tidak trim
		require.Equal(t, "  Status Spasi  ", s.NamaStatus)
	})
}

// ==========================================
// FIND BY ID
// ==========================================
func TestStatusPegawaiRepository_FindByID(t *testing.T) {
	cleanStatusPegawaiTable(t)
	repo := NewStatusPegawaiRepository(testDB)
	ctx := context.Background()

	s := &entity.StatusPegawai{NamaStatus: "Honorer"}
	repo.Create(ctx, s)

	t.Run("Happy Path - Data ditemukan", func(t *testing.T) {
		result, err := repo.FindByID(ctx, s.ID)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, "Honorer", result.NamaStatus)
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
func TestStatusPegawaiRepository_FindAll(t *testing.T) {
	cleanStatusPegawaiTable(t)
	repo := NewStatusPegawaiRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Urut berdasarkan ID ASC", func(t *testing.T) {
		repo.Create(ctx, &entity.StatusPegawai{NamaStatus: "PNS"})
		repo.Create(ctx, &entity.StatusPegawai{NamaStatus: "PPPK"})

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Len(t, results, 2)
		require.Equal(t, "PNS", results[0].NamaStatus)
		require.Equal(t, "PPPK", results[1].NamaStatus)
	})

	t.Run("Edge Case - Database kosong", func(t *testing.T) {
		cleanStatusPegawaiTable(t)

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Empty(t, results)
	})

	t.Run("Edge Case - Banyak data (100 row)", func(t *testing.T) {
		cleanStatusPegawaiTable(t)

		for i := 0; i < 100; i++ {
			err := repo.Create(ctx, &entity.StatusPegawai{
				NamaStatus: "Bulk " + strconv.Itoa(i),
			})
			require.NoError(t, err)
		}

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Len(t, results, 100)

		for i := 1; i < len(results); i++ {
			require.Less(t, results[i-1].ID, results[i].ID)
		}
	})
}

// ==========================================
// UPDATE
// ==========================================
func TestStatusPegawaiRepository_Update(t *testing.T) {
	cleanStatusPegawaiTable(t)
	repo := NewStatusPegawaiRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Update berhasil", func(t *testing.T) {
		s := &entity.StatusPegawai{NamaStatus: "Honorer"}
		repo.Create(ctx, s)

		s.NamaStatus = "Tenaga Kontrak"
		err := repo.Update(ctx, s)
		require.NoError(t, err)

		updated, _ := repo.FindByID(ctx, s.ID)
		require.Equal(t, "Tenaga Kontrak", updated.NamaStatus)
	})

	t.Run("Negative Path - Update ID yang tidak ada", func(t *testing.T) {
		fake := &entity.StatusPegawai{ID: 9999, NamaStatus: "Fiktif"}
		err := repo.Update(ctx, fake)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Boundary Value - Update ke nama duplikat (Unique Constraint)", func(t *testing.T) {
		cleanStatusPegawaiTable(t)

		s1 := &entity.StatusPegawai{NamaStatus: "PNS"}
		s2 := &entity.StatusPegawai{NamaStatus: "PPPK"}
		repo.Create(ctx, s1)
		repo.Create(ctx, s2)

		s2.NamaStatus = "PNS"
		err := repo.Update(ctx, s2)

		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23505", pgErr.Code)
	})
}

// ==========================================
// DELETE
// ==========================================
func TestStatusPegawaiRepository_Delete(t *testing.T) {
	cleanStatusPegawaiTable(t)
	repo := NewStatusPegawaiRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Data berhasil dihapus", func(t *testing.T) {
		s := &entity.StatusPegawai{NamaStatus: "Hapus Saja"}
		repo.Create(ctx, s)

		err := repo.Delete(ctx, s.ID)
		require.NoError(t, err)

		result, errFind := repo.FindByID(ctx, s.ID)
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
		s := &entity.StatusPegawai{NamaStatus: "Idempotent"}
		repo.Create(ctx, s)

		err1 := repo.Delete(ctx, s.ID)
		require.NoError(t, err1)

		err2 := repo.Delete(ctx, s.ID)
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
// CONCURRENCY
// ==========================================
func TestStatusPegawaiRepository_Concurrency(t *testing.T) {
	cleanStatusPegawaiTable(t)
	repo := NewStatusPegawaiRepository(testDB)
	ctx := context.Background()

	t.Run("Concurrency - Beberapa goroutine insert nama sama", func(t *testing.T) {
		cleanStatusPegawaiTable(t)

		const goroutines = 5
		var wg sync.WaitGroup
		errs := make([]error, goroutines)

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				s := &entity.StatusPegawai{NamaStatus: "Race Condition"}
				errs[idx] = repo.Create(ctx, s)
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
		cleanStatusPegawaiTable(t)

		const goroutines = 30
		var wg sync.WaitGroup
		errs := make([]error, goroutines)

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				s := &entity.StatusPegawai{
					NamaStatus: "Paralel " + strconv.Itoa(idx),
				}
				errs[idx] = repo.Create(ctx, s)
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
		cleanStatusPegawaiTable(t)

		s := &entity.StatusPegawai{NamaStatus: "Concurrent"}
		repo.Create(ctx, s)

		var wg sync.WaitGroup
		wg.Add(2)

		var deleteErr error
		var findErr error

		go func() {
			defer wg.Done()
			deleteErr = repo.Delete(ctx, s.ID)
		}()

		go func() {
			defer wg.Done()
			_, findErr = repo.FindByID(ctx, s.ID)
		}()

		wg.Wait()

		require.NoError(t, deleteErr)
		if findErr != nil {
			require.Equal(t, pgx.ErrNoRows, findErr)
		}
	})
}

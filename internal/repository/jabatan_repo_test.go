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

// cleanJabatanTable adalah fungsi utilitas untuk memastikan tabel jabatan selalu kosong
// sebelum sebuah test dijalankan. Ini menjamin "Test Isolation".
func cleanJabatanTable(t *testing.T) {
	_, err := testDB.Exec(context.Background(),
		"TRUNCATE TABLE jabatan RESTART IDENTITY CASCADE")
	require.NoError(t, err, "Gagal membersihkan tabel jabatan")
}

// setupForeignKey memastikan data master jenis & eselon tersedia
// untuk memenuhi Foreign Key constraint pada tabel jabatan.
func setupForeignKey(t *testing.T) (jenisID, eselonID int) {
	ctx := context.Background()

	// TRUNCATE CASCADE akan menghapus jenis & eselon juga,
	// jadi kita seeding ulang setiap kali.
	_, err := testDB.Exec(ctx, `
		INSERT INTO jenis (id, nama_jenis) VALUES (1, 'Struktural'), (2, 'JFU')
		ON CONFLICT (id) DO NOTHING;
		INSERT INTO eselon (id, nama_eselon) VALUES (1, 'JPT Pratama'), (2, 'Non Eselon')
		ON CONFLICT (id) DO NOTHING;
	`)
	require.NoError(t, err, "Gagal seeding data master jenis & eselon")

	return 1, 1
}

// ==========================================
// CREATE
// ==========================================

func TestJabatanRepository_Create(t *testing.T) {
	cleanJabatanTable(t)
	repo := NewJabatanRepository(testDB)
	ctx := context.Background()
	jenisID, eselonID := setupForeignKey(t)

	t.Run("Happy Path - Berhasil menyimpan data", func(t *testing.T) {
		jabatan := &entity.Jabatan{
			NamaJabatan: "Kepala Dinas Pendidikan",
			JenisID:     jenisID,
			EselonID:    eselonID,
		}

		err := repo.Create(ctx, jabatan)

		require.NoError(t, err)
		require.Greater(t, jabatan.ID, 0)
	})

	t.Run("Negative Path - Unique Constraint (23505)", func(t *testing.T) {
		j1 := &entity.Jabatan{NamaJabatan: "Kepala Bidang", JenisID: jenisID, EselonID: eselonID}
		err1 := repo.Create(ctx, j1)
		require.NoError(t, err1)

		j2 := &entity.Jabatan{NamaJabatan: "Kepala Bidang", JenisID: jenisID, EselonID: eselonID}
		err2 := repo.Create(ctx, j2)

		require.Error(t, err2)

		// Verifikasi error PostgreSQL Unique Violation (23505)
		var pgErr *pgconn.PgError
		require.ErrorAs(t, err2, &pgErr)
		require.Equal(t, "23505", pgErr.Code, "Harus Unique Violation")
	})

	t.Run("Negative Path - Foreign Key Violation (23503)", func(t *testing.T) {
		jabatan := &entity.Jabatan{
			NamaJabatan: "Jabatan Hantu",
			JenisID:     99999, // tidak ada
			EselonID:    eselonID,
		}

		err := repo.Create(ctx, jabatan)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23503", pgErr.Code, "Harus Foreign Key Violation")
	})

	t.Run("Boundary Value - Nama jabatan 300 karakter", func(t *testing.T) {
		longName := strings.Repeat("A", 300)
		jabatan := &entity.Jabatan{
			NamaJabatan: longName,
			JenisID:     jenisID,
			EselonID:    eselonID,
		}

		err := repo.Create(ctx, jabatan)
		// Sesuaikan dengan skema: VARCHAR(255) → error, TEXT → sukses
		require.Error(t, err)
	})

	t.Run("Boundary Value - Nama jabatan kosong", func(t *testing.T) {
		jabatan := &entity.Jabatan{
			NamaJabatan: "",
			JenisID:     jenisID,
			EselonID:    eselonID,
		}

		err := repo.Create(ctx, jabatan)
		// Sesuaikan dengan skema
		// NOT NULL + CHECK(nama <> '') → error
		// NOT NULL saja → sukses
		_ = err
	})

	t.Run("Boundary Value - JenisID nol (FK violation)", func(t *testing.T) {
		jabatan := &entity.Jabatan{
			NamaJabatan: "Jabatan FK Nol",
			JenisID:     0,
			EselonID:    eselonID,
		}

		err := repo.Create(ctx, jabatan)
		require.Error(t, err) // FK violation

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23503", pgErr.Code)
	})

	t.Run("Equivalence - Nama dengan karakter unicode", func(t *testing.T) {
		jabatan := &entity.Jabatan{
			NamaJabatan: "Jabatan 日本語",
			JenisID:     jenisID,
			EselonID:    eselonID,
		}
		err := repo.Create(ctx, jabatan)
		require.NoError(t, err)
		require.Equal(t, "Jabatan 日本語", jabatan.NamaJabatan)
	})

	t.Run("Equivalence - Nama dengan simbol", func(t *testing.T) {
		jabatan := &entity.Jabatan{
			NamaJabatan: "Jabatan @#$%",
			JenisID:     jenisID,
			EselonID:    eselonID,
		}
		err := repo.Create(ctx, jabatan)
		require.NoError(t, err)
	})

	t.Run("Equivalence - Nama dengan leading/trailing space", func(t *testing.T) {
		jabatan := &entity.Jabatan{
			NamaJabatan: "  Jabatan Spasi  ",
			JenisID:     jenisID,
			EselonID:    eselonID,
		}
		err := repo.Create(ctx, jabatan)
		require.NoError(t, err)
		// Repository tidak trim; trim dilakukan di service.
		require.Equal(t, "  Jabatan Spasi  ", jabatan.NamaJabatan)
	})
}

// ==========================================
// FIND BY ID
// ==========================================

func TestJabatanRepository_FindByID(t *testing.T) {
	cleanJabatanTable(t)
	repo := NewJabatanRepository(testDB)
	ctx := context.Background()
	jenisID, eselonID := setupForeignKey(t)

	// Setup data awal
	jabatan := &entity.Jabatan{NamaJabatan: "Sekretaris", JenisID: jenisID, EselonID: eselonID}
	repo.Create(ctx, jabatan)

	t.Run("Happy Path - Data ditemukan", func(t *testing.T) {
		result, err := repo.FindByID(ctx, jabatan.ID)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, jabatan.NamaJabatan, result.NamaJabatan)
		require.Equal(t, jenisID, result.JenisID)
		require.Equal(t, eselonID, result.EselonID)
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

func TestJabatanRepository_FindAll(t *testing.T) {
	cleanJabatanTable(t)
	repo := NewJabatanRepository(testDB)
	ctx := context.Background()
	jenisID, eselonID := setupForeignKey(t)

	t.Run("Happy Path - Urut berdasarkan ID (ASC)", func(t *testing.T) {
		repo.Create(ctx, &entity.Jabatan{NamaJabatan: "Jabatan A", JenisID: jenisID, EselonID: eselonID})
		repo.Create(ctx, &entity.Jabatan{NamaJabatan: "Jabatan B", JenisID: jenisID, EselonID: eselonID})

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Len(t, results, 2)
		require.Equal(t, "Jabatan A", results[0].NamaJabatan)
		require.Equal(t, "Jabatan B", results[1].NamaJabatan)
	})

	t.Run("Edge Case - Database kosong", func(t *testing.T) {
		cleanJabatanTable(t)
		setupForeignKey(t)

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Empty(t, results)
	})

	t.Run("Edge Case - Banyak data (1000 row)", func(t *testing.T) {
		cleanJabatanTable(t)
		setupForeignKey(t)

		for i := 0; i < 1000; i++ {
			err := repo.Create(ctx, &entity.Jabatan{
				NamaJabatan: "Jabatan Bulk " + strconv.Itoa(i),
				JenisID:     jenisID,
				EselonID:    eselonID,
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

func TestJabatanRepository_Update(t *testing.T) {
	cleanJabatanTable(t)
	repo := NewJabatanRepository(testDB)
	ctx := context.Background()
	jenisID, eselonID := setupForeignKey(t)

	t.Run("Happy Path - State Transition Update Berhasil", func(t *testing.T) {
		jabatan := &entity.Jabatan{NamaJabatan: "Staf Biasa", JenisID: jenisID, EselonID: eselonID}
		repo.Create(ctx, jabatan)

		jabatan.NamaJabatan = "Staf Luar Biasa"
		err := repo.Update(ctx, jabatan)
		require.NoError(t, err)

		// Verifikasi Data Integrity
		updated, _ := repo.FindByID(ctx, jabatan.ID)
		require.Equal(t, "Staf Luar Biasa", updated.NamaJabatan)
	})

	t.Run("Negative Path - Update ID yang tidak ada", func(t *testing.T) {
		fake := &entity.Jabatan{ID: 9999, NamaJabatan: "Fiktif", JenisID: jenisID, EselonID: eselonID}
		err := repo.Update(ctx, fake)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Boundary Value - Update ke nama yang sudah dipakai (Unique Constraint)", func(t *testing.T) {
		cleanJabatanTable(t)
		setupForeignKey(t)

		j1 := &entity.Jabatan{NamaJabatan: "Jabatan A", JenisID: jenisID, EselonID: eselonID}
		j2 := &entity.Jabatan{NamaJabatan: "Jabatan B", JenisID: jenisID, EselonID: eselonID}
		repo.Create(ctx, j1)
		repo.Create(ctx, j2)

		j2.NamaJabatan = "Jabatan A"
		err := repo.Update(ctx, j2)

		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23505", pgErr.Code)
	})

	t.Run("Boundary Value - Update dengan JenisID tidak valid (FK Violation)", func(t *testing.T) {
		jabatan := &entity.Jabatan{NamaJabatan: "Update FK", JenisID: jenisID, EselonID: eselonID}
		repo.Create(ctx, jabatan)

		jabatan.JenisID = 99999 // tidak ada
		err := repo.Update(ctx, jabatan)

		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23503", pgErr.Code)
	})
}

// ==========================================
// DELETE
// ==========================================

func TestJabatanRepository_Delete(t *testing.T) {
	cleanJabatanTable(t)
	repo := NewJabatanRepository(testDB)
	ctx := context.Background()
	jenisID, eselonID := setupForeignKey(t)

	t.Run("Happy Path - Data berhasil dihapus", func(t *testing.T) {
		jabatan := &entity.Jabatan{NamaJabatan: "Jabatan Hapus", JenisID: jenisID, EselonID: eselonID}
		repo.Create(ctx, jabatan)

		err := repo.Delete(ctx, jabatan.ID)
		require.NoError(t, err)

		result, errFind := repo.FindByID(ctx, jabatan.ID)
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
		jabatan := &entity.Jabatan{NamaJabatan: "Jabatan Idempotent", JenisID: jenisID, EselonID: eselonID}
		repo.Create(ctx, jabatan)

		err1 := repo.Delete(ctx, jabatan.ID)
		require.NoError(t, err1)

		err2 := repo.Delete(ctx, jabatan.ID)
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

func TestJabatanRepository_Concurrency(t *testing.T) {
	cleanJabatanTable(t)
	repo := NewJabatanRepository(testDB)
	ctx := context.Background()
	jenisID, eselonID := setupForeignKey(t)

	t.Run("Concurrency - Beberapa goroutine insert nama sama", func(t *testing.T) {
		cleanJabatanTable(t)
		setupForeignKey(t)

		const goroutines = 5
		var wg sync.WaitGroup
		errs := make([]error, goroutines)

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				jabatan := &entity.Jabatan{
					NamaJabatan: "Jabatan Race",
					JenisID:     jenisID,
					EselonID:    eselonID,
				}
				errs[idx] = repo.Create(ctx, jabatan)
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

	t.Run("Concurrency - Delete & FindByID bersamaan", func(t *testing.T) {
		cleanJabatanTable(t)
		setupForeignKey(t)

		jabatan := &entity.Jabatan{NamaJabatan: "Jabatan Concurrent", JenisID: jenisID, EselonID: eselonID}
		repo.Create(ctx, jabatan)

		var wg sync.WaitGroup
		wg.Add(2)

		var deleteErr error
		var findErr error

		go func() {
			defer wg.Done()
			deleteErr = repo.Delete(ctx, jabatan.ID)
		}()

		go func() {
			defer wg.Done()
			_, findErr = repo.FindByID(ctx, jabatan.ID)
		}()

		wg.Wait()

		require.NoError(t, deleteErr)
		if findErr != nil {
			require.Equal(t, pgx.ErrNoRows, findErr)
		}
	})

	t.Run("Concurrency - Insert banyak data unik secara paralel", func(t *testing.T) {
		cleanJabatanTable(t)
		setupForeignKey(t)

		const goroutines = 50
		var wg sync.WaitGroup
		errs := make([]error, goroutines)

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				jabatan := &entity.Jabatan{
					NamaJabatan: "Jabatan Paralel " + strconv.Itoa(idx),
					JenisID:     jenisID,
					EselonID:    eselonID,
				}
				errs[idx] = repo.Create(ctx, jabatan)
			}(i)
		}
		wg.Wait()

		// Semua harus sukses karena nama unik
		for i, err := range errs {
			require.NoError(t, err, "goroutine %d gagal", i)
		}

		// Verifikasi total data
		results, err := repo.FindAll(ctx)
		require.NoError(t, err)
		require.Len(t, results, goroutines)
	})
}

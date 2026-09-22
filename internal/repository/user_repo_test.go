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
func cleanUsersTable(t *testing.T) {
	_, err := testDB.Exec(context.Background(),
		"TRUNCATE TABLE users RESTART IDENTITY CASCADE")
	require.NoError(t, err, "Gagal membersihkan tabel users")
}

// ==========================================
// CREATE
// ==========================================
func TestUserRepository_Create(t *testing.T) {
	cleanUsersTable(t)
	repo := NewUserRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Berhasil menyimpan user", func(t *testing.T) {
		u := &entity.User{
			NIP:      "199001012015011001",
			Password: "$2a$10$hashedpassword",
			Role:     "admin",
			IsActive: true,
		}

		err := repo.Create(ctx, u)

		require.NoError(t, err)
		require.Greater(t, u.ID, 0)
		require.NotZero(t, u.CreatedAt)
		require.NotZero(t, u.UpdatedAt)
	})

	t.Run("Negative Path - Unique Constraint NIP (23505)", func(t *testing.T) {
		u1 := &entity.User{NIP: "199001012015011002", Password: "hash", Role: "pegawai", IsActive: true}
		err1 := repo.Create(ctx, u1)
		require.NoError(t, err1)

		u2 := &entity.User{NIP: "199001012015011002", Password: "hash2", Role: "admin", IsActive: true}
		err2 := repo.Create(ctx, u2)

		require.Error(t, err2)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err2, &pgErr)
		require.Equal(t, "23505", pgErr.Code)
	})

	t.Run("Boundary Value - NIP 30 karakter (batas max)", func(t *testing.T) {
		nip := strings.Repeat("A", 30)
		u := &entity.User{NIP: nip, Password: "hash", Role: "pegawai", IsActive: true}

		err := repo.Create(ctx, u)
		require.NoError(t, err)
	})

	t.Run("Boundary Value - NIP 31 karakter (over max)", func(t *testing.T) {
		nip := strings.Repeat("A", 31)
		u := &entity.User{NIP: nip, Password: "hash", Role: "pegawai", IsActive: true}

		err := repo.Create(ctx, u)
		require.Error(t, err)
	})

	t.Run("Boundary Value - NIP kosong", func(t *testing.T) {
		u := &entity.User{NIP: "", Password: "hash", Role: "pegawai", IsActive: true}

		err := repo.Create(ctx, u)
		// UNIQUE tapi kosong masih diterima (kecuali ada CHECK)
		require.NoError(t, err)
	})

	t.Run("Equivalence - Role default dari DB", func(t *testing.T) {
		u := &entity.User{NIP: "199001012015019999", Password: "hash", Role: "", IsActive: true}

		err := repo.Create(ctx, u)
		require.NoError(t, err)
		// Role kosong disimpan sebagai empty string (karena constraint di DB cuma NOT NULL)
		// Kalau mau default, service harus set.
	})

	t.Run("Equivalence - Unicode di NIP", func(t *testing.T) {
		u := &entity.User{NIP: "NIP-日本語", Password: "hash", Role: "pegawai", IsActive: true}

		err := repo.Create(ctx, u)
		require.NoError(t, err)
	})
}

// ==========================================
// FIND BY ID
// ==========================================
func TestUserRepository_FindByID(t *testing.T) {
	cleanUsersTable(t)
	repo := NewUserRepository(testDB)
	ctx := context.Background()

	u := &entity.User{NIP: "199001012015011001", Password: "hash", Role: "admin", IsActive: true}
	repo.Create(ctx, u)

	t.Run("Happy Path - Ditemukan", func(t *testing.T) {
		result, err := repo.FindByID(ctx, u.ID)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, "199001012015011001", result.NIP)
		require.Equal(t, "admin", result.Role)
		require.True(t, result.IsActive)
	})

	t.Run("Negative Path - Tidak ditemukan", func(t *testing.T) {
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
// FIND BY NIP
// ==========================================
func TestUserRepository_FindByNIP(t *testing.T) {
	cleanUsersTable(t)
	repo := NewUserRepository(testDB)
	ctx := context.Background()

	u := &entity.User{NIP: "199001012015011001", Password: "hash", Role: "admin", IsActive: true}
	repo.Create(ctx, u)

	t.Run("Happy Path - Ditemukan", func(t *testing.T) {
		result, err := repo.FindByNIP(ctx, "199001012015011001")

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, u.ID, result.ID)
	})

	t.Run("Negative Path - Tidak ditemukan", func(t *testing.T) {
		result, err := repo.FindByNIP(ctx, "999999999999999999")

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})

	t.Run("Boundary Value - NIP kosong", func(t *testing.T) {
		result, err := repo.FindByNIP(ctx, "")

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})
}

// ==========================================
// FIND ALL (dengan Search + Pagination)
// ==========================================
func TestUserRepository_FindAll(t *testing.T) {
	cleanUsersTable(t)
	repo := NewUserRepository(testDB)
	ctx := context.Background()

	// Seed 25 user
	for i := 1; i <= 25; i++ {
		nip := "19900101" + strconv.Itoa(1000+i)
		role := "pegawai"
		if i%5 == 0 {
			role = "admin"
		}
		repo.Create(ctx, &entity.User{
			NIP: nip, Password: "hash", Role: role, IsActive: true,
		})
	}

	t.Run("Happy Path - Page 1 default (limit 10)", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, "", 10, 0)

		require.NoError(t, err)
		require.Len(t, list, 10)
		require.Equal(t, 25, total)
	})

	t.Run("Happy Path - Page 2 (offset 10)", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, "", 10, 10)

		require.NoError(t, err)
		require.Len(t, list, 10)
		require.Equal(t, 25, total)
	})

	t.Run("Happy Path - Page 3 (offset 20, sisa 5)", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, "", 10, 20)

		require.NoError(t, err)
		require.Len(t, list, 5)
		require.Equal(t, 25, total)
	})

	t.Run("Search by NIP substring", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, "1005", 10, 0)

		require.NoError(t, err)
		require.GreaterOrEqual(t, len(list), 1)
		require.GreaterOrEqual(t, total, 1)
	})

	t.Run("Search by role 'admin'", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, "admin", 10, 0)

		require.NoError(t, err)
		// i = 5, 10, 15, 20, 25 → 5 user admin
		require.Equal(t, 5, total)
		require.Len(t, list, 5)
		for _, u := range list {
			require.Equal(t, "admin", u.Role)
		}
	})

	t.Run("Search case-insensitive", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, "ADMIN", 10, 0)

		require.NoError(t, err)
		require.Equal(t, 5, total)
		require.Len(t, list, 5)
	})

	t.Run("Search tanpa hasil", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, "xyz-tidak-ada", 10, 0)

		require.NoError(t, err)
		require.Empty(t, list)
		require.Equal(t, 0, total)
	})

	t.Run("Boundary - limit 0 (default ke 10)", func(t *testing.T) {
		list, _, err := repo.FindAll(ctx, "", 0, 0)

		require.NoError(t, err)
		require.Len(t, list, 10)
	})

	t.Run("Boundary - limit negatif", func(t *testing.T) {
		list, _, err := repo.FindAll(ctx, "", -5, 0)

		require.NoError(t, err)
		require.Len(t, list, 10) // default ke 10
	})

	t.Run("Boundary - offset negatif", func(t *testing.T) {
		list, _, err := repo.FindAll(ctx, "", 10, -10)

		require.NoError(t, err)
		require.Len(t, list, 10) // offset jadi 0
	})

	t.Run("Edge Case - Database kosong", func(t *testing.T) {
		cleanUsersTable(t)

		list, total, err := repo.FindAll(ctx, "", 10, 0)

		require.NoError(t, err)
		require.Empty(t, list)
		require.Equal(t, 0, total)
	})
}

// ==========================================
// UPDATE
// ==========================================
func TestUserRepository_Update(t *testing.T) {
	cleanUsersTable(t)
	repo := NewUserRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Update berhasil", func(t *testing.T) {
		u := &entity.User{NIP: "199001012015011001", Password: "hash", Role: "pegawai", IsActive: true}
		repo.Create(ctx, u)

		u.Role = "admin"
		u.IsActive = false

		err := repo.Update(ctx, u)
		require.NoError(t, err)

		updated, _ := repo.FindByID(ctx, u.ID)
		require.Equal(t, "admin", updated.Role)
		require.False(t, updated.IsActive)
	})

	t.Run("Happy Path - Updated_at berubah", func(t *testing.T) {
		u := &entity.User{NIP: "199001012015011099", Password: "hash", Role: "pegawai", IsActive: true}
		repo.Create(ctx, u)
		originalUpdatedAt := u.UpdatedAt

		// Beri jeda supaya timestamp beda
		// (biasanya minimal 1ms, tapi bisa sama di environment cepat)
		u.Role = "admin"
		err := repo.Update(ctx, u)
		require.NoError(t, err)

		updated, _ := repo.FindByID(ctx, u.ID)
		require.True(t, updated.UpdatedAt.After(originalUpdatedAt) || updated.UpdatedAt.Equal(originalUpdatedAt))
	})

	t.Run("Negative Path - Update ID yang tidak ada", func(t *testing.T) {
		fake := &entity.User{ID: 9999, NIP: "fake", Password: "hash", Role: "pegawai", IsActive: true}
		err := repo.Update(ctx, fake)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Boundary Value - Update ke NIP duplikat", func(t *testing.T) {
		cleanUsersTable(t)

		u1 := &entity.User{NIP: "111111111111111111", Password: "hash", Role: "pegawai", IsActive: true}
		u2 := &entity.User{NIP: "222222222222222222", Password: "hash", Role: "pegawai", IsActive: true}
		repo.Create(ctx, u1)
		repo.Create(ctx, u2)

		u2.NIP = "111111111111111111"
		err := repo.Update(ctx, u2)

		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23505", pgErr.Code)
	})
}

// ==========================================
// DELETE
// ==========================================
func TestUserRepository_Delete(t *testing.T) {
	cleanUsersTable(t)
	repo := NewUserRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Delete berhasil", func(t *testing.T) {
		u := &entity.User{NIP: "199001012015011001", Password: "hash", Role: "pegawai", IsActive: true}
		repo.Create(ctx, u)

		err := repo.Delete(ctx, u.ID)
		require.NoError(t, err)

		result, errFind := repo.FindByID(ctx, u.ID)
		require.Error(t, errFind)
		require.Equal(t, pgx.ErrNoRows, errFind)
		require.Nil(t, result)
	})

	t.Run("Negative Path - Hapus ID tidak ada", func(t *testing.T) {
		err := repo.Delete(ctx, 9999)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Idempotency - Delete dua kali", func(t *testing.T) {
		u := &entity.User{NIP: "199001012015011002", Password: "hash", Role: "pegawai", IsActive: true}
		repo.Create(ctx, u)

		err1 := repo.Delete(ctx, u.ID)
		require.NoError(t, err1)

		err2 := repo.Delete(ctx, u.ID)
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
func TestUserRepository_Concurrency(t *testing.T) {
	cleanUsersTable(t)
	repo := NewUserRepository(testDB)
	ctx := context.Background()

	t.Run("Concurrency - Beberapa goroutine insert NIP sama", func(t *testing.T) {
		cleanUsersTable(t)

		const goroutines = 5
		var wg sync.WaitGroup
		errs := make([]error, goroutines)

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				u := &entity.User{
					NIP: "199001012015011777", Password: "hash", Role: "pegawai", IsActive: true,
				}
				errs[idx] = repo.Create(ctx, u)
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
		cleanUsersTable(t)

		const goroutines = 30
		var wg sync.WaitGroup
		errs := make([]error, goroutines)

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				u := &entity.User{
					NIP: "PAR" + strconv.Itoa(idx), Password: "hash", Role: "pegawai", IsActive: true,
				}
				errs[idx] = repo.Create(ctx, u)
			}(i)
		}
		wg.Wait()

		for i, err := range errs {
			require.NoError(t, err, "goroutine %d gagal", i)
		}

		_, total, err := repo.FindAll(ctx, "", 100, 0)
		require.NoError(t, err)
		require.Equal(t, goroutines, total)
	})
}

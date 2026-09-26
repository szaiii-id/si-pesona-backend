package repository

import (
	"context"
	"fmt"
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
// cleanUsersTable + seed pegawai (karena users butuh pegawai_id).
func cleanUsersTable(t *testing.T) {
	_, err := testDB.Exec(context.Background(),
		"TRUNCATE TABLE users, pegawai RESTART IDENTITY CASCADE")
	require.NoError(t, err, "Gagal membersihkan tabel users & pegawai")
}

// seedPegawaiForUser membuat 1 pegawai untuk test user.
// Return pegawaiID.
func seedPegawaiForUser(t *testing.T, nip string) int {
	ctx := context.Background()

	// Pastikan status_pegawai ada
	_, err := testDB.Exec(ctx, `
		INSERT INTO status_pegawai (id, nama_status) VALUES (1, 'Aktif')
		ON CONFLICT (id) DO NOTHING;
	`)
	require.NoError(t, err, "Gagal seed status_pegawai")

	// Insert pegawai
	var pegawaiID int
	err = testDB.QueryRow(ctx, `
		INSERT INTO pegawai (nip, nama, status_pegawai_id)
		VALUES ($1, $2, 1)
		RETURNING id
	`, nip, "Pegawai Test").Scan(&pegawaiID)
	require.NoError(t, err, "Gagal seed pegawai")

	return pegawaiID
}

// ==========================================
// CREATE
// ==========================================
func TestUserRepository_Create(t *testing.T) {
	cleanUsersTable(t)
	repo := NewUserRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Berhasil menyimpan user", func(t *testing.T) {
		pegawaiID := seedPegawaiForUser(t, "199001012015011001")

		u := &entity.User{
			PegawaiID:          pegawaiID,
			Password:           "$2a$10$hashedpassword",
			Role:               "admin",
			IsActive:           true,
			MustChangePassword: true,
		}

		err := repo.Create(ctx, u)

		require.NoError(t, err)
		require.Greater(t, u.ID, 0)
		require.NotZero(t, u.CreatedAt)
		require.NotZero(t, u.UpdatedAt)
	})

	t.Run("Negative Path - Unique Constraint pegawai_id (23505)", func(t *testing.T) {
		pegawaiID := seedPegawaiForUser(t, "199001012015011002")

		u1 := &entity.User{PegawaiID: pegawaiID, Password: "hash", Role: "pegawai", IsActive: true}
		err1 := repo.Create(ctx, u1)
		require.NoError(t, err1)

		// Coba insert user kedua dengan pegawai_id sama
		u2 := &entity.User{PegawaiID: pegawaiID, Password: "hash2", Role: "admin", IsActive: true}
		err2 := repo.Create(ctx, u2)

		require.Error(t, err2)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err2, &pgErr)
		require.Equal(t, "23505", pgErr.Code)
	})

	t.Run("Negative Path - FK pegawai_id tidak ada (23503)", func(t *testing.T) {
		u := &entity.User{
			PegawaiID: 99999,
			Password:  "hash",
			Role:      "pegawai",
			IsActive:  true,
		}

		err := repo.Create(ctx, u)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23503", pgErr.Code)
	})
}

// ==========================================
// FIND BY ID
// ==========================================
func TestUserRepository_FindByID(t *testing.T) {
	cleanUsersTable(t)
	repo := NewUserRepository(testDB)
	ctx := context.Background()

	nip := "199001012015011001"
	pegawaiID := seedPegawaiForUser(t, nip)

	u := &entity.User{PegawaiID: pegawaiID, Password: "hash", Role: "admin", IsActive: true}
	repo.Create(ctx, u)

	t.Run("Happy Path - Ditemukan (join ke pegawai)", func(t *testing.T) {
		result, err := repo.FindByID(ctx, u.ID)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, nip, result.NIP) // ← NIP dari join pegawai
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
// FIND BY PEGAWAI ID
// ==========================================
func TestUserRepository_FindByPegawaiID(t *testing.T) {
	cleanUsersTable(t)
	repo := NewUserRepository(testDB)
	ctx := context.Background()

	nip := "199001012015011001"
	pegawaiID := seedPegawaiForUser(t, nip)

	u := &entity.User{PegawaiID: pegawaiID, Password: "hash", Role: "admin", IsActive: true}
	repo.Create(ctx, u)

	t.Run("Happy Path - Ditemukan", func(t *testing.T) {
		result, err := repo.FindByPegawaiID(ctx, pegawaiID)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, u.ID, result.ID)
		require.Equal(t, pegawaiID, result.PegawaiID)
	})

	t.Run("Negative Path - Tidak ditemukan", func(t *testing.T) {
		result, err := repo.FindByPegawaiID(ctx, 99999)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})
}

// ==========================================
// FIND BY NIP (join ke pegawai)
// ==========================================
func TestUserRepository_FindByNIP(t *testing.T) {
	cleanUsersTable(t)
	repo := NewUserRepository(testDB)
	ctx := context.Background()

	nip := "199001012015011001"
	pegawaiID := seedPegawaiForUser(t, nip)

	u := &entity.User{PegawaiID: pegawaiID, Password: "hash", Role: "admin", IsActive: true}
	repo.Create(ctx, u)

	t.Run("Happy Path - Ditemukan", func(t *testing.T) {
		result, err := repo.FindByNIP(ctx, nip)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, u.ID, result.ID)
		require.Equal(t, nip, result.NIP)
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

	// Seed 25 user (dengan pegawai masing-masing)
	for i := 1; i <= 25; i++ {
		nip := fmt.Sprintf("19900101%06d", 1000+i)
		pegawaiID := seedPegawaiForUser(t, nip)
		role := "pegawai"
		if i%5 == 0 {
			role = "admin"
		}
		repo.Create(ctx, &entity.User{
			PegawaiID: pegawaiID, Password: "hash", Role: role, IsActive: true,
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

	t.Run("Boundary - offset negatif", func(t *testing.T) {
		list, _, err := repo.FindAll(ctx, "", 10, -10)

		require.NoError(t, err)
		require.Len(t, list, 10)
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
		pegawaiID := seedPegawaiForUser(t, "199001012015011001")

		u := &entity.User{PegawaiID: pegawaiID, Password: "hash", Role: "pegawai", IsActive: true, MustChangePassword: true}
		repo.Create(ctx, u)

		u.Role = "admin"
		u.IsActive = false
		u.MustChangePassword = false

		err := repo.Update(ctx, u)
		require.NoError(t, err)

		updated, _ := repo.FindByID(ctx, u.ID)
		require.Equal(t, "admin", updated.Role)
		require.False(t, updated.IsActive)
		require.False(t, updated.MustChangePassword)
	})

	t.Run("Negative Path - Update ID yang tidak ada", func(t *testing.T) {
		fake := &entity.User{ID: 9999, PegawaiID: 1, Password: "hash", Role: "pegawai", IsActive: true}
		err := repo.Update(ctx, fake)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})
}

// ==========================================
// UPDATE LAST LOGIN
// ==========================================
func TestUserRepository_UpdateLastLogin(t *testing.T) {
	cleanUsersTable(t)
	repo := NewUserRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Update last_login_at berhasil", func(t *testing.T) {
		pegawaiID := seedPegawaiForUser(t, "199001012015011099")

		u := &entity.User{PegawaiID: pegawaiID, Password: "hash", Role: "pegawai", IsActive: true}
		repo.Create(ctx, u)

		err := repo.UpdateLastLogin(ctx, u.ID)
		require.NoError(t, err)

		updated, _ := repo.FindByID(ctx, u.ID)
		require.NotNil(t, updated.LastLoginAt)
	})

	t.Run("Negative Path - Update ID tidak ada", func(t *testing.T) {
		err := repo.UpdateLastLogin(ctx, 9999)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})
}

// ==========================================
// SOFT DELETE
// ==========================================
func TestUserRepository_SoftDelete(t *testing.T) {
	cleanUsersTable(t)
	repo := NewUserRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Soft delete berhasil", func(t *testing.T) {
		pegawaiID := seedPegawaiForUser(t, "199001012015011001")

		u := &entity.User{PegawaiID: pegawaiID, Password: "hash", Role: "pegawai", IsActive: true}
		repo.Create(ctx, u)

		err := repo.SoftDelete(ctx, u.ID, 1)
		require.NoError(t, err)

		// Verifikasi: FindByID tidak menemukan
		result, errFind := repo.FindByID(ctx, u.ID)
		require.Error(t, errFind)
		require.Equal(t, pgx.ErrNoRows, errFind)
		require.Nil(t, result)

		// Verifikasi: data masih ada di DB (deleted_at terisi)
		var deletedAt *string
		testDB.QueryRow(ctx, "SELECT deleted_at::text FROM users WHERE id = $1", u.ID).Scan(&deletedAt)
		require.NotNil(t, deletedAt)
	})

	t.Run("Negative Path - Soft delete ID tidak ada", func(t *testing.T) {
		err := repo.SoftDelete(ctx, 9999, 1)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Idempotency - Soft delete dua kali", func(t *testing.T) {
		pegawaiID := seedPegawaiForUser(t, "199001012015011002")

		u := &entity.User{PegawaiID: pegawaiID, Password: "hash", Role: "pegawai", IsActive: true}
		repo.Create(ctx, u)

		err1 := repo.SoftDelete(ctx, u.ID, 1)
		require.NoError(t, err1)

		err2 := repo.SoftDelete(ctx, u.ID, 1)
		require.Equal(t, pgx.ErrNoRows, err2)
	})
}

// ==========================================
// CONCURRENCY
// ==========================================
func TestUserRepository_Concurrency(t *testing.T) {
	cleanUsersTable(t)
	repo := NewUserRepository(testDB)
	ctx := context.Background()

	t.Run("Concurrency - Beberapa goroutine insert pegawai_id sama", func(t *testing.T) {
		cleanUsersTable(t)

		// Buat 1 pegawai — semua goroutine coba pakai pegawai_id ini
		pegawaiID := seedPegawaiForUser(t, "199001012015011777")

		const goroutines = 5
		var wg sync.WaitGroup
		errs := make([]error, goroutines)

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				u := &entity.User{
					PegawaiID: pegawaiID, Password: "hash", Role: "pegawai", IsActive: true,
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
				// ✅ FIXED: NIP hanya digit (constraint check_nip_format = ^[0-9]+$)
				// Sebelumnya: "PAR" + strconv.Itoa(idx) → melanggar constraint
				nip := fmt.Sprintf("19900101%06d", 900000+idx)
				pegawaiID := seedPegawaiForUser(t, nip)

				u := &entity.User{
					PegawaiID: pegawaiID, Password: "hash", Role: "pegawai", IsActive: true,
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

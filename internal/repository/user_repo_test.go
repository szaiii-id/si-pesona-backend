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
func cleanUsersTable(t *testing.T) {
	_, err := testDB.Exec(context.Background(),
		"TRUNCATE TABLE audit_user, users, pegawai RESTART IDENTITY CASCADE")
	require.NoError(t, err, "Gagal membersihkan tabel users & pegawai")
}

func seedPegawaiForUser(t *testing.T, nip string) int {
	ctx := context.Background()

	_, err := testDB.Exec(ctx, `
		INSERT INTO status_pegawai (id, nama_status) VALUES (1, 'Aktif')
		ON CONFLICT (id) DO NOTHING;
	`)
	require.NoError(t, err, "Gagal seed status_pegawai")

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
		require.Equal(t, nip, result.NIP)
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
// FIND BY NIP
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
// FIND ALL
// ==========================================
func TestUserRepository_FindAll(t *testing.T) {
	cleanUsersTable(t)
	repo := NewUserRepository(testDB)
	ctx := context.Background()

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

		result, errFind := repo.FindByID(ctx, u.ID)
		require.Error(t, errFind)
		require.Equal(t, pgx.ErrNoRows, errFind)
		require.Nil(t, result)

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

// ==========================================
// 7. METHOD BARU — USER MANAGEMENT
// ==========================================

// FindAllWithFilter — test filter search, role, is_active
func TestUserRepository_FindAllWithFilter(t *testing.T) {
	cleanUsersTable(t)
	repo := NewUserRepository(testDB)
	ctx := context.Background()

	// Seed: 10 user
	// - 5 pegawai aktif
	// - 3 admin aktif
	// - 2 pegawai nonaktif
	for i := 1; i <= 10; i++ {
		nip := fmt.Sprintf("19900101%06d", 2000+i)
		pegawaiID := seedPegawaiForUser(t, nip)

		role := "pegawai"
		isActive := true

		if i > 5 && i <= 8 {
			role = "admin"
		}
		if i > 8 {
			isActive = false
		}

		repo.Create(ctx, &entity.User{
			PegawaiID: pegawaiID, Password: "hash", Role: role, IsActive: isActive,
		})
	}

	t.Run("Happy Path - Tanpa filter (semua user)", func(t *testing.T) {
		list, total, err := repo.FindAllWithFilter(ctx, "", "", nil, 10, 0)

		require.NoError(t, err)
		require.Len(t, list, 10)
		require.Equal(t, 10, total)
	})

	t.Run("Filter by role 'pegawai'", func(t *testing.T) {
		list, total, err := repo.FindAllWithFilter(ctx, "", "pegawai", nil, 10, 0)

		require.NoError(t, err)
		require.Equal(t, 7, total)
		for _, u := range list {
			require.Equal(t, "pegawai", u.Role)
		}
	})

	t.Run("Filter by role 'admin'", func(t *testing.T) {
		list, total, err := repo.FindAllWithFilter(ctx, "", "admin", nil, 10, 0)

		require.NoError(t, err)
		require.Equal(t, 3, total)
		for _, u := range list {
			require.Equal(t, "admin", u.Role)
		}
	})

	t.Run("Filter by is_active=true", func(t *testing.T) {
		active := true
		list, total, err := repo.FindAllWithFilter(ctx, "", "", &active, 10, 0)

		require.NoError(t, err)
		require.Equal(t, 8, total)
		for _, u := range list {
			require.True(t, u.IsActive)
		}
	})

	t.Run("Filter by is_active=false", func(t *testing.T) {
		inactive := false
		list, total, err := repo.FindAllWithFilter(ctx, "", "", &inactive, 10, 0)

		require.NoError(t, err)
		require.Equal(t, 2, total)
		for _, u := range list {
			require.False(t, u.IsActive)
		}
	})

	t.Run("Kombinasi role + is_active", func(t *testing.T) {
		active := true
		list, total, err := repo.FindAllWithFilter(ctx, "", "pegawai", &active, 10, 0)

		require.NoError(t, err)
		require.Equal(t, 5, total)
		for _, u := range list {
			require.Equal(t, "pegawai", u.Role)
			require.True(t, u.IsActive)
		}
	})

	t.Run("Search by NIP substring", func(t *testing.T) {
		list, total, err := repo.FindAllWithFilter(ctx, "2003", "", nil, 10, 0)

		require.NoError(t, err)
		require.GreaterOrEqual(t, total, 1)
		require.GreaterOrEqual(t, len(list), 1)
	})

	t.Run("Filter tidak ada hasil", func(t *testing.T) {
		list, total, err := repo.FindAllWithFilter(ctx, "", "pimpinan", nil, 10, 0)

		require.NoError(t, err)
		require.Empty(t, list)
		require.Equal(t, 0, total)
	})
}

// UpdateRole
func TestUserRepository_UpdateRole(t *testing.T) {
	cleanUsersTable(t)
	repo := NewUserRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Update role berhasil", func(t *testing.T) {
		pegawaiID := seedPegawaiForUser(t, "199001012015011001")

		u := &entity.User{PegawaiID: pegawaiID, Password: "hash", Role: "pegawai", IsActive: true}
		repo.Create(ctx, u)

		err := repo.UpdateRole(ctx, u.ID, "admin", 1)
		require.NoError(t, err)

		updated, _ := repo.FindByID(ctx, u.ID)
		require.Equal(t, "admin", updated.Role)
	})

	t.Run("Negative Path - User tidak ada", func(t *testing.T) {
		err := repo.UpdateRole(ctx, 9999, "admin", 1)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})
}

// UpdateStatus
func TestUserRepository_UpdateStatus(t *testing.T) {
	cleanUsersTable(t)
	repo := NewUserRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Nonaktifkan user", func(t *testing.T) {
		pegawaiID := seedPegawaiForUser(t, "199001012015011001")

		u := &entity.User{PegawaiID: pegawaiID, Password: "hash", Role: "pegawai", IsActive: true}
		repo.Create(ctx, u)

		err := repo.UpdateStatus(ctx, u.ID, false, 1)
		require.NoError(t, err)

		updated, _ := repo.FindByID(ctx, u.ID)
		require.False(t, updated.IsActive)
	})

	t.Run("Happy Path - Aktifkan user", func(t *testing.T) {
		pegawaiID := seedPegawaiForUser(t, "199001012015011002")

		u := &entity.User{PegawaiID: pegawaiID, Password: "hash", Role: "pegawai", IsActive: false}
		repo.Create(ctx, u)

		err := repo.UpdateStatus(ctx, u.ID, true, 1)
		require.NoError(t, err)

		updated, _ := repo.FindByID(ctx, u.ID)
		require.True(t, updated.IsActive)
	})

	t.Run("Negative Path - User tidak ada", func(t *testing.T) {
		err := repo.UpdateStatus(ctx, 9999, false, 1)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})
}

// ResetPassword
func TestUserRepository_ResetPassword(t *testing.T) {
	cleanUsersTable(t)
	repo := NewUserRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Reset password berhasil", func(t *testing.T) {
		pegawaiID := seedPegawaiForUser(t, "199001012015011001")

		u := &entity.User{
			PegawaiID: pegawaiID, Password: "hash-lama",
			Role: "pegawai", IsActive: true, MustChangePassword: false,
		}
		repo.Create(ctx, u)

		err := repo.ResetPassword(ctx, u.ID, "hash-baru", true, 1)
		require.NoError(t, err)

		updated, _ := repo.FindByID(ctx, u.ID)
		require.Equal(t, "hash-baru", updated.Password)
		require.True(t, updated.MustChangePassword)
	})

	t.Run("Negative Path - User tidak ada", func(t *testing.T) {
		err := repo.ResetPassword(ctx, 9999, "hash", true, 1)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})
}

// FindPegawaiWithoutUser
func TestUserRepository_FindPegawaiWithoutUser(t *testing.T) {
	cleanUsersTable(t)
	repo := NewUserRepository(testDB)
	ctx := context.Background()

	// Seed 5 pegawai
	pegawaiIDs := make([]int, 5)
	for i := 0; i < 5; i++ {
		nip := fmt.Sprintf("19900101%06d", 3000+i)
		pegawaiIDs[i] = seedPegawaiForUser(t, nip)
	}

	// Bikin user untuk pegawai ke-1 dan ke-3
	repo.Create(ctx, &entity.User{PegawaiID: pegawaiIDs[0], Password: "hash", Role: "pegawai", IsActive: true})
	repo.Create(ctx, &entity.User{PegawaiID: pegawaiIDs[2], Password: "hash", Role: "pegawai", IsActive: true})

	t.Run("Happy Path - Hanya tampil pegawai tanpa user", func(t *testing.T) {
		list, err := repo.FindPegawaiWithoutUser(ctx, "", 50)

		require.NoError(t, err)
		require.Len(t, list, 3)

		// Pastikan pegawai yang sudah punya user TIDAK muncul
		for _, p := range list {
			require.NotEqual(t, pegawaiIDs[0], p.ID)
			require.NotEqual(t, pegawaiIDs[2], p.ID)
		}
	})

	t.Run("Search by NIP", func(t *testing.T) {
		list, err := repo.FindPegawaiWithoutUser(ctx, "3001", 50)

		require.NoError(t, err)
		require.GreaterOrEqual(t, len(list), 1)
	})

	t.Run("Semua pegawai sudah punya user", func(t *testing.T) {
		// Bikin user untuk semua pegawai
		repo.Create(ctx, &entity.User{PegawaiID: pegawaiIDs[1], Password: "hash", Role: "pegawai", IsActive: true})
		repo.Create(ctx, &entity.User{PegawaiID: pegawaiIDs[3], Password: "hash", Role: "pegawai", IsActive: true})
		repo.Create(ctx, &entity.User{PegawaiID: pegawaiIDs[4], Password: "hash", Role: "pegawai", IsActive: true})

		list, err := repo.FindPegawaiWithoutUser(ctx, "", 50)

		require.NoError(t, err)
		require.Empty(t, list)
	})
}

// CountByRole
func TestUserRepository_CountByRole(t *testing.T) {
	cleanUsersTable(t)
	repo := NewUserRepository(testDB)
	ctx := context.Background()

	// Seed: 2 admin aktif, 1 admin nonaktif, 3 pegawai aktif
	roles := []struct {
		role     string
		isActive bool
	}{
		{"admin", true},
		{"admin", true},
		{"admin", false},
		{"pegawai", true},
		{"pegawai", true},
		{"pegawai", true},
	}

	for i, r := range roles {
		nip := fmt.Sprintf("19900101%06d", 4000+i)
		pegawaiID := seedPegawaiForUser(t, nip)
		repo.Create(ctx, &entity.User{
			PegawaiID: pegawaiID, Password: "hash", Role: r.role, IsActive: r.isActive,
		})
	}

	t.Run("Count admin aktif (2)", func(t *testing.T) {
		count, err := repo.CountByRole(ctx, "admin")

		require.NoError(t, err)
		require.Equal(t, 2, count)
	})

	t.Run("Count pegawai aktif (3)", func(t *testing.T) {
		count, err := repo.CountByRole(ctx, "pegawai")

		require.NoError(t, err)
		require.Equal(t, 3, count)
	})

	t.Run("Count role yang tidak ada (0)", func(t *testing.T) {
		count, err := repo.CountByRole(ctx, "pimpinan")

		require.NoError(t, err)
		require.Equal(t, 0, count)
	})
}

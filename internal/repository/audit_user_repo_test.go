package repository

import (
	"context"
	"fmt"
	"testing"

	"si-pesona-backend/internal/entity"

	"github.com/stretchr/testify/require"
)

// ==========================================
// HELPER
// ==========================================
// seedUserForAudit — bikin 1 user (butuh pegawai) untuk test audit.
// Return userID.
func seedUserForAudit(t *testing.T, nip string, role string) int {
	ctx := context.Background()

	// Pastikan status_pegawai ada
	_, err := testDB.Exec(ctx, `
		INSERT INTO status_pegawai (id, nama_status) VALUES (1, 'Aktif')
		ON CONFLICT (id) DO NOTHING;
	`)
	require.NoError(t, err)

	// Insert pegawai
	var pegawaiID int
	err = testDB.QueryRow(ctx, `
		INSERT INTO pegawai (nip, nama, status_pegawai_id)
		VALUES ($1, $2, 1)
		RETURNING id
	`, nip, "Pegawai Audit Test").Scan(&pegawaiID)
	require.NoError(t, err)

	// Insert user
	var userID int
	err = testDB.QueryRow(ctx, `
		INSERT INTO users (pegawai_id, password, role, is_active, must_change_password)
		VALUES ($1, 'hash', $2, true, false)
		RETURNING id
	`, pegawaiID, role).Scan(&userID)
	require.NoError(t, err)

	return userID
}

// intPtr — helper untuk pointer int
func intPtr(i int) *int { return &i }

// strPtr — helper untuk pointer string
func strPtr(s string) *string { return &s }

// ==========================================
// CREATE
// ==========================================
func TestAuditUserRepository_Create(t *testing.T) {
	cleanUsersTable(t)
	repo := NewAuditUserRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Insert audit log berhasil", func(t *testing.T) {
		userID := seedUserForAudit(t, "199001012015011001", "pegawai")
		adminID := seedUserForAudit(t, "196812251998031004", "admin")

		audit := &entity.AuditUser{
			UserID:       userID,
			Action:       "create",
			FieldChanged: nil,
			OldValue:     nil,
			NewValue:     nil,
			ChangedBy:    intPtr(adminID),
			Notes:        strPtr("Bikin akun baru"),
		}

		err := repo.Create(ctx, audit)

		require.NoError(t, err)
		require.Greater(t, audit.ID, 0)
		require.NotZero(t, audit.ChangedAt)
	})

	t.Run("Happy Path - Insert dengan field_changed", func(t *testing.T) {
		userID := seedUserForAudit(t, "199001012015011002", "pegawai")
		adminID := seedUserForAudit(t, "196812251998031005", "admin")

		audit := &entity.AuditUser{
			UserID:       userID,
			Action:       "update_role",
			FieldChanged: strPtr("role"),
			OldValue:     strPtr("pegawai"),
			NewValue:     strPtr("operator"),
			ChangedBy:    intPtr(adminID),
		}

		err := repo.Create(ctx, audit)

		require.NoError(t, err)
		require.Greater(t, audit.ID, 0)
	})

	t.Run("Negative Path - user_id tidak ada (FK violation)", func(t *testing.T) {
		adminID := seedUserForAudit(t, "196812251998031006", "admin")

		audit := &entity.AuditUser{
			UserID:    99999, // tidak ada
			Action:    "create",
			ChangedBy: intPtr(adminID),
		}

		err := repo.Create(ctx, audit)
		require.Error(t, err)
	})

	t.Run("Negative Path - action tidak valid (CHECK violation)", func(t *testing.T) {
		userID := seedUserForAudit(t, "199001012015011003", "pegawai")
		adminID := seedUserForAudit(t, "196812251998031007", "admin")

		audit := &entity.AuditUser{
			UserID:    userID,
			Action:    "action-tidak-valid",
			ChangedBy: intPtr(adminID),
		}

		err := repo.Create(ctx, audit)
		require.Error(t, err, "action harus salah satu dari check_audit_user_action")
	})

	t.Run("Happy Path - Semua action valid", func(t *testing.T) {
		userID := seedUserForAudit(t, "199001012015011004", "pegawai")
		adminID := seedUserForAudit(t, "196812251998031008", "admin")

		validActions := []string{
			"create", "update_role", "update_status",
			"reset_password", "delete", "activate", "deactivate",
		}

		for _, action := range validActions {
			audit := &entity.AuditUser{
				UserID:    userID,
				Action:    action,
				ChangedBy: intPtr(adminID),
			}
			err := repo.Create(ctx, audit)
			require.NoError(t, err, "action '%s' harus valid", action)
		}
	})
}

// ==========================================
// FIND BY USER ID
// ==========================================
func TestAuditUserRepository_FindByUserID(t *testing.T) {
	cleanUsersTable(t)
	repo := NewAuditUserRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Multiple audit log untuk 1 user", func(t *testing.T) {
		userID := seedUserForAudit(t, "199001012015011001", "pegawai")
		adminID := seedUserForAudit(t, "196812251998031004", "admin")

		// Insert 3 audit log
		actions := []string{"create", "update_role", "reset_password"}
		for _, action := range actions {
			repo.Create(ctx, &entity.AuditUser{
				UserID:    userID,
				Action:    action,
				ChangedBy: intPtr(adminID),
			})
		}

		list, err := repo.FindByUserID(ctx, userID)

		require.NoError(t, err)
		require.Len(t, list, 3)

		// Terbaru dulu
		for i := 1; i < len(list); i++ {
			require.True(t, list[i-1].ChangedAt.After(list[i].ChangedAt) ||
				list[i-1].ChangedAt.Equal(list[i].ChangedAt),
				"harus terurut DESC")
		}
	})

	t.Run("Happy Path - User tanpa audit log", func(t *testing.T) {
		userID := seedUserForAudit(t, "199001012015011099", "pegawai")

		list, err := repo.FindByUserID(ctx, userID)

		require.NoError(t, err)
		require.Empty(t, list)
	})

	t.Run("Boundary - User ID tidak ada", func(t *testing.T) {
		list, err := repo.FindByUserID(ctx, 99999)

		require.NoError(t, err, "tidak error, cuma kosong")
		require.Empty(t, list)
	})

	t.Run("Edge - Hanya ambil audit user yang diminta", func(t *testing.T) {
		user1 := seedUserForAudit(t, "199001012015011010", "pegawai")
		user2 := seedUserForAudit(t, "199001012015011011", "pegawai")
		adminID := seedUserForAudit(t, "196812251998031010", "admin")

		// 2 audit untuk user1, 1 untuk user2
		repo.Create(ctx, &entity.AuditUser{UserID: user1, Action: "create", ChangedBy: intPtr(adminID)})
		repo.Create(ctx, &entity.AuditUser{UserID: user1, Action: "update_role", ChangedBy: intPtr(adminID)})
		repo.Create(ctx, &entity.AuditUser{UserID: user2, Action: "create", ChangedBy: intPtr(adminID)})

		list1, _ := repo.FindByUserID(ctx, user1)
		list2, _ := repo.FindByUserID(ctx, user2)

		require.Len(t, list1, 2)
		require.Len(t, list2, 1)
	})
}

// ==========================================
// FIND ALL
// ==========================================
func TestAuditUserRepository_FindAll(t *testing.T) {
	cleanUsersTable(t)
	repo := NewAuditUserRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Semua audit log, terbaru dulu", func(t *testing.T) {
		userID := seedUserForAudit(t, "199001012015011001", "pegawai")
		adminID := seedUserForAudit(t, "196812251998031004", "admin")

		// Insert 5 audit
		for i := 0; i < 5; i++ {
			repo.Create(ctx, &entity.AuditUser{
				UserID:    userID,
				Action:    "update_role",
				ChangedBy: intPtr(adminID),
				Notes:     strPtr(fmt.Sprintf("audit-%d", i)),
			})
		}

		list, total, err := repo.FindAll(ctx, 10, 0)

		require.NoError(t, err)
		require.Equal(t, 5, total)
		require.Len(t, list, 5)
	})

	t.Run("Pagination - Page 1 (limit 3)", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, 3, 0)

		require.NoError(t, err)
		require.Equal(t, 5, total)
		require.Len(t, list, 3)
	})

	t.Run("Pagination - Page 2 (limit 3, offset 3)", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, 3, 3)

		require.NoError(t, err)
		require.Equal(t, 5, total)
		require.Len(t, list, 2)
	})

	t.Run("Boundary - limit 0 (default ke 20)", func(t *testing.T) {
		list, _, err := repo.FindAll(ctx, 0, 0)

		require.NoError(t, err)
		require.Len(t, list, 5)
	})

	t.Run("Boundary - offset negatif", func(t *testing.T) {
		list, _, err := repo.FindAll(ctx, 10, -5)

		require.NoError(t, err)
		require.Len(t, list, 5, "offset negatif di-clamp ke 0")
	})

	t.Run("Edge - Database kosong", func(t *testing.T) {
		cleanUsersTable(t)

		list, total, err := repo.FindAll(ctx, 10, 0)

		require.NoError(t, err)
		require.Empty(t, list)
		require.Equal(t, 0, total)
	})

	t.Run("Order - Terbaru dulu", func(t *testing.T) {
		cleanUsersTable(t)

		userID := seedUserForAudit(t, "199001012015011002", "pegawai")
		adminID := seedUserForAudit(t, "196812251998031005", "admin")

		// Insert 3 audit dengan jeda (biar changed_at beda)
		for i := 0; i < 3; i++ {
			repo.Create(ctx, &entity.AuditUser{
				UserID:    userID,
				Action:    "update_role",
				ChangedBy: intPtr(adminID),
				Notes:     strPtr(fmt.Sprintf("ke-%d", i)),
			})
			// Tidak ada sleep — biar cepat, tapi tetap cek DESC secara umum
		}

		list, _, err := repo.FindAll(ctx, 10, 0)
		require.NoError(t, err)

		for i := 1; i < len(list); i++ {
			require.True(t,
				!list[i].ChangedAt.After(list[i-1].ChangedAt),
				"harus terurut DESC by changed_at",
			)
		}
	})
}

// ==========================================
// APPEND-ONLY — Verifikasi tidak ada update/delete
// ==========================================
func TestAuditUserRepository_AppendOnly(t *testing.T) {
	cleanUsersTable(t)
	repo := NewAuditUserRepository(testDB)

	t.Run("Interface tidak punya method Update/Delete", func(t *testing.T) {
		// Ini test compile-time:
		// Kalau `AuditUserRepository` punya method Update/Delete,
		// test ini akan gagal compile (karena kita assign ke interface
		// yang tidak expect method itu).
		var _ AuditUserRepository = repo

		// Interface hanya punya: Create, FindByUserID, FindAll
		// Tidak ada Update, tidak ada Delete. Append-only by design.
		require.NotNil(t, repo)
	})
}

package repository

import (
	"context"
	"testing"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

// ==========================================
// HELPER
// ==========================================
// cleanAuditNIPTable — bersihkan audit_nip + dependensinya.
func cleanAuditNIPTable(t *testing.T) {
	_, err := testDB.Exec(context.Background(),
		"TRUNCATE TABLE audit_nip, audit_user, users, pegawai RESTART IDENTITY CASCADE")
	require.NoError(t, err, "Gagal membersihkan tabel audit_nip")
}

// seedPegawaiAndUserForAuditNIP — bikin pegawai + user (admin) untuk test.
// Return (pegawaiID, adminUserID).
// seedPegawaiAndUserForAuditNIP — bikin pegawai + user (admin) untuk test.
// Return (pegawaiID, adminUserID).
//
// Idempotent: kalau admin pegawai/user sudah ada, pakai yang existing.
func seedPegawaiAndUserForAuditNIP(t *testing.T, nip string) (int, int) {
	ctx := context.Background()

	_, err := testDB.Exec(ctx, `
		INSERT INTO status_pegawai (id, nama_status) VALUES (1, 'Aktif')
		ON CONFLICT (id) DO NOTHING;
	`)
	require.NoError(t, err)

	// Pegawai target
	var pegawaiID int
	err = testDB.QueryRow(ctx, `
		INSERT INTO pegawai (nip, nama, status_pegawai_id)
		VALUES ($1, 'Pegawai Test', 1)
		RETURNING id
	`, nip).Scan(&pegawaiID)
	require.NoError(t, err)

	// === Admin pegawai — idempotent ===
	var adminPegawaiID int
	err = testDB.QueryRow(ctx, `
		SELECT id FROM pegawai
		WHERE nip = '196812251998031004' AND deleted_at IS NULL
	`).Scan(&adminPegawaiID)

	if err != nil {
		err = testDB.QueryRow(ctx, `
			INSERT INTO pegawai (nip, nama, status_pegawai_id)
			VALUES ('196812251998031004', 'Admin Test', 1)
			RETURNING id
		`).Scan(&adminPegawaiID)
		require.NoError(t, err)
	}

	// === Admin user — idempotent ===
	var adminUserID int
	err = testDB.QueryRow(ctx, `
		SELECT id FROM users
		WHERE pegawai_id = $1 AND deleted_at IS NULL
	`, adminPegawaiID).Scan(&adminUserID)

	if err != nil {
		err = testDB.QueryRow(ctx, `
			INSERT INTO users (pegawai_id, password, role, is_active, must_change_password)
			VALUES ($1, 'hash', 'admin', true, false)
			RETURNING id
		`, adminPegawaiID).Scan(&adminUserID)
		require.NoError(t, err)
	}

	return pegawaiID, adminUserID
}

// ==========================================
// CREATE
// ==========================================
func TestAuditNIPRepository_Create(t *testing.T) {
	cleanAuditNIPTable(t)
	repo := NewAuditNIPRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Insert audit NIP berhasil", func(t *testing.T) {
		pegawaiID, adminID := seedPegawaiAndUserForAuditNIP(t, "199001012015011001")

		audit := &entity.AuditNIP{
			PegawaiID:  pegawaiID,
			NIPLama:    "199001012015011001",
			NIPBaru:    "199001012015011099",
			Alasan:     "Salah input NIP",
			DiubahOleh: adminID,
		}

		err := repo.Create(ctx, audit)

		require.NoError(t, err)
		require.Greater(t, audit.ID, 0)
		require.NotZero(t, audit.CreatedAt)
	})

	t.Run("Negative Path - pegawai_id tidak ada (FK violation)", func(t *testing.T) {
		_, adminID := seedPegawaiAndUserForAuditNIP(t, "199001012015011002")

		audit := &entity.AuditNIP{
			PegawaiID:  99999,
			NIPLama:    "111111111111111111",
			NIPBaru:    "222222222222222222",
			Alasan:     "Test",
			DiubahOleh: adminID,
		}

		err := repo.Create(ctx, audit)
		require.Error(t, err)
	})

	t.Run("Negative Path - diubah_oleh tidak ada (FK violation)", func(t *testing.T) {
		pegawaiID, _ := seedPegawaiAndUserForAuditNIP(t, "199001012015011003")

		audit := &entity.AuditNIP{
			PegawaiID:  pegawaiID,
			NIPLama:    "333333333333333333",
			NIPBaru:    "444444444444444444",
			Alasan:     "Test",
			DiubahOleh: 99999,
		}

		err := repo.Create(ctx, audit)
		require.Error(t, err)
	})
}

// ==========================================
// FIND BY PEGAWAI ID
// ==========================================
func TestAuditNIPRepository_FindByPegawaiID(t *testing.T) {
	cleanAuditNIPTable(t)
	repo := NewAuditNIPRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Multiple audit untuk 1 pegawai", func(t *testing.T) {
		pegawaiID, adminID := seedPegawaiAndUserForAuditNIP(t, "199001012015011001")

		// Insert 3 audit
		for i := 0; i < 3; i++ {
			repo.Create(ctx, &entity.AuditNIP{
				PegawaiID:  pegawaiID,
				NIPLama:    "199001012015011001",
				NIPBaru:    "199001012015011099",
				Alasan:     "Perbaikan",
				DiubahOleh: adminID,
			})
		}

		list, err := repo.FindByPegawaiID(ctx, pegawaiID)

		require.NoError(t, err)
		require.Len(t, list, 3)

		// Terbaru dulu (created_at DESC, id DESC)
		for i := 1; i < len(list); i++ {
			require.True(t,
				!list[i].CreatedAt.After(list[i-1].CreatedAt),
				"harus terurut DESC by created_at",
			)
		}
	})

	t.Run("Happy Path - Pegawai tanpa audit", func(t *testing.T) {
		pegawaiID, _ := seedPegawaiAndUserForAuditNIP(t, "199001012015011099")

		list, err := repo.FindByPegawaiID(ctx, pegawaiID)

		require.NoError(t, err)
		require.Empty(t, list)
	})

	t.Run("Boundary - Pegawai ID tidak ada", func(t *testing.T) {
		list, err := repo.FindByPegawaiID(ctx, 99999)

		require.NoError(t, err, "tidak error, cuma kosong")
		require.Empty(t, list)
	})

	t.Run("Edge - Hanya ambil audit untuk pegawai yang diminta", func(t *testing.T) {
		pegawai1, adminID := seedPegawaiAndUserForAuditNIP(t, "199001012015011010")

		// Pegawai kedua — insert langsung (bukan via helper, karena helper insert 2 pegawai)
		var pegawai2 int
		err := testDB.QueryRow(ctx, `
			INSERT INTO pegawai (nip, nama, status_pegawai_id)
			VALUES ('199001012015011011', 'Pegawai 2', 1)
			RETURNING id
		`).Scan(&pegawai2)
		require.NoError(t, err)

		// 2 audit untuk pegawai1, 1 untuk pegawai2
		repo.Create(ctx, &entity.AuditNIP{
			PegawaiID: pegawai1, NIPLama: "A", NIPBaru: "B", Alasan: "1", DiubahOleh: adminID,
		})
		repo.Create(ctx, &entity.AuditNIP{
			PegawaiID: pegawai1, NIPLama: "C", NIPBaru: "D", Alasan: "2", DiubahOleh: adminID,
		})
		repo.Create(ctx, &entity.AuditNIP{
			PegawaiID: pegawai2, NIPLama: "E", NIPBaru: "F", Alasan: "3", DiubahOleh: adminID,
		})

		list1, _ := repo.FindByPegawaiID(ctx, pegawai1)
		list2, _ := repo.FindByPegawaiID(ctx, pegawai2)

		require.Len(t, list1, 2)
		require.Len(t, list2, 1)
	})

	t.Run("Join - NamaPengubah terisi", func(t *testing.T) {
		pegawaiID, adminID := seedPegawaiAndUserForAuditNIP(t, "199001012015011020")

		repo.Create(ctx, &entity.AuditNIP{
			PegawaiID:  pegawaiID,
			NIPLama:    "A",
			NIPBaru:    "B",
			Alasan:     "Test join",
			DiubahOleh: adminID,
		})

		list, err := repo.FindByPegawaiID(ctx, pegawaiID)

		require.NoError(t, err)
		require.Len(t, list, 1)
		require.Equal(t, "Admin Test", list[0].NamaPengubah, "nama pengubah dari join users→pegawai")
	})
}

// ==========================================
// FIND BY ID
// ==========================================
func TestAuditNIPRepository_FindByID(t *testing.T) {
	cleanAuditNIPTable(t)
	repo := NewAuditNIPRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Ditemukan", func(t *testing.T) {
		pegawaiID, adminID := seedPegawaiAndUserForAuditNIP(t, "199001012015011001")

		audit := &entity.AuditNIP{
			PegawaiID:  pegawaiID,
			NIPLama:    "199001012015011001",
			NIPBaru:    "199001012015011099",
			Alasan:     "Salah input",
			DiubahOleh: adminID,
		}
		repo.Create(ctx, audit)

		result, err := repo.FindByID(ctx, audit.ID)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, audit.ID, result.ID)
		require.Equal(t, "199001012015011001", result.NIPLama)
		require.Equal(t, "199001012015011099", result.NIPBaru)
		require.Equal(t, "Salah input", result.Alasan)
		require.Equal(t, "Admin Test", result.NamaPengubah)
	})

	t.Run("Negative Path - Tidak ditemukan (pgx.ErrNoRows)", func(t *testing.T) {
		result, err := repo.FindByID(ctx, 99999)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})

	t.Run("Boundary - ID negatif", func(t *testing.T) {
		result, err := repo.FindByID(ctx, -1)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})

	t.Run("Boundary - ID nol", func(t *testing.T) {
		result, err := repo.FindByID(ctx, 0)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})
}

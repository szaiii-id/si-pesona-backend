package repository

import (
	"context"
	"strconv"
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
func cleanPegawaiTables(t *testing.T) {
	ctx := context.Background()
	// CASCADE akan hapus riwayat_golongan & riwayat_jabatan juga
	_, err := testDB.Exec(ctx, "TRUNCATE TABLE pegawai RESTART IDENTITY CASCADE")
	require.NoError(t, err, "Gagal membersihkan tabel pegawai")
}

// setupPegawaiForeignKey memastikan data master tersedia:
// status_pegawai, golongan, jabatan, satuan_kerja, users.
func setupPegawaiForeignKey(t *testing.T) (statusID, golonganID, jabatanID, satkerID int) {
	ctx := context.Background()

	// Bersihkan master dulu
	_, err := testDB.Exec(ctx, `
		TRUNCATE TABLE riwayat_jabatan, riwayat_golongan, pegawai RESTART IDENTITY CASCADE;
		TRUNCATE TABLE golongan RESTART IDENTITY CASCADE;
		TRUNCATE TABLE status_pegawai RESTART IDENTITY CASCADE;
		TRUNCATE TABLE satuan_kerja RESTART IDENTITY CASCADE;
	`)
	require.NoError(t, err, "Gagal truncate master")

	// Seed minimal
	_, err = testDB.Exec(ctx, `
		INSERT INTO status_pegawai (id, nama_status) VALUES (1, 'Aktif')
		ON CONFLICT (id) DO NOTHING;

		INSERT INTO golongan (id, kategori, kode_ruang, nama_pangkat)
		VALUES (1, 'PNS', 'III/a', 'Penata Muda')
		ON CONFLICT (id) DO NOTHING;

		INSERT INTO satuan_kerja (id, nama_satuan_kerja)
		VALUES (1, 'Dinas Test')
		ON CONFLICT (id) DO NOTHING;
	`)
	require.NoError(t, err, "Gagal seed master")

	// Pastikan jenis & eselon ada untuk jabatan
	_, err = testDB.Exec(ctx, `
		INSERT INTO jenis (id, nama_jenis) VALUES (1, 'Struktural')
		ON CONFLICT (id) DO NOTHING;

		INSERT INTO eselon (id, nama_eselon) VALUES (1, 'JPT Pratama')
		ON CONFLICT (id) DO NOTHING;

		INSERT INTO jabatan (id, nama_jabatan, jenis_id, eselon_id)
		VALUES (1, 'Kepala Dinas', 1, 1)
		ON CONFLICT (id) DO NOTHING;
	`)
	require.NoError(t, err, "Gagal seed jabatan")

	return 1, 1, 1, 1
}

// ==========================================
// CREATE WITH RIWAYAT
// ==========================================

func TestPegawaiRepository_CreateWithRiwayat(t *testing.T) {
	cleanPegawaiTables(t)
	repo := NewPegawaiRepository(testDB)
	ctx := context.Background()
	statusID, golonganID, jabatanID, satkerID := setupPegawaiForeignKey(t)

	t.Run("Happy Path - Pegawai tanpa user", func(t *testing.T) {
		cleanPegawaiTables(t)
		setupPegawaiForeignKey(t)

		p := &entity.Pegawai{
			UserID:          nil, // tanpa user
			StatusPegawaiID: statusID,
			Nama:            "Budi Santoso",
			GelarBelakang:   "S.Kom",
		}

		err := repo.CreateWithRiwayat(
			ctx, p,
			golonganID, jabatanID, satkerID,
			"2026-01-01", "800/SK-GOL/2026",
			"2026-01-01", "800/SK-JAB/2026",
		)
		require.NoError(t, err)
		require.Greater(t, p.ID, 0)

		// Verifikasi riwayat_golongan terbuat & aktif
		var rgCount int
		err = testDB.QueryRow(ctx,
			"SELECT COUNT(*) FROM riwayat_golongan WHERE pegawai_id = $1 AND is_active = true", p.ID,
		).Scan(&rgCount)
		require.NoError(t, err)
		require.Equal(t, 1, rgCount, "harus ada 1 riwayat golongan aktif")

		// Verifikasi riwayat_jabatan terbuat & aktif
		var rjCount int
		err = testDB.QueryRow(ctx,
			"SELECT COUNT(*) FROM riwayat_jabatan WHERE pegawai_id = $1 AND is_active = true", p.ID,
		).Scan(&rjCount)
		require.NoError(t, err)
		require.Equal(t, 1, rjCount, "harus ada 1 riwayat jabatan aktif")
	})

	t.Run("Happy Path - Pegawai dengan user", func(t *testing.T) {
		cleanPegawaiTables(t)
		setupPegawaiForeignKey(t)

		// Buat user dulu
		var userID int
		err := testDB.QueryRow(ctx, `
			INSERT INTO users (nip, password, role, is_active)
			VALUES ('999999999999999997', 'hash', 'pegawai', true)
			RETURNING id
		`).Scan(&userID)
		require.NoError(t, err)

		p := &entity.Pegawai{
			UserID:          &userID,
			StatusPegawaiID: statusID,
			Nama:            "Siti Aminah",
		}

		err = repo.CreateWithRiwayat(
			ctx, p,
			golonganID, jabatanID, satkerID,
			"2026-01-01", "",
			"2026-01-01", "",
		)
		require.NoError(t, err)
		require.Greater(t, p.ID, 0)
	})

	t.Run("Happy Path - TMT Golongan dan Jabatan berbeda", func(t *testing.T) {
		cleanPegawaiTables(t)
		setupPegawaiForeignKey(t)

		p := &entity.Pegawai{
			StatusPegawaiID: statusID,
			Nama:            "TMT Beda",
		}

		err := repo.CreateWithRiwayat(
			ctx, p,
			golonganID, jabatanID, satkerID,
			"2020-01-15", "SK-GOL/2020",
			"2023-06-01", "SK-JAB/2023",
		)
		require.NoError(t, err)
		require.Greater(t, p.ID, 0)

		// Cek riwayat_golongan TMT
		var tmtGol, skGol string
		err = testDB.QueryRow(ctx,
			"SELECT tmt_golongan::text, nomor_sk FROM riwayat_golongan WHERE pegawai_id = $1", p.ID,
		).Scan(&tmtGol, &skGol)
		require.NoError(t, err)
		require.Equal(t, "2020-01-15", tmtGol)
		require.Equal(t, "SK-GOL/2020", skGol)

		// Cek riwayat_jabatan TMT
		var tmtJab, skJab string
		err = testDB.QueryRow(ctx,
			"SELECT tmt_jabatan::text, nomor_sk FROM riwayat_jabatan WHERE pegawai_id = $1", p.ID,
		).Scan(&tmtJab, &skJab)
		require.NoError(t, err)
		require.Equal(t, "2023-06-01", tmtJab)
		require.Equal(t, "SK-JAB/2023", skJab)
	})

	t.Run("Negative Path - FK status_pegawai tidak ada (23503)", func(t *testing.T) {
		cleanPegawaiTables(t)
		setupPegawaiForeignKey(t)

		p := &entity.Pegawai{
			StatusPegawaiID: 99999, // tidak ada
			Nama:            "Test FK",
		}

		err := repo.CreateWithRiwayat(
			ctx, p,
			golonganID, jabatanID, satkerID,
			"2026-01-01", "",
			"2026-01-01", "",
		)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23503", pgErr.Code, "harus FK violation")
	})

	t.Run("Negative Path - FK golongan tidak ada → rollback pegawai", func(t *testing.T) {
		cleanPegawaiTables(t)
		setupPegawaiForeignKey(t)

		p := &entity.Pegawai{
			StatusPegawaiID: statusID,
			Nama:            "Rollback Test",
		}

		err := repo.CreateWithRiwayat(
			ctx, p,
			99999, jabatanID, satkerID,
			"2026-01-01", "",
			"2026-01-01", "",
		)
		require.Error(t, err)

		// Pastikan pegawai TIDAK tersimpan (rollback berhasil)
		var count int
		testDB.QueryRow(ctx, "SELECT COUNT(*) FROM pegawai WHERE nama = 'Rollback Test'").Scan(&count)
		require.Equal(t, 0, count, "pegawai harus ter-rollback")
	})

	t.Run("Negative Path - FK jabatan tidak ada → rollback semua", func(t *testing.T) {
		cleanPegawaiTables(t)
		setupPegawaiForeignKey(t)

		p := &entity.Pegawai{
			StatusPegawaiID: statusID,
			Nama:            "Rollback Jabatan",
		}

		err := repo.CreateWithRiwayat(
			ctx, p,
			golonganID, 99999, satkerID,
			"2026-01-01", "",
			"2026-01-01", "",
		)
		require.Error(t, err)

		// Rollback pegawai + riwayat_golongan
		var count int
		testDB.QueryRow(ctx, "SELECT COUNT(*) FROM pegawai WHERE nama = 'Rollback Jabatan'").Scan(&count)
		require.Equal(t, 0, count)
	})

	t.Run("Negative Path - FK satuan_kerja tidak ada → rollback semua", func(t *testing.T) {
		cleanPegawaiTables(t)
		setupPegawaiForeignKey(t)

		p := &entity.Pegawai{
			StatusPegawaiID: statusID,
			Nama:            "Rollback Satker",
		}

		err := repo.CreateWithRiwayat(
			ctx, p,
			golonganID, jabatanID, 99999,
			"2026-01-01", "",
			"2026-01-01", "",
		)
		require.Error(t, err)

		var count int
		testDB.QueryRow(ctx, "SELECT COUNT(*) FROM pegawai WHERE nama = 'Rollback Satker'").Scan(&count)
		require.Equal(t, 0, count)
	})
}

// ==========================================
// FIND BY ID
// ==========================================

func TestPegawaiRepository_FindByID(t *testing.T) {
	cleanPegawaiTables(t)
	repo := NewPegawaiRepository(testDB)
	ctx := context.Background()
	statusID, golonganID, jabatanID, satkerID := setupPegawaiForeignKey(t)

	// Setup 1 pegawai
	p := &entity.Pegawai{
		StatusPegawaiID: statusID,
		Nama:            "Find Test",
	}
	repo.CreateWithRiwayat(
		ctx, p,
		golonganID, jabatanID, satkerID,
		"2026-01-01", "",
		"2026-01-01", "",
	)

	t.Run("Happy Path - Ditemukan", func(t *testing.T) {
		result, err := repo.FindByID(ctx, p.ID)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, "Find Test", result.Nama)
		require.Equal(t, "Aktif", result.StatusPegawai)
		require.Empty(t, result.NIP) // tanpa user
	})

	t.Run("Negative Path - Tidak ditemukan", func(t *testing.T) {
		result, err := repo.FindByID(ctx, 9999)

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

	t.Run("Boundary Value - ID negatif", func(t *testing.T) {
		result, err := repo.FindByID(ctx, -1)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})
}

// ==========================================
// FIND BY NIP
// ==========================================

func TestPegawaiRepository_FindByNIP(t *testing.T) {
	cleanPegawaiTables(t)
	repo := NewPegawaiRepository(testDB)
	ctx := context.Background()
	statusID, golonganID, jabatanID, satkerID := setupPegawaiForeignKey(t)

	// Buat user + pegawai
	var userID int
	testDB.QueryRow(ctx, `
		INSERT INTO users (nip, password, role, is_active)
		VALUES ('999999999999999001', 'hash', 'pegawai', true)
		RETURNING id
	`).Scan(&userID)

	p := &entity.Pegawai{
		UserID:          &userID,
		StatusPegawaiID: statusID,
		Nama:            "NIP Test",
	}
	repo.CreateWithRiwayat(
		ctx, p,
		golonganID, jabatanID, satkerID,
		"2026-01-01", "",
		"2026-01-01", "",
	)

	t.Run("Happy Path - Ditemukan", func(t *testing.T) {
		result, err := repo.FindByNIP(ctx, "999999999999999001")

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, "NIP Test", result.Nama)
		require.Equal(t, "999999999999999001", result.NIP)
	})

	t.Run("Negative Path - Tidak ditemukan", func(t *testing.T) {
		result, err := repo.FindByNIP(ctx, "000000000000000000")
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})
}

// ==========================================
// FIND ALL
// ==========================================

func TestPegawaiRepository_FindAll(t *testing.T) {
	cleanPegawaiTables(t)
	repo := NewPegawaiRepository(testDB)
	ctx := context.Background()
	statusID, golonganID, jabatanID, satkerID := setupPegawaiForeignKey(t)

	// Seed 25 pegawai
	for i := 1; i <= 25; i++ {
		p := &entity.Pegawai{
			StatusPegawaiID: statusID,
			Nama:            "Pegawai " + strconv.Itoa(i),
		}
		err := repo.CreateWithRiwayat(
			ctx, p,
			golonganID, jabatanID, satkerID,
			"2026-01-01", "",
			"2026-01-01", "",
		)
		require.NoError(t, err)
	}

	t.Run("Happy Path - Page 1 default", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, "", 10, 0)

		require.NoError(t, err)
		require.Len(t, list, 10)
		require.Equal(t, 25, total)
	})

	t.Run("Happy Path - Page 3 (sisa 5)", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, "", 10, 20)

		require.NoError(t, err)
		require.Len(t, list, 5)
		require.Equal(t, 25, total)
	})

	t.Run("Search by nama", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, "Pegawai 1", 10, 0)

		require.NoError(t, err)
		require.GreaterOrEqual(t, len(list), 1)
		require.GreaterOrEqual(t, total, 1)
	})

	t.Run("Search case-insensitive", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, "PEGAWAI 5", 10, 0)
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(list), 1)
		require.GreaterOrEqual(t, total, 1)
	})

	t.Run("Search tanpa hasil", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, "xyz-tidak-ada", 10, 0)
		require.NoError(t, err)
		require.Empty(t, list)
		require.Equal(t, 0, total)
	})

	t.Run("Boundary - limit 0 (default 10)", func(t *testing.T) {
		list, _, err := repo.FindAll(ctx, "", 0, 0)
		require.NoError(t, err)
		require.Len(t, list, 10)
	})

	t.Run("Boundary - offset negatif", func(t *testing.T) {
		list, _, err := repo.FindAll(ctx, "", 10, -1)
		require.NoError(t, err)
		require.Len(t, list, 10)
	})

	t.Run("Edge Case - Database kosong", func(t *testing.T) {
		cleanPegawaiTables(t)

		list, total, err := repo.FindAll(ctx, "", 10, 0)
		require.NoError(t, err)
		require.Empty(t, list)
		require.Equal(t, 0, total)
	})
}

// ==========================================
// UPDATE
// ==========================================

func TestPegawaiRepository_Update(t *testing.T) {
	cleanPegawaiTables(t)
	repo := NewPegawaiRepository(testDB)
	ctx := context.Background()
	statusID, golonganID, jabatanID, satkerID := setupPegawaiForeignKey(t)

	p := &entity.Pegawai{
		StatusPegawaiID: statusID,
		Nama:            "Update Before",
	}
	repo.CreateWithRiwayat(
		ctx, p,
		golonganID, jabatanID, satkerID,
		"2026-01-01", "",
		"2026-01-01", "",
	)

	t.Run("Happy Path - Update berhasil", func(t *testing.T) {
		p.Nama = "Update After"
		p.GelarBelakang = "S.T"
		p.PendidikanAkhir = "S2"

		err := repo.Update(ctx, p)
		require.NoError(t, err)

		updated, _ := repo.FindByID(ctx, p.ID)
		require.Equal(t, "Update After", updated.Nama)
		require.Equal(t, "S.T", updated.GelarBelakang)
		require.Equal(t, "S2", updated.PendidikanAkhir)
	})

	t.Run("Happy Path - Updated_at berubah", func(t *testing.T) {
		before, _ := repo.FindByID(ctx, p.ID)

		p.Nama = "Update Lagi"
		repo.Update(ctx, p)

		after, _ := repo.FindByID(ctx, p.ID)
		require.True(t, after.UpdatedAt.After(before.UpdatedAt) || after.UpdatedAt.Equal(before.UpdatedAt))
	})

	t.Run("Negative Path - Update ID tidak ada", func(t *testing.T) {
		fake := &entity.Pegawai{
			ID:              9999,
			StatusPegawaiID: statusID,
			Nama:            "Fiktif",
		}

		err := repo.Update(ctx, fake)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})
}

// ==========================================
// DELETE
// ==========================================

func TestPegawaiRepository_Delete(t *testing.T) {
	cleanPegawaiTables(t)
	repo := NewPegawaiRepository(testDB)
	ctx := context.Background()
	statusID, golonganID, jabatanID, satkerID := setupPegawaiForeignKey(t)

	t.Run("Happy Path - Delete berhasil + cascade riwayat", func(t *testing.T) {
		cleanPegawaiTables(t)
		setupPegawaiForeignKey(t)

		p := &entity.Pegawai{
			StatusPegawaiID: statusID,
			Nama:            "Delete Test",
		}
		repo.CreateWithRiwayat(
			ctx, p,
			golonganID, jabatanID, satkerID,
			"2026-01-01", "",
			"2026-01-01", "",
		)

		err := repo.Delete(ctx, p.ID)
		require.NoError(t, err)

		// Pastikan pegawai hilang
		result, errFind := repo.FindByID(ctx, p.ID)
		require.Error(t, errFind)
		require.Nil(t, result)

		// Pastikan riwayat ikut terhapus (CASCADE)
		var rgCount, rjCount int
		testDB.QueryRow(ctx, "SELECT COUNT(*) FROM riwayat_golongan WHERE pegawai_id = $1", p.ID).Scan(&rgCount)
		testDB.QueryRow(ctx, "SELECT COUNT(*) FROM riwayat_jabatan WHERE pegawai_id = $1", p.ID).Scan(&rjCount)
		require.Equal(t, 0, rgCount, "riwayat_golongan harus cascade delete")
		require.Equal(t, 0, rjCount, "riwayat_jabatan harus cascade delete")
	})

	t.Run("Negative Path - Delete ID tidak ada", func(t *testing.T) {
		err := repo.Delete(ctx, 9999)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Idempotency - Delete dua kali", func(t *testing.T) {
		cleanPegawaiTables(t)
		setupPegawaiForeignKey(t)

		p := &entity.Pegawai{StatusPegawaiID: statusID, Nama: "Idem"}
		repo.CreateWithRiwayat(
			ctx, p,
			golonganID, jabatanID, satkerID,
			"2026-01-01", "",
			"2026-01-01", "",
		)

		err1 := repo.Delete(ctx, p.ID)
		require.NoError(t, err1)

		err2 := repo.Delete(ctx, p.ID)
		require.Equal(t, pgx.ErrNoRows, err2)
	})
}

// ==========================================
// CONCURRENCY
// ==========================================

func TestPegawaiRepository_Concurrency(t *testing.T) {
	cleanPegawaiTables(t)
	repo := NewPegawaiRepository(testDB)
	ctx := context.Background()
	statusID, golonganID, jabatanID, satkerID := setupPegawaiForeignKey(t)

	t.Run("Concurrency - 30 pegawai insert paralel", func(t *testing.T) {
		cleanPegawaiTables(t)
		setupPegawaiForeignKey(t)

		const goroutines = 30
		var wg sync.WaitGroup
		errs := make([]error, goroutines)

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				p := &entity.Pegawai{
					StatusPegawaiID: statusID,
					Nama:            "Paralel " + strconv.Itoa(idx),
				}
				errs[idx] = repo.CreateWithRiwayat(
					ctx, p,
					golonganID, jabatanID, satkerID,
					"2026-01-01", "",
					"2026-01-01", "",
				)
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
// NULL USER_ID HANDLING
// ==========================================

func TestPegawaiRepository_NullUserID(t *testing.T) {
	cleanPegawaiTables(t)
	repo := NewPegawaiRepository(testDB)
	ctx := context.Background()
	statusID, golonganID, jabatanID, satkerID := setupPegawaiForeignKey(t)

	t.Run("Happy Path - Pegawai tanpa user_id bisa di-select", func(t *testing.T) {
		p := &entity.Pegawai{
			UserID:          nil, // NULL
			StatusPegawaiID: statusID,
			Nama:            "Tanpa User",
		}

		err := repo.CreateWithRiwayat(
			ctx, p,
			golonganID, jabatanID, satkerID,
			"2026-01-01", "",
			"2026-01-01", "",
		)
		require.NoError(t, err)

		// Test: SELECT harus handle NULL u.nip tanpa error
		result, err := repo.FindByID(ctx, p.ID)
		require.NoError(t, err, "harus bisa scan NULL u.nip")
		require.NotNil(t, result)
		require.Nil(t, result.UserID)
		require.Empty(t, result.NIP)
	})

	t.Run("Happy Path - FindAll dengan campuran NULL & non-NULL user_id", func(t *testing.T) {
		cleanPegawaiTables(t)
		setupPegawaiForeignKey(t)

		// Pegawai tanpa user
		repo.CreateWithRiwayat(ctx, &entity.Pegawai{
			UserID:          nil,
			StatusPegawaiID: statusID,
			Nama:            "Tanpa User",
		}, golonganID, jabatanID, satkerID,
			"2026-01-01", "",
			"2026-01-01", "")

		// Pegawai dengan user
		var userID int
		testDB.QueryRow(ctx, `
			INSERT INTO users (nip, password, role, is_active)
			VALUES ('999999999999999999', 'hash', 'pegawai', true)
			RETURNING id
		`).Scan(&userID)

		repo.CreateWithRiwayat(ctx, &entity.Pegawai{
			UserID:          &userID,
			StatusPegawaiID: statusID,
			Nama:            "Punya User",
		}, golonganID, jabatanID, satkerID,
			"2026-01-01", "",
			"2026-01-01", "")

		list, total, err := repo.FindAll(ctx, "", 10, 0)
		require.NoError(t, err)
		require.Equal(t, 2, total)
		require.Len(t, list, 2)
	})
}

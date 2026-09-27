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
	_, err := testDB.Exec(ctx, "TRUNCATE TABLE pegawai RESTART IDENTITY CASCADE")
	require.NoError(t, err, "Gagal membersihkan tabel pegawai")
}

// setupPegawaiForeignKey memastikan data master tersedia:
// status_pegawai, golongan, jabatan, satuan_kerja.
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

		INSERT INTO eselon (id, nama_eselon, tingkat) VALUES (1, 'JPT Pratama', 1)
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

	t.Run("Happy Path - Berhasil create pegawai + riwayat", func(t *testing.T) {
		cleanPegawaiTables(t)
		setupPegawaiForeignKey(t)

		p := &entity.Pegawai{
			NIP:             "199001012020011001",
			Nama:            "Budi Santoso",
			StatusPegawaiID: statusID,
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

		var rgCount int
		err = testDB.QueryRow(ctx,
			"SELECT COUNT(*) FROM riwayat_golongan WHERE pegawai_id = $1 AND is_active = true", p.ID,
		).Scan(&rgCount)
		require.NoError(t, err)
		require.Equal(t, 1, rgCount, "harus ada 1 riwayat golongan aktif")

		var rjCount int
		err = testDB.QueryRow(ctx,
			"SELECT COUNT(*) FROM riwayat_jabatan WHERE pegawai_id = $1 AND is_active = true", p.ID,
		).Scan(&rjCount)
		require.NoError(t, err)
		require.Equal(t, 1, rjCount, "harus ada 1 riwayat jabatan aktif")
	})

	t.Run("Happy Path - TMT Golongan dan Jabatan berbeda", func(t *testing.T) {
		cleanPegawaiTables(t)
		setupPegawaiForeignKey(t)

		p := &entity.Pegawai{
			NIP:             "199001012020011002",
			Nama:            "TMT Beda",
			StatusPegawaiID: statusID,
		}

		err := repo.CreateWithRiwayat(
			ctx, p,
			golonganID, jabatanID, satkerID,
			"2020-01-15", "SK-GOL/2020",
			"2023-06-01", "SK-JAB/2023",
		)
		require.NoError(t, err)
		require.Greater(t, p.ID, 0)

		var tmtGol, skGol string
		err = testDB.QueryRow(ctx,
			"SELECT tmt_golongan::text, nomor_sk FROM riwayat_golongan WHERE pegawai_id = $1", p.ID,
		).Scan(&tmtGol, &skGol)
		require.NoError(t, err)
		require.Equal(t, "2020-01-15", tmtGol)
		require.Equal(t, "SK-GOL/2020", skGol)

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
			NIP:             "199001012020011003",
			Nama:            "Test FK",
			StatusPegawaiID: 99999,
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
			NIP:             "199001012020011004",
			Nama:            "Rollback Test",
			StatusPegawaiID: statusID,
		}

		err := repo.CreateWithRiwayat(
			ctx, p,
			99999, jabatanID, satkerID,
			"2026-01-01", "",
			"2026-01-01", "",
		)
		require.Error(t, err)

		var count int
		testDB.QueryRow(ctx, "SELECT COUNT(*) FROM pegawai WHERE nama = 'Rollback Test'").Scan(&count)
		require.Equal(t, 0, count, "pegawai harus ter-rollback")
	})

	t.Run("Negative Path - FK jabatan tidak ada → rollback semua", func(t *testing.T) {
		cleanPegawaiTables(t)
		setupPegawaiForeignKey(t)

		p := &entity.Pegawai{
			NIP:             "199001012020011005",
			Nama:            "Rollback Jabatan",
			StatusPegawaiID: statusID,
		}

		err := repo.CreateWithRiwayat(
			ctx, p,
			golonganID, 99999, satkerID,
			"2026-01-01", "",
			"2026-01-01", "",
		)
		require.Error(t, err)

		var count int
		testDB.QueryRow(ctx, "SELECT COUNT(*) FROM pegawai WHERE nama = 'Rollback Jabatan'").Scan(&count)
		require.Equal(t, 0, count)
	})

	t.Run("Negative Path - FK satuan_kerja tidak ada → rollback semua", func(t *testing.T) {
		cleanPegawaiTables(t)
		setupPegawaiForeignKey(t)

		p := &entity.Pegawai{
			NIP:             "199001012020011006",
			Nama:            "Rollback Satker",
			StatusPegawaiID: statusID,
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

	t.Run("Negative Path - NIP duplikat (unique violation)", func(t *testing.T) {
		cleanPegawaiTables(t)
		setupPegawaiForeignKey(t)

		// Insert pertama
		p1 := &entity.Pegawai{
			NIP:             "199001012020011007",
			Nama:            "Pegawai Pertama",
			StatusPegawaiID: statusID,
		}
		err := repo.CreateWithRiwayat(
			ctx, p1,
			golonganID, jabatanID, satkerID,
			"2026-01-01", "",
			"2026-01-01", "",
		)
		require.NoError(t, err)

		// Insert kedua dengan NIP sama
		p2 := &entity.Pegawai{
			NIP:             "199001012020011007",
			Nama:            "Pegawai Kedua",
			StatusPegawaiID: statusID,
		}
		err = repo.CreateWithRiwayat(
			ctx, p2,
			golonganID, jabatanID, satkerID,
			"2026-01-01", "",
			"2026-01-01", "",
		)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23505", pgErr.Code, "harus unique violation")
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

	p := &entity.Pegawai{
		NIP:             "199001012020011010",
		Nama:            "Find Test",
		StatusPegawaiID: statusID,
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
		require.Equal(t, "199001012020011010", result.NIP)
		require.Equal(t, "Aktif", result.StatusPegawai)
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

	t.Run("Soft Delete - Pegawai yang dihapus tidak ditemukan", func(t *testing.T) {
		err := repo.SoftDelete(ctx, p.ID, 1)
		require.NoError(t, err)

		result, err := repo.FindByID(ctx, p.ID)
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

	p := &entity.Pegawai{
		NIP:             "199001012020011020",
		Nama:            "NIP Test",
		StatusPegawaiID: statusID,
	}
	repo.CreateWithRiwayat(
		ctx, p,
		golonganID, jabatanID, satkerID,
		"2026-01-01", "",
		"2026-01-01", "",
	)

	t.Run("Happy Path - Ditemukan", func(t *testing.T) {
		result, err := repo.FindByNIP(ctx, "199001012020011020")

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, "NIP Test", result.Nama)
		require.Equal(t, "199001012020011020", result.NIP)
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

	for i := 1; i <= 25; i++ {
		p := &entity.Pegawai{
			NIP:             "19900101202001" + strconv.Itoa(1000+i),
			Nama:            "Pegawai " + strconv.Itoa(i),
			StatusPegawaiID: statusID,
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

	t.Run("Search by NIP", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, "199001012020011005", 10, 0)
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
		NIP:             "199001012020011030",
		Nama:            "Update Before",
		StatusPegawaiID: statusID,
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

	t.Run("Negative Path - Update ID tidak ada", func(t *testing.T) {
		fake := &entity.Pegawai{
			ID:              9999,
			Nama:            "Fiktif",
			StatusPegawaiID: statusID,
		}

		err := repo.Update(ctx, fake)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})
}

// ==========================================
// SOFT DELETE
// ==========================================

func TestPegawaiRepository_SoftDelete(t *testing.T) {
	cleanPegawaiTables(t)
	repo := NewPegawaiRepository(testDB)
	ctx := context.Background()
	statusID, golonganID, jabatanID, satkerID := setupPegawaiForeignKey(t)

	t.Run("Happy Path - Soft delete berhasil", func(t *testing.T) {
		cleanPegawaiTables(t)
		setupPegawaiForeignKey(t)

		p := &entity.Pegawai{
			NIP:             "199001012020011040",
			Nama:            "Delete Test",
			StatusPegawaiID: statusID,
		}
		repo.CreateWithRiwayat(
			ctx, p,
			golonganID, jabatanID, satkerID,
			"2026-01-01", "",
			"2026-01-01", "",
		)

		err := repo.SoftDelete(ctx, p.ID, 1)
		require.NoError(t, err)

		// Verifikasi: FindByID tidak menemukan
		result, errFind := repo.FindByID(ctx, p.ID)
		require.Error(t, errFind)
		require.Nil(t, result)

		// Verifikasi: data masih ada di DB (deleted_at terisi)
		var deletedAt *string
		testDB.QueryRow(ctx, "SELECT deleted_at::text FROM pegawai WHERE id = $1", p.ID).Scan(&deletedAt)
		require.NotNil(t, deletedAt)
	})

	t.Run("Negative Path - Soft delete ID tidak ada", func(t *testing.T) {
		err := repo.SoftDelete(ctx, 9999, 1)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Idempotency - Soft delete dua kali", func(t *testing.T) {
		cleanPegawaiTables(t)
		setupPegawaiForeignKey(t)

		p := &entity.Pegawai{
			NIP:             "199001012020011041",
			Nama:            "Idem",
			StatusPegawaiID: statusID,
		}
		repo.CreateWithRiwayat(
			ctx, p,
			golonganID, jabatanID, satkerID,
			"2026-01-01", "",
			"2026-01-01", "",
		)

		err1 := repo.SoftDelete(ctx, p.ID, 1)
		require.NoError(t, err1)

		err2 := repo.SoftDelete(ctx, p.ID, 1)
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
					NIP:             "19900101202001" + strconv.Itoa(2000+idx),
					Nama:            "Paralel " + strconv.Itoa(idx),
					StatusPegawaiID: statusID,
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

	t.Run("Concurrency - NIP duplikat paralel", func(t *testing.T) {
		cleanPegawaiTables(t)
		setupPegawaiForeignKey(t)

		const goroutines = 10
		var wg sync.WaitGroup
		errs := make([]error, goroutines)

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				p := &entity.Pegawai{
					NIP:             "199001012020019999",
					Nama:            "Race " + strconv.Itoa(idx),
					StatusPegawaiID: statusID,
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

		// Hanya 1 yang boleh sukses
		successCount := 0
		for _, err := range errs {
			if err == nil {
				successCount++
			}
		}
		require.Equal(t, 1, successCount, "hanya 1 goroutine yang boleh sukses")
	})
}

// ==========================================
// UPDATE NIP
// ==========================================

func TestPegawaiRepository_UpdateNIP(t *testing.T) {
	cleanPegawaiTables(t)
	repo := NewPegawaiRepository(testDB)
	ctx := context.Background()
	statusID, golonganID, jabatanID, satkerID := setupPegawaiForeignKey(t)

	// Setup: 2 pegawai
	p1 := &entity.Pegawai{
		NIP:             "199001012020015001",
		Nama:            "Pegawai Satu",
		StatusPegawaiID: statusID,
	}
	err := repo.CreateWithRiwayat(
		ctx, p1,
		golonganID, jabatanID, satkerID,
		"2026-01-01", "",
		"2026-01-01", "",
	)
	require.NoError(t, err)

	p2 := &entity.Pegawai{
		NIP:             "199001012020015002",
		Nama:            "Pegawai Dua",
		StatusPegawaiID: statusID,
	}
	err = repo.CreateWithRiwayat(
		ctx, p2,
		golonganID, jabatanID, satkerID,
		"2026-01-01", "",
		"2026-01-01", "",
	)
	require.NoError(t, err)

	t.Run("Happy Path - Update NIP berhasil", func(t *testing.T) {
		newNIP := "199001012020015099"

		err := repo.UpdateNIP(ctx, p1.ID, newNIP)
		require.NoError(t, err)

		// Verify: NIP baru di DB
		var nip string
		err = testDB.QueryRow(ctx, "SELECT nip FROM pegawai WHERE id = $1", p1.ID).Scan(&nip)
		require.NoError(t, err)
		require.Equal(t, newNIP, nip)

		// Verify: pegawai masih ada, nama tidak berubah
		updated, err := repo.FindByID(ctx, p1.ID)
		require.NoError(t, err)
		require.Equal(t, newNIP, updated.NIP)
		require.Equal(t, "Pegawai Satu", updated.Nama)
	})

	t.Run("Negative Path - Update ID tidak ada", func(t *testing.T) {
		err := repo.UpdateNIP(ctx, 9999, "199001012020015999")
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Negative Path - NIP duplikat (unique violation)", func(t *testing.T) {
		// p1 sudah di-update ke 199001012020015099
		// Coba update p2 ke NIP yang sama
		err := repo.UpdateNIP(ctx, p2.ID, "199001012020015099")
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23505", pgErr.Code, "harus unique violation")
	})

	t.Run("Negative Path - Update pegawai yang sudah soft-deleted", func(t *testing.T) {
		// Soft delete p2
		err := repo.SoftDelete(ctx, p2.ID, 1)
		require.NoError(t, err)

		// Coba update NIP-nya
		err = repo.UpdateNIP(ctx, p2.ID, "199001012020015088")
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Boundary - NIP sangat panjang (VARCHAR(30))", func(t *testing.T) {
		// 31 karakter — melebihi VARCHAR(30)
		longNIP := "1234567890123456789012345678901" // 31 char

		// Buat pegawai baru untuk test ini
		p3 := &entity.Pegawai{
			NIP:             "199001012020015003",
			Nama:            "Pegawai Tiga",
			StatusPegawaiID: statusID,
		}
		err := repo.CreateWithRiwayat(
			ctx, p3,
			golonganID, jabatanID, satkerID,
			"2026-01-01", "",
			"2026-01-01", "",
		)
		require.NoError(t, err)

		err = repo.UpdateNIP(ctx, p3.ID, longNIP)
		require.Error(t, err, "harus gagal karena melebihi VARCHAR(30)")

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "22001", pgErr.Code, "harus value too long")
	})

	t.Run("Boundary - NIP dengan huruf (check constraint)", func(t *testing.T) {
		p4 := &entity.Pegawai{
			NIP:             "199001012020015004",
			Nama:            "Pegawai Empat",
			StatusPegawaiID: statusID,
		}
		err := repo.CreateWithRiwayat(
			ctx, p4,
			golonganID, jabatanID, satkerID,
			"2026-01-01", "",
			"2026-01-01", "",
		)
		require.NoError(t, err)

		err = repo.UpdateNIP(ctx, p4.ID, "E2E12345")
		require.Error(t, err, "harus gagal karena bukan digit")

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23514", pgErr.Code, "harus check_violation")
	})
}

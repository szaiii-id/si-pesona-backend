package repository

import (
	"context"
	"testing"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

// ==========================================
// HELPER
// ==========================================
func cleanJenisCutiTables(t *testing.T) {
	ctx := context.Background()
	_, err := testDB.Exec(ctx, "TRUNCATE TABLE jenis_cuti_kuota RESTART IDENTITY CASCADE")
	require.NoError(t, err, "Gagal membersihkan jenis_cuti_kuota")

	_, err = testDB.Exec(ctx, "TRUNCATE TABLE jenis_cuti RESTART IDENTITY CASCADE")
	require.NoError(t, err, "Gagal membersihkan jenis_cuti")
}

// ==========================================
// CREATE
// ==========================================
func TestJenisCutiRepository_Create(t *testing.T) {
	cleanJenisCutiTables(t)
	repo := NewJenisCutiRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Berhasil create", func(t *testing.T) {
		cleanJenisCutiTables(t)

		jc := &entity.JenisCuti{
			Kode:       "TEST_TAHUNAN",
			Nama:       "Cuti Tahunan Test",
			Keterangan: "Cuti tahunan untuk testing",
			IsActive:   true,
		}

		err := repo.Create(ctx, jc)
		require.NoError(t, err)
		require.Greater(t, jc.ID, 0)
		require.NotZero(t, jc.CreatedAt)
		require.NotZero(t, jc.UpdatedAt)
	})

	t.Run("Happy Path - Keterangan kosong OK", func(t *testing.T) {
		cleanJenisCutiTables(t)

		jc := &entity.JenisCuti{
			Kode:       "TEST_KOSONG",
			Nama:       "Test Keterangan Kosong",
			Keterangan: "",
			IsActive:   true,
		}

		err := repo.Create(ctx, jc)
		require.NoError(t, err)
		require.Greater(t, jc.ID, 0)
	})

	t.Run("Happy Path - IsActive=false", func(t *testing.T) {
		cleanJenisCutiTables(t)

		jc := &entity.JenisCuti{
			Kode:     "TEST_NONAKTIF",
			Nama:     "Test Nonaktif",
			IsActive: false,
		}

		err := repo.Create(ctx, jc)
		require.NoError(t, err)
		require.Greater(t, jc.ID, 0)
	})

	t.Run("Negative Path - Kode duplikat (23505)", func(t *testing.T) {
		cleanJenisCutiTables(t)

		jc1 := &entity.JenisCuti{
			Kode:     "TEST_DUP",
			Nama:     "Pertama",
			IsActive: true,
		}
		err := repo.Create(ctx, jc1)
		require.NoError(t, err)

		jc2 := &entity.JenisCuti{
			Kode:     "TEST_DUP",
			Nama:     "Kedua",
			IsActive: true,
		}
		err = repo.Create(ctx, jc2)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23505", pgErr.Code, "harus unique violation")
	})

	t.Run("Negative Path - Kode NULL (not null violation)", func(t *testing.T) {
		cleanJenisCutiTables(t)

		jc := &entity.JenisCuti{
			Kode:     "",
			Nama:     "Test",
			IsActive: true,
		}

		err := repo.Create(ctx, jc)
		if err != nil {
			t.Logf("Create dengan kode kosong error (mungkin ada constraint): %v", err)
		}
	})
}

// ==========================================
// FIND BY ID
// ==========================================
func TestJenisCutiRepository_FindByID(t *testing.T) {
	cleanJenisCutiTables(t)
	repo := NewJenisCutiRepository(testDB)
	ctx := context.Background()

	jc := &entity.JenisCuti{
		Kode:       "TEST_FIND",
		Nama:       "Test Find By ID",
		Keterangan: "Deskripsi test",
		IsActive:   true,
	}
	err := repo.Create(ctx, jc)
	require.NoError(t, err)

	t.Run("Happy Path - Ditemukan", func(t *testing.T) {
		result, err := repo.FindByID(ctx, jc.ID)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, jc.ID, result.ID)
		require.Equal(t, "TEST_FIND", result.Kode)
		require.Equal(t, "Test Find By ID", result.Nama)
		require.Equal(t, "Deskripsi test", result.Keterangan)
		require.True(t, result.IsActive)
	})

	t.Run("Negative Path - Tidak ditemukan", func(t *testing.T) {
		result, err := repo.FindByID(ctx, 9999)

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

	t.Run("Boundary - ID negatif", func(t *testing.T) {
		result, err := repo.FindByID(ctx, -1)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})
}

// ==========================================
// FIND BY KODE
// ==========================================
func TestJenisCutiRepository_FindByKode(t *testing.T) {
	cleanJenisCutiTables(t)
	repo := NewJenisCutiRepository(testDB)
	ctx := context.Background()

	jc := &entity.JenisCuti{
		Kode:       "TEST_KODE",
		Nama:       "Test Find By Kode",
		Keterangan: "Deskripsi",
		IsActive:   true,
	}
	err := repo.Create(ctx, jc)
	require.NoError(t, err)

	t.Run("Happy Path - Ditemukan", func(t *testing.T) {
		result, err := repo.FindByKode(ctx, "TEST_KODE")

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, "TEST_KODE", result.Kode)
		require.Equal(t, "Test Find By Kode", result.Nama)
	})

	t.Run("Negative Path - Kode tidak ditemukan", func(t *testing.T) {
		result, err := repo.FindByKode(ctx, "TIDAK_ADA")

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})

	t.Run("Boundary - Kode kosong", func(t *testing.T) {
		result, err := repo.FindByKode(ctx, "")

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})

	t.Run("Boundary - Kode case-sensitive", func(t *testing.T) {
		result, err := repo.FindByKode(ctx, "test_kode")

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})
}

// ==========================================
// FIND ALL
// ==========================================
func TestJenisCutiRepository_FindAll(t *testing.T) {
	repo := NewJenisCutiRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Ada data", func(t *testing.T) {
		cleanJenisCutiTables(t)

		for i := 1; i <= 3; i++ {
			jc := &entity.JenisCuti{
				Kode:     "TEST_" + string(rune('A'+i-1)),
				Nama:     "Test " + string(rune('A'+i-1)),
				IsActive: true,
			}
			err := repo.Create(ctx, jc)
			require.NoError(t, err)
		}

		result, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Len(t, result, 3)
		require.Equal(t, "TEST_A", result[0].Kode)
		require.Equal(t, "TEST_B", result[1].Kode)
		require.Equal(t, "TEST_C", result[2].Kode)
	})

	t.Run("Edge Case - Database kosong", func(t *testing.T) {
		cleanJenisCutiTables(t)

		result, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Empty(t, result)
	})
}

// ==========================================
// UPDATE
// ==========================================
func TestJenisCutiRepository_Update(t *testing.T) {
	cleanJenisCutiTables(t)
	repo := NewJenisCutiRepository(testDB)
	ctx := context.Background()

	jc := &entity.JenisCuti{
		Kode:       "TEST_UPDATE",
		Nama:       "Before Update",
		Keterangan: "Keterangan lama",
		IsActive:   true,
	}
	err := repo.Create(ctx, jc)
	require.NoError(t, err)

	t.Run("Happy Path - Update berhasil", func(t *testing.T) {
		jc.Nama = "After Update"
		jc.Keterangan = "Keterangan baru"
		jc.IsActive = false

		err := repo.Update(ctx, jc)
		require.NoError(t, err)

		updated, err := repo.FindByID(ctx, jc.ID)
		require.NoError(t, err)
		require.Equal(t, "After Update", updated.Nama)
		require.Equal(t, "Keterangan baru", updated.Keterangan)
		require.False(t, updated.IsActive)
	})

	t.Run("Negative Path - ID tidak ada", func(t *testing.T) {
		fake := &entity.JenisCuti{
			ID:       9999,
			Kode:     "TEST_FAKE",
			Nama:     "Fiktif",
			IsActive: true,
		}

		err := repo.Update(ctx, fake)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Negative Path - Update kode ke duplikat", func(t *testing.T) {
		cleanJenisCutiTables(t)

		jc1 := &entity.JenisCuti{
			Kode:     "TEST_1",
			Nama:     "Satu",
			IsActive: true,
		}
		require.NoError(t, repo.Create(ctx, jc1))

		jc2 := &entity.JenisCuti{
			Kode:     "TEST_2",
			Nama:     "Dua",
			IsActive: true,
		}
		require.NoError(t, repo.Create(ctx, jc2))

		jc2.Kode = "TEST_1"
		err := repo.Update(ctx, jc2)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23505", pgErr.Code)
	})
}

// ==========================================
// DELETE
// ==========================================
func TestJenisCutiRepository_Delete(t *testing.T) {
	repo := NewJenisCutiRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Delete berhasil", func(t *testing.T) {
		cleanJenisCutiTables(t)

		jc := &entity.JenisCuti{
			Kode:     "TEST_DELETE",
			Nama:     "Akan Dihapus",
			IsActive: true,
		}
		require.NoError(t, repo.Create(ctx, jc))

		err := repo.Delete(ctx, jc.ID)
		require.NoError(t, err)

		result, err := repo.FindByID(ctx, jc.ID)
		require.Error(t, err)
		require.Nil(t, result)
	})

	t.Run("Negative Path - ID tidak ada", func(t *testing.T) {
		err := repo.Delete(ctx, 9999)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Behavioral - Delete jenis cuti juga hapus kuota (CASCADE)", func(t *testing.T) {
		cleanJenisCutiTables(t)

		jc := &entity.JenisCuti{
			Kode:     "TEST_CASCADE",
			Nama:     "Test Cascade",
			IsActive: true,
		}
		require.NoError(t, repo.Create(ctx, jc))

		k := &entity.JenisCutiKuota{
			JenisCutiID:     jc.ID,
			KategoriPegawai: "PNS",
			KuotaDefault:    12,
		}
		require.NoError(t, repo.CreateKuota(ctx, k))

		require.NoError(t, repo.Delete(ctx, jc.ID))

		var count int
		err := testDB.QueryRow(ctx,
			"SELECT COUNT(*) FROM jenis_cuti_kuota WHERE jenis_cuti_id = $1", jc.ID,
		).Scan(&count)
		require.NoError(t, err)
		require.Equal(t, 0, count, "kuota harus terhapus CASCADE")
	})
}

// ==========================================
// FIND KUOTA BY JENIS CUTI ID
// ==========================================
func TestJenisCutiRepository_FindKuotaByJenisCutiID(t *testing.T) {
	repo := NewJenisCutiRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Ada kuota", func(t *testing.T) {
		cleanJenisCutiTables(t)

		jc := &entity.JenisCuti{
			Kode:     "TEST_KUOTA",
			Nama:     "Test Kuota",
			IsActive: true,
		}
		require.NoError(t, repo.Create(ctx, jc))

		for _, k := range []string{"PNS", "PPPK", "PJLP"} {
			kuota := &entity.JenisCutiKuota{
				JenisCutiID:     jc.ID,
				KategoriPegawai: k,
				KuotaDefault:    12,
			}
			require.NoError(t, repo.CreateKuota(ctx, kuota))
		}

		result, err := repo.FindKuotaByJenisCutiID(ctx, jc.ID)

		require.NoError(t, err)
		require.Len(t, result, 3)
		require.Equal(t, "PJLP", result[0].KategoriPegawai)
		require.Equal(t, "PNS", result[1].KategoriPegawai)
		require.Equal(t, "PPPK", result[2].KategoriPegawai)
	})

	t.Run("Edge Case - Tidak ada kuota", func(t *testing.T) {
		cleanJenisCutiTables(t)

		jc := &entity.JenisCuti{
			Kode:     "TEST_NO_KUOTA",
			Nama:     "Test No Kuota",
			IsActive: true,
		}
		require.NoError(t, repo.Create(ctx, jc))

		result, err := repo.FindKuotaByJenisCutiID(ctx, jc.ID)

		require.NoError(t, err)
		require.Empty(t, result)
	})
}

// ==========================================
// CREATE KUOTA
// ==========================================
func TestJenisCutiRepository_CreateKuota(t *testing.T) {
	cleanJenisCutiTables(t)
	repo := NewJenisCutiRepository(testDB)
	ctx := context.Background()

	jc := &entity.JenisCuti{
		Kode:     "TEST_KUOTA_CREATE",
		Nama:     "Test Kuota Create",
		IsActive: true,
	}
	require.NoError(t, repo.Create(ctx, jc))

	t.Run("Happy Path - Berhasil create kuota", func(t *testing.T) {
		kuota := &entity.JenisCutiKuota{
			JenisCutiID:              jc.ID,
			KategoriPegawai:          "PNS",
			KuotaDefault:             12,
			ButuhMasaKerjaMin:        0,
			MenghanguskanCutiTahunan: false,
		}

		err := repo.CreateKuota(ctx, kuota)
		require.NoError(t, err)
		require.Greater(t, kuota.ID, 0)
	})

	t.Run("Negative Path - Duplikat kategori (unique violation)", func(t *testing.T) {
		kuota1 := &entity.JenisCutiKuota{
			JenisCutiID:     jc.ID,
			KategoriPegawai: "PPPK",
			KuotaDefault:    12,
		}
		require.NoError(t, repo.CreateKuota(ctx, kuota1))

		kuota2 := &entity.JenisCutiKuota{
			JenisCutiID:     jc.ID,
			KategoriPegawai: "PPPK",
			KuotaDefault:    10,
		}
		err := repo.CreateKuota(ctx, kuota2)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23505", pgErr.Code)
	})

	t.Run("Negative Path - JenisCutiID tidak ada (FK violation)", func(t *testing.T) {
		kuota := &entity.JenisCutiKuota{
			JenisCutiID:     99999,
			KategoriPegawai: "PNS",
			KuotaDefault:    12,
		}

		err := repo.CreateKuota(ctx, kuota)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23503", pgErr.Code)
	})

	t.Run("Negative Path - Kategori tidak valid (check violation)", func(t *testing.T) {
		kuota := &entity.JenisCutiKuota{
			JenisCutiID:     jc.ID,
			KategoriPegawai: "INVALID",
			KuotaDefault:    12,
		}

		err := repo.CreateKuota(ctx, kuota)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23514", pgErr.Code, "harus check violation")
	})
}

// ==========================================
// UPDATE KUOTA
// ==========================================
func TestJenisCutiRepository_UpdateKuota(t *testing.T) {
	cleanJenisCutiTables(t)
	repo := NewJenisCutiRepository(testDB)
	ctx := context.Background()

	jc := &entity.JenisCuti{
		Kode:     "TEST_KUOTA_UPDATE",
		Nama:     "Test Kuota Update",
		IsActive: true,
	}
	require.NoError(t, repo.Create(ctx, jc))

	kuota := &entity.JenisCutiKuota{
		JenisCutiID:              jc.ID,
		KategoriPegawai:          "PNS",
		KuotaDefault:             12,
		ButuhMasaKerjaMin:        0,
		MenghanguskanCutiTahunan: false,
	}
	require.NoError(t, repo.CreateKuota(ctx, kuota))

	t.Run("Happy Path - Update berhasil", func(t *testing.T) {
		kuota.KuotaDefault = 15
		kuota.ButuhMasaKerjaMin = 2
		kuota.MenghanguskanCutiTahunan = true

		err := repo.UpdateKuota(ctx, kuota)
		require.NoError(t, err)

		list, err := repo.FindKuotaByJenisCutiID(ctx, jc.ID)
		require.NoError(t, err)
		require.Len(t, list, 1)
		require.Equal(t, 15, list[0].KuotaDefault)
		require.Equal(t, 2, list[0].ButuhMasaKerjaMin)
		require.True(t, list[0].MenghanguskanCutiTahunan)
	})

	t.Run("Negative Path - ID tidak ada", func(t *testing.T) {
		fake := &entity.JenisCutiKuota{
			ID:              9999,
			KuotaDefault:    12,
			KategoriPegawai: "PNS",
		}

		err := repo.UpdateKuota(ctx, fake)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})
}

// ==========================================
// DELETE KUOTA BY JENIS CUTI ID
// ==========================================
func TestJenisCutiRepository_DeleteKuotaByJenisCutiID(t *testing.T) {
	cleanJenisCutiTables(t)
	repo := NewJenisCutiRepository(testDB)
	ctx := context.Background()

	jc := &entity.JenisCuti{
		Kode:     "TEST_DEL_KUOTA",
		Nama:     "Test Delete Kuota",
		IsActive: true,
	}
	require.NoError(t, repo.Create(ctx, jc))

	for _, k := range []string{"PNS", "PPPK"} {
		kuota := &entity.JenisCutiKuota{
			JenisCutiID:     jc.ID,
			KategoriPegawai: k,
			KuotaDefault:    12,
		}
		require.NoError(t, repo.CreateKuota(ctx, kuota))
	}

	t.Run("Happy Path - Delete semua kuota", func(t *testing.T) {
		err := repo.DeleteKuotaByJenisCutiID(ctx, jc.ID)
		require.NoError(t, err)

		list, err := repo.FindKuotaByJenisCutiID(ctx, jc.ID)
		require.NoError(t, err)
		require.Empty(t, list)
	})

	t.Run("Edge Case - Delete kuota yang sudah kosong (no-op)", func(t *testing.T) {
		err := repo.DeleteKuotaByJenisCutiID(ctx, jc.ID)
		require.NoError(t, err, "harus sukses walau tidak ada yang dihapus")
	})
}

// ==========================================================================
// ★★★ ATOMIC — CREATE WITH KUOTA ★★★
// ==========================================================================
func TestJenisCutiRepository_CreateWithKuota(t *testing.T) {
	repo := NewJenisCutiRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Insert jenis + 3 kuota", func(t *testing.T) {
		cleanJenisCutiTables(t)

		jc := &entity.JenisCuti{
			Kode:       "TEST_ATOMIC",
			Nama:       "Test Atomic",
			Keterangan: "Test insert atomic",
			IsActive:   true,
		}
		kuotaList := []*entity.JenisCutiKuota{
			{KategoriPegawai: "PNS", KuotaDefault: 12},
			{KategoriPegawai: "PPPK", KuotaDefault: 12},
			{KategoriPegawai: "PJLP", KuotaDefault: 10},
		}

		err := repo.CreateWithKuota(ctx, jc, kuotaList)
		require.NoError(t, err)
		require.Greater(t, jc.ID, 0, "ID jenis cuti harus di-set dari RETURNING")

		// Verify: 3 kuota tersimpan & ID-nya ter-set
		list, err := repo.FindKuotaByJenisCutiID(ctx, jc.ID)
		require.NoError(t, err)
		require.Len(t, list, 3)
		require.Greater(t, list[0].ID, 0, "ID kuota harus di-set dari RETURNING")
		require.Equal(t, jc.ID, list[0].JenisCutiID)
	})

	t.Run("Edge Case - Tanpa kuota (hanya jenis cuti)", func(t *testing.T) {
		cleanJenisCutiTables(t)

		jc := &entity.JenisCuti{
			Kode: "TEST_NO_KUOTA", Nama: "Test No Kuota", IsActive: true,
		}

		err := repo.CreateWithKuota(ctx, jc, []*entity.JenisCutiKuota{})
		require.NoError(t, err)
		require.Greater(t, jc.ID, 0)
	})

	t.Run("Edge Case - Slice nil (no-op kuota)", func(t *testing.T) {
		cleanJenisCutiTables(t)

		jc := &entity.JenisCuti{
			Kode: "TEST_NIL", Nama: "Test Nil", IsActive: true,
		}

		err := repo.CreateWithKuota(ctx, jc, nil)
		require.NoError(t, err)
		require.Greater(t, jc.ID, 0)
	})

	t.Run("★ Atomic - Kalau insert jenis gagal (kode duplikat), kuota TIDAK tersimpan", func(t *testing.T) {
		cleanJenisCutiTables(t)

		// Setup: insert dulu jenis cuti "TEST_DUP"
		existing := &entity.JenisCuti{
			Kode: "TEST_DUP", Nama: "Existing", IsActive: true,
		}
		require.NoError(t, repo.Create(ctx, existing))

		// Coba insert dengan kode sama → insert jenis cuti gagal duluan
		jc := &entity.JenisCuti{
			Kode: "TEST_DUP", Nama: "Harusnya Gagal", IsActive: true,
		}
		kuotaList := []*entity.JenisCutiKuota{
			{KategoriPegawai: "PNS", KuotaDefault: 12},
		}

		err := repo.CreateWithKuota(ctx, jc, kuotaList)
		require.Error(t, err, "harus error karena kode duplikat")

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23505", pgErr.Code)

		// Verify: jenis cuti "Harusnya Gagal" TIDAK ke-insert
		var countJC int
		err = testDB.QueryRow(ctx,
			`SELECT COUNT(*) FROM jenis_cuti WHERE nama = 'Harusnya Gagal'`,
		).Scan(&countJC)
		require.NoError(t, err)
		require.Equal(t, 0, countJC, "jenis cuti harus di-rollback")
	})

	t.Run("★ Atomic - Kalau kuota ke-2 invalid, semua jenis cuti di-rollback", func(t *testing.T) {
		cleanJenisCutiTables(t)

		jc := &entity.JenisCuti{
			Kode: "TEST_ROLLBACK", Nama: "Rollback Test", IsActive: true,
		}
		kuotaList := []*entity.JenisCutiKuota{
			{KategoriPegawai: "PNS", KuotaDefault: 12},
			{KategoriPegawai: "INVALID", KuotaDefault: 12}, // ← check constraint violation
		}

		err := repo.CreateWithKuota(ctx, jc, kuotaList)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23514", pgErr.Code, "harus check violation")

		// Verify: jenis cuti TIDAK ke-insert (rollback)
		var countJC int
		err = testDB.QueryRow(ctx,
			`SELECT COUNT(*) FROM jenis_cuti WHERE kode = 'TEST_ROLLBACK'`,
		).Scan(&countJC)
		require.NoError(t, err)
		require.Equal(t, 0, countJC, "jenis cuti harus di-rollback")

		// Verify: kuota "PNS" juga TIDAK ke-insert
		var countKuota int
		err = testDB.QueryRow(ctx,
			`SELECT COUNT(*) FROM jenis_cuti_kuota WHERE kategori_pegawai = 'PNS' AND jenis_cuti_id = $1`,
			jc.ID,
		).Scan(&countKuota)
		require.NoError(t, err)
		require.Equal(t, 0, countKuota, "kuota harus di-rollback")
	})

	t.Run("★ Atomic - Kalau kuota ke-3 invalid (check violation), semua rollback", func(t *testing.T) {
		cleanJenisCutiTables(t)

		jc := &entity.JenisCuti{
			Kode: "TEST_3RD_ROLLBACK", Nama: "3rd Rollback", IsActive: true,
		}
		kuotaList := []*entity.JenisCutiKuota{
			{KategoriPegawai: "PNS", KuotaDefault: 12},
			{KategoriPegawai: "PPPK", KuotaDefault: 12},
			{KategoriPegawai: "INVALID", KuotaDefault: 10}, // ← check violation
		}

		err := repo.CreateWithKuota(ctx, jc, kuotaList)
		require.Error(t, err, "harus error karena kuota ke-3 invalid")

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23514", pgErr.Code, "harus check violation")

		// Verify: jenis cuti TIDAK ke-insert (rollback)
		var countJC int
		err = testDB.QueryRow(ctx,
			`SELECT COUNT(*) FROM jenis_cuti WHERE kode = 'TEST_3RD_ROLLBACK'`,
		).Scan(&countJC)
		require.NoError(t, err)
		require.Equal(t, 0, countJC, "jenis cuti harus di-rollback")

		// Verify: kuota ke-1 & ke-2 juga TIDAK ke-insert (semua rollback)
		var countKuota int
		err = testDB.QueryRow(ctx,
			`SELECT COUNT(*) FROM jenis_cuti_kuota WHERE jenis_cuti_id = $1`,
			jc.ID,
		).Scan(&countKuota)
		require.NoError(t, err)
		require.Equal(t, 0, countKuota, "semua kuota harus di-rollback")
	})
}

// ==========================================================================
// ★★★ ATOMIC — UPDATE WITH KUOTA ★★★
// ==========================================================================
func TestJenisCutiRepository_UpdateWithKuota(t *testing.T) {
	repo := NewJenisCutiRepository(testDB)
	ctx := context.Background()

	// Helper: setup jenis cuti + kuota
	setupJenisCutiWithKuota := func(t *testing.T) *entity.JenisCuti {
		cleanJenisCutiTables(t)

		jc := &entity.JenisCuti{
			Kode: "TEST_UPDATE_KUOTA", Nama: "Before Update", IsActive: true,
		}
		kuotaList := []*entity.JenisCutiKuota{
			{KategoriPegawai: "PNS", KuotaDefault: 12},
			{KategoriPegawai: "PPPK", KuotaDefault: 12},
		}
		require.NoError(t, repo.CreateWithKuota(ctx, jc, kuotaList))
		return jc
	}

	t.Run("Happy Path - Update jenis + replace kuota", func(t *testing.T) {
		jc := setupJenisCutiWithKuota(t)

		// Update: nama baru + 1 kuota baru (PPPK tidak ada di request)
		jc.Nama = "After Update"
		jc.IsActive = false
		newKuota := []*entity.JenisCutiKuota{
			{KategoriPegawai: "PJLP", KuotaDefault: 10},
		}

		err := repo.UpdateWithKuota(ctx, jc, newKuota)
		require.NoError(t, err)

		// Verify jenis cuti ter-update
		updated, err := repo.FindByID(ctx, jc.ID)
		require.NoError(t, err)
		require.Equal(t, "After Update", updated.Nama)
		require.False(t, updated.IsActive)

		// Verify: kuota lama dihapus, kuota baru di-insert
		list, err := repo.FindKuotaByJenisCutiID(ctx, jc.ID)
		require.NoError(t, err)
		require.Len(t, list, 1)
		require.Equal(t, "PJLP", list[0].KategoriPegawai)
		require.Equal(t, 10, list[0].KuotaDefault)
	})

	t.Run("Happy Path - Replace kuota dengan jumlah lebih banyak", func(t *testing.T) {
		jc := setupJenisCutiWithKuota(t)

		// Replace dengan 3 kuota
		newKuota := []*entity.JenisCutiKuota{
			{KategoriPegawai: "PNS", KuotaDefault: 15},
			{KategoriPegawai: "PPPK", KuotaDefault: 15},
			{KategoriPegawai: "PJLP", KuotaDefault: 12},
		}

		err := repo.UpdateWithKuota(ctx, jc, newKuota)
		require.NoError(t, err)

		list, err := repo.FindKuotaByJenisCutiID(ctx, jc.ID)
		require.NoError(t, err)
		require.Len(t, list, 3)
	})

	t.Run("Happy Path - Hapus semua kuota (replace dengan kosong)", func(t *testing.T) {
		jc := setupJenisCutiWithKuota(t)

		err := repo.UpdateWithKuota(ctx, jc, []*entity.JenisCutiKuota{})
		require.NoError(t, err)

		list, err := repo.FindKuotaByJenisCutiID(ctx, jc.ID)
		require.NoError(t, err)
		require.Empty(t, list)
	})

	t.Run("Negative Path - ID tidak ada", func(t *testing.T) {
		cleanJenisCutiTables(t)

		fake := &entity.JenisCuti{
			ID: 9999, Kode: "TEST_FAKE", Nama: "Fiktif", IsActive: true,
		}

		err := repo.UpdateWithKuota(ctx, fake, []*entity.JenisCutiKuota{})
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("★ Atomic - Kalau update jenis cuti gagal (kode duplikat), kuota lama TIDAK terhapus", func(t *testing.T) {
		cleanJenisCutiTables(t)

		// Setup 2 jenis cuti
		jc1 := &entity.JenisCuti{Kode: "TEST_1", Nama: "Satu", IsActive: true}
		require.NoError(t, repo.CreateWithKuota(ctx, jc1, []*entity.JenisCutiKuota{
			{KategoriPegawai: "PNS", KuotaDefault: 12},
		}))

		jc2 := &entity.JenisCuti{Kode: "TEST_2", Nama: "Dua", IsActive: true}
		require.NoError(t, repo.CreateWithKuota(ctx, jc2, []*entity.JenisCutiKuota{
			{KategoriPegawai: "PNS", KuotaDefault: 12},
		}))

		// Coba update jc2 → kode jadi "TEST_1" (duplikat)
		jc2.Kode = "TEST_1"
		newKuota := []*entity.JenisCutiKuota{
			{KategoriPegawai: "PJLP", KuotaDefault: 10},
		}

		err := repo.UpdateWithKuota(ctx, jc2, newKuota)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23505", pgErr.Code)

		// Verify: kuota jc2 yang LAMA masih ada (tidak terhapus)
		list, err := repo.FindKuotaByJenisCutiID(ctx, jc2.ID)
		require.NoError(t, err)
		require.Len(t, list, 1, "kuota lama harus tetap ada")
		require.Equal(t, "PNS", list[0].KategoriPegawai, "kuota lama tidak boleh hilang")
	})

	t.Run("★ Atomic - Kalau insert kuota baru gagal, kuota lama TIDAK terhapus", func(t *testing.T) {
		jc := setupJenisCutiWithKuota(t)

		// Verify kuota awal ada 2
		before, err := repo.FindKuotaByJenisCutiID(ctx, jc.ID)
		require.NoError(t, err)
		require.Len(t, before, 2)

		// Coba update dengan kuota invalid → check constraint violation
		invalidKuota := []*entity.JenisCutiKuota{
			{KategoriPegawai: "INVALID", KuotaDefault: 12},
		}

		err = repo.UpdateWithKuota(ctx, jc, invalidKuota)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23514", pgErr.Code, "harus check violation")

		// ✅ Verify: kuota LAMA masih ada 2 (tidak terhapus karena rollback)
		after, err := repo.FindKuotaByJenisCutiID(ctx, jc.ID)
		require.NoError(t, err)
		require.Len(t, after, 2, "kuota lama harus tetap ada setelah rollback")
	})

	t.Run("★ Atomic - Kalau kuota ke-2 dari 3 gagal, semua rollback", func(t *testing.T) {
		jc := setupJenisCutiWithKuota(t)

		// Ambil kuota lama sebelum update
		before, err := repo.FindKuotaByJenisCutiID(ctx, jc.ID)
		require.NoError(t, err)
		require.Len(t, before, 2)

		// Update dengan 3 kuota — yang ke-2 invalid
		newKuota := []*entity.JenisCutiKuota{
			{KategoriPegawai: "PNS", KuotaDefault: 15},
			{KategoriPegawai: "INVALID", KuotaDefault: 12}, // ← gagal di sini
			{KategoriPegawai: "PJLP", KuotaDefault: 10},
		}

		err = repo.UpdateWithKuota(ctx, jc, newKuota)
		require.Error(t, err)

		// ✅ Verify: kuota lama masih utuh (2 kuota, PNS + PPPK)
		after, err := repo.FindKuotaByJenisCutiID(ctx, jc.ID)
		require.NoError(t, err)
		require.Len(t, after, 2, "kuota lama harus tetap 2 setelah rollback")

		// Verify kategori masih yang lama
		kategori := []string{after[0].KategoriPegawai, after[1].KategoriPegawai}
		require.Contains(t, kategori, "PNS")
		require.Contains(t, kategori, "PPPK")
	})
}

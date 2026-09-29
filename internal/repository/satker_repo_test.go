package repository

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"testing"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

// ==========================================
// HELPER
// ==========================================
// cleanSatkerTable — bersihkan satuan_kerja + dependensinya.
// ⚠️ TRUNCATE satuan_kerja CASCADE — karena self-reference (parent_id).
func cleanSatkerTable(t *testing.T) {
	_, err := testDB.Exec(context.Background(),
		"TRUNCATE TABLE satuan_kerja RESTART IDENTITY CASCADE")
	require.NoError(t, err, "Gagal membersihkan tabel satuan_kerja")
}

// seedSatker — helper untuk bikin satker cepat.
func seedSatker(t *testing.T, repo SatkerRepository, nama string, alias string, parentID *int64) *entity.SatuanKerja {
	ctx := context.Background()

	var aliasPtr *string
	if alias != "" {
		aliasPtr = &alias
	}

	s := &entity.SatuanKerja{
		NamaSatuanKerja: nama,
		Alias:           aliasPtr,
		ParentID:        parentID,
	}
	err := repo.Create(ctx, s)
	require.NoError(t, err)
	return s
}

// ==========================================
// CREATE
// ==========================================

func TestSatkerRepository_Create(t *testing.T) {
	cleanSatkerTable(t)
	repo := NewSatkerRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Berhasil menyimpan data (root)", func(t *testing.T) {
		satker := &entity.SatuanKerja{
			NamaSatuanKerja: "Dinas Kesehatan",
		}

		err := repo.Create(ctx, satker)

		require.NoError(t, err)
		require.Greater(t, satker.ID, int64(0))
	})

	t.Run("Happy Path - Berhasil menyimpan dengan alias", func(t *testing.T) {
		cleanSatkerTable(t)

		alias := "Unpeg"
		satker := &entity.SatuanKerja{
			NamaSatuanKerja: "Sub Bagian Umum dan Kepegawaian",
			Alias:           &alias,
		}

		err := repo.Create(ctx, satker)
		require.NoError(t, err)

		result, err := repo.FindByID(ctx, satker.ID)
		require.NoError(t, err)
		require.NotNil(t, result.Alias)
		require.Equal(t, "Unpeg", *result.Alias)
	})

	t.Run("Happy Path - Alias nil disimpan sebagai NULL", func(t *testing.T) {
		cleanSatkerTable(t)

		satker := &entity.SatuanKerja{
			NamaSatuanKerja: "Dinas Tanpa Alias",
			Alias:           nil,
		}

		err := repo.Create(ctx, satker)
		require.NoError(t, err)

		result, err := repo.FindByID(ctx, satker.ID)
		require.NoError(t, err)
		require.Nil(t, result.Alias)
	})

	t.Run("Happy Path - Berhasil menyimpan dengan parent", func(t *testing.T) {
		cleanSatkerTable(t)

		parent := seedSatker(t, repo, "Dinas Pariwisata", "Dispar", nil)

		child := &entity.SatuanKerja{
			NamaSatuanKerja: "Sekretariat",
			Alias:           strPtr("Sekret"),
			ParentID:        &parent.ID,
		}

		err := repo.Create(ctx, child)
		require.NoError(t, err)
		require.Greater(t, child.ID, int64(0))

		// Verify parent_id tersimpan
		result, err := repo.FindByID(ctx, child.ID)
		require.NoError(t, err)
		require.NotNil(t, result.ParentID)
		require.Equal(t, parent.ID, *result.ParentID)
	})

	t.Run("Negative Path - Parent tidak ada (FK violation)", func(t *testing.T) {
		cleanSatkerTable(t)

		nonExistentParent := int64(99999)
		satker := &entity.SatuanKerja{
			NamaSatuanKerja: "Child Tanpa Parent",
			ParentID:        &nonExistentParent,
		}

		err := repo.Create(ctx, satker)
		require.Error(t, err)
	})

	t.Run("Negative Path - Error duplikat data (Unique Constraint)", func(t *testing.T) {
		cleanSatkerTable(t)

		seedSatker(t, repo, "Dinas Pendidikan", "", nil)

		satker2 := &entity.SatuanKerja{NamaSatuanKerja: "Dinas Pendidikan"}
		err := repo.Create(ctx, satker2)

		require.Error(t, err)
	})

	t.Run("Negative Path - Alias duplikat (Unique Constraint)", func(t *testing.T) {
		cleanSatkerTable(t)

		seedSatker(t, repo, "Dinas A", "DA", nil)

		s2 := &entity.SatuanKerja{
			NamaSatuanKerja: "Dinas B",
			Alias:           strPtr("DA"),
		}
		err := repo.Create(ctx, s2)
		require.Error(t, err)
	})

	t.Run("Boundary Value - Nama satker sangat panjang (300 karakter)", func(t *testing.T) {
		cleanSatkerTable(t)

		longName := strings.Repeat("A", 300)
		satker := &entity.SatuanKerja{NamaSatuanKerja: longName}

		err := repo.Create(ctx, satker)

		require.Error(t, err)
	})

	t.Run("Boundary Value - Nama satker kosong (string empty)", func(t *testing.T) {
		cleanSatkerTable(t)

		satker := &entity.SatuanKerja{NamaSatuanKerja: ""}

		err := repo.Create(ctx, satker)

		require.NoError(t, err)
	})

	t.Run("Boundary Value - Alias sangat panjang (100 karakter)", func(t *testing.T) {
		cleanSatkerTable(t)

		longAlias := strings.Repeat("X", 100)
		satker := &entity.SatuanKerja{
			NamaSatuanKerja: "Dinas Alias Panjang",
			Alias:           &longAlias,
		}

		err := repo.Create(ctx, satker)
		require.Error(t, err)
	})

	t.Run("Equivalence - Nama dengan karakter unicode", func(t *testing.T) {
		cleanSatkerTable(t)

		satker := &entity.SatuanKerja{NamaSatuanKerja: "Dinas 日本語"}
		err := repo.Create(ctx, satker)
		require.NoError(t, err)
		require.Equal(t, "Dinas 日本語", satker.NamaSatuanKerja)
	})

	t.Run("Equivalence - Nama dengan simbol", func(t *testing.T) {
		cleanSatkerTable(t)

		satker := &entity.SatuanKerja{NamaSatuanKerja: "Dinas @#$%"}
		err := repo.Create(ctx, satker)
		require.NoError(t, err)
	})

	t.Run("Equivalence - Nama dengan leading/trailing space", func(t *testing.T) {
		cleanSatkerTable(t)

		satker := &entity.SatuanKerja{NamaSatuanKerja: "  Dinas Spasi  "}
		err := repo.Create(ctx, satker)
		require.NoError(t, err)
		require.Equal(t, "  Dinas Spasi  ", satker.NamaSatuanKerja)
	})

	t.Run("Equivalence - Alias dengan leading/trailing space", func(t *testing.T) {
		cleanSatkerTable(t)

		alias := "  DAS  "
		satker := &entity.SatuanKerja{
			NamaSatuanKerja: "Dinas Alias Spasi",
			Alias:           &alias,
		}
		err := repo.Create(ctx, satker)
		require.NoError(t, err)

		result, _ := repo.FindByID(ctx, satker.ID)
		require.NotNil(t, result.Alias)
		require.Equal(t, "  DAS  ", *result.Alias)
	})
}

// ==========================================
// FIND BY ID
// ==========================================

func TestSatkerRepository_FindByID(t *testing.T) {
	cleanSatkerTable(t)
	repo := NewSatkerRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Data ditemukan", func(t *testing.T) {
		cleanSatkerTable(t)
		satker := seedSatker(t, repo, "Dinas Sosial", "", nil)

		result, err := repo.FindByID(ctx, satker.ID)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, satker.NamaSatuanKerja, result.NamaSatuanKerja)
	})

	t.Run("Happy Path - Data dengan alias ditemukan", func(t *testing.T) {
		cleanSatkerTable(t)

		s := seedSatker(t, repo, "Dinas Pariwisata", "Disparda", nil)

		result, err := repo.FindByID(ctx, s.ID)

		require.NoError(t, err)
		require.NotNil(t, result.Alias)
		require.Equal(t, "Disparda", *result.Alias)
	})

	t.Run("Happy Path - Parent info terisi", func(t *testing.T) {
		cleanSatkerTable(t)

		parent := seedSatker(t, repo, "Dinas Pariwisata", "Dispar", nil)
		child := seedSatker(t, repo, "Sekretariat", "Sekret", &parent.ID)

		result, err := repo.FindByID(ctx, child.ID)

		require.NoError(t, err)
		require.NotNil(t, result.ParentNama)
		require.Equal(t, "Dinas Pariwisata", *result.ParentNama)
		require.NotNil(t, result.ParentAlias)
		require.Equal(t, "Dispar", *result.ParentAlias)
	})

	t.Run("Happy Path - Child count terisi", func(t *testing.T) {
		cleanSatkerTable(t)

		parent := seedSatker(t, repo, "Dinas Pariwisata", "Dispar", nil)
		seedSatker(t, repo, "Sekretariat", "Sekret", &parent.ID)
		seedSatker(t, repo, "Bidang Pemasaran", "Bid. Pemasaran", &parent.ID)

		result, err := repo.FindByID(ctx, parent.ID)

		require.NoError(t, err)
		require.Equal(t, 2, result.ChildCount)
	})

	t.Run("Negative Path - Data tidak ditemukan (Error Handling)", func(t *testing.T) {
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

	t.Run("Soft delete - Satker yang dihapus tidak ditemukan", func(t *testing.T) {
		cleanSatkerTable(t)
		s := seedSatker(t, repo, "Dinas Soft Delete", "", nil)
		repo.Delete(ctx, s.ID)

		result, err := repo.FindByID(ctx, s.ID)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})
}

// ==========================================
// FIND ALL
// ==========================================

func TestSatkerRepository_FindAll(t *testing.T) {
	cleanSatkerTable(t)
	repo := NewSatkerRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Mengembalikan list berurutan berdasarkan nama (ASC)", func(t *testing.T) {
		cleanSatkerTable(t)
		seedSatker(t, repo, "Zebra Dept", "", nil)
		seedSatker(t, repo, "Alpha Dept", "", nil)

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Len(t, results, 2)
		require.Equal(t, "Alpha Dept", results[0].NamaSatuanKerja)
		require.Equal(t, "Zebra Dept", results[1].NamaSatuanKerja)
	})

	t.Run("Happy Path - List dengan alias", func(t *testing.T) {
		cleanSatkerTable(t)

		seedSatker(t, repo, "Dinas A", "DA", nil)
		seedSatker(t, repo, "Dinas B", "", nil)

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Len(t, results, 2)

		var dinasA, dinasB *entity.SatuanKerja
		for _, r := range results {
			if r.NamaSatuanKerja == "Dinas A" {
				dinasA = r
			}
			if r.NamaSatuanKerja == "Dinas B" {
				dinasB = r
			}
		}

		require.NotNil(t, dinasA.Alias)
		require.Equal(t, "DA", *dinasA.Alias)
		require.Nil(t, dinasB.Alias)
	})

	t.Run("Edge Case - Database kosong, return nil/empty", func(t *testing.T) {
		cleanSatkerTable(t)

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Empty(t, results)
	})

	t.Run("Edge Case - Banyak data (100 row)", func(t *testing.T) {
		cleanSatkerTable(t)

		for i := 0; i < 100; i++ {
			err := repo.Create(ctx, &entity.SatuanKerja{
				NamaSatuanKerja: "Satker Bulk " + strconv.Itoa(i),
			})
			require.NoError(t, err)
		}

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Len(t, results, 100)

		for i := 1; i < len(results); i++ {
			require.LessOrEqual(t,
				results[i-1].NamaSatuanKerja,
				results[i].NamaSatuanKerja,
			)
		}
	})

	t.Run("Soft delete - Satker yang dihapus tidak muncul", func(t *testing.T) {
		cleanSatkerTable(t)

		s1 := seedSatker(t, repo, "Dinas A", "", nil)
		seedSatker(t, repo, "Dinas B", "", nil)
		repo.Delete(ctx, s1.ID)

		results, err := repo.FindAll(ctx)

		require.NoError(t, err)
		require.Len(t, results, 1)
		require.Equal(t, "Dinas B", results[0].NamaSatuanKerja)
	})
}

// ==========================================
// FIND ALL WITH PARENT
// ==========================================

func TestSatkerRepository_FindAllWithParent(t *testing.T) {
	cleanSatkerTable(t)
	repo := NewSatkerRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Parent info terisi di semua child", func(t *testing.T) {
		cleanSatkerTable(t)

		parent := seedSatker(t, repo, "Dinas Pariwisata", "Dispar", nil)
		seedSatker(t, repo, "Sekretariat", "Sekret", &parent.ID)
		seedSatker(t, repo, "Bidang Pemasaran", "Bid. Pemasaran", &parent.ID)

		results, err := repo.FindAllWithParent(ctx)

		require.NoError(t, err)
		require.Len(t, results, 3)

		// Cari child (bukan parent)
		for _, r := range results {
			if r.ID != parent.ID {
				require.NotNil(t, r.ParentNama)
				require.Equal(t, "Dinas Pariwisata", *r.ParentNama)
			}
		}
	})
}

// ==========================================
// UPDATE
// ==========================================

func TestSatkerRepository_Update(t *testing.T) {
	cleanSatkerTable(t)
	repo := NewSatkerRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - State Transition Update Berhasil", func(t *testing.T) {
		cleanSatkerTable(t)

		satker := seedSatker(t, repo, "Dinas Pariwisata", "", nil)
		satker.NamaSatuanKerja = "Dinas Pariwisata & Budaya"

		err := repo.Update(ctx, satker)
		require.NoError(t, err)

		updatedSatker, _ := repo.FindByID(ctx, satker.ID)
		require.Equal(t, "Dinas Pariwisata & Budaya", updatedSatker.NamaSatuanKerja)
	})

	t.Run("Happy Path - Update alias berhasil", func(t *testing.T) {
		cleanSatkerTable(t)

		s := seedSatker(t, repo, "Dinas C", "DC", nil)

		newAlias := "DC-New"
		s.Alias = &newAlias
		err := repo.Update(ctx, s)
		require.NoError(t, err)

		updated, _ := repo.FindByID(ctx, s.ID)
		require.NotNil(t, updated.Alias)
		require.Equal(t, "DC-New", *updated.Alias)
	})

	t.Run("Happy Path - Update alias ke nil (NULL)", func(t *testing.T) {
		cleanSatkerTable(t)

		s := seedSatker(t, repo, "Dinas D", "DD", nil)

		s.Alias = nil
		err := repo.Update(ctx, s)
		require.NoError(t, err)

		updated, _ := repo.FindByID(ctx, s.ID)
		require.Nil(t, updated.Alias)
	})

	t.Run("Happy Path - Update parent berhasil (pindah hierarki)", func(t *testing.T) {
		cleanSatkerTable(t)

		parentA := seedSatker(t, repo, "Dinas A", "DA", nil)
		parentB := seedSatker(t, repo, "Dinas B", "DB", nil)
		child := seedSatker(t, repo, "Sekretariat", "Sekret", &parentA.ID)

		// Pindah ke parentB
		child.ParentID = &parentB.ID
		err := repo.Update(ctx, child)
		require.NoError(t, err)

		updated, _ := repo.FindByID(ctx, child.ID)
		require.NotNil(t, updated.ParentID)
		require.Equal(t, parentB.ID, *updated.ParentID)
	})

	t.Run("Happy Path - Update parent ke NULL (jadikan root)", func(t *testing.T) {
		cleanSatkerTable(t)

		parent := seedSatker(t, repo, "Dinas A", "DA", nil)
		child := seedSatker(t, repo, "Sekretariat", "Sekret", &parent.ID)

		child.ParentID = nil
		err := repo.Update(ctx, child)
		require.NoError(t, err)

		updated, _ := repo.FindByID(ctx, child.ID)
		require.Nil(t, updated.ParentID)
	})

	t.Run("Negative Path - Update ID yang tidak ada", func(t *testing.T) {
		fakeSatker := &entity.SatuanKerja{ID: 9999, NamaSatuanKerja: "Dinas Fiktif"}
		err := repo.Update(ctx, fakeSatker)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Boundary Value - Update ke nama yang sudah dipakai (Unique Constraint)", func(t *testing.T) {
		cleanSatkerTable(t)

		seedSatker(t, repo, "Dinas A", "", nil)
		s2 := seedSatker(t, repo, "Dinas B", "", nil)

		s2.NamaSatuanKerja = "Dinas A"
		err := repo.Update(ctx, s2)

		require.Error(t, err)
	})

	t.Run("Boundary Value - Update ke alias yang sudah dipakai (Unique Constraint)", func(t *testing.T) {
		cleanSatkerTable(t)

		seedSatker(t, repo, "Dinas A", "DA", nil)
		s2 := seedSatker(t, repo, "Dinas B", "DB", nil)

		newAlias := "DA"
		s2.Alias = &newAlias
		err := repo.Update(ctx, s2)

		require.Error(t, err)
	})

	t.Run("Negative Path - Set parent = diri sendiri (self-parent) — via DB constraint", func(t *testing.T) {
		cleanSatkerTable(t)

		s := seedSatker(t, repo, "Dinas A", "DA", nil)

		// Coba set parent = diri sendiri
		s.ParentID = &s.ID
		err := repo.Update(ctx, s)

		// Harus error karena constraint check_satuan_kerja_no_self_parent
		require.Error(t, err)
	})
}

// ==========================================
// DELETE (soft delete)
// ==========================================

func TestSatkerRepository_Delete(t *testing.T) {
	cleanSatkerTable(t)
	repo := NewSatkerRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Data berhasil dihapus (soft delete)", func(t *testing.T) {
		cleanSatkerTable(t)
		satker := seedSatker(t, repo, "Dinas Perhubungan", "", nil)

		err := repo.Delete(ctx, satker.ID)
		require.NoError(t, err)

		// Verify: tidak ditemukan via FindByID
		result, errFind := repo.FindByID(ctx, satker.ID)
		require.Error(t, errFind)
		require.Equal(t, pgx.ErrNoRows, errFind)
		require.Nil(t, result)

		// Verify: deleted_at terisi di DB
		var deletedAt *string
		testDB.QueryRow(ctx, "SELECT deleted_at::text FROM satuan_kerja WHERE id = $1", satker.ID).Scan(&deletedAt)
		require.NotNil(t, deletedAt)
	})

	t.Run("Negative Path - Hapus ID yang tidak ada", func(t *testing.T) {
		err := repo.Delete(ctx, 9999)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Idempotency - Delete dua kali", func(t *testing.T) {
		cleanSatkerTable(t)

		satkerIdem := seedSatker(t, repo, "Satker Idempotent", "", nil)

		err1 := repo.Delete(ctx, satkerIdem.ID)
		require.NoError(t, err1)

		err2 := repo.Delete(ctx, satkerIdem.ID)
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
// HIERARKI — CountChildren
// ==========================================

func TestSatkerRepository_CountChildren(t *testing.T) {
	cleanSatkerTable(t)
	repo := NewSatkerRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Parent dengan 2 child", func(t *testing.T) {
		cleanSatkerTable(t)

		parent := seedSatker(t, repo, "Dinas Pariwisata", "Dispar", nil)
		seedSatker(t, repo, "Sekretariat", "Sekret", &parent.ID)
		seedSatker(t, repo, "Bidang Pemasaran", "Bid. Pemasaran", &parent.ID)

		count, err := repo.CountChildren(ctx, parent.ID)

		require.NoError(t, err)
		require.Equal(t, 2, count)
	})

	t.Run("Happy Path - Satker tanpa child", func(t *testing.T) {
		cleanSatkerTable(t)

		s := seedSatker(t, repo, "Seksi Promosi", "Seksi Promosi", nil)

		count, err := repo.CountChildren(ctx, s.ID)

		require.NoError(t, err)
		require.Equal(t, 0, count)
	})

	t.Run("Soft delete - Child yang dihapus tidak dihitung", func(t *testing.T) {
		cleanSatkerTable(t)

		parent := seedSatker(t, repo, "Dinas A", "DA", nil)
		child := seedSatker(t, repo, "Sekretariat", "Sekret", &parent.ID)

		repo.Delete(ctx, child.ID)

		count, err := repo.CountChildren(ctx, parent.ID)
		require.NoError(t, err)
		require.Equal(t, 0, count)
	})

	t.Run("Boundary - ID tidak ada", func(t *testing.T) {
		count, err := repo.CountChildren(ctx, 9999)
		require.NoError(t, err)
		require.Equal(t, 0, count)
	})
}

// ==========================================
// HIERARKI — CountPegawai
// ==========================================

func TestSatkerRepository_CountPegawai(t *testing.T) {
	cleanSatkerTable(t)
	repo := NewSatkerRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Satker tanpa pegawai", func(t *testing.T) {
		cleanSatkerTable(t)

		s := seedSatker(t, repo, "Dinas A", "DA", nil)

		count, err := repo.CountPegawai(ctx, s.ID)
		require.NoError(t, err)
		require.Equal(t, 0, count)
	})

	t.Run("Boundary - ID tidak ada", func(t *testing.T) {
		count, err := repo.CountPegawai(ctx, 9999)
		require.NoError(t, err)
		require.Equal(t, 0, count)
	})
}

// ==========================================
// HIERARKI — FindDescendantIDs
// ==========================================

func TestSatkerRepository_FindDescendantIDs(t *testing.T) {
	cleanSatkerTable(t)
	repo := NewSatkerRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Parent dengan 2 child", func(t *testing.T) {
		cleanSatkerTable(t)

		parent := seedSatker(t, repo, "Dinas A", "DA", nil)
		c1 := seedSatker(t, repo, "Sekretariat", "Sekret", &parent.ID)
		c2 := seedSatker(t, repo, "Bidang", "Bid", &parent.ID)

		ids, err := repo.FindDescendantIDs(ctx, parent.ID)

		require.NoError(t, err)
		require.Len(t, ids, 2)
		require.Contains(t, ids, c1.ID)
		require.Contains(t, ids, c2.ID)
	})

	t.Run("Happy Path - Multi-level (grandchild)", func(t *testing.T) {
		cleanSatkerTable(t)

		root := seedSatker(t, repo, "Root", "R", nil)
		mid := seedSatker(t, repo, "Mid", "M", &root.ID)
		leaf := seedSatker(t, repo, "Leaf", "L", &mid.ID)

		ids, err := repo.FindDescendantIDs(ctx, root.ID)

		require.NoError(t, err)
		require.Len(t, ids, 2)
		require.Contains(t, ids, mid.ID)
		require.Contains(t, ids, leaf.ID)
	})

	t.Run("Happy Path - Satker tanpa descendant", func(t *testing.T) {
		cleanSatkerTable(t)

		s := seedSatker(t, repo, "Leaf", "L", nil)

		ids, err := repo.FindDescendantIDs(ctx, s.ID)
		require.NoError(t, err)
		require.Empty(t, ids)
	})
}

// ==========================================
// HIERARKI — IsDescendant
// ==========================================

func TestSatkerRepository_IsDescendant(t *testing.T) {
	cleanSatkerTable(t)
	repo := NewSatkerRepository(testDB)
	ctx := context.Background()

	t.Run("Happy Path - Cek descendant langsung", func(t *testing.T) {
		cleanSatkerTable(t)

		parent := seedSatker(t, repo, "Dinas A", "DA", nil)
		child := seedSatker(t, repo, "Sekretariat", "Sekret", &parent.ID)

		isDesc, err := repo.IsDescendant(ctx, parent.ID, child.ID)
		require.NoError(t, err)
		require.True(t, isDesc)
	})

	t.Run("Happy Path - Cek grandchild", func(t *testing.T) {
		cleanSatkerTable(t)

		root := seedSatker(t, repo, "Root", "R", nil)
		mid := seedSatker(t, repo, "Mid", "M", &root.ID)
		leaf := seedSatker(t, repo, "Leaf", "L", &mid.ID)

		isDesc, err := repo.IsDescendant(ctx, root.ID, leaf.ID)
		require.NoError(t, err)
		require.True(t, isDesc)
	})

	t.Run("Negative - Bukan descendant", func(t *testing.T) {
		cleanSatkerTable(t)

		a := seedSatker(t, repo, "A", "A", nil)
		b := seedSatker(t, repo, "B", "B", nil)

		isDesc, err := repo.IsDescendant(ctx, a.ID, b.ID)
		require.NoError(t, err)
		require.False(t, isDesc)
	})

	t.Run("Negative - Cek diri sendiri (bukan descendant diri sendiri)", func(t *testing.T) {
		cleanSatkerTable(t)

		s := seedSatker(t, repo, "A", "A", nil)

		isDesc, err := repo.IsDescendant(ctx, s.ID, s.ID)
		require.NoError(t, err)
		require.False(t, isDesc, "satker bukan descendant dirinya sendiri")
	})
}

// ==========================================
// CONCURRENCY / RACE CONDITION
// ==========================================

func TestSatkerRepository_Concurrency(t *testing.T) {
	cleanSatkerTable(t)
	repo := NewSatkerRepository(testDB)
	ctx := context.Background()

	t.Run("Concurrency - Dua goroutine insert nama sama", func(t *testing.T) {
		cleanSatkerTable(t)

		const goroutines = 5
		var wg sync.WaitGroup
		errs := make([]error, goroutines)

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				satker := &entity.SatuanKerja{NamaSatuanKerja: "Satker Race"}
				errs[idx] = repo.Create(ctx, satker)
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

	t.Run("Concurrency - Dua goroutine insert alias sama", func(t *testing.T) {
		cleanSatkerTable(t)

		const goroutines = 5
		var wg sync.WaitGroup
		errs := make([]error, goroutines)

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				alias := "RACE"
				satker := &entity.SatuanKerja{
					NamaSatuanKerja: "Satker Alias Race " + strconv.Itoa(idx),
					Alias:           &alias,
				}
				errs[idx] = repo.Create(ctx, satker)
			}(i)
		}
		wg.Wait()

		successCount := 0
		for _, err := range errs {
			if err == nil {
				successCount++
			}
		}

		require.Equal(t, 1, successCount, "hanya 1 goroutine yang boleh sukses insert alias")
	})

	t.Run("Concurrency - Delete & FindByID bersamaan", func(t *testing.T) {
		cleanSatkerTable(t)

		satker := seedSatker(t, repo, "Satker Concurrent", "", nil)

		var wg sync.WaitGroup
		wg.Add(2)

		var deleteErr error
		var findErr error

		go func() {
			defer wg.Done()
			deleteErr = repo.Delete(ctx, satker.ID)
		}()

		go func() {
			defer wg.Done()
			_, findErr = repo.FindByID(ctx, satker.ID)
		}()

		wg.Wait()

		require.NoError(t, deleteErr)
		if findErr != nil {
			require.Equal(t, pgx.ErrNoRows, findErr)
		}
	})
}

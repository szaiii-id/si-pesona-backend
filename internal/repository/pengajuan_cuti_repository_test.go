package repository

import (
	"context"
	"strconv"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

// ==========================================
// HELPER — SETUP DATA
// ==========================================
//
// Setup: 2 pegawai + 1 jenis cuti + 1 status.
// Return: pegawaiID1, pegawaiID2, jenisCutiID.
func setupPengajuanCutiForeignKey(t *testing.T) (pegawaiID1, pegawaiID2, jenisCutiID int) {
	ctx := context.Background()

	// Truncate
	_, err := testDB.Exec(ctx, `
		TRUNCATE TABLE pengajuan_cuti_libur RESTART IDENTITY CASCADE;
		TRUNCATE TABLE pengajuan_cuti RESTART IDENTITY CASCADE;
		TRUNCATE TABLE kuota_cuti RESTART IDENTITY CASCADE;
		TRUNCATE TABLE riwayat_jabatan, riwayat_golongan RESTART IDENTITY CASCADE;
		TRUNCATE TABLE pegawai RESTART IDENTITY CASCADE;
		TRUNCATE TABLE jenis_cuti RESTART IDENTITY CASCADE;
		TRUNCATE TABLE status_pegawai RESTART IDENTITY CASCADE;
		TRUNCATE TABLE golongan RESTART IDENTITY CASCADE;
		TRUNCATE TABLE satuan_kerja RESTART IDENTITY CASCADE;
		TRUNCATE TABLE jenis RESTART IDENTITY CASCADE;
		TRUNCATE TABLE eselon RESTART IDENTITY CASCADE;
		TRUNCATE TABLE jabatan RESTART IDENTITY CASCADE;
		TRUNCATE TABLE users RESTART IDENTITY CASCADE;
	`)
	require.NoError(t, err, "Gagal truncate")

	// Seed master minimal
	_, err = testDB.Exec(ctx, `
		INSERT INTO status_pegawai (id, nama_status) VALUES (1, 'Aktif')
		ON CONFLICT (id) DO NOTHING;

		INSERT INTO golongan (id, kategori, kode_ruang, nama_pangkat)
		VALUES (1, 'PNS', 'III/a', 'Penata Muda')
		ON CONFLICT (id) DO NOTHING;

		INSERT INTO satuan_kerja (id, nama_satuan_kerja)
		VALUES (1, 'Dinas Test')
		ON CONFLICT (id) DO NOTHING;

		INSERT INTO jenis (id, nama_jenis) VALUES (1, 'Struktural')
		ON CONFLICT (id) DO NOTHING;

		INSERT INTO eselon (id, nama_eselon, tingkat) VALUES (1, 'JPT Pratama', 1)
		ON CONFLICT (id) DO NOTHING;

		INSERT INTO jabatan (id, nama_jabatan, jenis_id, eselon_id)
		VALUES (1, 'Kepala Dinas', 1, 1)
		ON CONFLICT (id) DO NOTHING;

		INSERT INTO pegawai (id, nip, nama, status_pegawai_id) VALUES
		(1, '199001012020011001', 'Pegawai Satu', 1),
		(2, '199001012020011002', 'Pegawai Dua', 1)
		ON CONFLICT (id) DO NOTHING;

		INSERT INTO jenis_cuti (id, kode, nama, is_active)
		VALUES (1, 'TAHUNAN', 'Cuti Tahunan', true)
		ON CONFLICT (id) DO NOTHING;

		INSERT INTO users (id, pegawai_id, password, role, is_active, must_change_password)
		VALUES (1, 1, 'hashed', 'admin', true, false)
		ON CONFLICT (id) DO NOTHING;
	`)
	require.NoError(t, err, "Gagal seed master")

	return 1, 2, 1
}

// ==========================================
// CREATE
// ==========================================
func TestPengajuanCutiRepository_Create(t *testing.T) {
	repo := NewPengajuanCutiRepository(testDB)
	ctx := context.Background()
	pegawaiID, _, jenisCutiID := setupPengajuanCutiForeignKey(t)

	t.Run("Happy Path - Tanpa libur", func(t *testing.T) {
		p := &entity.PengajuanCuti{
			PegawaiID:         pegawaiID,
			JenisCutiID:       jenisCutiID,
			Alasan:            "Keperluan keluarga",
			TanggalMulai:      time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			TanggalSelesai:    time.Date(2026, 1, 7, 0, 0, 0, 0, time.UTC),
			JumlahHariKerja:   3,
			AlamatSelamaCuti:  "Jl. Contoh",
			TeleponSelamaCuti: "081234567890",
			TanggalSurat:      time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC),
			SisaN2:            0,
			SisaN1:            0,
			SisaN:             12,
			CarryN2:           0,
			CarryN1:           0,
			SisaNRumus:        "12 + 0 + 0 - 3 = 9",
			Status:            "aktif",
			CreatedBy:         intPtr(1),
		}

		err := repo.Create(ctx, p, nil)
		require.NoError(t, err)
		require.Greater(t, p.ID, 0)
		require.NotZero(t, p.CreatedAt)
	})

	t.Run("Happy Path - Dengan 2 libur", func(t *testing.T) {
		p := &entity.PengajuanCuti{
			PegawaiID:       pegawaiID,
			JenisCutiID:     jenisCutiID,
			Alasan:          "Test libur",
			TanggalMulai:    time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
			TanggalSelesai:  time.Date(2026, 2, 5, 0, 0, 0, 0, time.UTC),
			JumlahHariKerja: 3,
			TanggalSurat:    time.Date(2026, 1, 30, 0, 0, 0, 0, time.UTC),
			Status:          "aktif",
		}

		liburList := []*entity.PengajuanCutiLibur{
			{Tanggal: time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC), Keterangan: "Libur nasional"},
			{Tanggal: time.Date(2026, 2, 4, 0, 0, 0, 0, time.UTC), Keterangan: "Cuti bersama"},
		}

		err := repo.Create(ctx, p, liburList)
		require.NoError(t, err)
		require.Greater(t, p.ID, 0)

		// Verify libur tersimpan
		libur, err := repo.FindLiburByPengajuanID(ctx, p.ID)
		require.NoError(t, err)
		require.Len(t, libur, 2)
	})

	t.Run("Negative Path - FK pegawai tidak ada", func(t *testing.T) {
		p := &entity.PengajuanCuti{
			PegawaiID:       99999,
			JenisCutiID:     jenisCutiID,
			Alasan:          "Test FK",
			TanggalMulai:    time.Now(),
			TanggalSelesai:  time.Now(),
			JumlahHariKerja: 1,
			TanggalSurat:    time.Now(),
			Status:          "aktif",
		}

		err := repo.Create(ctx, p, nil)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23503", pgErr.Code)
	})

	t.Run("Negative Path - FK jenis cuti tidak ada", func(t *testing.T) {
		p := &entity.PengajuanCuti{
			PegawaiID:       pegawaiID,
			JenisCutiID:     99999,
			Alasan:          "Test FK",
			TanggalMulai:    time.Now(),
			TanggalSelesai:  time.Now(),
			JumlahHariKerja: 1,
			TanggalSurat:    time.Now(),
			Status:          "aktif",
		}

		err := repo.Create(ctx, p, nil)
		require.Error(t, err)

		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "23503", pgErr.Code)
	})
}

// ==========================================
// FIND BY ID
// ==========================================
func TestPengajuanCutiRepository_FindByID(t *testing.T) {
	repo := NewPengajuanCutiRepository(testDB)
	ctx := context.Background()
	pegawaiID, _, jenisCutiID := setupPengajuanCutiForeignKey(t)

	// Seed
	p := &entity.PengajuanCuti{
		PegawaiID:            pegawaiID,
		JenisCutiID:          jenisCutiID,
		Alasan:               "Test Find By ID",
		TanggalMulai:         time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC),
		TanggalSelesai:       time.Date(2026, 3, 3, 0, 0, 0, 0, time.UTC),
		JumlahHariKerja:      3,
		TanggalSurat:         time.Date(2026, 2, 28, 0, 0, 0, 0, time.UTC),
		KodeKlasifikasiSurat: "800.1.11.4",
		NomorSuratKeluar:     "1893",
		NamaInstansi:         "DISPAR",
		TahunSurat:           2026,
		SisaN2:               5,
		SisaN1:               7,
		SisaN:                9,
		CarryN2:              5,
		CarryN1:              6,
		SisaNRumus:           "12 + 6 + 5 - 14 = 9",
		Status:               "aktif",
	}
	require.NoError(t, repo.Create(ctx, p, nil))

	t.Run("Happy Path - Ditemukan", func(t *testing.T) {
		result, err := repo.FindByID(ctx, p.ID)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, p.ID, result.ID)
		require.Equal(t, "Test Find By ID", result.Alasan)
		require.Equal(t, "800.1.11.4", result.KodeKlasifikasiSurat)
		require.Equal(t, "1893", result.NomorSuratKeluar)
		require.Equal(t, "DISPAR", result.NamaInstansi)
		require.Equal(t, 2026, result.TahunSurat)
		require.Equal(t, 5, result.SisaN2)
		require.Equal(t, 7, result.SisaN1)
		require.Equal(t, 9, result.SisaN)
		require.Equal(t, 5, result.CarryN2)
		require.Equal(t, 6, result.CarryN1)
		require.Equal(t, "12 + 6 + 5 - 14 = 9", result.SisaNRumus)

		list, total, err := repo.FindAll(ctx, PengajuanCutiFilter{PegawaiID: pegawaiID})
		require.NoError(t, err)
		require.Equal(t, 1, total)
		require.Len(t, list, 1)
		require.Equal(t, "1893", list[0].NomorSuratKeluar)
		require.Equal(t, "DISPAR", list[0].NamaInstansi)
		require.Equal(t, 2026, list[0].TahunSurat)
	})

	t.Run("Negative Path - Tidak ditemukan", func(t *testing.T) {
		result, err := repo.FindByID(ctx, 9999)

		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})

	t.Run("Soft Delete - Tidak ditemukan", func(t *testing.T) {
		require.NoError(t, repo.SoftDelete(ctx, p.ID, 1))

		result, err := repo.FindByID(ctx, p.ID)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
		require.Nil(t, result)
	})
}

// ==========================================
// FIND ALL
// ==========================================
func TestPengajuanCutiRepository_FindAll(t *testing.T) {
	repo := NewPengajuanCutiRepository(testDB)
	ctx := context.Background()
	pegawaiID, pegawaiID2, jenisCutiID := setupPengajuanCutiForeignKey(t)

	// Seed 5 pengajuan
	for i := 0; i < 5; i++ {
		p := &entity.PengajuanCuti{
			PegawaiID:       pegawaiID,
			JenisCutiID:     jenisCutiID,
			Alasan:          "Test " + strconv.Itoa(i),
			TanggalMulai:    time.Date(2026, time.Month(i+1), 1, 0, 0, 0, 0, time.UTC),
			TanggalSelesai:  time.Date(2026, time.Month(i+1), 3, 0, 0, 0, 0, time.UTC),
			JumlahHariKerja: 3,
			TanggalSurat:    time.Now(),
			Status:          "aktif",
		}
		require.NoError(t, repo.Create(ctx, p, nil))
	}

	// 1 pengajuan pegawai lain
	p2 := &entity.PengajuanCuti{
		PegawaiID:       pegawaiID2,
		JenisCutiID:     jenisCutiID,
		Alasan:          "Pegawai Dua",
		TanggalMulai:    time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		TanggalSelesai:  time.Date(2026, 6, 3, 0, 0, 0, 0, time.UTC),
		JumlahHariKerja: 3,
		TanggalSurat:    time.Now(),
		Status:          "aktif",
	}
	require.NoError(t, repo.Create(ctx, p2, nil))

	t.Run("Happy Path - Tanpa filter", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, PengajuanCutiFilter{})

		require.NoError(t, err)
		require.Len(t, list, 6)
		require.Equal(t, 6, total)
	})

	t.Run("Filter by pegawai_id", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, PengajuanCutiFilter{PegawaiID: pegawaiID})

		require.NoError(t, err)
		require.Len(t, list, 5)
		require.Equal(t, 5, total)
	})

	t.Run("Filter by jenis_cuti_id", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, PengajuanCutiFilter{JenisCutiID: jenisCutiID})

		require.NoError(t, err)
		require.Len(t, list, 6)
		require.Equal(t, 6, total)
	})

	t.Run("Filter by status", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, PengajuanCutiFilter{Status: "aktif"})

		require.NoError(t, err)
		require.Len(t, list, 6)
		require.Equal(t, 6, total)
	})

	t.Run("Filter by search (nama pegawai)", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, PengajuanCutiFilter{Search: "Pegawai Dua"})

		require.NoError(t, err)
		require.Len(t, list, 1)
		require.Equal(t, 1, total)
	})

	t.Run("Filter tanggal dari", func(t *testing.T) {
		list, _, err := repo.FindAll(ctx, PengajuanCutiFilter{
			TanggalDari: "2026-03-01",
		})

		require.NoError(t, err)
		require.GreaterOrEqual(t, len(list), 1)
	})

	t.Run("Pagination - Limit 3", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, PengajuanCutiFilter{Limit: 3, Offset: 0})

		require.NoError(t, err)
		require.Len(t, list, 3)
		require.Equal(t, 6, total)
	})

	t.Run("Pagination - Halaman 2", func(t *testing.T) {
		list, total, err := repo.FindAll(ctx, PengajuanCutiFilter{Limit: 3, Offset: 3})

		require.NoError(t, err)
		require.Len(t, list, 3)
		require.Equal(t, 6, total)
	})

	t.Run("Boundary - Limit 0 (default 10)", func(t *testing.T) {
		list, _, err := repo.FindAll(ctx, PengajuanCutiFilter{})

		require.NoError(t, err)
		require.Len(t, list, 6)
	})

	t.Run("Boundary - Offset negatif (default 0)", func(t *testing.T) {
		list, _, err := repo.FindAll(ctx, PengajuanCutiFilter{Offset: -1})

		require.NoError(t, err)
		require.Len(t, list, 6)
	})

	t.Run("Behavioral - Soft-deleted TIDAK muncul", func(t *testing.T) {
		// Hapus 1
		list, _, _ := repo.FindAll(ctx, PengajuanCutiFilter{Limit: 1})
		require.NoError(t, repo.SoftDelete(ctx, list[0].ID, 1))

		// Cek ulang
		_, total, err := repo.FindAll(ctx, PengajuanCutiFilter{})
		require.NoError(t, err)
		require.Equal(t, 5, total)
	})
}

// ==========================================
// UPDATE
// ==========================================
func TestPengajuanCutiRepository_Update(t *testing.T) {
	repo := NewPengajuanCutiRepository(testDB)
	ctx := context.Background()
	pegawaiID, _, jenisCutiID := setupPengajuanCutiForeignKey(t)

	// Seed
	p := &entity.PengajuanCuti{
		PegawaiID:       pegawaiID,
		JenisCutiID:     jenisCutiID,
		Alasan:          "Before Update",
		TanggalMulai:    time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
		TanggalSelesai:  time.Date(2026, 4, 3, 0, 0, 0, 0, time.UTC),
		JumlahHariKerja: 3,
		TanggalSurat:    time.Now(),
		Status:          "aktif",
	}
	require.NoError(t, repo.Create(ctx, p, []*entity.PengajuanCutiLibur{
		{Tanggal: time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC), Keterangan: "Libur lama"},
	}))

	t.Run("Happy Path - Update field + replace libur", func(t *testing.T) {
		p.Alasan = "After Update"
		p.JumlahHariKerja = 5
		p.SisaN = 7
		p.SisaNRumus = "12 + 0 + 0 - 5 = 7"

		newLibur := []*entity.PengajuanCutiLibur{
			{Tanggal: time.Date(2026, 4, 4, 0, 0, 0, 0, time.UTC), Keterangan: "Libur baru 1"},
			{Tanggal: time.Date(2026, 4, 5, 0, 0, 0, 0, time.UTC), Keterangan: "Libur baru 2"},
		}

		err := repo.Update(ctx, p, newLibur)
		require.NoError(t, err)

		// Verify
		updated, err := repo.FindByID(ctx, p.ID)
		require.NoError(t, err)
		require.Equal(t, "After Update", updated.Alasan)
		require.Equal(t, 5, updated.JumlahHariKerja)
		require.Equal(t, 7, updated.SisaN)

		// Verify libur ter-replace
		libur, err := repo.FindLiburByPengajuanID(ctx, p.ID)
		require.NoError(t, err)
		require.Len(t, libur, 2)
		require.Equal(t, "Libur baru 1", libur[0].Keterangan)
	})

	t.Run("Negative Path - ID tidak ada", func(t *testing.T) {
		fake := &entity.PengajuanCuti{
			ID:     9999,
			Alasan: "Fiktif",
			Status: "aktif",
		}

		err := repo.Update(ctx, fake, nil)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})
}

// ==========================================
// SOFT DELETE
// ==========================================
func TestPengajuanCutiRepository_SoftDelete(t *testing.T) {
	repo := NewPengajuanCutiRepository(testDB)
	ctx := context.Background()
	pegawaiID, _, jenisCutiID := setupPengajuanCutiForeignKey(t)

	p := &entity.PengajuanCuti{
		PegawaiID:       pegawaiID,
		JenisCutiID:     jenisCutiID,
		Alasan:          "Test Soft Delete",
		TanggalMulai:    time.Now(),
		TanggalSelesai:  time.Now().Add(48 * time.Hour),
		JumlahHariKerja: 3,
		TanggalSurat:    time.Now(),
		Status:          "aktif",
	}
	require.NoError(t, repo.Create(ctx, p, nil))

	t.Run("Happy Path - Soft delete berhasil", func(t *testing.T) {
		err := repo.SoftDelete(ctx, p.ID, 1)
		require.NoError(t, err)

		// Verify
		result, err := repo.FindByID(ctx, p.ID)
		require.Error(t, err)
		require.Nil(t, result)

		// Verify deleted_at terisi
		var deletedAt *time.Time
		testDB.QueryRow(ctx, `SELECT deleted_at FROM pengajuan_cuti WHERE id = $1`, p.ID).Scan(&deletedAt)
		require.NotNil(t, deletedAt)
	})

	t.Run("Negative Path - ID tidak ada", func(t *testing.T) {
		err := repo.SoftDelete(ctx, 9999, 1)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})

	t.Run("Idempotent - Soft delete 2x", func(t *testing.T) {
		err := repo.SoftDelete(ctx, p.ID, 1)
		require.Error(t, err)
		require.Equal(t, pgx.ErrNoRows, err)
	})
}

// ==========================================
// FIND LIBUR BY PENGAJUAN ID
// ==========================================
func TestPengajuanCutiRepository_FindLiburByPengajuanID(t *testing.T) {
	repo := NewPengajuanCutiRepository(testDB)
	ctx := context.Background()
	pegawaiID, _, jenisCutiID := setupPengajuanCutiForeignKey(t)

	p := &entity.PengajuanCuti{
		PegawaiID:       pegawaiID,
		JenisCutiID:     jenisCutiID,
		Alasan:          "Test libur",
		TanggalMulai:    time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC),
		TanggalSelesai:  time.Date(2026, 5, 5, 0, 0, 0, 0, time.UTC),
		JumlahHariKerja: 3,
		TanggalSurat:    time.Now(),
		Status:          "aktif",
	}
	require.NoError(t, repo.Create(ctx, p, []*entity.PengajuanCutiLibur{
		{Tanggal: time.Date(2026, 5, 3, 0, 0, 0, 0, time.UTC), Keterangan: "Libur A"},
		{Tanggal: time.Date(2026, 5, 2, 0, 0, 0, 0, time.UTC), Keterangan: "Libur B"},
	}))

	t.Run("Happy Path - 2 libur, ORDER BY tanggal ASC", func(t *testing.T) {
		libur, err := repo.FindLiburByPengajuanID(ctx, p.ID)

		require.NoError(t, err)
		require.Len(t, libur, 2)
		// ORDER BY tanggal ASC
		require.Equal(t, "Libur B", libur[0].Keterangan) // 2 Mei
		require.Equal(t, "Libur A", libur[1].Keterangan) // 3 Mei
	})

	t.Run("Edge Case - Tidak ada libur", func(t *testing.T) {
		libur, err := repo.FindLiburByPengajuanID(ctx, 9999)

		require.NoError(t, err)
		require.Empty(t, libur)
	})
}

// ==========================================
// DELETE LIBUR BY PENGAJUAN ID
// ==========================================
func TestPengajuanCutiRepository_DeleteLiburByPengajuanID(t *testing.T) {
	repo := NewPengajuanCutiRepository(testDB)
	ctx := context.Background()
	pegawaiID, _, jenisCutiID := setupPengajuanCutiForeignKey(t)

	p := &entity.PengajuanCuti{
		PegawaiID:       pegawaiID,
		JenisCutiID:     jenisCutiID,
		Alasan:          "Test delete libur",
		TanggalMulai:    time.Now(),
		TanggalSelesai:  time.Now().Add(48 * time.Hour),
		JumlahHariKerja: 3,
		TanggalSurat:    time.Now(),
		Status:          "aktif",
	}
	require.NoError(t, repo.Create(ctx, p, []*entity.PengajuanCutiLibur{
		{Tanggal: time.Now(), Keterangan: "Libur 1"},
		{Tanggal: time.Now().Add(24 * time.Hour), Keterangan: "Libur 2"},
	}))

	t.Run("Happy Path - Delete semua libur", func(t *testing.T) {
		err := repo.DeleteLiburByPengajuanID(ctx, p.ID)
		require.NoError(t, err)

		libur, err := repo.FindLiburByPengajuanID(ctx, p.ID)
		require.NoError(t, err)
		require.Empty(t, libur)
	})

	t.Run("Edge Case - Delete libur yang sudah kosong", func(t *testing.T) {
		err := repo.DeleteLiburByPengajuanID(ctx, p.ID)
		require.NoError(t, err)
	})
}

// ==========================================
// COUNT OVERLAP
// ==========================================
func TestPengajuanCutiRepository_CountOverlap(t *testing.T) {
	repo := NewPengajuanCutiRepository(testDB)
	ctx := context.Background()
	pegawaiID, _, jenisCutiID := setupPengajuanCutiForeignKey(t)

	// Seed pengajuan: 1-5 Mei 2026
	p := &entity.PengajuanCuti{
		PegawaiID:       pegawaiID,
		JenisCutiID:     jenisCutiID,
		Alasan:          "Cuti Mei",
		TanggalMulai:    time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC),
		TanggalSelesai:  time.Date(2026, 5, 5, 0, 0, 0, 0, time.UTC),
		JumlahHariKerja: 5,
		TanggalSurat:    time.Now(),
		Status:          "aktif",
	}
	require.NoError(t, repo.Create(ctx, p, nil))

	t.Run("Overlap - Tanggal sama persis", func(t *testing.T) {
		count, err := repo.CountOverlap(ctx, pegawaiID, "2026-05-01", "2026-05-05", 0)
		require.NoError(t, err)
		require.Equal(t, 1, count)
	})

	t.Run("Overlap - Tanggal tumpang tindih sebagian", func(t *testing.T) {
		count, err := repo.CountOverlap(ctx, pegawaiID, "2026-05-03", "2026-05-07", 0)
		require.NoError(t, err)
		require.Equal(t, 1, count)
	})

	t.Run("Overlap - Tanggal sepenuhnya di dalam", func(t *testing.T) {
		count, err := repo.CountOverlap(ctx, pegawaiID, "2026-05-02", "2026-05-03", 0)
		require.NoError(t, err)
		require.Equal(t, 1, count)
	})

	t.Run("No Overlap - Sebelum", func(t *testing.T) {
		count, err := repo.CountOverlap(ctx, pegawaiID, "2026-04-25", "2026-04-30", 0)
		require.NoError(t, err)
		require.Equal(t, 0, count)
	})

	t.Run("No Overlap - Sesudah", func(t *testing.T) {
		count, err := repo.CountOverlap(ctx, pegawaiID, "2026-05-10", "2026-05-15", 0)
		require.NoError(t, err)
		require.Equal(t, 0, count)
	})

	t.Run("Exclude ID - Update pengajuan sendiri", func(t *testing.T) {
		count, err := repo.CountOverlap(ctx, pegawaiID, "2026-05-01", "2026-05-05", p.ID)
		require.NoError(t, err)
		require.Equal(t, 0, count, "harus 0 karena exclude ID sendiri")
	})

	t.Run("Behavioral - Soft-deleted TIDAK dihitung", func(t *testing.T) {
		require.NoError(t, repo.SoftDelete(ctx, p.ID, 1))

		count, err := repo.CountOverlap(ctx, pegawaiID, "2026-05-01", "2026-05-05", 0)
		require.NoError(t, err)
		require.Equal(t, 0, count, "soft-deleted tidak dihitung")
	})

	t.Run("Behavioral - Status bukan 'aktif' TIDAK dihitung", func(t *testing.T) {
		// Seed baru dengan status 'dibatalkan'
		p2 := &entity.PengajuanCuti{
			PegawaiID:       pegawaiID,
			JenisCutiID:     jenisCutiID,
			Alasan:          "Cuti Dibatalkan",
			TanggalMulai:    time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
			TanggalSelesai:  time.Date(2026, 6, 5, 0, 0, 0, 0, time.UTC),
			JumlahHariKerja: 5,
			TanggalSurat:    time.Now(),
			Status:          "dibatalkan",
		}
		require.NoError(t, repo.Create(ctx, p2, nil))

		count, err := repo.CountOverlap(ctx, pegawaiID, "2026-06-01", "2026-06-05", 0)
		require.NoError(t, err)
		require.Equal(t, 0, count, "status 'dibatalkan' tidak dihitung")
	})
}

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func seedCutiKalenderFixture(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	_, err := testDB.Exec(ctx, `
		TRUNCATE TABLE pengajuan_cuti_libur RESTART IDENTITY CASCADE;
		TRUNCATE TABLE pengajuan_cuti RESTART IDENTITY CASCADE;
		TRUNCATE TABLE kuota_cuti RESTART IDENTITY CASCADE;
		TRUNCATE TABLE riwayat_jabatan, riwayat_golongan RESTART IDENTITY CASCADE;
		TRUNCATE TABLE pegawai RESTART IDENTITY CASCADE;
		TRUNCATE TABLE jenis_cuti RESTART IDENTITY CASCADE;
		TRUNCATE TABLE status_pegawai RESTART IDENTITY CASCADE;
		TRUNCATE TABLE satuan_kerja RESTART IDENTITY CASCADE;
		TRUNCATE TABLE jenis RESTART IDENTITY CASCADE;
		TRUNCATE TABLE eselon RESTART IDENTITY CASCADE;
		TRUNCATE TABLE jabatan RESTART IDENTITY CASCADE;
		TRUNCATE TABLE users RESTART IDENTITY CASCADE;
	`)
	require.NoError(t, err)

	_, err = testDB.Exec(ctx, `
		INSERT INTO status_pegawai (id, nama_status) VALUES (1, 'Aktif');
		INSERT INTO satuan_kerja (id, nama_satuan_kerja) VALUES
			(1, 'Bidang Pendidikan'), (2, 'Sekretariat');
		INSERT INTO jenis (id, nama_jenis) VALUES (1, 'Struktural');
		INSERT INTO eselon (id, nama_eselon, tingkat) VALUES (1, 'Pengawas', 3);
		INSERT INTO jabatan (id, nama_jabatan, jenis_id, eselon_id) VALUES
			(1, 'Kepala Sekolah', 1, 1), (2, 'Kasubbag', 1, 1);
		INSERT INTO pegawai (id, nip, nama, gelar_depan, gelar_belakang, status_pegawai_id) VALUES
			(1, '199001012020011001', 'Siti Aminah', '', '', 1),
			(2, '199001012020011002', 'Budi Santoso', '', '', 1),
			(3, '199001012020011003', 'Andi Wijaya', 'Drs.', '', 1);
		INSERT INTO riwayat_jabatan (pegawai_id, jabatan_id, satuan_kerja_id, tmt_jabatan, is_active) VALUES
			(1, 1, 1, '2020-01-01', true),
			(2, 2, 2, '2020-01-01', true),
			(3, 2, 1, '2020-01-01', true);
		INSERT INTO jenis_cuti (id, kode, nama, is_active) VALUES
			(1, 'TAHUNAN', 'Cuti Tahunan', true),
			(2, 'SAKIT', 'Cuti Sakit', true);
		INSERT INTO pengajuan_cuti
			(id, pegawai_id, jenis_cuti_id, alasan, tanggal_mulai, tanggal_selesai, jumlah_hari_kerja,
			 tahun_surat, tanggal_surat, durasi_nilai, satuan_durasi, status, deleted_at)
		VALUES
			(1, 1, 1, 'Keluarga', '2026-12-01', '2026-12-03', 3, 2026, '2026-11-25', 3, 'hari_kerja', 'aktif', NULL),
			(2, 1, 2, 'Sakit', '2026-12-20', '2026-12-22', 3, 2026, '2026-12-18', 3, 'hari_kalender', 'aktif', NULL),
			(3, 2, 1, 'Liburan', '2026-12-28', '2027-01-02', 4, 2026, '2026-12-20', 4, 'hari_kerja', 'aktif', NULL),
			(4, 3, 2, 'Batal', '2026-12-15', '2026-12-16', 2, 2026, '2026-12-10', 2, 'hari_kalender', 'dibatalkan', NULL),
			(5, 3, 1, 'Dihapus', '2026-12-17', '2026-12-18', 2, 2026, '2026-12-10', 2, 'hari_kerja', 'aktif', NOW()),
			(6, 3, 1, 'Nopember', '2026-11-28', '2026-11-30', 3, 2026, '2026-11-20', 3, 'hari_kerja', 'aktif', NULL);
	`)
	require.NoError(t, err)
}

func tglTest(s string) time.Time {
	d, _ := time.Parse("2006-01-02", s)
	return d
}

func TestCutiKalenderRepository_OverlapStatusAndFilter(t *testing.T) {
	seedCutiKalenderFixture(t)
	repo := NewCutiKalenderRepository(testDB)
	ctx := context.Background()

	mulai := tglTest("2026-11-30")
	selesai := tglTest("2027-01-10")
	rows, err := repo.FindEvents(ctx, CutiKalenderFilter{Mulai: mulai, Selesai: selesai})
	require.NoError(t, err)
	require.Len(t, rows, 4)
	ids := make([]int, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	require.ElementsMatch(t, []int{1, 2, 3, 6}, ids)

	// Cuti lintas tahun muncul di query Januari.
	rowsJan, err := repo.FindEvents(ctx, CutiKalenderFilter{
		Mulai: tglTest("2027-01-01"), Selesai: tglTest("2027-01-05"),
	})
	require.NoError(t, err)
	require.Len(t, rowsJan, 1)
	require.Equal(t, 3, rowsJan[0].ID)

	// Filter satuan kerja.
	rowsSatker, err := repo.FindEvents(ctx, CutiKalenderFilter{
		Mulai: mulai, Selesai: selesai, SatuanKerjaID: 2,
	})
	require.NoError(t, err)
	require.Len(t, rowsSatker, 1)
	require.Equal(t, 3, rowsSatker[0].ID)

	// Filter jenis cuti.
	rowsJenis, err := repo.FindEvents(ctx, CutiKalenderFilter{
		Mulai: mulai, Selesai: selesai, JenisCutiID: 2,
	})
	require.NoError(t, err)
	require.Len(t, rowsJenis, 1)
	require.Equal(t, 2, rowsJenis[0].ID)

	// Pencarian nama vs NIP.
	rowsNama, err := repo.FindEvents(ctx, CutiKalenderFilter{
		Mulai: mulai, Selesai: selesai, Search: "siti",
	})
	require.NoError(t, err)
	require.Len(t, rowsNama, 2)

	rowsNIPFalse, err := repo.FindEvents(ctx, CutiKalenderFilter{
		Mulai: mulai, Selesai: selesai, Search: "199001012020011002", SearchNIP: false,
	})
	require.NoError(t, err)
	require.Empty(t, rowsNIPFalse)

	rowsNIPTrue, err := repo.FindEvents(ctx, CutiKalenderFilter{
		Mulai: mulai, Selesai: selesai, Search: "199001012020011002", SearchNIP: true,
	})
	require.NoError(t, err)
	require.Len(t, rowsNIPTrue, 1)
	require.Equal(t, 3, rowsNIPTrue[0].ID)
}

func TestCutiKalenderRepository_SummaryMonthActiveDistinct(t *testing.T) {
	seedCutiKalenderFixture(t)
	repo := NewCutiKalenderRepository(testDB)
	ctx := context.Background()

	filter := CutiKalenderFilter{
		Mulai:            tglTest("2026-11-30"),
		Selesai:          tglTest("2027-01-10"),
		RingkasanMulai:   tglTest("2026-12-01"),
		RingkasanSelesai: tglTest("2026-12-31"),
		IncludePerJenis:  true,
	}
	summary, err := repo.Summarize(ctx, filter)
	require.NoError(t, err)
	require.Equal(t, 2, summary.TotalPegawai, "Siti (2 pengajuan) + Budi = 2 pegawai unik")
	require.Equal(t, 3, summary.TotalPengajuan)
	require.Len(t, summary.PerJenis, 2)
	jumlah := map[string]int{}
	for _, item := range summary.PerJenis {
		jumlah[item.Kode] = item.Jumlah
	}
	require.Equal(t, 2, jumlah["TAHUNAN"])
	require.Equal(t, 1, jumlah["SAKIT"])

	filter.IncludePerJenis = false
	summary, err = repo.Summarize(ctx, filter)
	require.NoError(t, err)
	require.Equal(t, 2, summary.TotalPegawai)
	require.Equal(t, 3, summary.TotalPengajuan)
	require.Nil(t, summary.PerJenis)
}

package repository

import (
	"context"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/stretchr/testify/require"
)

func TestSppdRepository_CRUDValidasiNomorDanPembatalan(t *testing.T) {
	pegawaiID1, pegawaiID2, _ := setupPengajuanCutiForeignKey(t)
	ctx := context.Background()
	_, err := testDB.Exec(ctx, `
		INSERT INTO jenis_surat (kode, nama_label, mode_penomoran, nomor_awal)
		VALUES ('sppd', 'Surat Perjalanan Dinas', 'auto', 1)
		ON CONFLICT (kode) DO UPDATE SET mode_penomoran = 'auto', nomor_awal = 1
	`)
	require.NoError(t, err)

	stRepo := NewSuratTugasRepository(testDB)
	st1 := baseSuratTugasRepo(2026, time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC), nil, nil)
	st1.Peserta = nil
	require.NoError(t, stRepo.Create(ctx, st1, SuratTugasCreateOptions{}))
	st2 := baseSuratTugasRepo(2026, time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC), nil, nil)
	st2.Peserta = nil
	require.NoError(t, stRepo.Create(ctx, st2, SuratTugasCreateOptions{}))

	repo := NewSppdRepository(testDB)
	buat := func(pegawaiID int, sptID *int64, mulai, selesai time.Time) *entity.Sppd {
		return &entity.Sppd{
			PegawaiID:             pegawaiID,
			SuratTugasID:          sptID,
			TahunSurat:            2026,
			TanggalDikeluarkan:    time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			TanggalBerangkat:      mulai,
			TanggalKembali:        selesai,
			LamaHari:              int(selesai.Sub(mulai).Hours()/24) + 1,
			PegawaiNama:           "Pegawai Uji",
			PegawaiLabelIdentitas: "NIP",
			PegawaiNomorIdentitas: "199001012020011001",
			Perihal:               "Perjalanan Dinas",
			KodeKlasifikasi:       "800.1",
			KodeInstansi:          "DIS",
			Status:                "draft",
			Pengikut:              []entity.SppdPengikut{},
		}
	}

	sp1 := buat(pegawaiID1, &st1.ID, time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 3, 3, 0, 0, 0, 0, time.UTC))
	require.NoError(t, repo.Create(ctx, sp1))
	require.NotZero(t, sp1.ID)
	require.Equal(t, 1, *sp1.NomorUrut)
	require.Equal(t, "800.1/1/DIS/2026", sp1.NomorLengkap)
	require.Equal(t, "draft", sp1.NomorStatus)

	var sourceType, status, nomorLengkap string
	var sourceID int64
	require.NoError(t, testDB.QueryRow(ctx, `
		SELECT source_type, source_id, status, nomor_lengkap
		FROM nomor_surat WHERE id = $1
	`, sp1.NomorSuratID).Scan(&sourceType, &sourceID, &status, &nomorLengkap))
	require.Equal(t, "sppd", sourceType)
	require.Equal(t, sp1.ID, sourceID)
	require.Equal(t, "draft", status)
	require.Equal(t, "800.1/1/DIS/2026", nomorLengkap)

	sp2 := buat(pegawaiID2, &st2.ID, time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC))
	sp2.TanggalDikeluarkan = time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	require.NoError(t, repo.Create(ctx, sp2))
	require.Equal(t, 2, *sp2.NomorUrut)

	// Duplikasi aktif untuk (surat_tugas_id, pegawai_id).
	dup := buat(pegawaiID1, &st1.ID, time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 5, 2, 0, 0, 0, 0, time.UTC))
	err = repo.Create(ctx, dup)
	require.ErrorIs(t, err, ErrSppdDuplikatAktif)

	// Overlap jadwal aktif pegawai yang sama.
	overlap := buat(pegawaiID1, nil, time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC), time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC))
	err = repo.Create(ctx, overlap)
	require.ErrorIs(t, err, ErrSppdJadwalBentrok)

	// Alur status terbit -> selesai -> batal.
	require.NoError(t, repo.Publish(ctx, sp2.ID, 1))
	require.NoError(t, testDB.QueryRow(ctx, `SELECT status FROM nomor_surat WHERE id = $1`, sp2.NomorSuratID).Scan(&status))
	require.Equal(t, "terbit", status)
	require.ErrorIs(t, repo.SoftDelete(ctx, sp2.ID, 1), ErrSppdState)

	// Tahun terkunci setelah terbit.
	terbit, err := repo.FindByID(ctx, sp2.ID)
	require.NoError(t, err)
	require.Equal(t, "terbit", terbit.Status)
	terbit.TahunSurat = 2027
	err = repo.Update(ctx, terbit)
	require.ErrorIs(t, err, ErrSppdTahunTerkunci)

	require.NoError(t, repo.Finish(ctx, sp2.ID, 1))
	selesai, err := repo.FindByID(ctx, sp2.ID)
	require.NoError(t, err)
	require.Equal(t, "selesai", selesai.Status)
	require.ErrorIs(t, repo.Finish(ctx, sp2.ID, 1), ErrSppdState)

	require.NoError(t, repo.Cancel(ctx, sp2.ID, "Jadwal dibatalkan", 1))
	var alasan string
	require.NoError(t, testDB.QueryRow(ctx, `
		SELECT status, alasan_batal FROM nomor_surat WHERE id = $1
	`, sp2.NomorSuratID).Scan(&status, &alasan))
	require.Equal(t, "batal", status)
	require.Equal(t, "Jadwal dibatalkan", alasan)
	require.ErrorIs(t, repo.Cancel(ctx, sp2.ID, "lagi", 1), ErrSppdState)

	// Hapus draft: soft delete dan nomor ikut batal. Nomor batal tidak dipakai ulang.
	require.NoError(t, repo.SoftDelete(ctx, sp1.ID, 1))
	require.NoError(t, testDB.QueryRow(ctx, `SELECT status FROM nomor_surat WHERE id = $1`, sp1.NomorSuratID).Scan(&status))
	require.Equal(t, "batal", status)

	sp3 := buat(pegawaiID1, &st1.ID, time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 7, 2, 0, 0, 0, 0, time.UTC))
	sp3.TanggalDikeluarkan = time.Date(2026, 6, 20, 0, 0, 0, 0, time.UTC)
	require.NoError(t, repo.Create(ctx, sp3))
	require.Equal(t, 3, *sp3.NomorUrut)
	require.Equal(t, "800.1/3/DIS/2026", sp3.NomorLengkap)

	// Sinkronisasi metadata ke nomor_surat pada update draft.
	got, err := repo.FindByID(ctx, sp3.ID)
	require.NoError(t, err)
	got.KodeKlasifikasi = "900.2"
	got.Perihal = "Perjalanan Revisi"
	got.PengajuNama = "Pengaju Revisi"
	got.TanggalDikeluarkan = time.Date(2026, 6, 21, 0, 0, 0, 0, time.UTC)
	got.TanggalSurat = time.Date(2026, 6, 21, 0, 0, 0, 0, time.UTC)
	require.NoError(t, repo.Update(ctx, got))

	var perihal, pengaju, kodeKlas, tanggalSurat string
	require.NoError(t, testDB.QueryRow(ctx, `
		SELECT perihal, pengaju_nama, kode_klasifikasi, tanggal_surat::text
		FROM nomor_surat WHERE id = $1
	`, sp3.NomorSuratID).Scan(&perihal, &pengaju, &kodeKlas, &tanggalSurat))
	require.Equal(t, "Perjalanan Revisi", perihal)
	require.Equal(t, "Pengaju Revisi", pengaju)
	require.Equal(t, "900.2", kodeKlas)
	require.Equal(t, "2026-06-21", tanggalSurat)

	// Ganti tahun saat masih draft -> alokasi ulang nomor urut di tahun baru.
	got.TahunSurat = 2027
	got.TanggalDikeluarkan = time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC)
	got.TanggalSurat = time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC)
	require.NoError(t, repo.Update(ctx, got))
	require.Equal(t, 1, *got.NomorUrut)
	require.Equal(t, "900.2/1/DIS/2027", got.NomorLengkap)
}

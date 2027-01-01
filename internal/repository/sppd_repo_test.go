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
	require.Nil(t, sp1.NomorSuratID)
	require.Nil(t, sp1.NomorUrut)
	require.Equal(t, "draft", sp1.Status)
	var jumlahNomor int
	require.NoError(t, testDB.QueryRow(ctx, `SELECT COUNT(*) FROM nomor_surat WHERE source_type='sppd'`).Scan(&jumlahNomor))
	require.Zero(t, jumlahNomor)

	// Draft tetap tampil di daftar dan detail (LEFT JOIN).
	gotDraft, err := repo.FindByID(ctx, sp1.ID)
	require.NoError(t, err)
	require.Equal(t, "draft", gotDraft.Status)
	_, total, err := repo.FindAll(ctx, SppdFilter{})
	require.NoError(t, err)
	require.GreaterOrEqual(t, total, 1)

	dup := buat(pegawaiID1, &st1.ID, time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 5, 2, 0, 0, 0, 0, time.UTC))
	require.ErrorIs(t, repo.Create(ctx, dup), ErrSppdDuplikatAktif)
	overlap := buat(pegawaiID1, nil, time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC), time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC))
	require.ErrorIs(t, repo.Create(ctx, overlap), ErrSppdJadwalBentrok)

	sp2 := buat(pegawaiID2, &st2.ID, time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC))
	sp2.TanggalDikeluarkan = time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	require.NoError(t, repo.Create(ctx, sp2))
	require.Nil(t, sp2.NomorSuratID)

	require.NoError(t, repo.(*sppdRepository).PublishWithAudit(ctx, sp2.ID, 1, "", false, false))
	sp2, err = repo.FindByID(ctx, sp2.ID)
	require.NoError(t, err)
	var status string
	require.NotNil(t, sp2.NomorSuratID)
	require.NoError(t, testDB.QueryRow(ctx, `SELECT status FROM nomor_surat WHERE id = $1`, *sp2.NomorSuratID).Scan(&status))
	require.Equal(t, "terbit", status)
	require.Equal(t, 1, *sp2.NomorUrut)
	require.Equal(t, "800.1/0001/DIS/2026", sp2.NomorLengkap)
	require.ErrorIs(t, repo.SoftDelete(ctx, sp2.ID, 1), ErrSppdState)

	terbit, err := repo.FindByID(ctx, sp2.ID)
	require.NoError(t, err)
	require.Equal(t, "terbit", terbit.Status)
	terbit.TahunSurat = 2027
	require.ErrorIs(t, repo.Update(ctx, terbit), ErrSppdTahunTerkunci)

	require.NoError(t, repo.Finish(ctx, sp2.ID, 1))
	selesai, err := repo.FindByID(ctx, sp2.ID)
	require.NoError(t, err)
	require.Equal(t, "selesai", selesai.Status)
	require.ErrorIs(t, repo.Finish(ctx, sp2.ID, 1), ErrSppdState)
	require.NoError(t, repo.Cancel(ctx, sp2.ID, "Jadwal dibatalkan", 1))
	require.ErrorIs(t, repo.Cancel(ctx, sp2.ID, "lagi", 1), ErrSppdState)

	// Hapus draft: tidak membuat/meninggalkan nomor batal.
	require.NoError(t, repo.SoftDelete(ctx, sp1.ID, 1))
	_, err = repo.FindByID(ctx, sp1.ID)
	require.Error(t, err)

	sp3 := buat(pegawaiID1, &st1.ID, time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 7, 2, 0, 0, 0, 0, time.UTC))
	sp3.TanggalDikeluarkan = time.Date(2026, 6, 20, 0, 0, 0, 0, time.UTC)
	require.NoError(t, repo.Create(ctx, sp3))
	require.Nil(t, sp3.NomorUrut)
	sp3.Perihal = "Perjalanan Revisi"
	sp3.PengajuNama = "Pengaju Revisi"
	require.NoError(t, repo.Update(ctx, sp3))
	require.NoError(t, repo.(*sppdRepository).PublishWithAudit(ctx, sp3.ID, 1, "", false, false))
	sp3, err = repo.FindByID(ctx, sp3.ID)
	require.NoError(t, err)
	require.Equal(t, 2, *sp3.NomorUrut)
	require.Equal(t, "800.1/0002/DIS/2026", sp3.NomorLengkap)
}

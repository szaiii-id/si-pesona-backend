package repository

import (
	"context"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/stretchr/testify/require"
)

func TestSuratTugasRepository_IntegrasiNomorSurat(t *testing.T) {
	cleanSuratTugasTables(t)
	repo := NewSuratTugasRepository(testDB)
	ctx := context.Background()

	create := func(tanggal time.Time) *entity.SuratTugas {
		st := baseSuratTugasRepo(2026, tanggal, nil, nil)
		st.Peserta = nil
		st.KodeKlasifikasiSPT = "800.1"
		st.PengajuNama = ptrStrRepo("Pengaju Awal")
		err := repo.Create(ctx, st, SuratTugasCreateOptions{
			AutoNomor: true, IntegrasiNomorSurat: true, KodeInstansi: "DIS",
		})
		require.NoError(t, err)
		return st
	}

	first := create(time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC))
	require.NotNil(t, first.NomorSuratID)
	require.NotNil(t, first.NomorUrut)
	require.Equal(t, 1, *first.NomorUrut)
	require.Equal(t, "800.1/0001/DIS/2026", *first.NomorSurat)

	var sourceType, kodeKlasifikasi, kodeInstansi, nomorLengkap, status string
	var sourceID int64
	var nomorUrut int
	var perihal string
	require.NoError(t, testDB.QueryRow(ctx, `
		SELECT source_type, source_id, nomor_urut, kode_klasifikasi, kode_instansi, nomor_lengkap, status, perihal
		FROM nomor_surat WHERE id = $1
	`, *first.NomorSuratID).Scan(&sourceType, &sourceID, &nomorUrut, &kodeKlasifikasi, &kodeInstansi, &nomorLengkap, &status, &perihal))
	require.Equal(t, "surat_tugas", sourceType)
	require.Equal(t, first.ID, sourceID)
	require.Equal(t, 1, nomorUrut)
	require.Equal(t, "800.1", kodeKlasifikasi)
	require.Equal(t, "DIS", kodeInstansi)
	require.Equal(t, "800.1/0001/DIS/2026", nomorLengkap)
	require.Equal(t, "terbit", status)
	require.Equal(t, "Rapat Koordinasi", perihal)

	second := create(time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC))
	require.Equal(t, 2, *second.NomorUrut)
	require.Equal(t, "800.1/0002/DIS/2026", *second.NomorSurat)

	// Edit hanya menyinkronkan field sumber; nomor urut & tahun tetap.
	updated, err := repo.FindByID(ctx, first.ID)
	require.NoError(t, err)
	updated.KodeKlasifikasiSPT = "900.2"
	updated.Perihal = "Rapat Revisi"
	updated.TanggalSurat = time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC)
	updated.PengajuNama = ptrStrRepo("Pengaju Revisi")
	updated.NomorSurat = ptrStrRepo("800.1/0001/DIS/2026")
	require.NoError(t, repo.Update(ctx, updated, SuratTugasCreateOptions{
		IntegrasiNomorSurat: true, KodeInstansi: "DIS",
	}))

	var tahun int
	require.NoError(t, testDB.QueryRow(ctx, `
		SELECT tahun, nomor_urut, kode_klasifikasi, nomor_lengkap, perihal, pengaju_nama
		FROM nomor_surat WHERE id = $1
	`, *first.NomorSuratID).Scan(&tahun, &nomorUrut, &kodeKlasifikasi, &nomorLengkap, &perihal, new(string)))
	require.Equal(t, 2026, tahun)
	require.Equal(t, 1, nomorUrut)
	require.Equal(t, "800.1", kodeKlasifikasi)
	require.Equal(t, "800.1/0001/DIS/2026", nomorLengkap)
	require.Equal(t, "Rapat Revisi", perihal)

	// Hapus SPT -> nomor batal dan tidak dipakai ulang.
	require.NoError(t, repo.SoftDelete(ctx, first.ID, 0))
	require.NoError(t, testDB.QueryRow(ctx, `SELECT status FROM nomor_surat WHERE id = $1`, *first.NomorSuratID).Scan(&status))
	require.Equal(t, "batal", status)

	third := create(time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC))
	require.Equal(t, 3, *third.NomorUrut)
	require.Equal(t, "800.1/0003/DIS/2026", *third.NomorSurat)
	next, err := repo.NextNomorUrut(ctx, 2026, 1)
	require.NoError(t, err)
	require.Equal(t, 4, next)
}

func TestPengajuanCutiRepository_IntegrasiNomorSurat(t *testing.T) {
	pegawaiID, _, jenisCutiID := setupPengajuanCutiForeignKey(t)
	ctx := context.Background()
	_, err := testDB.Exec(ctx, `
		INSERT INTO jenis_surat (kode, nama_label, mode_penomoran, nomor_awal)
		VALUES ('surat_keluar', 'Surat Keluar', 'auto', 1)
		ON CONFLICT (kode) DO UPDATE SET mode_penomoran = 'auto', nomor_awal = 1
	`)
	require.NoError(t, err)

	repo := NewPengajuanCutiRepository(testDB).(*pengajuanCutiRepository)
	buatCuti := func(tahun int, nomorManual string) *entity.PengajuanCuti {
		p := &entity.PengajuanCuti{
			PegawaiID:            pegawaiID,
			JenisCutiID:          jenisCutiID,
			Alasan:               "Keperluan keluarga",
			TanggalMulai:         time.Date(tahun, 1, 5, 0, 0, 0, 0, time.UTC),
			TanggalSelesai:       time.Date(tahun, 1, 7, 0, 0, 0, 0, time.UTC),
			JumlahHariKerja:      3,
			AlamatSelamaCuti:     "Jl. Contoh",
			TeleponSelamaCuti:    "081234567890",
			KodeKlasifikasiSurat: "800.1",
			NomorSuratKeluar:     nomorManual,
			NamaInstansi:         "DIS",
			TahunSurat:           tahun,
			TanggalSurat:         time.Date(tahun, 1, 2, 0, 0, 0, 0, time.UTC),
			Status:               "aktif",
		}
		return p
	}

	first := buatCuti(2026, "")
	require.NoError(t, repo.CreateAtomic(ctx, first, nil, nil))
	require.NotNil(t, first.NomorSuratID)
	require.Equal(t, "0001", first.NomorSuratKeluar)

	var sourceType, kodeKlasifikasi, kodeInstansi, nomorLengkap, status, perihal string
	var sourceID int64
	var nomorUrut *int
	require.NoError(t, testDB.QueryRow(ctx, `
		SELECT source_type, source_id, nomor_urut, kode_klasifikasi, kode_instansi, nomor_lengkap, status, perihal
		FROM nomor_surat WHERE id = $1
	`, *first.NomorSuratID).Scan(&sourceType, &sourceID, &nomorUrut, &kodeKlasifikasi, &kodeInstansi, &nomorLengkap, &status, &perihal))
	require.Equal(t, "pengajuan_cuti", sourceType)
	require.Equal(t, int64(first.ID), sourceID)
	require.NotNil(t, nomorUrut)
	require.Equal(t, 1, *nomorUrut)
	require.Equal(t, "800.1", kodeKlasifikasi)
	require.Equal(t, "DIS", kodeInstansi)
	require.Equal(t, "800.1/0001/DIS/2026", nomorLengkap)
	require.Equal(t, "terbit", status)
	require.Equal(t, "Surat Izin Cuti", perihal)

	second := buatCuti(2026, "")
	require.NoError(t, repo.CreateAtomic(ctx, second, nil, nil))
	require.Equal(t, "0002", second.NomorSuratKeluar)

	// Nomor manual yang sudah dipakai cuti lain ditolak.
	collision := buatCuti(2026, "1")
	err = repo.CreateAtomic(ctx, collision, nil, nil)
	require.ErrorIs(t, err, ErrNomorSuratDuplikat)

	// Nomor manual berkonflik dengan surat umum standalone juga ditolak (409).
	jenisRepo := NewJenisSuratRepository(testDB)
	jenis, err := jenisRepo.FindByKode(ctx, "surat_keluar")
	require.NoError(t, err)
	nsRepo := NewNomorSuratRepository(testDB)
	standalone := &entity.NomorSurat{
		JenisID:         jenis.ID,
		Tahun:           2027,
		KodeKlasifikasi: "800.1",
		KodeInstansi:    "DIS",
		TanggalSurat:    time.Date(2027, 1, 3, 0, 0, 0, 0, time.UTC),
		Perihal:         "Surat Umum",
		Status:          "terbit",
		SourceType:      "standalone",
	}
	require.NoError(t, nsRepo.Create(ctx, standalone, jenis, func(n *entity.NomorSurat) string {
		if n.NomorUrut == nil {
			return ""
		}
		return "800.1/" + itoaRepo(*n.NomorUrut) + "/DIS/2027"
	}))
	manual2027 := buatCuti(2027, "1")
	err = repo.CreateAtomic(ctx, manual2027, nil, nil)
	require.ErrorIs(t, err, ErrNomorSuratDuplikat, "nomor urut 1 tahun 2027 sudah dipakai surat standalone")

	// Hapus cuti -> nomor batal, tetapi nomor berikutnya tetap maju.
	require.NoError(t, repo.SoftDeleteAtomic(ctx, first.ID, 1, nil))
	require.NoError(t, testDB.QueryRow(ctx, `SELECT status FROM nomor_surat WHERE id = $1`, *first.NomorSuratID).Scan(&status))
	require.Equal(t, "batal", status)

	third := buatCuti(2026, "")
	require.NoError(t, repo.CreateAtomic(ctx, third, nil, nil))
	require.Equal(t, "0003", third.NomorSuratKeluar)

	// Status cuti dibatalkan juga membatalkan nomor surat terkait.
	gotThird, err := repo.FindByID(ctx, third.ID)
	require.NoError(t, err)
	gotThird.Status = "dibatalkan"
	require.NoError(t, repo.UpdateAtomic(ctx, gotThird, nil, nil))
	require.NoError(t, testDB.QueryRow(ctx, `SELECT status FROM nomor_surat WHERE id = $1`, *third.NomorSuratID).Scan(&status))
	require.Equal(t, "batal", status)

	// Nomor manual non-numerik disimpan apa adanya dengan nomor_urut NULL.
	nonNumerik := buatCuti(2026, "800/99/DIS/2026")
	require.NoError(t, repo.CreateAtomic(ctx, nonNumerik, nil, nil))
	require.NotNil(t, nonNumerik.NomorSuratID)
	var nonNumerikUrut *int
	require.NoError(t, testDB.QueryRow(ctx, `
		SELECT nomor_urut, nomor_lengkap FROM nomor_surat WHERE id = $1
	`, *nonNumerik.NomorSuratID).Scan(&nonNumerikUrut, &nomorLengkap))
	require.Nil(t, nonNumerikUrut)
	require.Equal(t, "800/99/DIS/2026", nomorLengkap)
}

func itoaRepo(v int) string {
	if v == 0 {
		return "0"
	}
	digits := make([]byte, 0, 10)
	for v > 0 {
		digits = append([]byte{byte('0' + v%10)}, digits...)
		v /= 10
	}
	return string(digits)
}

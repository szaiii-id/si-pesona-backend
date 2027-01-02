package repository

import (
	"context"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/stretchr/testify/require"
)

func seedLifecycleJenis(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	_, err := testDB.Exec(ctx, `
		INSERT INTO jenis_surat (kode, nama_label, mode_penomoran, nomor_awal) VALUES
		('spt', 'SPT', 'auto', 1),
		('sppd', 'SPPD', 'auto', 1),
		('nota_dinas', 'Nota Dinas', 'auto', 1),
		('surat_keluar', 'Surat Keluar', 'auto', 1)
		ON CONFLICT (kode) DO UPDATE SET mode_penomoran = 'auto', nomor_awal = 1
	`)
	require.NoError(t, err)
}

func TestLifecycleDraftTanpaNomor(t *testing.T) {
	pegawaiID, _, jenisCutiID := setupPengajuanCutiForeignKey(t)
	seedLifecycleJenis(t)
	ctx := context.Background()
	tgl := time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC)

	// SPT draft tanpa nomor.
	sptRepo := NewSuratTugasRepository(testDB)
	spt := &entity.SuratTugas{
		TahunSurat: 2027, TanggalSurat: tgl, Perihal: "Uji SPT", Untuk: "Uji",
		TujuanDaerah: "Kota", TempatTujuan: "Kantor", TanggalMulai: tgl, TanggalSelesai: tgl,
		PengajuPegawaiID: &pegawaiID, CreatedBy: intPtr(1), UpdatedBy: intPtr(1),
	}
	require.NoError(t, sptRepo.Create(ctx, spt, SuratTugasCreateOptions{}))
	require.Nil(t, spt.NomorSuratID)
	require.Nil(t, spt.NomorUrut)
	require.Equal(t, "draft", spt.Status)
	require.NoError(t, sptRepo.(*suratTugasRepository).Submit(ctx, spt.ID, 1, ""))
	submittedSPT, err := sptRepo.FindByID(ctx, spt.ID)
	require.NoError(t, err)
	require.NotNil(t, submittedSPT.SubmittedAt)
	require.NoError(t, sptRepo.(*suratTugasRepository).Publish(ctx, spt.ID, 1, "", false, false, 1))
	gotSPT, err := sptRepo.FindByID(ctx, spt.ID)
	require.NoError(t, err)
	require.Equal(t, "terbit", gotSPT.Status)
	require.NotNil(t, gotSPT.NomorUrut)
	require.Equal(t, 1, *gotSPT.NomorUrut)
	require.Contains(t, *gotSPT.NomorSurat, "0001")
	require.Nil(t, gotSPT.SubmittedAt, "publish harus melepas kunci submitted_at")

	// SPPD draft tanpa nomor tetap terbaca lewat LEFT JOIN.
	sppdRepo := NewSppdRepository(testDB)
	sppd := &entity.Sppd{
		PegawaiID: pegawaiID, SuratTugasID: &spt.ID, TahunSurat: 2027,
		TanggalDikeluarkan: tgl, TanggalBerangkat: tgl, TanggalKembali: tgl, LamaHari: 1,
		PegawaiNama: "Pegawai Satu", PegawaiLabelIdentitas: "NIP", PegawaiNomorIdentitas: "1",
		Perihal: "Uji SPPD", KodeKlasifikasi: "800", Pengikut: []entity.SppdPengikut{},
		CreatedBy: intPtr(1), UpdatedBy: intPtr(1),
	}
	require.NoError(t, sppdRepo.Create(ctx, sppd))
	require.Nil(t, sppd.NomorSuratID)
	gotDraft, err := sppdRepo.FindByID(ctx, sppd.ID)
	require.NoError(t, err)
	require.Equal(t, "draft", gotDraft.Status)
	require.Nil(t, gotDraft.NomorSuratID)
	list, total, err := sppdRepo.FindAll(ctx, SppdFilter{})
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(list), 1)
	require.GreaterOrEqual(t, total, 1)
	require.NoError(t, sppdRepo.(*sppdRepository).Submit(ctx, sppd.ID, 1, ""))
	submittedSPPD, err := sppdRepo.FindByID(ctx, sppd.ID)
	require.NoError(t, err)
	require.NotNil(t, submittedSPPD.SubmittedAt)
	require.NoError(t, sppdRepo.(*sppdRepository).PublishWithAudit(ctx, sppd.ID, 1, "", false, false))
	gotSPPD, err := sppdRepo.FindByID(ctx, sppd.ID)
	require.NoError(t, err)
	require.Equal(t, "terbit", gotSPPD.Status)
	require.NotNil(t, gotSPPD.NomorSuratID)
	require.NotNil(t, gotSPPD.NomorUrut)
	require.Equal(t, 1, *gotSPPD.NomorUrut)
	require.Nil(t, gotSPPD.SubmittedAt, "publish harus melepas kunci submitted_at")

	// Cuti draft tidak membuat nomor & tidak memotong kuota; publish membuat nomor.
	cutiRepo := NewPengajuanCutiRepository(testDB)
	cuti := &entity.PengajuanCuti{
		PegawaiID: pegawaiID, JenisCutiID: jenisCutiID, Alasan: "Keperluan keluarga",
		TanggalMulai: tgl, TanggalSelesai: tgl, JumlahHariKerja: 1,
		TanggalSurat: tgl, TahunSurat: 2027, Status: "draft", CreatedBy: intPtr(1),
	}
	require.NoError(t, cutiRepo.Create(ctx, cuti, nil))
	require.Nil(t, cuti.NomorSuratID)
	require.Empty(t, cuti.NomorSuratKeluar)
	require.NoError(t, cutiRepo.(*pengajuanCutiRepository).SubmitDraft(ctx, cuti.ID, 1, ""))
	submittedCuti, err := cutiRepo.FindByID(ctx, cuti.ID)
	require.NoError(t, err)
	require.NotNil(t, submittedCuti.SubmittedAt)
	require.NoError(t, cutiRepo.(*pengajuanCutiRepository).PublishDraft(ctx, cuti, nil, nil, 1, "", false, false))
	gotCuti, err := cutiRepo.FindByID(ctx, cuti.ID)
	require.NoError(t, err)
	require.Equal(t, "aktif", gotCuti.Status)
	require.NotNil(t, gotCuti.NomorSuratID)
	require.Equal(t, "0001", gotCuti.NomorSuratKeluar)
	require.Nil(t, gotCuti.SubmittedAt, "publish cuti sudah melepas kunci submitted_at")

	// Buku mandiri: submit lalu publish langsung harus melepas submitted_at.
	jenisRepo := NewJenisSuratRepository(testDB)
	jenis, err := jenisRepo.FindByKode(ctx, "nota_dinas")
	require.NoError(t, err)
	nsRepo := NewNomorSuratRepository(testDB)
	ns := &entity.NomorSurat{
		JenisID: jenis.ID, Tahun: 2027, TanggalSurat: tgl, Perihal: "Uji Nota Dinas",
		KodeKlasifikasi: "800", Status: "draft", CreatedBy: intPtr(1), UpdatedBy: intPtr(1),
	}
	require.NoError(t, nsRepo.Create(ctx, ns, jenis, nil))
	require.NoError(t, nsRepo.Submit(ctx, jenis.ID, ns.ID, 1, ""))
	require.NoError(t, nsRepo.PublishDraft(ctx, ns.ID, jenis.ID, jenis, nil, 1, nil, "", false, false))
	gotNS, err := nsRepo.FindByID(ctx, jenis.ID, ns.ID)
	require.NoError(t, err)
	require.Equal(t, "terbit", gotNS.Status)
	require.NotNil(t, gotNS.NomorUrut)
	require.Equal(t, 1, *gotNS.NomorUrut)
	require.Nil(t, gotNS.SubmittedAt, "publish buku mandiri harus melepas kunci submitted_at")
}

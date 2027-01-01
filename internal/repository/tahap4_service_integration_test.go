package repository_test

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/service"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func testPoolTahap4(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://sipesona_dev:sipesona04!@localhost:5432/sipesona_test?sslmode=disable"
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	return pool
}

func TestTahap4Service_KwitansiValidasiDanWorkflow(t *testing.T) {
	ctx := context.Background()
	pool := testPoolTahap4(t)
	_, err := pool.Exec(ctx, `
		TRUNCATE TABLE laporan_pd_foto, laporan_pd, bukti_perjalanan_sppd, bukti_perjalanan,
			sppd_rincian_biaya_item, sppd_rincian_biaya, kwitansi, sppd, surat_tugas_peserta,
			surat_tugas, nomor_surat, jenis_surat, pengaturan_instansi, users, pegawai,
			status_pegawai RESTART IDENTITY CASCADE;
		INSERT INTO status_pegawai (id, nama_status) VALUES (9001, 'Aktif Uji');
		INSERT INTO pegawai (id, nip, nama, status_pegawai_id) VALUES
			(9001, '900190019001900190', 'Pegawai Uji', 9001),
			(9002, '900290029002900290', 'Pegawai Dua', 9001);
		INSERT INTO users (id, pegawai_id, password, role, is_active, must_change_password)
			VALUES (9001, 9001, 'hash', 'admin', true, false);
		INSERT INTO jenis_surat (kode, nama_label) VALUES ('sppd', 'Surat Perjalanan Dinas');
	`)
	require.NoError(t, err)

	sppdRepo := repository.NewSppdRepository(pool)
	rincianRepo := repository.NewRincianBiayaRepository(pool)
	kwitansiRepo := repository.NewKwitansiRepository(pool)
	buktiRepo := repository.NewBuktiPerjalananRepository(pool)
	suratTugasRepo := repository.NewSuratTugasRepository(pool)
	laporanRepo := repository.NewLaporanPDRepository(pool)
	uid := 9001

	buatSPPD := func(pegawaiID int, bln time.Month, kodeRek string) *entity.Sppd {
		sp := &entity.Sppd{
			PegawaiID: pegawaiID, TahunSurat: 2026,
			TanggalDikeluarkan: time.Date(2026, bln, 1, 0, 0, 0, 0, time.UTC),
			TanggalBerangkat:   time.Date(2026, bln, 2, 0, 0, 0, 0, time.UTC),
			TanggalKembali:     time.Date(2026, bln, 3, 0, 0, 0, 0, time.UTC),
			LamaHari:           2, PegawaiNama: "Pegawai Uji", PegawaiLabelIdentitas: "NIP",
			PegawaiNomorIdentitas: "900190019001900190", Perihal: "Perjalanan Dinas",
			KodeKlasifikasi: "800.1", KodeInstansi: "DIS", Status: "draft",
			KodeSubKegiatan: "1.01.02", KodeRekening: kodeRek, NamaSubKegiatan: "Sub Uji",
			PALabel: "Pengguna Anggaran", PenandatanganNama: "Pejabat PA", PenandatanganNIP: "197001011990031001",
			Pengikut: []entity.SppdPengikut{}, CreatedBy: &uid, UpdatedBy: &uid,
		}
		require.NoError(t, sppdRepo.Create(ctx, sp))
		return sp
	}
	sp1 := buatSPPD(9001, time.January, "5.1.02")
	sp2 := buatSPPD(9001, time.February, "5.1.99")
	sp3 := buatSPPD(9002, time.March, "5.1.02")

	rincianSvc := service.NewRincianBiayaService(rincianRepo, sppdRepo, nil)
	actor := service.SppdActor{UserID: 9001, Role: "admin"}

	// Validasi nominal rincian: negatif, batas NUMERIC, dan overflow int64 harus 400.
	spValidasi := buatSPPD(9002, time.April, "5.1.02")
	neg := int64(-1)
	rincianReq := func() *dto.RincianBiayaRequest {
		return &dto.RincianBiayaRequest{
			TanggalLampiran: spValidasi.TanggalDikeluarkan.Format("2006-01-02"),
			Items:           []dto.RincianBiayaItemRequest{{UraianBiaya: "Tiket", Qty: 1, TarifSatuan: 100000}},
		}
	}
	invalidRincian := []struct {
		name   string
		mutate func(*dto.RincianBiayaRequest)
	}{
		{"uang dibayar semula negatif", func(r *dto.RincianBiayaRequest) { r.UangDibayarSemula = -1 }},
		{"nilai bukti riil negatif", func(r *dto.RincianBiayaRequest) { r.Items[0].NilaiBuktiRiil = &neg }},
		{"qty melebihi batas numeric", func(r *dto.RincianBiayaRequest) { r.Items[0].Qty = 100_000_000 }},
		{"jumlah item overflow int64", func(r *dto.RincianBiayaRequest) {
			r.Items[0].Qty = 2
			r.Items[0].TarifSatuan = math.MaxInt64
		}},
		{"total biaya overflow int64", func(r *dto.RincianBiayaRequest) {
			r.Items = []dto.RincianBiayaItemRequest{
				{UraianBiaya: "Tiket A", Qty: 1, TarifSatuan: 6_000_000_000_000_000_000},
				{UraianBiaya: "Tiket B", Qty: 1, TarifSatuan: 6_000_000_000_000_000_000},
			}
		}},
	}
	for _, tc := range invalidRincian {
		t.Run("rincian_"+tc.name, func(t *testing.T) {
			req := rincianReq()
			tc.mutate(req)
			_, err := rincianSvc.Save(ctx, spValidasi.ID, req, actor)
			require.ErrorIs(t, err, apperror.ErrInvalidInput)
		})
	}

	buatRincian := func(sp *entity.Sppd) *entity.SppdRincianBiaya {
		res, err := rincianSvc.Save(ctx, sp.ID, &dto.RincianBiayaRequest{
			TanggalLampiran: sp.TanggalDikeluarkan.Format("2006-01-02"),
			Items: []dto.RincianBiayaItemRequest{
				{UraianBiaya: "Tiket", Qty: 2, Satuan: "kali", TarifSatuan: 100000},
			},
		}, actor)
		require.NoError(t, err)
		require.Equal(t, int64(200000), res.TotalBiaya)
		require.NoError(t, rincianRepo.UpdateStatus(ctx, res.ID, "disetujui", "", 9001))
		return &entity.SppdRincianBiaya{ID: res.ID, SPPDID: sp.ID, TotalBiaya: res.TotalBiaya, Status: "disetujui"}
	}
	r1 := buatRincian(sp1)
	r2 := buatRincian(sp2)
	r3 := buatRincian(sp3)

	// DPR: hanya item bertanda pengeluaran riil yang masuk dokumen; total rincian tetap normal.
	dprRes, err := rincianSvc.Save(ctx, spValidasi.ID, &dto.RincianBiayaRequest{
		TanggalLampiran: spValidasi.TanggalDikeluarkan.Format("2006-01-02"),
		Items: []dto.RincianBiayaItemRequest{
			{UraianBiaya: "Uang Harian", Qty: 3, Satuan: "hari", TarifSatuan: 100000},
			{UraianBiaya: "Taksi konvensional", Qty: 1, Satuan: "kali", TarifSatuan: 75000, IsPengeluaranRiil: true},
		},
	}, actor)
	require.NoError(t, err)
	require.Equal(t, 1, dprRes.JumlahItemPengeluaranRiil)
	require.False(t, dprRes.Items[0].IsPengeluaranRiil)
	require.True(t, dprRes.Items[1].IsPengeluaranRiil)
	require.Equal(t, int64(375000), dprRes.TotalBiaya)
	dprBuf, dprName, err := rincianSvc.DokumenDPR(ctx, spValidasi.ID, "docx", actor)
	require.NoError(t, err)
	require.True(t, bytes.HasPrefix(dprBuf.Bytes(), []byte("PK")))
	expectedDPR := fmt.Sprintf("dpr_%d.docx", spValidasi.ID)
	if spValidasi.NomorUrut != nil && *spValidasi.NomorUrut > 0 {
		expectedDPR = fmt.Sprintf("dpr_%d.docx", *spValidasi.NomorUrut)
	}
	require.Equal(t, expectedDPR, dprName)
	_, _, err = rincianSvc.DokumenDPR(ctx, spValidasi.ID, "docx", service.SppdActor{UserID: 9001, Role: "pimpinan"})
	require.NoError(t, err)
	_, _, err = rincianSvc.DokumenDPR(ctx, spValidasi.ID, "docx", service.SppdActor{UserID: 9001, Role: "pegawai"})
	require.ErrorIs(t, err, apperror.ErrForbidden)
	_, _, err = rincianSvc.DokumenDPR(ctx, sp3.ID, "pdf", actor)
	require.ErrorIs(t, err, apperror.ErrInvalidInput)
	spTanpaRincian := buatSPPD(9002, time.July, "5.1.02")
	_, _, err = rincianSvc.DokumenDPR(ctx, spTanpaRincian.ID, "docx", actor)
	require.ErrorIs(t, err, apperror.ErrNotFound)

	kwitansiSvc := service.NewKwitansiService(kwitansiRepo, rincianRepo, sppdRepo, nil)

	// Nominal kwitansi negatif dan overflow total rincian juga ditolak 400.
	_, err = kwitansiSvc.Create(ctx, &dto.KwitansiRequest{
		TahunAnggaran: 2026, JumlahUang: -1,
	}, actor)
	require.ErrorIs(t, err, apperror.ErrInvalidInput)
	spBesar1 := buatSPPD(9001, time.May, "5.1.02")
	spBesar2 := buatSPPD(9002, time.June, "5.1.02")
	buatRincianBesar := func(sp *entity.Sppd) *entity.SppdRincianBiaya {
		res, err := rincianSvc.Save(ctx, sp.ID, &dto.RincianBiayaRequest{
			TanggalLampiran: sp.TanggalDikeluarkan.Format("2006-01-02"),
			Items:           []dto.RincianBiayaItemRequest{{UraianBiaya: "Paket Besar", Qty: 1, TarifSatuan: 6_000_000_000_000_000_000}},
		}, actor)
		require.NoError(t, err)
		require.Equal(t, int64(6_000_000_000_000_000_000), res.TotalBiaya)
		require.NoError(t, rincianRepo.UpdateStatus(ctx, res.ID, "disetujui", "", 9001))
		return &entity.SppdRincianBiaya{ID: res.ID, SPPDID: sp.ID, TotalBiaya: res.TotalBiaya, Status: "disetujui"}
	}
	rBesar1 := buatRincianBesar(spBesar1)
	rBesar2 := buatRincianBesar(spBesar2)
	_, err = kwitansiSvc.Create(ctx, &dto.KwitansiRequest{
		TahunAnggaran: 2026, RincianBiayaIDs: []int64{rBesar1.ID, rBesar2.ID},
	}, actor)
	require.ErrorIs(t, err, apperror.ErrInvalidInput)

	// Penggabungan lintas rekening ditolak 400.
	_, err = kwitansiSvc.Create(ctx, &dto.KwitansiRequest{
		TahunAnggaran: 2026, JumlahUang: 400000, RincianBiayaIDs: []int64{r1.ID, r2.ID},
	}, actor)
	require.ErrorIs(t, err, apperror.ErrInvalidInput)

	// PPTK == Penerima diizinkan dan validasi pajak berjalan.
	pid := 9001
	_, err = kwitansiSvc.Create(ctx, &dto.KwitansiRequest{
		TahunAnggaran: 2026, JumlahUang: 100000, PPN: 20000, PPh: 10000,
		PenerimaPegawaiID: &pid, PPTKPegawaiID: &pid,
		PenerimaNama: "Penerima", PPTKNama: "PPTK",
	}, actor)
	require.NoError(t, err)
	_, err = kwitansiSvc.Create(ctx, &dto.KwitansiRequest{
		TahunAnggaran: 2026, JumlahUang: 100000, PPN: 60000, PPh: 50000,
	}, actor)
	require.ErrorIs(t, err, apperror.ErrInvalidInput)

	// Gabungkan rincian dengan rekening sama, lalu workflow sampai lunas.
	k, err := kwitansiSvc.Create(ctx, &dto.KwitansiRequest{
		TahunAnggaran: 2026, JumlahUang: 200000, PPN: 10000, PPh: 5000,
		RincianBiayaIDs: []int64{r1.ID},
	}, actor)
	require.NoError(t, err)
	require.Equal(t, int64(200000), k.JumlahUang)
	require.Equal(t, int64(190000), k.Sisa)
	require.Equal(t, int64(185000), k.JumlahDibayarkan)

	_, err = kwitansiSvc.VerifikasiPPK(ctx, k.ID, actor)
	require.NoError(t, err)
	_, err = kwitansiSvc.SetujuiPA(ctx, k.ID, actor)
	require.NoError(t, err)
	_, err = kwitansiSvc.Lunaskan(ctx, k.ID, &dto.LunaskanKwitansiRequest{
		NoBKU: "BKU-001", TanggalBKU: "2026-04-01",
	}, actor)
	require.NoError(t, err)
	gotR, err := rincianRepo.FindByID(ctx, r1.ID)
	require.NoError(t, err)
	require.Equal(t, "lunas", gotR.Status)

	// Non-blocking warning bukti di luar jadwal SPPD.
	uploadDirBukti := t.TempDir()
	buktiSvc := service.NewBuktiPerjalananService(buktiRepo, sppdRepo, uploadDirBukti)
	resBukti, err := buktiSvc.Upload(ctx, service.BuktiUploadInput{
		KeteranganBukti: "Bukti di luar jadwal",
		TanggalBukti:    "2026-05-01",
		NamaAsli:        "bukti.pdf",
		Data:            []byte("%PDF-1.4\n"),
	}, []int64{sp1.ID}, nil, actor)
	require.NoError(t, err)
	require.NotEmpty(t, resBukti.Warnings)
	require.Contains(t, resBukti.Warnings[0], "di luar rentang")

	// Soft delete bukti: hilang dari daftar aktif, file fisik tetap untuk arsip.
	buktiAktif, err := buktiRepo.FindByID(ctx, resBukti.ID)
	require.NoError(t, err)
	buktiPath := filepath.Join(uploadDirBukti, filepath.FromSlash(buktiAktif.StoragePath))
	_, err = os.Stat(buktiPath)
	require.NoError(t, err)
	require.NoError(t, buktiSvc.Delete(ctx, resBukti.ID, actor))
	_, err = buktiRepo.FindByID(ctx, resBukti.ID)
	require.ErrorIs(t, err, pgx.ErrNoRows)
	_, err = os.Stat(buktiPath)
	require.NoError(t, err)

	// Laporan PD prefill dari SPT.
	var sptID int64
	err = pool.QueryRow(ctx, `
		INSERT INTO surat_tugas (
			tahun_surat, nomor_urut, nomor_surat, tanggal_surat, perihal, dasar, untuk, untuk_items,
			tujuan_daerah, tempat_tujuan, tanggal_mulai, tanggal_selesai,
			pengaju_pegawai_id, pengaju_nama, pengaju_nip, ditetapkan_di,
			penandatangan_label, penandatangan_nama, penandatangan_nip, paraf_hierarki,
			created_by, updated_by
		) VALUES (
			2026, 1, '800/1/DIS/2026', '2026-01-10', 'Koordinasi SPT',
			'["Dasar A"]'::jsonb, 'Untuk', '["Untuk"]'::jsonb,
			'Banjarbaru', 'Aula', '2026-01-11', '2026-01-12',
			9001, 'Pengaju', '900190019001900190', 'Banjarbaru',
			'Kepala Dinas', 'Pejabat', '197001011990031001', '[]'::jsonb,
			9001, 9001
		) RETURNING id
	`).Scan(&sptID)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `
		INSERT INTO surat_tugas_peserta (surat_tugas_id, pegawai_id, nama, nip, jabatan, urutan)
		VALUES ($1, 9001, 'Pegawai Uji', '900190019001900190', 'Analis', 1)
	`, sptID)
	require.NoError(t, err)
	uploadDirLaporan := t.TempDir()
	laporanSvc := service.NewLaporanPDService(laporanRepo, suratTugasRepo, nil, uploadDirLaporan)
	laporan, err := laporanSvc.Get(ctx, sptID, service.SppdActor{UserID: 9001, Role: "pimpinan"})
	require.NoError(t, err)
	require.Equal(t, []string{"Dasar A"}, laporan.DasarItems)
	require.Equal(t, "Koordinasi SPT", laporan.Keperluan)
	require.Len(t, laporan.PenandatanganPeserta, 1)
	require.Equal(t, "Pegawai Uji", laporan.PenandatanganPeserta[0].Nama)

	// Soft delete foto laporan: hilang dari daftar dan dokumen, file fisik tetap ada.
	var pngBuf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 10, G: 100, B: 200, A: 255})
	require.NoError(t, png.Encode(&pngBuf, img))
	resLap, err := laporanSvc.UploadFoto(ctx, sptID, service.LaporanFotoUploadInput{
		KeteranganFoto: "Foto Uji", Urutan: 1, NamaAsli: "foto.png", Data: pngBuf.Bytes(),
	}, actor)
	require.NoError(t, err)
	require.Len(t, resLap.Foto, 1)
	fotoID := resLap.Foto[0].ID
	laporanDenganFoto, err := laporanRepo.FindBySuratTugasID(ctx, sptID)
	require.NoError(t, err)
	require.Len(t, laporanDenganFoto.Foto, 1)
	fotoPath := filepath.Join(uploadDirLaporan, filepath.FromSlash(laporanDenganFoto.Foto[0].StoragePath))
	_, err = os.Stat(fotoPath)
	require.NoError(t, err)
	resHapusFoto, err := laporanSvc.DeleteFoto(ctx, sptID, fotoID, actor)
	require.NoError(t, err)
	require.Empty(t, resHapusFoto.Foto)
	_, _, err = laporanSvc.GetFotoFile(ctx, sptID, fotoID, actor)
	require.ErrorIs(t, err, apperror.ErrNotFound)
	_, err = os.Stat(fotoPath)
	require.NoError(t, err)

	// RBAC: pimpinan mutasi ditolak, pegawai baca ditolak.
	_, err = kwitansiSvc.Create(ctx, &dto.KwitansiRequest{TahunAnggaran: 2026}, service.SppdActor{UserID: 9001, Role: "pimpinan"})
	require.ErrorIs(t, err, apperror.ErrForbidden)
	_, err = rincianSvc.Get(ctx, sp1.ID, service.SppdActor{UserID: 9001, Role: "pegawai"})
	require.ErrorIs(t, err, apperror.ErrForbidden)

	_ = fmt.Sprintf("%v %v %v", sp2, r2, r3)
}

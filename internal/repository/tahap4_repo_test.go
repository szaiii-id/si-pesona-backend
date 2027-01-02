package repository

import (
	"context"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/stretchr/testify/require"
)

func TestTahap4Repository_RincianKwitansiBuktiLaporan(t *testing.T) {
	pegawaiID1, pegawaiID2, _ := setupPengajuanCutiForeignKey(t)
	ctx := context.Background()
	_, err := testDB.Exec(ctx, `
		INSERT INTO jenis_surat (kode, nama_label, mode_penomoran, nomor_awal)
		VALUES ('sppd', 'Surat Perjalanan Dinas', 'auto', 1)
		ON CONFLICT (kode) DO UPDATE SET mode_penomoran = 'auto', nomor_awal = 1
	`)
	require.NoError(t, err)

	st := baseSuratTugasRepo(2026, time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC), nil, nil)
	st.Peserta = nil
	require.NoError(t, NewSuratTugasRepository(testDB).Create(ctx, st, SuratTugasCreateOptions{}))

	sppdRepo := NewSppdRepository(testDB)
	buatSPPD := func(pegawaiID int, bln time.Month, kodeRek, kodeSub string) *entity.Sppd {
		sp := &entity.Sppd{
			PegawaiID: pegawaiID, TahunSurat: 2026,
			TanggalDikeluarkan: time.Date(2026, bln, 1, 0, 0, 0, 0, time.UTC),
			TanggalBerangkat:   time.Date(2026, bln, 2, 0, 0, 0, 0, time.UTC),
			TanggalKembali:     time.Date(2026, bln, 3, 0, 0, 0, 0, time.UTC),
			LamaHari:           2, PegawaiNama: "Pegawai Uji", PegawaiLabelIdentitas: "NIP",
			PegawaiNomorIdentitas: "199001012020011001", Perihal: "Perjalanan Dinas",
			KodeKlasifikasi: "800.1", KodeInstansi: "DIS", Status: "draft",
			KodeSubKegiatan: kodeSub, KodeRekening: kodeRek, NamaSubKegiatan: "Sub Uji",
			Pengikut: []entity.SppdPengikut{},
		}
		require.NoError(t, sppdRepo.Create(ctx, sp))
		return sp
	}
	sp1 := buatSPPD(pegawaiID1, time.January, "5.1.02", "1.01.02")
	sp2 := buatSPPD(pegawaiID1, time.February, "5.1.02", "1.01.02")
	sp3 := buatSPPD(pegawaiID2, time.March, "5.1.99", "1.01.02")

	rincianRepo := NewRincianBiayaRepository(testDB)
	buatRincian := func(sp *entity.Sppd) *entity.SppdRincianBiaya {
		r := &entity.SppdRincianBiaya{
			SPPDID: sp.ID, TanggalLampiran: sp.TanggalDikeluarkan, UangDibayarSemula: 50000,
			KotaTandaTerima: "Banjarbaru", Status: "draft",
			PALabel: "Pengguna Anggaran", PANama: "Pejabat PA", PANIP: "197001011990031001",
			PenerimaNama: "Pegawai Uji", PenerimaLabelIdentitas: "NIP",
			PenerimaNomorIdentitas: "199001012020011001",
			Items: []entity.SppdRincianBiayaItem{
				{UraianBiaya: "Tiket", Qty: 1.5, Satuan: "kali", TarifSatuan: 100000, Jumlah: 1, IsPengeluaranRiil: true},
				{UraianBiaya: "Penginapan", Qty: 2, Satuan: "malam", TarifSatuan: 50000, Jumlah: 1},
			},
		}
		require.NoError(t, rincianRepo.Save(ctx, r))
		return r
	}
	r1 := buatRincian(sp1)
	require.Equal(t, int64(150000), r1.Items[0].Jumlah)
	require.Equal(t, int64(100000), r1.Items[1].Jumlah)
	require.Equal(t, int64(250000), r1.TotalBiaya)
	require.Equal(t, int64(200000), r1.SisaKurangLebih)
	loadedR1, err := rincianRepo.FindByID(ctx, r1.ID)
	require.NoError(t, err)
	require.True(t, loadedR1.Items[0].IsPengeluaranRiil)
	require.False(t, loadedR1.Items[1].IsPengeluaranRiil)
	// Baris lama yang di-insert tanpa kolom baru mendapat default false.
	var defaultItemID int64
	require.NoError(t, testDB.QueryRow(ctx, `
		INSERT INTO sppd_rincian_biaya_item (
			rincian_biaya_id, urutan, uraian_biaya, qty, satuan, tarif_satuan, jumlah
		) VALUES ($1, 99, 'Item Lama', 1, '', 1000, 1000) RETURNING id
	`, r1.ID).Scan(&defaultItemID))
	var defaultFlag bool
	require.NoError(t, testDB.QueryRow(ctx, `SELECT is_pengeluaran_riil FROM sppd_rincian_biaya_item WHERE id = $1`, defaultItemID).Scan(&defaultFlag))
	require.False(t, defaultFlag)
	_, err = testDB.Exec(ctx, `DELETE FROM sppd_rincian_biaya_item WHERE id = $1`, defaultItemID)
	require.NoError(t, err)
	require.NoError(t, rincianRepo.UpdateStatus(ctx, r1.ID, "disetujui", "", 1))

	r2 := buatRincian(sp2)
	require.NoError(t, rincianRepo.UpdateStatus(ctx, r2.ID, "disetujui", "", 1))
	r3 := buatRincian(sp3)
	require.NoError(t, rincianRepo.UpdateStatus(ctx, r3.ID, "disetujui", "", 1))

	// Rincian ID fetch.
	list, err := rincianRepo.FindByIDs(ctx, []int64{r1.ID, r2.ID, r3.ID})
	require.NoError(t, err)
	require.Len(t, list, 3)

	kwitansiRepo := NewKwitansiRepository(testDB)
	buatKwitansi := func(rincianIDs []int64) (*entity.Kwitansi, error) {
		k := &entity.Kwitansi{
			TahunAnggaran: 2026, KodeRekening: "5.1.02", KodeSubKegiatan: "1.01.02",
			NamaSubKegiatan: "Sub Uji", SudahTerimaDari: "Bendahara", Keperluan: "Koordinasi",
			JumlahUang: 400000, PPN: 0, PPh: 0, Sisa: 400000, JumlahDibayarkan: 400000,
			BendaharaNama: "Bendahara Uji", BendaharaNIP: "111",
			PenerimaNama: "Penerima Uji", PenerimaLabelIdentitas: "NIP", PenerimaNomorIdentitas: "222",
			PALabel: "Pengguna Anggaran", PANama: "PA Uji", PANIP: "333",
			PPTKNama: "PPTK Uji", PPTKNIP: "444", TampilkanKotakParafPPK: true,
			Status: "draft",
		}
		if err := kwitansiRepo.Create(ctx, k, rincianIDs); err != nil {
			return nil, err
		}
		return k, nil
	}

	k1, err := buatKwitansi([]int64{r1.ID, r2.ID})
	require.NoError(t, err)
	require.NotZero(t, k1.ID)
	require.ElementsMatch(t, []int64{r1.ID, r2.ID}, k1.RincianBiayaIDs)

	// Rincian yang sudah tertaut tidak boleh ditautkan ke kwitansi lain.
	_, err = buatKwitansi([]int64{r2.ID})
	require.ErrorIs(t, err, ErrKwitansiRincianTerpakai)

	// Pelunasan menyinkronkan semua rincian tertaut menjadi lunas.
	require.NoError(t, kwitansiRepo.Lunaskan(ctx, k1.ID, "BKU-001", time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC), 1))
	lunas, err := kwitansiRepo.FindByID(ctx, k1.ID)
	require.NoError(t, err)
	require.Equal(t, "lunas", lunas.Status)
	require.Equal(t, "BKU-001", lunas.NoBKU)
	for _, id := range []int64{r1.ID, r2.ID} {
		r, err := rincianRepo.FindByID(ctx, id)
		require.NoError(t, err)
		require.Equal(t, "lunas", r.Status)
	}

	// Batal melepas kwitansi_id rincian terkait dan tidak meninggalkan status lunas.
	require.NoError(t, kwitansiRepo.Cancel(ctx, k1.ID, "Salah input", 1))
	batal, err := kwitansiRepo.FindByID(ctx, k1.ID)
	require.NoError(t, err)
	require.Equal(t, "batal", batal.Status)
	for _, id := range []int64{r1.ID, r2.ID} {
		r, err := rincianRepo.FindByID(ctx, id)
		require.NoError(t, err)
		require.Nil(t, r.KwitansiID)
		require.Equal(t, "disetujui", r.Status)
	}

	// Bukti perjalanan many-to-many.
	buktiRepo := NewBuktiPerjalananRepository(testDB)
	b := &entity.BuktiPerjalanan{
		KeteranganBukti: "Bukti grup", TanggalBukti: ptrTimeRepo(time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)),
		NominalBukti: ptrInt64Repo(150000), NomorReferensi: "REF-1",
		NamaAsli: "bukti.pdf", MimeType: "application/pdf", UkuranBytes: 100,
	}
	require.NoError(t, buktiRepo.Create(ctx, b, []int64{sp1.ID, sp2.ID}, &r1.Items[0].ID, func(id int64) (string, error) {
		return "perjalanan/1/bukti.pdf", nil
	}))
	require.Equal(t, "perjalanan/1/bukti.pdf", b.StoragePath)
	require.ElementsMatch(t, []int64{sp1.ID, sp2.ID}, b.SPPDIDs)
	found, err := buktiRepo.FindBySPPDID(ctx, sp1.ID)
	require.NoError(t, err)
	require.Len(t, found, 1)
	require.Equal(t, b.ID, found[0].ID)
	require.NoError(t, buktiRepo.SoftDelete(ctx, b.ID))
	_, err = buktiRepo.FindByID(ctx, b.ID)
	require.Error(t, err)

	// Laporan PD + foto.
	laporanRepo := NewLaporanPDRepository(testDB)
	l := &entity.LaporanPD{
		SuratTugasID:  sp1.ID,
		DasarItems:    []string{"Dasar 1"},
		TanggalTempat: "Banjarbaru, 3 Januari 2026",
		Keperluan:     "Koordinasi",
		HasilLaporan:  "Selesai",
		TindakLanjut:  "Tindak lanjut",
		PenandatanganPeserta: []entity.LaporanPenandatangan{
			{Nama: "Pegawai Uji", NIP: "199001012020011001", Jabatan: "Analis", Urutan: 1},
		},
	}
	require.NoError(t, laporanRepo.Save(ctx, l))
	require.NotZero(t, l.ID)
	foto := &entity.LaporanPDFoto{LaporanPDID: l.ID, KeteranganFoto: "Kegiatan", StoragePath: "laporan_pd/1/a.png", MimeType: "image/png", UkuranBytes: 10}
	require.NoError(t, laporanRepo.AddFoto(ctx, foto))
	gotL, err := laporanRepo.FindBySuratTugasID(ctx, st.ID)
	require.NoError(t, err)
	require.Len(t, gotL.Foto, 1)
	require.Equal(t, "Kegiatan", gotL.Foto[0].KeteranganFoto)
	deleted, err := laporanRepo.DeleteFoto(ctx, l.ID, foto.ID)
	require.NoError(t, err)
	require.Equal(t, "laporan_pd/1/a.png", deleted.StoragePath)
	gotL, err = laporanRepo.FindBySuratTugasID(ctx, st.ID)
	require.NoError(t, err)
	require.Empty(t, gotL.Foto)
	var deletedAt *time.Time
	require.NoError(t, testDB.QueryRow(ctx, `SELECT deleted_at FROM laporan_pd_foto WHERE id = $1`, foto.ID).Scan(&deletedAt))
	require.NotNil(t, deletedAt)
}

func ptrTimeRepo(t time.Time) *time.Time { return &t }
func ptrInt64Repo(v int64) *int64        { return &v }

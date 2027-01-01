package dokumen

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/stretchr/testify/require"
)

func pngUji(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: 10, G: 100, B: 200, A: 255})
		}
	}
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func TestRenderDokumenTahap4(t *testing.T) {
	inst := &entity.PengaturanInstansi{
		Pemprov: "PEMERINTAH CONTOH", Dinas: "DINAS CONTOH", Kota: "Banjarbaru",
		JudulSPPD: "SPD", PALabel: "Pengguna Anggaran", KodeInstansiSurat: "DISPAR",
	}
	sp := &entity.Sppd{
		ID: 1, NomorLengkap: "800/1/DIS/2026", NomorUrut: intPtrDok(1),
		TahunSurat: 2026, LokasiTujuanLengkap: "Jakarta Pusat",
		PegawaiNama: "Budi", PegawaiLabelIdentitas: "NIP",
		PegawaiNomorIdentitas: "199001012020011001",
	}
	tgl := time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)
	tglPtr := &tgl
	buktiPtr := int64(250000)
	r := &entity.SppdRincianBiaya{
		ID: 1, SPPDID: 1, TanggalLampiran: tgl, TotalBiaya: 250000,
		PALabel: "Pengguna Anggaran", PANama: "Pejabat PA", PANIP: "197001011990031001",
		PAPangkatGolongan: stringPtrDokumen("Pangkat PA Uji"),
		BendaharaNama:     "Bendahara Uji", BendaharaNIP: "111",
		PenerimaNama: "Budi", PenerimaLabelIdentitas: "NI PPPK Paruh Waktu",
		PenerimaNomorIdentitas: "199001012020011001",
		Items: []entity.SppdRincianBiayaItem{
			{Urutan: 1, UraianBiaya: "Tiket Pesawat", Qty: 2, Satuan: "kali", TarifSatuan: 100000, Jumlah: 200000, NilaiBuktiRiil: &buktiPtr, Keterangan: "PP"},
			{Urutan: 2, UraianBiaya: "Taksi", Qty: 1, Satuan: "kali", TarifSatuan: 50000, Jumlah: 50000, Keterangan: "Lokal"},
		},
	}
	data, err := RenderRincianBiaya(r, sp, inst, nil)
	require.NoError(t, err)
	xml := bacaDocumentXML(t, data)
	require.Contains(t, xml, "RINCIAN BIAYA PERJALANAN DINAS")
	require.Contains(t, xml, "JAKARTA PUSAT")
	require.Contains(t, xml, "800/1/DIS/2026")
	require.Contains(t, xml, "Tiket Pesawat")
	require.Contains(t, xml, "Rp 250.000")
	require.Contains(t, xml, "Dua Ratus Lima Puluh Ribu Rupiah")
	require.Contains(t, xml, "Telah dibayar sejumlah")
	require.Contains(t, xml, "Telah menerima jumlah uang sebesar")
	require.Contains(t, xml, "Bendahara pengeluaran,")
	require.Contains(t, xml, "yang menerima,")
	require.Contains(t, xml, "Ditetapkan sejumlah")
	require.NotContains(t, xml, "Di tetapkan sejumlah")
	require.Contains(t, xml, "Jumlah")
	require.Contains(t, xml, `<w:gridSpan w:val="2"/>`)
	require.NotContains(t, xml, "Pangkat PA Uji")
	require.NotContains(t, xml, "Rp 0")
	require.Contains(t, xml, "Uang telah dibayar semula")
	require.Contains(t, xml, "Sisa kurang/lebih")
	require.Contains(t, xml, "Perhitungan SPD rampung")
	require.Contains(t, xml, "Pengguna anggaran")
	require.Contains(t, xml, `<w:bottom w:val="single" w:sz="4"`)

	k := &entity.Kwitansi{
		ID: 1, TahunAnggaran: 2026, KodeRekening: "5.1.02.01", KodeSubKegiatan: "1.01.02",
		NamaSubKegiatan: "Koordinasi Program", NoBKU: "BKU-001", TanggalBKU: tglPtr,
		SudahTerimaDari: "Bendahara Pengeluaran", Keperluan: "Perjalanan Dinas",
		JumlahUang: 1_500_000_000, PPN: 150_000_000, Sisa: 1_350_000_000, PPh: 50_000_000,
		JumlahDibayarkan: 1_300_000_000, KotaKwitansi: "Banjarbaru", TanggalKwitansi: tglPtr,
		BendaharaNama: "Bendahara Uji", BendaharaNIP: "111",
		PenerimaNama: "Budi", PenerimaLabelIdentitas: "NI PPPK Paruh Waktu",
		PenerimaNomorIdentitas:  "199001012020011001",
		PenerimaPangkatGolongan: stringPtrDokumen("Pangkat Penerima Uji"),
		PALabel:                 "Pengguna Anggaran", PANama: "Pejabat PA", PANIP: "197001011990031001",
		PAPangkatGolongan: stringPtrDokumen("Pangkat PA Kwitansi"),
		PPTKNama:          "PPTK Uji", PPTKNIP: "222", TampilkanKotakParafPPK: true,
	}
	data, err = RenderKwitansi(k, inst)
	require.NoError(t, err)
	xml = bacaDocumentXML(t, data)
	require.Contains(t, xml, "KWITANSI")
	require.Contains(t, xml, "Sudah Terima Dari")
	require.Contains(t, xml, "Uang Sejumlah")
	require.Contains(t, xml, "= Satu Miliar Lima Ratus Juta Rupiah =")
	require.Contains(t, xml, "Keperluan")
	require.Contains(t, xml, "Anggaran Diambil Dari Sub Kegiatan Koordinasi Program (1.01.02).")
	require.Contains(t, xml, "Jumlah Uang")
	require.Contains(t, xml, "PPN")
	require.Contains(t, xml, "Sisa")
	require.Contains(t, xml, "PPh")
	require.Contains(t, xml, "Jumlah Dibayarkan")
	require.Contains(t, xml, "PPK-SKPD")
	require.Contains(t, xml, "DINAS CONTOH")
	require.Contains(t, xml, "PARAF")
	require.Contains(t, xml, "Tanggal :")
	require.Contains(t, xml, "Lunas dibayar")
	require.Contains(t, xml, "Bendahara Pengeluaran,")
	require.Contains(t, xml, "Setuju dibayar")
	require.Contains(t, xml, "Penerima,")
	require.Contains(t, xml, "Pengguna Anggaran,")
	require.Contains(t, xml, "Pejabat Pelaksana Teknis Kegiatan,")
	require.NotContains(t, xml, "Pangkat Penerima Uji")
	require.NotContains(t, xml, "Pangkat PA Kwitansi")
	require.NotContains(t, xml, "PEMERINTAH CONTOH")
	k.TampilkanKotakParafPPK = false
	data, err = RenderKwitansi(k, inst)
	require.NoError(t, err)
	require.NotContains(t, bacaDocumentXML(t, data), "PPK-SKPD")
	k.PPN = 0
	k.PPh = 0
	data, err = RenderKwitansi(k, inst)
	require.NoError(t, err)
	require.GreaterOrEqual(t, strings.Count(bacaDocumentXML(t, data), "Rp.-"), 2)

	l := &entity.LaporanPD{
		ID: 1, SuratTugasID: 10,
		DasarItems:    []string{"Dasar Pertama", "Dasar Kedua"},
		TanggalTempat: "Banjarbaru, 5 Maret 2026",
		Keperluan:     "Koordinasi Program",
		HasilLaporan:  "Rapat berjalan lancar",
		TindakLanjut:  "Tindak lanjuti hasil",
		PenandatanganPeserta: []entity.LaporanPenandatangan{
			{Nama: "Budi", NIP: "199001012020011001", Jabatan: "Analis", Urutan: 1},
			{Nama: "Siti", NIP: "199001012020011002", Jabatan: "Staf", Urutan: 2},
		},
		Foto: []entity.LaporanPDFoto{
			{ID: 1, Urutan: 1, KeteranganFoto: "Foto Rapat 1", MimeType: "image/png", Data: pngUji(t, 20, 10)},
			{ID: 2, Urutan: 2, KeteranganFoto: "Foto Rapat 2", MimeType: "image/png", Data: pngUji(t, 10, 20)},
			{ID: 3, Urutan: 3, KeteranganFoto: "Foto Rapat 3", MimeType: "image/png", Data: pngUji(t, 15, 15)},
		},
	}
	data, err = RenderLaporanPD(l, nil, inst, nil)
	require.NoError(t, err)
	xml = bacaDocumentXML(t, data)
	require.Contains(t, xml, "LAPORAN PERJALANAN DINAS")
	require.Contains(t, xml, "I. Dasar")
	require.Contains(t, xml, "II. Tanggal/Tempat")
	require.Contains(t, xml, "III. Keperluan")
	require.Contains(t, xml, "IV. Hasil")
	require.Contains(t, xml, "Budi")
	require.Contains(t, xml, "Siti")
	require.Contains(t, xml, "Yang membuat laporan:")
	require.Contains(t, xml, "(               )")
	require.NotContains(t, xml, "Analis")
	require.NotContains(t, xml, "NIP. 199001012020011001")
	require.Contains(t, xml, "LAMPIRAN FOTO DOKUMENTASI")
	require.Contains(t, xml, "Foto Rapat 1")
	require.Contains(t, xml, "Foto Rapat 3")
	require.Equal(t, 1, strings.Count(xml, `<w:br w:type="page"/>`))
}

func intPtrDok(v int) *int { return &v }

func TestIdentitasPegawaiLineNIPBertitik(t *testing.T) {
	require.Equal(t, "NIP. 19900101 202001 1 001", identitasPegawaiLine("NIP", "199001012020011001"))
	require.Equal(t, "NIP. 19900101 202001 1 001", identitasPegawaiLine("NIP.", "199001012020011001"))
	require.Equal(t, "NI PPPK Paruh Waktu 19900101 202001 1 001", identitasPegawaiLine("NI PPPK Paruh Waktu", "199001012020011001"))
}

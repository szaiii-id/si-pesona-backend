package dokumen

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/stretchr/testify/require"
)

func contohDPR() (*entity.SppdRincianBiaya, *entity.Sppd, *entity.PengaturanInstansi) {
	tgl := time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)
	sp := contohSppdDokumen()
	sp.NomorLengkap = "800/1/DIS/2026"
	sp.TanggalDikeluarkan = tgl
	sp.TempatDikeluarkan = "Banjarbaru"
	sp.PegawaiNama = "Budi Pelaksana"
	sp.PegawaiJabatan = "Analis Kepegawaian"
	sp.PegawaiNomorIdentitas = "199001012020011001"
	sp.PALabel = "Pengguna Anggaran"
	sp.PenandatanganNama = "Pejabat PA"
	sp.PenandatanganNIP = "197001011990031001"

	r := &entity.SppdRincianBiaya{
		ID: 1, SPPDID: 1, TanggalLampiran: tgl,
		KotaTandaTerima: "Banjarbaru",
		PALabel:         "Pengguna Anggaran",
		PANama:          "Pejabat PA",
		PANIP:           "197001011990031001",
		Items: []entity.SppdRincianBiayaItem{
			{Urutan: 1, UraianBiaya: "Uang Harian", Qty: 3, Satuan: "hari", TarifSatuan: 150000, Jumlah: 450000},
			{Urutan: 2, UraianBiaya: "Tiket Pesawat", Qty: 2, Satuan: "kali", TarifSatuan: 500000, Jumlah: 1000000},
			{Urutan: 3, UraianBiaya: "Penginapan", Qty: 2, Satuan: "malam", TarifSatuan: 300000, Jumlah: 600000},
			{Urutan: 4, UraianBiaya: "Transportasi lokal / taksi konvensional tanpa bukti struk", Qty: 1, TarifSatuan: 75000, Jumlah: 75000, IsPengeluaranRiil: true},
		},
	}
	inst := &entity.PengaturanInstansi{
		Pemprov: "PEMERINTAH PROVINSI CONTOH",
		Dinas:   "DINAS CONTOH",
		Alamat:  "Jalan Contoh 1",
		Kota:    "Banjarbaru",
	}
	return r, sp, inst
}

func TestRenderDPR_StrukturDanItemCampuran(t *testing.T) {
	r, sp, inst := contohDPR()
	data, err := RenderDPR(r, sp, inst, nil)
	require.NoError(t, err)
	xml := bacaDocumentXML(t, data)

	// Margin, kop, dan tipografi.
	for _, want := range []string{
		`w:left="1100"`, `w:right="1100"`, `w:top="794"`, `w:bottom="794"`,
		`<w:sz w:val="20"/>`, `<w:sz w:val="24"/>`,
		`<w:gridCol w:w="1247"/>`, `<w:gridCol w:w="7212"/>`,
		`<w:gridCol w:w="1800"/>`, `<w:gridCol w:w="200"/>`, `<w:gridCol w:w="7706"/>`,
		`<w:gridCol w:w="600"/>`, `<w:gridCol w:w="6706"/>`, `<w:gridCol w:w="2400"/>`,
		`<w:gridCol w:w="4853"/>`,
		`<w:bottom w:val="double" w:sz="6" w:space="0" w:color="000000"/>`,
		"DAFTAR PENGELUARAN RIIL",
		"Yang bertanda tangan di bawah ini:",
		"Berdasarkan Surat Perjalanan Dinas (SPD) Nomor 800/1/DIS/2026 tanggal 5 Maret 2026",
		"1.", "Biaya transportasi pegawai dan/atau biaya penginapan di bawah ini tidak dapat diperoleh bukti-bukti pengeluarannya, yang meliputi:",
		"2.", "Jumlah uang tersebut di atas benar-benar dikeluarkan untuk pelaksanaan perjalanan dinas dimaksud",
		"Demikian pernyataan ini dibuat dengan sebenarnya untuk dipergunakan sebagaimana mestinya.",
		"<w:tblHeader/>",
		`<w:gridSpan w:val="2"/>`,
		`<w:tcW w:w="7306" w:type="dxa"/>`,
		`<w:bottom w:val="single" w:sz="4" w:space="4" w:color="000000"/>`,
		"<w:trHeight w:val=\"1040\" w:hRule=\"atLeast\"/>",
	} {
		require.Contains(t, xml, want)
	}
	require.Equal(t, 2, strings.Count(xml, `<w:gridCol w:w="4853"/>`))
	require.NotContains(t, xml, "<w:shd")

	// Identitas pelaksana dan nilai campuran; hanya item riil yang masuk tabel/terbilang.
	for _, want := range []string{
		">Budi Pelaksana</w:t>", ">19900101 202001 1 001</w:t>", ">Analis Kepegawaian</w:t>",
		"Transportasi lokal / taksi konvensional tanpa bukti struk",
		"Rp 75.000,-", "Tujuh Puluh Lima Ribu Rupiah",
		"PENGGUNA ANGGARAN,", "Mengetahui / Menyetujui,", "Pelaksana SPD,",
		"PEJABAT PA", "BUDI PELAKSANA", "NIP. 19700101 199003 1 001", "NIP. 19900101 202001 1 001",
	} {
		require.Contains(t, xml, want)
	}
	require.NotContains(t, xml, "Uang Harian")
	require.NotContains(t, xml, "Tiket Pesawat")
	require.NotContains(t, xml, "Penginapan")
	require.NotContains(t, xml, "Rp 2.125.000,-")

	// PA di kiri dan Pelaksana SPD di kanan tidak tertukar.
	idxMengetahui := strings.Index(xml, "Mengetahui / Menyetujui,")
	idxPelaksana := strings.Index(xml, "Pelaksana SPD,")
	idxPANama := strings.Index(xml, "PEJABAT PA")
	idxPelaksanaNama := strings.Index(xml, "BUDI PELAKSANA")
	require.Greater(t, idxMengetahui, 0)
	require.Greater(t, idxPelaksana, idxMengetahui)
	require.Greater(t, idxPANama, idxPelaksana)
	require.Greater(t, idxPelaksanaNama, idxPANama)
	require.Contains(t, xml[idxMengetahui:idxPelaksana], "PENGGUNA ANGGARAN,")
	require.NotContains(t, xml[idxMengetahui:idxPelaksana], "BUDI PELAKSANA")
	require.Contains(t, xml[idxPelaksana:idxPelaksanaNama], "Pelaksana SPD,")

	// Tidak ada hardcode data demo/instansi.
	for _, forbidden := range []string{"IWAN FITRIADY", "Banjarmasin", "Surabaya", "disparkalselprov", "disparprovkalsel"} {
		require.NotContains(t, xml, forbidden)
	}
}

func TestRenderDPR_DetailQtyDanPelaksanaTanpaNIP(t *testing.T) {
	r, sp, inst := contohDPR()
	r.Items = []entity.SppdRincianBiayaItem{{
		UraianBiaya: "Taksi konvensional", Qty: 2, Satuan: "kali",
		TarifSatuan: 50000, Jumlah: 100000, IsPengeluaranRiil: true,
	}}
	sp.PegawaiNomorIdentitas = ""
	data, err := RenderDPR(r, sp, inst, nil)
	require.NoError(t, err)
	xml := bacaDocumentXML(t, data)
	require.Contains(t, xml, "Taksi konvensional (2 kali x Rp 50.000,-)")
	require.Contains(t, xml, "Rp 100.000,-")
	require.Contains(t, xml, "Seratus Ribu Rupiah")
	require.Contains(t, xml, ">Budi Pelaksana</w:t>")
	require.Contains(t, xml, "<w:t xml:space=\"preserve\">-</w:t>")

	// Pelaksana tanpa NIP tidak boleh meninggalkan baris NIP menggantung.
	idxNamaPelaksana := strings.LastIndex(xml, "BUDI PELAKSANA")
	require.Greater(t, idxNamaPelaksana, 0)
	require.NotContains(t, xml[idxNamaPelaksana:], "NIP.")
}

func TestRenderDPR_TanpaItemRiilError(t *testing.T) {
	r, sp, inst := contohDPR()
	r.Items = []entity.SppdRincianBiayaItem{{UraianBiaya: "Uang Harian", Qty: 1, TarifSatuan: 100000, Jumlah: 100000}}
	_, err := RenderDPR(r, sp, inst, nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "tidak ada item pengeluaran riil")
}

func TestRenderDPR_BanyakItemHeaderBerulang(t *testing.T) {
	r, sp, inst := contohDPR()
	r.Items = make([]entity.SppdRincianBiayaItem, 0, 20)
	for i := 1; i <= 20; i++ {
		r.Items = append(r.Items, entity.SppdRincianBiayaItem{
			Urutan: i, UraianBiaya: fmt.Sprintf("Biaya riil nomor %d", i),
			Qty: 1, TarifSatuan: 10000, Jumlah: 10000, IsPengeluaranRiil: true,
		})
	}
	data, err := RenderDPR(r, sp, inst, nil)
	require.NoError(t, err)
	xml := bacaDocumentXML(t, data)
	require.Contains(t, xml, "Biaya riil nomor 1")
	require.Contains(t, xml, "Biaya riil nomor 20")
	require.Equal(t, 1, strings.Count(xml, "<w:tblHeader/>"))
	require.NotContains(t, xml, "<w:shd")
}

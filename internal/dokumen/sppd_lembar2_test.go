package dokumen

import (
	"strings"
	"testing"

	"si-pesona-backend/internal/entity"

	"github.com/stretchr/testify/require"
)

func contohSppdLembar2() (*entity.Sppd, *entity.PengaturanInstansi) {
	sp := contohSppdDokumen()
	sp.PenandatanganLabel = "Pengguna Anggaran, "
	sp.PenandatanganNama = "Pejabat Anggaran"
	sp.PenandatanganNIP = "197001011990031001"
	inst := &entity.PengaturanInstansi{
		Pemprov: "PEMERINTAH PROVINSI CONTOH",
		Dinas:   "DINAS CONTOH",
		Alamat:  "Jalan Contoh",
		Kota:    "Banjarbaru",
	}
	return sp, inst
}

func TestRenderSppdLembar2_StrukturDokumen(t *testing.T) {
	sp, inst := contohSppdLembar2()
	data, err := RenderSppdLembar2(sp, inst)
	require.NoError(t, err)
	xml := bacaDocumentXML(t, data)

	// Margin dan orientasi sama dengan Lembar 1.
	require.Contains(t, xml, `w:w="11906"`)
	require.Contains(t, xml, `w:h="16838"`)
	require.Contains(t, xml, `w:left="1100"`)
	require.Contains(t, xml, `w:right="1100"`)
	require.Contains(t, xml, `w:top="794"`)
	require.Contains(t, xml, `w:bottom="850"`)

	// Tanpa kop, logo, shading, atau garis bawah.
	require.NotContains(t, xml, `<w:drawing>`)
	require.NotContains(t, xml, "<w:shd")
	require.NotContains(t, xml, "<w:u ")
	require.NotContains(t, xml, "PEMERINTAH PROVINSI CONTOH")
	require.NotContains(t, xml, "DINAS CONTOH")
	require.NotContains(t, xml, `w:type="page"`)

	// Grid luar 4853|4853 dan grid KV dalam 340|1580|160|2553.
	require.Equal(t, 2, strings.Count(xml, `<w:gridCol w:w="4853"/>`))
	for _, w := range []int{340, 1580, 160, 2553} {
		require.Contains(t, xml, `<w:gridCol w:w="`+itoaTest(w)+`"/>`)
	}
	require.Contains(t, xml, `<w:tblCellMar><w:top w:w="65" w:type="dxa"/><w:left w:w="110" w:type="dxa"/><w:bottom w:w="65" w:type="dxa"/><w:right w:w="110" w:type="dxa"/></w:tblCellMar>`)
	require.Contains(t, xml, `<w:tblCellMar><w:top w:w="10" w:type="dxa"/><w:left w:w="0" w:type="dxa"/><w:bottom w:w="10" w:type="dxa"/><w:right w:w="0" w:type="dxa"/></w:tblCellMar>`)

	// Baris konten dan tanda tangan dipisah (termasuk II-IV dan V) dengan cantSplit.
	require.Equal(t, 11, strings.Count(xml, `<w:cantSplit/>`))
	for _, h := range []string{"2100", "860", "1280", "960", "1360", "840"} {
		require.Contains(t, xml, `<w:trHeight w:val="`+h+`" w:hRule="atLeast"/>`)
	}
	// Garis dalam antar baris konten dan baris tanda tangan disembunyikan (8 sel masing-masing).
	require.Equal(t, 8, strings.Count(xml, `<w:tcBorders><w:bottom w:val="nil"/></w:tcBorders>`))
	require.Equal(t, 8, strings.Count(xml, `<w:tcBorders><w:top w:val="nil"/></w:tcBorders>`))

	// Label bagian I-VII, sublabel italic, dan klausul baku.
	for _, want := range []string{
		"I.", "Berangkat dari", "(Tempat Kedudukan)", "Ke", "Pada tanggal",
		"II.", "III.", "IV.", "V.", "Tiba kembali di",
		"VI.   Catatan Lain-Lain", "VII.  PERHATIAN:",
		"PA/KPA yang menerbitkan SPD, pegawai yang melakukan perjalanan dinas",
		"Telah diperiksa, dengan keterangan bahwa perjalanan tersebut di atas benar dilakukan atas perintahnya",
		"Kepala " + strings.Repeat(".", 55),
		"( " + strings.Repeat(".", 55) + " )",
		"NIP. " + strings.Repeat(".", 55),
	} {
		require.Contains(t, xml, want)
	}
	require.Contains(t, xml, `<w:i/>`)
	require.Contains(t, xml, `<w:sz w:val="15"/>`)
	require.Contains(t, xml, `<w:sz w:val="17"/>`)
	require.Contains(t, xml, `<w:sz w:val="18"/>`)
	require.Contains(t, xml, `w:line="225" w:lineRule="auto"`)
	require.Contains(t, xml, `w:line="220" w:lineRule="auto"`)

	// Nilai snapshot SPPD.
	for _, want := range []string{
		"Banjarbaru", "Jakarta", "10 Maret 2026", "12 Maret 2026",
		"PENGGUNA ANGGARAN,", "PEJABAT ANGGARAN", "NIP. 19700101 199003 1 001",
	} {
		require.Contains(t, xml, want)
	}
	require.NotContains(t, xml, "PENGGUNA ANGGARAN,,")

	// Tidak ada hardcode data demo.
	for _, forbidden := range []string{"IWAN FITRIADY", "Banjarmasin", "Surabaya"} {
		require.NotContains(t, xml, forbidden)
	}
}

func TestRenderSppdLembar2_FallbackPenandatanganKosongDanNIPGanda(t *testing.T) {
	sp, inst := contohSppdLembar2()
	sp.PenandatanganLabel = " ,, "
	sp.PenandatanganNama = " "
	sp.PenandatanganNIP = "NIP. "
	data, err := RenderSppdLembar2(sp, inst)
	require.NoError(t, err)
	xml := bacaDocumentXML(t, data)
	require.NotContains(t, xml, `<w:t xml:space="preserve">,</w:t>`)
	require.NotContains(t, xml, "NIP. NIP.")
	require.Contains(t, xml, "NIP. "+strings.Repeat(".", 55))

	sp.PenandatanganLabel = "Pengguna Anggaran,,,"
	sp.PenandatanganNama = "Pejabat"
	sp.PenandatanganNIP = "NIP. 197001011990031001"
	data, err = RenderSppdLembar2(sp, inst)
	require.NoError(t, err)
	xml = bacaDocumentXML(t, data)
	require.Contains(t, xml, "PENGGUNA ANGGARAN,")
	require.NotContains(t, xml, "PENGGUNA ANGGARAN,,")
	require.NotContains(t, xml, "NIP. NIP.")
	require.Contains(t, xml, "NIP. 19700101 199003 1 001")
}

func TestRenderSppdLengkap_MenggabungkanDuaLembar(t *testing.T) {
	sp, inst := contohSppdLembar2()
	data, err := RenderSppdLengkap(sp, inst, nil)
	require.NoError(t, err)
	xml := bacaDocumentXML(t, data)

	require.Contains(t, xml, "SURAT PERINTAH PERJALANAN DINAS (SPD)")
	require.Contains(t, xml, "Berangkat dari")
	require.Contains(t, xml, "VII.  PERHATIAN:")
	require.Equal(t, 1, strings.Count(xml, `<w:br w:type="page"/>`))
	require.Contains(t, xml, `<w:spacing w:before="0" w:after="0" w:line="20" w:lineRule="exact"/>`)
	require.Contains(t, xml, `<w:sz w:val="2"/>`)
	require.NotContains(t, xml, "<w:shd")

	// Lembar 1 utuh dan tidak ikut berubah.
	require.Contains(t, xml, "PENGGUNA ANGGARAN,")
	require.Contains(t, xml, "Lembar Ke")
	require.Contains(t, xml, "Pembebanan Anggaran")
}

func TestRenderSppdLembar2_LimaPengikutPadaModeLengkapTetapDuaLembarXML(t *testing.T) {
	sp, inst := contohSppdLembar2()
	sp.Pengikut = []entity.SppdPengikut{
		{Nama: "Pengikut Satu", TanggalLahir: "1 Januari 1990", Keterangan: "Staf"},
		{Nama: "Pengikut Dua", TanggalLahir: "2 Februari 1991", Keterangan: "Staf"},
		{Nama: "Pengikut Tiga", TanggalLahir: "3 Maret 1992", Keterangan: "Staf"},
		{Nama: "Pengikut Empat", TanggalLahir: "4 April 1993", Keterangan: "Staf"},
		{Nama: "Pengikut Lima", TanggalLahir: "5 Mei 1994", Keterangan: "Staf"},
	}
	data, err := RenderSppdLengkap(sp, inst, nil)
	require.NoError(t, err)
	xml := bacaDocumentXML(t, data)
	require.Equal(t, 1, strings.Count(xml, `<w:br w:type="page"/>`))
	for _, nama := range []string{"Pengikut Satu", "Pengikut Dua", "Pengikut Tiga", "Pengikut Empat", "Pengikut Lima"} {
		require.Contains(t, xml, nama)
	}
	require.Contains(t, xml, "VII.  PERHATIAN:")
}

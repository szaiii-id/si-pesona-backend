package dokumen

import (
	"strings"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/stretchr/testify/require"
)

func TestRenderKwitansi_TataLetakPresisi(t *testing.T) {
	tgl := time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)
	inst := &entity.PengaturanInstansi{
		Pemprov:           "PEMERINTAH PROVINSI CONTOH",
		Dinas:             "DINAS PARIWISATA PROV. KALSEL",
		KodeInstansiSurat: "DISPAR",
	}
	k := &entity.Kwitansi{
		ID: 1, TahunAnggaran: 2026, KodeRekening: "5.1.02.01",
		KodeSubKegiatan: "1.01.02", NamaSubKegiatan: "Koordinasi Program",
		NoBKU: "BKU-001", TanggalBKU: &tgl,
		SudahTerimaDari: "Bendahara Pengeluaran", Keperluan: "Perjalanan Dinas",
		JumlahUang: 1_500_000_000, PPN: 150_000_000, Sisa: 1_350_000_000,
		PPh: 50_000_000, JumlahDibayarkan: 1_300_000_000,
		KotaKwitansi: "Banjarbaru", TanggalKwitansi: &tgl,
		BendaharaNama: "Bendahara Uji", BendaharaNIP: "111",
		PenerimaNama: "Budi Santoso", PenerimaLabelIdentitas: "NIP",
		PenerimaNomorIdentitas: "199001012020011001",
		PALabel:                "Pengguna Anggaran", PANama: "Pejabat PA", PANIP: "197001011990031001",
		PPTKNama: "PPTK Uji", PPTKNIP: "222", TampilkanKotakParafPPK: true,
	}
	data, err := RenderKwitansi(k, inst)
	require.NoError(t, err)
	xml := bacaDocumentXML(t, data)

	// Margin dan font.
	require.Contains(t, xml, `w:left="1100"`)
	require.Contains(t, xml, `w:right="1100"`)
	require.Contains(t, xml, `w:top="850"`)
	require.Contains(t, xml, `w:bottom="850"`)
	require.Contains(t, xml, `w:sz w:val="20"`)
	require.NotContains(t, xml, "<w:shd")

	// Meta atas: kiri | gutter | kanan, judul di bawah meta.
	for _, w := range []int{1850, 160, 2800, 786, 1050, 2900} {
		require.Contains(t, xml, `<w:gridCol w:w="`+itoaTest(w)+`"/>`)
	}
	require.Less(t, strings.Index(xml, "Kode Rekening"), strings.Index(xml, "KWITANSI"))
	require.Contains(t, xml, `w:sz w:val="32"`)
	require.Contains(t, xml, `<w:u w:val="single"/>`)

	// Info utama.
	for _, w := range []int{2200, 180, 7326} {
		require.Contains(t, xml, `<w:gridCol w:w="`+itoaTest(w)+`"/>`)
	}
	require.Contains(t, xml, "Rp 1.500.000.000,-")
	require.Contains(t, xml, "= Satu Miliar Lima Ratus Juta Rupiah =")
	require.Contains(t, xml, "Anggaran Diambil Dari Sub Kegiatan Koordinasi Program (1.01.02).")
	require.NotContains(t, xml, "<w:i/>")
	require.NotContains(t, xml, "<w:ind")

	// Dua garis tipis pembatas band perhitungan.
	require.Equal(t, 2, strings.Count(xml, `<w:pBdr><w:bottom w:val="single" w:sz="4"`))

	// Band perhitungan tanpa border + kotak PPK dinamis.
	for _, w := range []int{5200, 450, 4056, 2300, 2720, 2028} {
		require.Contains(t, xml, `<w:gridCol w:w="`+itoaTest(w)+`"/>`)
	}
	require.Contains(t, xml, "DINAS PARIWISATA PROV. KALSEL")
	require.NotContains(t, xml, "DISPAR")
	require.Contains(t, xml, `w:val="1350"`)

	// Tanda tangan: 4 nama kapital, bold, underline; baseline sejajar; tanggal tidak rata kanan.
	for _, nama := range []string{"BENDAHARA UJI", "BUDI SANTOSO", "PEJABAT PA", "PPTK UJI"} {
		require.Contains(t, xml, ">"+nama+"</w:t>")
	}
	for _, w := range []int{4850, 400, 4456} {
		require.Contains(t, xml, `<w:gridCol w:w="`+itoaTest(w)+`"/>`)
	}
	require.GreaterOrEqual(t, strings.Count(xml, `<w:vAlign w:val="bottom"/>`), 4)
	require.GreaterOrEqual(t, strings.Count(xml, `<w:spacing w:line="1250" w:lineRule="exact"/>`), 2)
	require.Contains(t, xml, `<w:trHeight w:val="440" w:hRule="atLeast"/>`)
	require.NotContains(t, xml, `<w:jc w:val="right"/>`)

	// Pajak nol -> Rp.-.
	k.PPN = 0
	k.PPh = 0
	data, err = RenderKwitansi(k, inst)
	require.NoError(t, err)
	require.Equal(t, 2, strings.Count(bacaDocumentXML(t, data), "Rp.-"))
}

func itoaTest(n int) string {
	if n == 0 {
		return "0"
	}
	digits := make([]byte, 0, 8)
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

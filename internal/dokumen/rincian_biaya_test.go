package dokumen

import (
	"strings"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/stretchr/testify/require"
)

func TestRenderRincianBiaya_TataLetakPresisi(t *testing.T) {
	inst := &entity.PengaturanInstansi{
		Pemprov: "PEMERINTAH PROVINSI CONTOH",
		Dinas:   "DINAS PARIWISATA",
		Kota:    "Banjarbaru",
	}
	tgl := time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)
	sp := &entity.Sppd{
		ID: 1, NomorLengkap: "800/1/DIS/2026", TahunSurat: 2026,
		Maksud: "Koordinasi Program", TempatTujuan: "Surabaya",
		LokasiTujuanLengkap: "Kantor Dinas Pariwisata Jawa Timur",
		TanggalBerangkat:    tgl, TanggalKembali: tgl,
	}
	bukti := int64(200000)
	r := &entity.SppdRincianBiaya{
		ID: 1, SPPDID: 1, TanggalLampiran: tgl, TotalBiaya: 250000,
		KotaTandaTerima: "Banjarbaru", TanggalTandaTerima: &tgl,
		BendaharaNama: "Bendahara Uji", BendaharaNIP: "111",
		PenerimaNama: "Budi", PenerimaLabelIdentitas: "NIP",
		PenerimaNomorIdentitas: "199001012020011001",
		PALabel:                "Pengguna Anggaran", PANama: "Pejabat PA", PANIP: "197001011990031001",
		PAPangkatGolongan: stringPtrDokumen("Pangkat PA Tidak Dicetak"),
		Items: []entity.SppdRincianBiayaItem{{
			Urutan: 1, UraianBiaya: "Tiket Pesawat Banjarmasin - Surabaya",
			Qty: 2, Satuan: "kali", TarifSatuan: 100000, Jumlah: 200000,
			NilaiBuktiRiil: &bukti,
		}},
	}
	data, err := RenderRincianBiaya(r, sp, inst, nil)
	require.NoError(t, err)
	xml := bacaDocumentXML(t, data)

	require.Contains(t, xml, `w:left="1100"`)
	require.Contains(t, xml, `w:right="1100"`)
	require.Contains(t, xml, `w:top="794"`)
	require.Contains(t, xml, `w:bottom="794"`)
	require.Contains(t, xml, `w:sz w:val="20"`)
	require.Contains(t, xml, `<w:gridCol w:w="560"/>`)
	require.Contains(t, xml, `<w:gridCol w:w="2900"/>`)
	require.Contains(t, xml, `<w:gridCol w:w="1850"/>`)
	require.Contains(t, xml, `<w:gridCol w:w="4396"/>`)
	require.NotContains(t, xml, `<w:gridCol w:w="2300"/>`)
	require.NotContains(t, xml, `<w:gridCol w:w="4996"/>`)
	require.NotContains(t, xml, "<w:shd")
	require.Contains(t, xml, `<w:tcW w:w="3460" w:type="dxa"/>`)
	require.Contains(t, xml, "Perincian biaya")
	require.Contains(t, xml, "DALAM RANGKA KOORDINASI PROGRAM")
	require.Contains(t, xml, "Rp 200.000,-")
	require.Contains(t, xml, "Rp 250.000,-")
	require.Contains(t, xml, "BUDI")
	require.Contains(t, xml, "PEJABAT PA")
	require.Contains(t, xml, "Rp ..................................")
	require.NotContains(t, xml, "Pangkat PA Tidak Dicetak")
	require.NotContains(t, xml, `<w:i/>`)
	require.Contains(t, xml, `<w:u w:val="single"/>`)
	require.Contains(t, xml, `<w:bottom w:val="single" w:sz="4"`)
	require.Contains(t, xml, `<w:br/><w:t xml:space="preserve">(Rp)</w:t>`)

	// Seluruh nominal Rp 250.000,- (total dan blok tanda tangan atas) harus bold.
	needle := `<w:t xml:space="preserve">Rp 250.000,-</w:t>`
	idx := 0
	boldCount := 0
	for {
		pos := strings.Index(xml[idx:], needle)
		if pos < 0 {
			break
		}
		pos += idx
		start := strings.LastIndex(xml[:pos], "<w:r>")
		require.GreaterOrEqual(t, start, 0)
		run := xml[start:pos]
		if strings.Contains(run, "<w:b/>") && strings.Contains(run, "<w:bCs/>") {
			boldCount++
		}
		idx = pos + len(needle)
	}
	require.GreaterOrEqual(t, boldCount, 3)

	// Nama penerima di kolom kanan harus sejajar dengan baris kanan lainnya.
	budiPos := strings.Index(xml, `<w:t xml:space="preserve">BUDI</w:t>`)
	require.Greater(t, budiPos, 0)
	pStart := strings.LastIndex(xml[:budiPos], "<w:p>")
	require.GreaterOrEqual(t, pStart, 0)
	require.Contains(t, xml[pStart:budiPos], `<w:ind w:left="400"/>`)
	require.GreaterOrEqual(t, strings.Count(xml, `<w:ind w:left="400"/>`), 6)
}

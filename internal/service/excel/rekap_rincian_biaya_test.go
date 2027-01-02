package excel

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

func TestBuildRekapRincianBiayaExportFile(t *testing.T) {
	nomor := 37
	riil := int64(125000)
	lunas := time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC)
	rows := []*entity.RekapRincianBiayaRow{
		{
			SPPDID: 1, RincianID: 10, ItemID: 100,
			TanggalSPPD: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
			NomorUrut:   &nomor, NomorSPPD: "800.1.11.4/0037/DISPAR/2026",
			PegawaiNama: "Pegawai A", PegawaiNomorIdentitas: "199001012020011001", SatuanKerja: "Bidang A",
			KodeRekening: "5.1.02", KodeSubKegiatan: "1.01.02", NamaSubKegiatan: "Sub Uji",
			UraianBiaya: "Tiket", Qty: 2, Satuan: "kali", TarifSatuan: 125000, Jumlah: 250000,
			NilaiBuktiRiil: &riil, StatusSPPD: "terbit", StatusRincian: "lunas",
			NoBKU: "BKU-001", TanggalLunas: &lunas, StatusKwitansi: "lunas",
		},
		{
			SPPDID: 2, RincianID: 20, ItemID: 200,
			TanggalSPPD: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC),
			NomorUrut:   &nomor, NomorSPPD: "800.1.11.4/0037/DISPAR/2026",
			PegawaiNama: "Pegawai Batal", PegawaiNomorIdentitas: "199001012020011002", SatuanKerja: "Bidang B",
			KodeRekening: "5.1.03", KodeSubKegiatan: "1.01.03", NamaSubKegiatan: "Sub Batal",
			UraianBiaya: "Hotel", Qty: 1, Satuan: "malam", TarifSatuan: 500000, Jumlah: 500000,
			StatusSPPD: "batal", StatusRincian: "disetujui", StatusKwitansi: "",
		},
	}
	f, err := BuildRekapRincianBiayaExportFile(rows)
	require.NoError(t, err)
	buf, err := f.WriteToBuffer()
	require.NoError(t, err)
	_ = f.Close()
	parsed, err := excelize.OpenReader(bytes.NewReader(buf.Bytes()))
	require.NoError(t, err)
	defer parsed.Close()

	require.Equal(t, []string{
		"Januari", "Februari", "Maret", "April", "Mei", "Juni",
		"Juli", "Agustus", "September", "Oktober", "November", "Desember", "Rekap Tahunan",
	}, parsed.GetSheetList())

	// Data Desember ada, Januari kosong.
	perihal, err := parsed.GetCellValue("Desember", "K4")
	require.NoError(t, err)
	require.Equal(t, "Hotel", perihal)
	noSPPD, err := parsed.GetCellValue("Desember", "C4", excelize.Options{RawCellValue: true})
	require.NoError(t, err)
	require.Equal(t, "37", noSPPD)
	styleID, err := parsed.GetCellStyle("Desember", "C4")
	require.NoError(t, err)
	style, err := parsed.GetStyle(styleID)
	require.NoError(t, err)
	require.NotNil(t, style.CustomNumFmt)
	require.Equal(t, "0000", *style.CustomNumFmt)

	rupiahID, err := parsed.GetCellStyle("Desember", "O5")
	require.NoError(t, err)
	rupiahStyle, err := parsed.GetStyle(rupiahID)
	require.NoError(t, err)
	require.NotNil(t, rupiahStyle.CustomNumFmt)
	require.Equal(t, `"Rp"#,##0`, *rupiahStyle.CustomNumFmt)

	// Baris batal (row 4) abu-abu italic dan status [BATAL].
	batalStyleID, err := parsed.GetCellStyle("Desember", "E4")
	require.NoError(t, err)
	batalStyle, err := parsed.GetStyle(batalStyleID)
	require.NoError(t, err)
	require.NotNil(t, batalStyle.Font)
	require.True(t, batalStyle.Font.Italic)
	require.Equal(t, "808080", batalStyle.Font.Color)
	statusBatal, err := parsed.GetCellValue("Desember", "Q4")
	require.NoError(t, err)
	require.Equal(t, "[BATAL]", statusBatal)

	// Total Desember memakai SUMIFS dan mengecualikan [BATAL].
	totalFormula, err := parsed.GetCellFormula("Desember", "O6")
	require.NoError(t, err)
	require.Contains(t, totalFormula, "SUMIFS(")
	require.Contains(t, totalFormula, "$O$4:$O$5")
	require.Contains(t, totalFormula, "<>[BATAL]")
	// Januari kosong: total O4 harus angka 0, bukan formula.
	janTotal, err := parsed.GetCellValue("Januari", "O4", excelize.Options{RawCellValue: true})
	require.NoError(t, err)
	require.Equal(t, "0", janTotal)
	janFormula, err := parsed.GetCellFormula("Januari", "O4")
	require.NoError(t, err)
	require.Empty(t, janFormula)

	// Rekap Tahunan: Desember memakai formula, Januari = 0, dan grand total formula.
	reqFormula, err := parsed.GetCellFormula("Rekap Tahunan", "B15")
	require.NoError(t, err)
	require.Contains(t, reqFormula, "Desember")
	require.Contains(t, reqFormula, "SUMIFS(")
	janRekap, err := parsed.GetCellValue("Rekap Tahunan", "B4", excelize.Options{RawCellValue: true})
	require.NoError(t, err)
	require.Equal(t, "0", janRekap)

	// Tidak ada formula rentang terbalik.
	for _, sheet := range parsed.GetSheetList() {
		rows, err := parsed.GetRows(sheet)
		require.NoError(t, err)
		for rIdx := range rows {
			for cIdx := range rows[rIdx] {
				cell, _ := excelize.CoordinatesToCellName(cIdx+1, rIdx+1)
				formula, _ := parsed.GetCellFormula(sheet, cell)
				require.NotContains(t, formula, ":O3", "formula rentang terbalik di %s!%s", sheet, cell)
				require.NotContains(t, strings.ToUpper(formula), "SALDO")
			}
		}
	}
}

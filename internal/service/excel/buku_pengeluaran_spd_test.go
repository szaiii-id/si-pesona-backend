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

func TestBuildBukuPengeluaranSPDExportFile(t *testing.T) {
	rows := []*entity.BukuPengeluaranSPDRow{
		{
			KwitansiID: 1, TanggalBKU: time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC),
			NoBKU: "BKU-001", NoKwitansi: "KW-000001",
			NoSPPDTerkait:    "0037, 0038, 0039",
			NomorSPPDTerkait: "800.1/0037/DISPAR/2026, 800.1/0038/DISPAR/2026, 800.1/0039/DISPAR/2026",
			TahunAnggaran:    2026, PegawaiNIP: "Pegawai A (111), Pegawai B (222)",
			KodeRekening: "5.1.02", KodeSubKegiatan: "1.01.02", NamaSubKegiatan: "Sub Uji",
			Keperluan: "Koordinasi", Penerima: "Pegawai A",
			JumlahUang: 500000, PPN: 50000, PPh: 2500, JumlahDibayarkan: 447500,
			Status: "lunas",
		},
		{
			KwitansiID: 2, TanggalBKU: time.Date(2027, 2, 2, 0, 0, 0, 0, time.UTC),
			NoBKU: "BKU-002", NoKwitansi: "KW-000002",
			NoSPPDTerkait: "0040", NomorSPPDTerkait: "800.1/0040/DISPAR/2026",
			TahunAnggaran: 2026, PegawaiNIP: "Pegawai C (333)",
			KodeRekening: "5.1.02", KodeSubKegiatan: "1.01.02", NamaSubKegiatan: "Sub Uji",
			Keperluan: "Batal", Penerima: "Pegawai C",
			JumlahUang: 100000, PPN: 0, PPh: 0, JumlahDibayarkan: 100000,
			Status: "batal",
		},
	}
	f, err := BuildBukuPengeluaranSPDExportFile(rows)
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

	noSPPD, err := parsed.GetCellValue("Januari", "D4")
	require.NoError(t, err)
	require.Equal(t, "0037, 0038, 0039", noSPPD)
	noKwitansi, err := parsed.GetCellValue("Januari", "C4")
	require.NoError(t, err)
	require.Equal(t, "KW-000001", noKwitansi)
	// Satu kwitansi = satu baris, tidak terduplikasi per SPPD.
	row5, err := parsed.GetCellValue("Januari", "A5")
	require.NoError(t, err)
	require.Equal(t, "TOTAL", row5)

	rupiahID, err := parsed.GetCellStyle("Januari", "M4")
	require.NoError(t, err)
	rupiahStyle, err := parsed.GetStyle(rupiahID)
	require.NoError(t, err)
	require.NotNil(t, rupiahStyle.CustomNumFmt)
	require.Equal(t, `"Rp"#,##0`, *rupiahStyle.CustomNumFmt)

	cumulative, err := parsed.GetCellFormula("Januari", "Q4")
	require.NoError(t, err)
	require.Contains(t, cumulative, "SUMIFS(")
	require.Contains(t, cumulative, "<>[BATAL]")
	require.NotContains(t, cumulative, "SALDO")

	totalFormula, err := parsed.GetCellFormula("Januari", "M5")
	require.NoError(t, err)
	require.Contains(t, totalFormula, "SUMIFS(")
	require.Contains(t, totalFormula, "$M$4:$M$4")

	// Baris batal Februari: [BATAL], abu-abu italic.
	statusBatal, err := parsed.GetCellValue("Februari", "R4")
	require.NoError(t, err)
	require.Equal(t, "[BATAL]", statusBatal)
	batalID, err := parsed.GetCellStyle("Februari", "K4")
	require.NoError(t, err)
	batalStyle, err := parsed.GetStyle(batalID)
	require.NoError(t, err)
	require.NotNil(t, batalStyle.Font)
	require.True(t, batalStyle.Font.Italic)

	// Bulan tanpa data: total ditulis 0, bukan formula.
	maretTotal, err := parsed.GetCellValue("Maret", "M4", excelize.Options{RawCellValue: true})
	require.NoError(t, err)
	require.Equal(t, "0", maretTotal)
	maretFormula, err := parsed.GetCellFormula("Maret", "M4")
	require.NoError(t, err)
	require.Empty(t, maretFormula)

	// Rekap Tahunan Januari formula dan Maret 0.
	rekapJan, err := parsed.GetCellFormula("Rekap Tahunan", "B4")
	require.NoError(t, err)
	require.Contains(t, rekapJan, "Januari")
	rekapMar, err := parsed.GetCellValue("Rekap Tahunan", "B6", excelize.Options{RawCellValue: true})
	require.NoError(t, err)
	require.Equal(t, "0", rekapMar)

	for _, sheet := range parsed.GetSheetList() {
		rows, err := parsed.GetRows(sheet)
		require.NoError(t, err)
		for rIdx := range rows {
			for cIdx := range rows[rIdx] {
				cell, _ := excelize.CoordinatesToCellName(cIdx+1, rIdx+1)
				formula, _ := parsed.GetCellFormula(sheet, cell)
				require.NotContains(t, strings.ToUpper(formula), "SALDO")
				require.NotContains(t, strings.ToUpper(rows[rIdx][cIdx]), "SALDO")
			}
		}
	}
}

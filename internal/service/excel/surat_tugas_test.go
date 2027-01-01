package excel

import (
	"bytes"
	"strconv"
	"strings"
	"testing"
	"time"

	"si-pesona-backend/internal/dto"

	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

func TestBuildSuratTugasExportFile_StrukturSPT12Bulan(t *testing.T) {
	rows := []dto.SuratTugasExportRow{
		{
			ID: 1, NomorUrut: intPtr(1100),
			TanggalSurat: time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC),
			Perihal:      "Rapat Februari", TujuanDaerah: "Banjarbaru",
			TanggalMulai: time.Date(2026, 2, 3, 0, 0, 0, 0, time.UTC),
			Peserta:      []string{"Peserta Satu", "Peserta Dua"}, PengajuNama: "Penanggung Jawab",
		},
		{
			ID: 2, NomorUrut: intPtr(1099),
			TanggalSurat: time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC),
			Perihal:      "Rapat Januari", TujuanDaerah: "Surabaya",
			TanggalMulai: time.Date(2026, 1, 16, 0, 0, 0, 0, time.UTC),
			Peserta:      []string{"Pegawai Januari"}, PengajuNama: "Pengaju Januari",
		},
		{
			ID: 3, NomorUrut: nil,
			TanggalSurat: time.Date(2026, 1, 20, 0, 0, 0, 0, time.UTC),
			Perihal:      "Tanpa Nomor B", TujuanDaerah: "Martapura",
			TanggalMulai: time.Date(2026, 1, 21, 0, 0, 0, 0, time.UTC),
			Peserta:      []string{"Pegawai Tanpa Nomor B"},
		},
		{
			ID: 4, NomorUrut: nil,
			TanggalSurat: time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC),
			Perihal:      "Tanpa Nomor A", TujuanDaerah: "Martapura",
			TanggalMulai: time.Date(2026, 1, 11, 0, 0, 0, 0, time.UTC),
			Peserta:      []string{"Pegawai Tanpa Nomor A"},
		},
		{
			ID: 5, NomorUrut: intPtr(1101),
			TanggalSurat: time.Date(2026, 9, 30, 0, 0, 0, 0, time.UTC),
			Perihal:      "Berangkat Oktober", TujuanDaerah: "Jakarta",
			TanggalMulai: time.Date(2026, 10, 2, 0, 0, 0, 0, time.UTC),
			Peserta:      []string{"Pegawai September"},
		},
	}

	f, err := BuildSuratTugasExportFile(rows)
	require.NoError(t, err)
	buf, err := f.WriteToBuffer()
	require.NoError(t, err)
	_ = f.Close()
	parsed, err := excelize.OpenReader(bytes.NewReader(buf.Bytes()))
	require.NoError(t, err)
	defer parsed.Close()

	sheets := parsed.GetSheetList()
	require.Equal(t, []string{
		"Januari", "Februari", "Maret", "April", "Mei", "Juni",
		"Juli", "Agustus", "September", "Oktober", "November", "Desember",
	}, sheets)

	expectedHeaders := []string{
		"TANGGAL", "NO SPT", "PERIHAL", "TUJUAN",
		"TANGGAL BERANGKAT", "NAMA PESERTA", "KETERANGAN",
	}
	for _, sheet := range sheets {
		title, err := parsed.GetCellValue(sheet, "A1")
		require.NoError(t, err)
		require.Equal(t, "SURAT PERINTAH TUGAS", title, "sheet %s judul", sheet)
		merges, err := parsed.GetMergeCells(sheet)
		require.NoError(t, err)
		require.Len(t, merges, 1)
		require.Equal(t, "A1", merges[0].GetStartAxis())
		require.Equal(t, "G1", merges[0].GetEndAxis())
		for i, want := range expectedHeaders {
			cell, _ := excelize.CoordinatesToCellName(i+1, 3)
			got, err := parsed.GetCellValue(sheet, cell)
			require.NoError(t, err)
			require.Equal(t, want, got, "sheet %s header kolom %d", sheet, i+1)
		}
		h8, err := parsed.GetCellValue(sheet, "H3")
		require.NoError(t, err)
		require.Empty(t, h8, "tidak boleh ada kolom ke-8")
		panes, err := parsed.GetPanes(sheet)
		require.NoError(t, err)
		require.True(t, panes.Freeze)
		require.Equal(t, 3, panes.YSplit)
		layout, err := parsed.GetPageLayout(sheet)
		require.NoError(t, err)
		require.NotNil(t, layout.Orientation)
		require.Equal(t, "landscape", *layout.Orientation)
		require.NotNil(t, layout.FitToWidth)
		require.Equal(t, 1, *layout.FitToWidth)
		require.NotNil(t, layout.FitToHeight)
		require.Equal(t, 0, *layout.FitToHeight)
		footer, err := parsed.GetHeaderFooter(sheet)
		require.NoError(t, err)
		require.Contains(t, footer.OddFooter, sheet)
		require.Contains(t, footer.OddFooter, "Halaman &P")
	}

	// Januari: nomor 1099 lebih dulu, baris tanpa nomor di bawah urut tanggal_surat.
	janA4, _ := parsed.GetCellValue("Januari", "A4")
	require.Equal(t, "15/01/2026", janA4)
	janB4, _ := parsed.GetCellValue("Januari", "B4")
	require.Equal(t, "1099", janB4)
	janC4, _ := parsed.GetCellValue("Januari", "C4")
	require.Equal(t, "Rapat Januari", janC4)
	janG4, _ := parsed.GetCellValue("Januari", "G4")
	require.Equal(t, "Pengaju Januari", janG4)
	janC5, _ := parsed.GetCellValue("Januari", "C5")
	require.Equal(t, "Tanpa Nomor A", janC5)
	janB5, _ := parsed.GetCellValue("Januari", "B5")
	require.Empty(t, janB5)
	janC6, _ := parsed.GetCellValue("Januari", "C6")
	require.Equal(t, "Tanpa Nomor B", janC6)

	// Februari melanjutkan 1100 (tidak reset per bulan).
	febB4, _ := parsed.GetCellValue("Februari", "B4")
	require.Equal(t, "1100", febB4)
	febF4, _ := parsed.GetCellValue("Februari", "F4")
	require.Equal(t, "1. Peserta Satu\n2. Peserta Dua", febF4)
	febG4, _ := parsed.GetCellValue("Februari", "G4")
	require.Equal(t, "Penanggung Jawab", febG4)

	// SPT dibuat 30/09, berangkat 02/10 tetap di sheet September.
	sepC4, _ := parsed.GetCellValue("September", "C4")
	require.Equal(t, "Berangkat Oktober", sepC4)
	sepB4, _ := parsed.GetCellValue("September", "B4")
	require.Equal(t, "1101", sepB4)
	oktC4, _ := parsed.GetCellValue("Oktober", "C4")
	require.Empty(t, oktC4)

	// Nomor SPT harus angka (bukan teks) dan format angka "0000".
	rawB4, _ := parsed.GetCellValue("Januari", "B4", excelize.Options{RawCellValue: true})
	require.Equal(t, "1099", rawB4)
	styleID, err := parsed.GetCellStyle("Januari", "B4")
	require.NoError(t, err)
	style, err := parsed.GetStyle(styleID)
	require.NoError(t, err)
	require.NotNil(t, style)
	require.NotNil(t, style.CustomNumFmt)
	require.Equal(t, "0000", *style.CustomNumFmt)

	// Tanggal memakai format dd/mm/yyyy.
	dateStyleID, err := parsed.GetCellStyle("Januari", "A4")
	require.NoError(t, err)
	dateStyle, err := parsed.GetStyle(dateStyleID)
	require.NoError(t, err)
	require.NotNil(t, dateStyle)
	require.NotNil(t, dateStyle.CustomNumFmt)
	require.Equal(t, "dd/mm/yyyy", *dateStyle.CustomNumFmt)
	require.NotNil(t, dateStyle.Alignment)
	require.Equal(t, "center", dateStyle.Alignment.Horizontal)
	require.Equal(t, "center", dateStyle.Alignment.Vertical)

	textStyleID, err := parsed.GetCellStyle("Januari", "C4")
	require.NoError(t, err)
	textStyle, err := parsed.GetStyle(textStyleID)
	require.NoError(t, err)
	require.NotNil(t, textStyle)
	require.NotNil(t, textStyle.Alignment)
	require.Empty(t, textStyle.Alignment.Horizontal)
	require.Equal(t, "center", textStyle.Alignment.Vertical)
	require.True(t, textStyle.Alignment.WrapText)

	// Header gelap teks putih.
	headerStyleID, _ := parsed.GetCellStyle("Januari", "A3")
	headerStyle, err := parsed.GetStyle(headerStyleID)
	require.NoError(t, err)
	require.NotNil(t, headerStyle)
	require.NotNil(t, headerStyle.Font)
	require.NotNil(t, headerStyle.Font.Color)
	require.Equal(t, "FFFFFF", headerStyle.Font.Color)
	require.True(t, headerStyle.Font.Bold)

	// Footer print title rows 1:3 tercatat.
	defined := parsed.GetDefinedName()
	foundTitle := false
	for _, item := range defined {
		if strings.Contains(item.Name, "Print_Titles") && strings.Contains(item.RefersTo, "$1:$3") {
			foundTitle = true
		}
	}
	require.True(t, foundTitle, "print title rows 1:3 harus diatur: %#v", defined)
}

func TestBuildSuratTugasExportFile_SanitasiFormula(t *testing.T) {
	rows := []dto.SuratTugasExportRow{
		{
			ID:           1,
			NomorUrut:    intPtr(1),
			TanggalSurat: time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC),
			Perihal:      "=1+1",
			TujuanDaerah: "+cmd|' /C calc'!A0",
			TanggalMulai: time.Date(2026, 1, 11, 0, 0, 0, 0, time.UTC),
			Peserta:      []string{"-2+3"},
			PengajuNama:  "@SUM(A1:A2)",
		},
	}
	f, err := BuildSuratTugasExportFile(rows)
	require.NoError(t, err)
	buf, err := f.WriteToBuffer()
	require.NoError(t, err)
	_ = f.Close()
	parsed, err := excelize.OpenReader(bytes.NewReader(buf.Bytes()))
	require.NoError(t, err)
	defer parsed.Close()

	perihal, err := parsed.GetCellValue("Januari", "C4")
	require.NoError(t, err)
	require.Equal(t, "'=1+1", perihal)
	tujuan, err := parsed.GetCellValue("Januari", "D4")
	require.NoError(t, err)
	require.Equal(t, "'+cmd|' /C calc'!A0", tujuan)
	peserta, err := parsed.GetCellValue("Januari", "F4")
	require.NoError(t, err)
	require.Equal(t, "'-2+3", peserta)
	pengaju, err := parsed.GetCellValue("Januari", "G4")
	require.NoError(t, err)
	require.Equal(t, "'@SUM(A1:A2)", pengaju)
}

func TestBuildSuratTugasExportFile_BatalTetapAngkaFormat0000(t *testing.T) {
	rows := []dto.SuratTugasExportRow{
		{ID: 1, Status: "terbit", NomorUrut: intPtr(1), TanggalSurat: time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC), Perihal: "Normal", TujuanDaerah: "A", TanggalMulai: time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC), Peserta: []string{"A"}},
		{ID: 2, Status: "terbit", NomorUrut: intPtr(2), TanggalSurat: time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC), Perihal: "Zebra", TujuanDaerah: "B", TanggalMulai: time.Date(2026, 1, 7, 0, 0, 0, 0, time.UTC), Peserta: []string{"B"}},
		{ID: 3, Status: "batal", NomorUrut: intPtr(3), TanggalSurat: time.Date(2026, 1, 7, 0, 0, 0, 0, time.UTC), Perihal: "Batal", TujuanDaerah: "C", TanggalMulai: time.Date(2026, 1, 8, 0, 0, 0, 0, time.UTC), Peserta: []string{"C"}, PengajuNama: "Pengaju Batal"},
	}
	f, err := BuildSuratTugasExportFile(rows)
	require.NoError(t, err)
	buf, err := f.WriteToBuffer()
	require.NoError(t, err)
	_ = f.Close()
	parsed, err := excelize.OpenReader(bytes.NewReader(buf.Bytes()))
	require.NoError(t, err)
	defer parsed.Close()

	for i, cell := range []string{"B4", "B5", "B6"} {
		raw, err := parsed.GetCellValue("Januari", cell, excelize.Options{RawCellValue: true})
		require.NoError(t, err)
		require.Equal(t, strconv.Itoa(i+1), raw, "sel %s harus angka", cell)
		styleID, err := parsed.GetCellStyle("Januari", cell)
		require.NoError(t, err)
		style, err := parsed.GetStyle(styleID)
		require.NoError(t, err)
		require.NotNil(t, style.CustomNumFmt)
		require.Equal(t, "0000", *style.CustomNumFmt, "sel %s", cell)
	}
	ket, err := parsed.GetCellValue("Januari", "G6")
	require.NoError(t, err)
	require.Equal(t, "[BATAL] Pengaju Batal", ket)
	styleID, err := parsed.GetCellStyle("Januari", "B6")
	require.NoError(t, err)
	style, err := parsed.GetStyle(styleID)
	require.NoError(t, err)
	require.NotNil(t, style.Font)
	require.True(t, style.Font.Italic)
	require.Equal(t, "808080", style.Font.Color)
}

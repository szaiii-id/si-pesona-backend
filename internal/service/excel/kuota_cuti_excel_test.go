package excel

import (
	"bytes"
	"testing"
	"time"

	"si-pesona-backend/internal/dto"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

// ==========================================
// HELPER — Buat file Excel dengan sheet "Kuota Cuti"
// ==========================================
func createKuotaCutiExcel(t *testing.T, header []string, data [][]any) []byte {
	t.Helper()

	f := excelize.NewFile()
	defer f.Close()

	// Set sheet name
	defaultSheet := f.GetSheetName(0)
	require.NoError(t, f.SetSheetName(defaultSheet, SheetKuotaCuti))

	// Tulis header
	for colIdx, h := range header {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 1)
		require.NoError(t, f.SetCellValue(SheetKuotaCuti, cell, h))
	}

	// Tulis data
	for rowIdx, row := range data {
		excelRow := rowIdx + DataStartRow
		for colIdx, val := range row {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, excelRow)
			require.NoError(t, f.SetCellValue(SheetKuotaCuti, cell, val))
		}
	}

	var buf bytes.Buffer
	require.NoError(t, f.Write(&buf))
	return buf.Bytes()
}

// buildHeader — header dinamis sesuai tahun
func buildHeader() []string {
	return BuildHeaderKuotaCuti(time.Now().Year())
}

// ==========================================
// 1. HELPER — parseExcelInt
// ==========================================
func TestParseExcelInt(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{"Kosong", "", 0},
		{"Spasi", "   ", 0},
		{"Integer", "12", 12},
		{"Float", "12.0", 12},
		{"Float desimal", "12.7", 12},
		{"Negatif", "-5", -5},
		{"Huruf", "abc", 0},
		{"Simbol", "@#$", 0},
		{"Spasi + integer", "  12  ", 12},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, parseExcelInt(tc.input))
		})
	}
}

// ==========================================
// 2. HELPER — parseExcelIntOrDefault
// ==========================================
func TestParseExcelIntOrDefault(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		def      int
		expected int
	}{
		{"Kosong → default", "", 12, 12},
		{"Spasi → default", "   ", 12, 12},
		{"Integer", "8", 12, 8},
		{"Float", "8.0", 12, 8},
		{"Nol", "0", 12, 0},
		{"Huruf → default", "abc", 12, 12},
		{"Simbol → default", "@#", 12, 12},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, parseExcelIntOrDefault(tc.input, tc.def))
		})
	}
}

// ==========================================
// 3. HELPER — parseKuotaOrDefault
// ==========================================
func TestParseKuotaOrDefault(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{"Kosong → 12", "", 12},
		{"Spasi → 12", "   ", 12},
		{"Nol → 12", "0", 12},
		{"Float nol → 12", "0.0", 12},
		{"Integer 8", "8", 8},
		{"Integer 12", "12", 12},
		{"Integer 24", "24", 24},
		{"Float 15.5", "15.5", 15},
		{"Huruf → 12", "abc", 12},
		{"Simbol → 12", "@#", 12},
		{"Spasi + angka", "  15  ", 15},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, parseKuotaOrDefault(tc.input))
		})
	}
}

// ==========================================
// 4. HELPER — parseExcelIntPtr
// ==========================================
func TestParseExcelIntPtr(t *testing.T) {
	t.Run("Kosong → nil", func(t *testing.T) {
		assert.Nil(t, parseExcelIntPtr(""))
	})

	t.Run("Spasi → nil", func(t *testing.T) {
		assert.Nil(t, parseExcelIntPtr("   "))
	})

	t.Run("Integer → pointer", func(t *testing.T) {
		result := parseExcelIntPtr("5")
		require.NotNil(t, result)
		assert.Equal(t, 5, *result)
	})

	t.Run("Nol → pointer ke 0 (BUKAN nil)", func(t *testing.T) {
		result := parseExcelIntPtr("0")
		require.NotNil(t, result)
		assert.Equal(t, 0, *result)
	})

	t.Run("Float → pointer", func(t *testing.T) {
		result := parseExcelIntPtr("8.0")
		require.NotNil(t, result)
		assert.Equal(t, 8, *result)
	})

	t.Run("Huruf → nil", func(t *testing.T) {
		assert.Nil(t, parseExcelIntPtr("abc"))
	})

	t.Run("Negatif → pointer", func(t *testing.T) {
		result := parseExcelIntPtr("-5")
		require.NotNil(t, result)
		assert.Equal(t, -5, *result)
	})
}

// ==========================================
// 5. PARSE IMPORT FILE
// ==========================================
func TestParseKuotaCutiImportFile_HappyPath(t *testing.T) {
	excelData := createKuotaCutiExcel(t, buildHeader(), [][]any{
		{"199001012020011001", "Budi", 12, 5, 12, 8, 12, 0},
		{"199001012020011002", "Ani", 12, 0, 12, 0, 12, 0},
	})

	result, err := ParseKuotaCutiImportFile(bytes.NewReader(excelData))

	require.NoError(t, err)
	require.Len(t, result, 2)

	// Baris 1
	assert.Equal(t, 2, result[0].RowNumber)
	assert.Equal(t, "199001012020011001", result[0].NIP)
	assert.Equal(t, "Budi", result[0].Nama)
	assert.Equal(t, 12, result[0].KuotaN2)
	require.NotNil(t, result[0].TerpakaiN2)
	assert.Equal(t, 5, *result[0].TerpakaiN2)
	assert.Equal(t, 12, result[0].KuotaN1)
	require.NotNil(t, result[0].TerpakaiN1)
	assert.Equal(t, 8, *result[0].TerpakaiN1)
	assert.Equal(t, 12, result[0].KuotaN)
	require.NotNil(t, result[0].TerpakaiN)
	assert.Equal(t, 0, *result[0].TerpakaiN)

	// Baris 2
	assert.Equal(t, 3, result[1].RowNumber)
	assert.Equal(t, "199001012020011002", result[1].NIP)
	assert.Equal(t, "Ani", result[1].Nama)
}

func TestParseKuotaCutiImportFile_KuotaKosong(t *testing.T) {
	excelData := createKuotaCutiExcel(t, buildHeader(), [][]any{
		{"199001012020011001", "Budi", "", "", "", "", "", ""},
	})

	result, err := ParseKuotaCutiImportFile(bytes.NewReader(excelData))

	require.NoError(t, err)
	require.Len(t, result, 1)

	// Kuota kosong → default 12
	assert.Equal(t, 12, result[0].KuotaN2)
	assert.Equal(t, 12, result[0].KuotaN1)
	assert.Equal(t, 12, result[0].KuotaN)

	// Terpakai kosong → nil
	assert.Nil(t, result[0].TerpakaiN2)
	assert.Nil(t, result[0].TerpakaiN1)
	assert.Nil(t, result[0].TerpakaiN)
}

func TestParseKuotaCutiImportFile_KuotaNol(t *testing.T) {
	excelData := createKuotaCutiExcel(t, buildHeader(), [][]any{
		{"199001012020011001", "Budi", 0, 0, 0, 0, 0, 0},
	})

	result, err := ParseKuotaCutiImportFile(bytes.NewReader(excelData))

	require.NoError(t, err)
	require.Len(t, result, 1)

	// Kuota 0 → default 12
	assert.Equal(t, 12, result[0].KuotaN2)
	assert.Equal(t, 12, result[0].KuotaN1)
	assert.Equal(t, 12, result[0].KuotaN)

	// Terpakai 0 → pointer ke 0 (BUKAN nil)
	require.NotNil(t, result[0].TerpakaiN2)
	assert.Equal(t, 0, *result[0].TerpakaiN2)
}

func TestParseKuotaCutiImportFile_TerpakaiNol(t *testing.T) {
	excelData := createKuotaCutiExcel(t, buildHeader(), [][]any{
		{"199001012020011001", "Budi", 12, 0, 12, 0, 12, 0},
	})

	result, err := ParseKuotaCutiImportFile(bytes.NewReader(excelData))

	require.NoError(t, err)
	require.Len(t, result, 1)

	// Terpakai 0 → pointer ke 0 (BUKAN nil)
	require.NotNil(t, result[0].TerpakaiN2)
	assert.Equal(t, 0, *result[0].TerpakaiN2)
}

func TestParseKuotaCutiImportFile_SkipEmptyRow(t *testing.T) {
	excelData := createKuotaCutiExcel(t, buildHeader(), [][]any{
		{"199001012020011001", "Budi", 12, 5, 12, 8, 12, 0},
		{}, // baris kosong
		{"199001012020011002", "Ani", 12, 0, 12, 0, 12, 0},
	})

	result, err := ParseKuotaCutiImportFile(bytes.NewReader(excelData))

	require.NoError(t, err)
	require.Len(t, result, 2, "baris kosong harus di-skip")

	assert.Equal(t, "199001012020011001", result[0].NIP)
	assert.Equal(t, "199001012020011002", result[1].NIP)
}

func TestParseKuotaCutiImportFile_OnlyHeader(t *testing.T) {
	excelData := createKuotaCutiExcel(t, buildHeader(), [][]any{})

	result, err := ParseKuotaCutiImportFile(bytes.NewReader(excelData))

	require.NoError(t, err)
	assert.Empty(t, result)
}

func TestParseKuotaCutiImportFile_InvalidFile(t *testing.T) {
	invalidData := []byte("bukan file excel")

	result, err := ParseKuotaCutiImportFile(bytes.NewReader(invalidData))

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestParseKuotaCutiImportFile_FallbackFirstSheet(t *testing.T) {
	// Bikin Excel dengan sheet name BEDA (bukan "Kuota Cuti")
	f := excelize.NewFile()
	defer f.Close()

	defaultSheet := f.GetSheetName(0)
	require.NoError(t, f.SetSheetName(defaultSheet, "Sheet Lain"))

	// Tulis header
	for colIdx, h := range buildHeader() {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 1)
		require.NoError(t, f.SetCellValue("Sheet Lain", cell, h))
	}

	// Tulis data
	data := []any{"199001012020011001", "Budi", 12, 5, 12, 8, 12, 0}
	for colIdx, val := range data {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 2)
		require.NoError(t, f.SetCellValue("Sheet Lain", cell, val))
	}

	var buf bytes.Buffer
	require.NoError(t, f.Write(&buf))

	// Parse — harus fallback ke sheet pertama
	result, err := ParseKuotaCutiImportFile(bytes.NewReader(buf.Bytes()))

	require.NoError(t, err)
	require.Len(t, result, 1)
	assert.Equal(t, "199001012020011001", result[0].NIP)
}

// ==========================================
// 6. BUILD EXPORT FILE
// ==========================================
func TestBuildKuotaCutiExportFile_HappyPath(t *testing.T) {
	rows := []dto.KuotaCutiExportRow{
		{
			NIP: "199001012020011001", Nama: "Budi",
			KuotaN2: 12, TerpakaiN2: 5,
			KuotaN1: 12, TerpakaiN1: 8,
			KuotaN: 12, TerpakaiN: 0,
		},
		{
			NIP: "199001012020011002", Nama: "Ani",
			KuotaN2: 12, TerpakaiN2: 0,
			KuotaN1: 12, TerpakaiN1: 0,
			KuotaN: 12, TerpakaiN: 0,
		},
	}
	ref := dto.KuotaCutiReferensiData{
		NIPs:  []string{"199001012020011001", "199001012020011002"},
		Namas: []string{"Budi", "Ani"},
	}

	f, err := BuildKuotaCutiExportFile(rows, ref)
	require.NoError(t, err)
	require.NotNil(t, f)
	defer f.Close()

	// Cek 2 sheet
	sheets := f.GetSheetList()
	assert.Contains(t, sheets, SheetKuotaCuti)
	assert.Contains(t, sheets, SheetReferensiKuota)
}

func TestBuildKuotaCutiExportFile_Header(t *testing.T) {
	rows := []dto.KuotaCutiExportRow{}
	ref := dto.KuotaCutiReferensiData{}

	f, err := BuildKuotaCutiExportFile(rows, ref)
	require.NoError(t, err)
	defer f.Close()

	// Cek header 8 kolom
	headerRow, err := f.GetRows(SheetKuotaCuti)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(headerRow), 1)

	expected := BuildHeaderKuotaCuti(time.Now().Year())
	assert.Equal(t, expected, headerRow[0])
}

func TestBuildKuotaCutiExportFile_Data(t *testing.T) {
	rows := []dto.KuotaCutiExportRow{
		{
			NIP: "199001012020011001", Nama: "Budi",
			KuotaN2: 12, TerpakaiN2: 5,
			KuotaN1: 12, TerpakaiN1: 8,
			KuotaN: 12, TerpakaiN: 0,
		},
	}
	ref := dto.KuotaCutiReferensiData{}

	f, err := BuildKuotaCutiExportFile(rows, ref)
	require.NoError(t, err)
	defer f.Close()

	dataRows, err := f.GetRows(SheetKuotaCuti)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(dataRows), 2)

	// Baris 2 = data
	assert.Equal(t, "199001012020011001", dataRows[1][0])
	assert.Equal(t, "Budi", dataRows[1][1])
	assert.Equal(t, "12", dataRows[1][2])
	assert.Equal(t, "5", dataRows[1][3])
	assert.Equal(t, "12", dataRows[1][4])
	assert.Equal(t, "8", dataRows[1][5])
	assert.Equal(t, "12", dataRows[1][6])
	assert.Equal(t, "0", dataRows[1][7])
}

func TestBuildKuotaCutiExportFile_EmptyRows(t *testing.T) {
	rows := []dto.KuotaCutiExportRow{}
	ref := dto.KuotaCutiReferensiData{}

	f, err := BuildKuotaCutiExportFile(rows, ref)
	require.NoError(t, err)
	defer f.Close()

	dataRows, _ := f.GetRows(SheetKuotaCuti)
	assert.Len(t, dataRows, 1, "hanya header")
}

func TestBuildKuotaCutiExportFile_Referensi(t *testing.T) {
	rows := []dto.KuotaCutiExportRow{}
	ref := dto.KuotaCutiReferensiData{
		NIPs:  []string{"199001012020011001", "199001012020011002"},
		Namas: []string{"Budi", "Ani"},
	}

	f, err := BuildKuotaCutiExportFile(rows, ref)
	require.NoError(t, err)
	defer f.Close()

	refRows, _ := f.GetRows(SheetReferensiKuota)
	require.GreaterOrEqual(t, len(refRows), 3)

	// Header
	assert.Equal(t, "nip", refRows[0][0])
	assert.Equal(t, "nama", refRows[0][1])

	// Data
	assert.Equal(t, "199001012020011001", refRows[1][0])
	assert.Equal(t, "Budi", refRows[1][1])
	assert.Equal(t, "199001012020011002", refRows[2][0])
	assert.Equal(t, "Ani", refRows[2][1])
}

// ==========================================
// 7. BUILD TEMPLATE FILE
// ==========================================
func TestBuildKuotaCutiTemplateFile_HappyPath(t *testing.T) {
	ref := dto.KuotaCutiReferensiData{
		NIPs:  []string{"199001012020011001", "199001012020011002"},
		Namas: []string{"Budi", "Ani"},
	}

	f, err := BuildKuotaCutiTemplateFile(ref)
	require.NoError(t, err)
	require.NotNil(t, f)
	defer f.Close()

	sheets := f.GetSheetList()
	assert.Contains(t, sheets, SheetKuotaCuti)
	assert.Contains(t, sheets, SheetReferensiKuota)
}

func TestBuildKuotaCutiTemplateFile_Header(t *testing.T) {
	ref := dto.KuotaCutiReferensiData{}

	f, err := BuildKuotaCutiTemplateFile(ref)
	require.NoError(t, err)
	defer f.Close()

	headerRow, _ := f.GetRows(SheetKuotaCuti)
	require.GreaterOrEqual(t, len(headerRow), 1)

	expected := BuildHeaderKuotaCuti(time.Now().Year())
	assert.Equal(t, expected, headerRow[0])
}

func TestBuildKuotaCutiTemplateFile_NIPNamaTerisi(t *testing.T) {
	ref := dto.KuotaCutiReferensiData{
		NIPs:  []string{"199001012020011001", "199001012020011002"},
		Namas: []string{"Budi", "Ani"},
	}

	f, err := BuildKuotaCutiTemplateFile(ref)
	require.NoError(t, err)
	defer f.Close()

	rows, _ := f.GetRows(SheetKuotaCuti)
	require.GreaterOrEqual(t, len(rows), 3)

	// Baris 2: NIP & Nama terisi
	assert.Equal(t, "199001012020011001", rows[1][0])
	assert.Equal(t, "Budi", rows[1][1])

	// Baris 3: NIP & Nama terisi
	assert.Equal(t, "199001012020011002", rows[2][0])
	assert.Equal(t, "Ani", rows[2][1])
}

func TestBuildKuotaCutiTemplateFile_KuotaTerpakaiKosong(t *testing.T) {
	ref := dto.KuotaCutiReferensiData{
		NIPs:  []string{"199001012020011001"},
		Namas: []string{"Budi"},
	}

	f, err := BuildKuotaCutiTemplateFile(ref)
	require.NoError(t, err)
	defer f.Close()

	rows, _ := f.GetRows(SheetKuotaCuti)
	require.GreaterOrEqual(t, len(rows), 2)

	// Baris 2: kolom C..H harus KOSONG
	dataRow := rows[1]
	assert.Equal(t, "199001012020011001", dataRow[0])
	assert.Equal(t, "Budi", dataRow[1])

	// Kolom C..H kosong — cek index 2..7
	for i := 2; i <= 7; i++ {
		if i < len(dataRow) {
			assert.Equal(t, "", dataRow[i], "kolom %d harus kosong", i)
		}
	}
}

func TestBuildKuotaCutiTemplateFile_EmptyReferensi(t *testing.T) {
	ref := dto.KuotaCutiReferensiData{}

	f, err := BuildKuotaCutiTemplateFile(ref)
	require.NoError(t, err)
	defer f.Close()

	// Harus tetap OK — hanya header, tidak ada data
	rows, _ := f.GetRows(SheetKuotaCuti)
	assert.Len(t, rows, 1, "hanya header")
}

func TestBuildKuotaCutiTemplateFile_Referensi(t *testing.T) {
	ref := dto.KuotaCutiReferensiData{
		NIPs:  []string{"199001012020011001"},
		Namas: []string{"Budi"},
	}

	f, err := BuildKuotaCutiTemplateFile(ref)
	require.NoError(t, err)
	defer f.Close()

	refRows, _ := f.GetRows(SheetReferensiKuota)
	require.GreaterOrEqual(t, len(refRows), 2)

	assert.Equal(t, "nip", refRows[0][0])
	assert.Equal(t, "nama", refRows[0][1])
	assert.Equal(t, "199001012020011001", refRows[1][0])
	assert.Equal(t, "Budi", refRows[1][1])
}

// ==========================================
// 8. ROUND-TRIP — Build → Parse
// ==========================================
func TestBuildKuotaCutiExportFile_RoundTrip(t *testing.T) {
	rows := []dto.KuotaCutiExportRow{
		{
			NIP: "199001012020011001", Nama: "Budi",
			KuotaN2: 12, TerpakaiN2: 5,
			KuotaN1: 12, TerpakaiN1: 8,
			KuotaN: 12, TerpakaiN: 3,
		},
	}
	ref := dto.KuotaCutiReferensiData{
		NIPs:  []string{"199001012020011001"},
		Namas: []string{"Budi"},
	}

	f, err := BuildKuotaCutiExportFile(rows, ref)
	require.NoError(t, err)

	// Write ke buffer
	var buf bytes.Buffer
	require.NoError(t, f.Write(&buf))
	f.Close()

	// Parse balik
	parsed, err := ParseKuotaCutiImportFile(bytes.NewReader(buf.Bytes()))
	require.NoError(t, err)
	require.Len(t, parsed, 1)

	// Bandingkan
	r := parsed[0]
	assert.Equal(t, "199001012020011001", r.NIP)
	assert.Equal(t, "Budi", r.Nama)
	assert.Equal(t, 12, r.KuotaN2)
	require.NotNil(t, r.TerpakaiN2)
	assert.Equal(t, 5, *r.TerpakaiN2)
	assert.Equal(t, 12, r.KuotaN1)
	require.NotNil(t, r.TerpakaiN1)
	assert.Equal(t, 8, *r.TerpakaiN1)
	assert.Equal(t, 12, r.KuotaN)
	require.NotNil(t, r.TerpakaiN)
	assert.Equal(t, 3, *r.TerpakaiN)
}

func TestBuildKuotaCutiTemplateFile_RoundTrip(t *testing.T) {
	ref := dto.KuotaCutiReferensiData{
		NIPs:  []string{"199001012020011001", "199001012020011002"},
		Namas: []string{"Budi", "Ani"},
	}

	f, err := BuildKuotaCutiTemplateFile(ref)
	require.NoError(t, err)

	var buf bytes.Buffer
	require.NoError(t, f.Write(&buf))
	f.Close()

	// Parse balik
	parsed, err := ParseKuotaCutiImportFile(bytes.NewReader(buf.Bytes()))
	require.NoError(t, err)
	require.Len(t, parsed, 2)

	// Kuota & terpakai harus default (12 & nil)
	assert.Equal(t, 12, parsed[0].KuotaN2)
	assert.Nil(t, parsed[0].TerpakaiN2)
	assert.Equal(t, 12, parsed[0].KuotaN1)
	assert.Nil(t, parsed[0].TerpakaiN1)
	assert.Equal(t, 12, parsed[0].KuotaN)
	assert.Nil(t, parsed[0].TerpakaiN)

	assert.Equal(t, "199001012020011001", parsed[0].NIP)
	assert.Equal(t, "199001012020011002", parsed[1].NIP)
}

// ==========================================
// 9. KONSISTENSI HEADER — BuildHeader vs Parse
// ==========================================
func TestBuildHeaderKuotaCuti_Length(t *testing.T) {
	header := BuildHeaderKuotaCuti(2026)
	assert.Len(t, header, 8, "harus 8 kolom")
}

func TestBuildHeaderKuotaCuti_Order(t *testing.T) {
	header := BuildHeaderKuotaCuti(2026)
	expected := []string{
		"nip", "nama",
		"kuota_2024", "terpakai_2024",
		"kuota_2025", "terpakai_2025",
		"kuota_2026", "terpakai_2026",
	}
	assert.Equal(t, expected, header)
}

func TestBuildHeaderKuotaCuti_TahunDinamis(t *testing.T) {
	header := BuildHeaderKuotaCuti(2030)
	expected := []string{
		"nip", "nama",
		"kuota_2028", "terpakai_2028",
		"kuota_2029", "terpakai_2029",
		"kuota_2030", "terpakai_2030",
	}
	assert.Equal(t, expected, header)
}

func TestBuildHeaderKuotaCuti_NoDuplicate(t *testing.T) {
	header := BuildHeaderKuotaCuti(2026)
	seen := make(map[string]bool)
	for _, h := range header {
		assert.False(t, seen[h], "header duplikat: %s", h)
		seen[h] = true
	}
}

func TestBuildHeaderKuotaCuti_MatchesParserIndex(t *testing.T) {
	// Verifikasi index parser vs header
	header := BuildHeaderKuotaCuti(2026)

	assert.Equal(t, "nip", header[0])
	assert.Equal(t, "nama", header[1])
	assert.Equal(t, "kuota_2024", header[2])    // KuotaN2
	assert.Equal(t, "terpakai_2024", header[3]) // TerpakaiN2
	assert.Equal(t, "kuota_2025", header[4])    // KuotaN1
	assert.Equal(t, "terpakai_2025", header[5]) // TerpakaiN1
	assert.Equal(t, "kuota_2026", header[6])    // KuotaN
	assert.Equal(t, "terpakai_2026", header[7]) // TerpakaiN
}

// ==========================================
// 10. SNAPSHOT — Header Referensi
// ==========================================
func TestHeaderReferensiKuota_Snapshot(t *testing.T) {
	assert.Equal(t, []string{"nip", "nama"}, HeaderReferensiKuota)
}

func TestHeaderReferensiKuota_Length(t *testing.T) {
	assert.Len(t, HeaderReferensiKuota, 2)
}

// ==========================================
// 11. KONSTANTA
// ==========================================
func TestConstants_SheetNamesKuota(t *testing.T) {
	assert.Equal(t, "Kuota Cuti", SheetKuotaCuti)
	assert.Equal(t, "Referensi", SheetReferensiKuota)
}

func TestConstants_DefaultKuota(t *testing.T) {
	assert.Equal(t, 12, DefaultKuotaAwalTahunan)
}

func TestConstants_FileNamesKuota(t *testing.T) {
	assert.Equal(t, "kuota-cuti-export", ContohNamaFileExportKuota)
	assert.Equal(t, "kuota-cuti-template", ContohNamaFileTemplateKuota)
}

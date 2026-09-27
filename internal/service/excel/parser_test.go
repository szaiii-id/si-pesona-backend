package excel

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

// ==========================================
// HELPER — bikin Excel di memory
// ==========================================
func buildExcelWithSheetName(t *testing.T, sheetName string, rows [][]string) *bytes.Buffer {
	f := excelize.NewFile()
	defaultSheet := f.GetSheetName(0)

	if sheetName != "" && sheetName != defaultSheet {
		require.NoError(t, f.SetSheetName(defaultSheet, sheetName))
		sheetName = sheetName
	} else {
		sheetName = defaultSheet
	}

	for rowIdx, row := range rows {
		for colIdx, val := range row {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx+1)
			require.NoError(t, f.SetCellValue(sheetName, cell, val))
		}
	}

	buf, err := f.WriteToBuffer()
	require.NoError(t, err)
	require.NoError(t, f.Close())
	return buf
}

// Header standar 14 kolom
var headerExcel = []string{
	"nip", "nama", "gelar_depan", "gelar_belakang", "nama_panggilan",
	"status_pegawai", "pendidikan_akhir", "golongan",
	"tmt_golongan", "nomor_sk_golongan", "jabatan", "satuan_kerja",
	"tmt_jabatan", "nomor_sk_jabatan",
}

// ==========================================
// 1. HAPPY PATH — Sheet bernama "Data Pegawai"
// ==========================================
func TestParseImportFile_SheetNamedDataPegawai(t *testing.T) {
	rows := [][]string{
		headerExcel,
		{
			"199001012020011001", "Budi", "", "", "", "Aktif", "", "III/a",
			"2020-01-15", "", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", "",
		},
	}

	buf := buildExcelWithSheetName(t, SheetDataPegawai, rows)
	result, err := ParseImportFile(buf)

	require.NoError(t, err)
	require.Len(t, result, 1)

	r := result[0]
	assert.Equal(t, 2, r.RowNumber)
	assert.Equal(t, "199001012020011001", r.NIP)
	assert.Equal(t, "Budi", r.Nama)
	assert.Equal(t, "Aktif", r.StatusPegawai)
	assert.Equal(t, "III/a", r.Golongan)
	assert.Equal(t, "2020-01-15", r.TMTGolongan)
	assert.Equal(t, "Kepala Dinas", r.Jabatan)
	assert.Equal(t, "Dinas Pariwisata", r.SatuanKerja)
	assert.Equal(t, "2020-01-15", r.TMTJabatan)
}

// ==========================================
// 2. FALLBACK — Sheet bernama "Sheet1" (bukan "Data Pegawai")
// ==========================================
// Ini test untuk regression bug: GetSheetIndex return -1
// tapi tidak error → fallback ke sheet pertama harus jalan.
func TestParseImportFile_FallbackToFirstSheet(t *testing.T) {
	rows := [][]string{
		headerExcel,
		{
			"199001012020011002", "Ani", "", "", "", "Aktif", "", "III/a",
			"2020-01-15", "", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", "",
		},
	}

	// Sheet name "" → pakai default "Sheet1"
	buf := buildExcelWithSheetName(t, "", rows)
	result, err := ParseImportFile(buf)

	require.NoError(t, err, "fallback ke sheet pertama harus jalan")
	require.Len(t, result, 1)
	assert.Equal(t, "199001012020011002", result[0].NIP)
	assert.Equal(t, "Ani", result[0].Nama)
}

// ==========================================
// 3. HANYA HEADER — tidak ada data
// ==========================================
func TestParseImportFile_OnlyHeader(t *testing.T) {
	rows := [][]string{headerExcel}

	buf := buildExcelWithSheetName(t, SheetDataPegawai, rows)
	result, err := ParseImportFile(buf)

	require.NoError(t, err)
	assert.Empty(t, result)
}

// ==========================================
// 4. FILE KOSONG — tidak ada baris sama sekali
// ==========================================
func TestParseImportFile_EmptyFile(t *testing.T) {
	rows := [][]string{}

	buf := buildExcelWithSheetName(t, SheetDataPegawai, rows)
	result, err := ParseImportFile(buf)

	require.NoError(t, err)
	assert.Empty(t, result)
}

// ==========================================
// 5. MULTIPLE ROWS — 3 baris data
// ==========================================
func TestParseImportFile_MultipleRows(t *testing.T) {
	rows := [][]string{
		headerExcel,
		{"111111111111111111", "Pegawai 1", "", "", "", "Aktif", "", "III/a",
			"2020-01-15", "", "Jabatan 1", "Satker 1", "2020-01-15", ""},
		{"222222222222222222", "Pegawai 2", "", "", "", "Aktif", "", "III/b",
			"2021-01-15", "", "Jabatan 2", "Satker 2", "2021-01-15", ""},
		{"333333333333333333", "Pegawai 3", "", "", "", "Aktif", "", "IV/a",
			"2022-01-15", "", "Jabatan 3", "Satker 3", "2022-01-15", ""},
	}

	buf := buildExcelWithSheetName(t, SheetDataPegawai, rows)
	result, err := ParseImportFile(buf)

	require.NoError(t, err)
	require.Len(t, result, 3)
	assert.Equal(t, "Pegawai 1", result[0].Nama)
	assert.Equal(t, "Pegawai 2", result[1].Nama)
	assert.Equal(t, "Pegawai 3", result[2].Nama)
	assert.Equal(t, 2, result[0].RowNumber)
	assert.Equal(t, 3, result[1].RowNumber)
	assert.Equal(t, 4, result[2].RowNumber)
}

// ==========================================
// 6. SKIP BARIS KOSONG di tengah
// ==========================================
func TestParseImportFile_SkipEmptyRow(t *testing.T) {
	rows := [][]string{
		headerExcel,
		{"111111111111111111", "Pegawai 1", "", "", "", "Aktif", "", "III/a",
			"2020-01-15", "", "Jabatan 1", "Satker 1", "2020-01-15", ""},
		{"", "", "", "", "", "", "", "", "", "", "", "", "", ""}, // baris kosong
		{"333333333333333333", "Pegawai 3", "", "", "", "Aktif", "", "IV/a",
			"2022-01-15", "", "Jabatan 3", "Satker 3", "2022-01-15", ""},
	}

	buf := buildExcelWithSheetName(t, SheetDataPegawai, rows)
	result, err := ParseImportFile(buf)

	require.NoError(t, err)
	require.Len(t, result, 2, "baris kosong harus di-skip")
	assert.Equal(t, "Pegawai 1", result[0].Nama)
	assert.Equal(t, "Pegawai 3", result[1].Nama)
	// RowNumber: baris 2 (Pegawai 1), baris 4 (Pegawai 3)
	assert.Equal(t, 2, result[0].RowNumber)
	assert.Equal(t, 4, result[1].RowNumber)
}

// ==========================================
// 7. TRIM SPASI di cell
// ==========================================
func TestParseImportFile_TrimSpaces(t *testing.T) {
	rows := [][]string{
		headerExcel,
		{"  199001012020011001  ", "  Budi  ", "", "", "", "  Aktif  ", "", "  III/a  ",
			"  2020-01-15  ", "", "  Kepala Dinas  ", "  Dinas Pariwisata  ", "  2020-01-15  ", ""},
	}

	buf := buildExcelWithSheetName(t, SheetDataPegawai, rows)
	result, err := ParseImportFile(buf)

	require.NoError(t, err)
	require.Len(t, result, 1)

	r := result[0]
	assert.Equal(t, "199001012020011001", r.NIP, "NIP harus di-trim")
	assert.Equal(t, "Budi", r.Nama, "Nama harus di-trim")
	assert.Equal(t, "Aktif", r.StatusPegawai, "Status harus di-trim")
	assert.Equal(t, "III/a", r.Golongan, "Golongan harus di-trim")
	assert.Equal(t, "Kepala Dinas", r.Jabatan, "Jabatan harus di-trim")
	assert.Equal(t, "Dinas Pariwisata", r.SatuanKerja, "Satker harus di-trim")
}

// ==========================================
// 8. ROW DENGAN KOLOM KURANG — graceful handling
// ==========================================
func TestParseImportFile_RowWithFewerColumns(t *testing.T) {
	rows := [][]string{
		headerExcel,
		{"199001012020011001", "Budi"}, // cuma 2 kolom
	}

	buf := buildExcelWithSheetName(t, SheetDataPegawai, rows)
	result, err := ParseImportFile(buf)

	require.NoError(t, err)
	require.Len(t, result, 1)

	r := result[0]
	assert.Equal(t, "199001012020011001", r.NIP)
	assert.Equal(t, "Budi", r.Nama)
	// Field lain harus kosong (tidak error)
	assert.Equal(t, "", r.StatusPegawai)
	assert.Equal(t, "", r.Golongan)
	assert.Equal(t, "", r.Jabatan)
	assert.Equal(t, "", r.SatuanKerja)
}

// ==========================================
// 9. GAGAL — bukan file Excel (bukan zip)
// ==========================================
func TestParseImportFile_InvalidFile(t *testing.T) {
	invalid := bytes.NewBufferString("bukan file excel")

	result, err := ParseImportFile(invalid)

	require.Error(t, err, "harus error untuk file bukan Excel")
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "buka file")
}

// ==========================================
// 10. REGRESSION — bug GetSheetIndex v2.11.0
// ==========================================
// Bug: GetSheetIndex return -1 (bukan error) untuk sheet yang tidak ada.
// Sebelum fix, parser gagal dengan "sheet Data Pegawai does not exist".
// Test ini memastikan fallback ke sheet pertama berjalan.
func TestParseImportFile_RegressionGetSheetIndex(t *testing.T) {
	// Bikin Excel dengan sheet bernama "CustomSheet" (bukan "Data Pegawai")
	rows := [][]string{
		headerExcel,
		{"199001012020011001", "Budi", "", "", "", "Aktif", "", "III/a",
			"2020-01-15", "", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", ""},
	}
	buf := buildExcelWithSheetName(t, "CustomSheet", rows)

	result, err := ParseImportFile(buf)

	require.NoError(t, err, "fallback ke sheet pertama harus jalan")
	require.Len(t, result, 1)
	assert.Equal(t, "Budi", result[0].Nama)
}

// ==========================================
// 11. PARSING FIELD OPSIONAL
// ==========================================
func TestParseImportFile_OptionalFields(t *testing.T) {
	rows := [][]string{
		headerExcel,
		{"199001012020011001", "Budi", "Dr.", "M.Kom.", "Bud", "Aktif", "S2", "III/a",
			"2020-01-15", "SK-GOL/2020", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", "SK-JAB/2020"},
	}

	buf := buildExcelWithSheetName(t, SheetDataPegawai, rows)
	result, err := ParseImportFile(buf)

	require.NoError(t, err)
	require.Len(t, result, 1)

	r := result[0]
	assert.Equal(t, "Dr.", r.GelarDepan)
	assert.Equal(t, "M.Kom.", r.GelarBelakang)
	assert.Equal(t, "Bud", r.NamaPanggilan)
	assert.Equal(t, "S2", r.PendidikanAkhir)
	assert.Equal(t, "SK-GOL/2020", r.NomorSKGolongan)
	assert.Equal(t, "SK-JAB/2020", r.NomorSKJabatan)
}

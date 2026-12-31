package excel

import (
	"bytes"
	"testing"

	"si-pesona-backend/internal/dto"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

// ==========================================
// HELPER — baca sheet → [][]string
// ==========================================
func readSheet(t *testing.T, f *excelize.File, sheetName string) [][]string {
	rows, err := f.GetRows(sheetName)
	require.NoError(t, err, "gagal baca sheet %s", sheetName)
	return rows
}

// ==========================================
// 1. BUILD EXPORT FILE
// ==========================================
func TestBuildExportFile_HappyPath(t *testing.T) {
	rows := []dto.PegawaiExportRow{
		{
			NIP: "199001012020011001", Nama: "Budi",
			StatusPegawai: "Aktif", Golongan: "III/a",
			TMTGolongan: "2020-01-15", Jabatan: "Kepala Dinas",
			SatuanKerja: "Dinas Pariwisata", TMTJabatan: "2020-01-15",
		},
		{
			NIP: "199001012020011002", Nama: "Ani",
			StatusPegawai: "Aktif", Golongan: "III/b",
			TMTGolongan: "2021-06-01", Jabatan: "Sekretaris",
			SatuanKerja: "Sekretariat", TMTJabatan: "2021-06-01",
		},
	}
	ref := dto.ReferensiData{
		StatusPegawai:    []string{"Aktif", "Cuti"},
		Golongan:         []string{"III/a", "III/b"},
		GolonganKategori: []string{"PNS", "PNS"},
		Jabatan:          []string{"Kepala Dinas", "Sekretaris"},
		SatuanKerja:      []string{"Dinas Pariwisata", "Sekretariat"},
	}

	f, err := BuildExportFile(rows, ref)
	require.NoError(t, err)
	require.NotNil(t, f)
	defer f.Close()

	// Cek 2 sheet ada
	sheets := f.GetSheetList()
	assert.Contains(t, sheets, SheetDataPegawai)
	assert.Contains(t, sheets, SheetReferensi)
}

func TestBuildExportFile_HeaderDataPegawai(t *testing.T) {
	rows := []dto.PegawaiExportRow{}
	ref := dto.ReferensiData{}

	f, err := BuildExportFile(rows, ref)
	require.NoError(t, err)
	defer f.Close()

	// Baris pertama harus header
	sheetRows := readSheet(t, f, SheetDataPegawai)
	require.GreaterOrEqual(t, len(sheetRows), 1)
	assert.Equal(t, HeaderDataPegawai, sheetRows[0], "header baris 1 harus sesuai konstanta")
}

func TestBuildExportFile_HeaderReferensi(t *testing.T) {
	rows := []dto.PegawaiExportRow{}
	ref := dto.ReferensiData{}

	f, err := BuildExportFile(rows, ref)
	require.NoError(t, err)
	defer f.Close()

	sheetRows := readSheet(t, f, SheetReferensi)
	require.GreaterOrEqual(t, len(sheetRows), 1)
	assert.Equal(t, HeaderReferensi, sheetRows[0], "header referensi baris 1")
}

func TestBuildExportFile_DataRows(t *testing.T) {
	rows := []dto.PegawaiExportRow{
		{
			NIP: "199001012020011001", Nama: "Budi",
			StatusPegawai: "Aktif", Golongan: "III/a",
			TMTGolongan: "2020-01-15", Jabatan: "Kepala Dinas",
			SatuanKerja: "Dinas Pariwisata", TMTJabatan: "2020-01-15",
		},
	}
	ref := dto.ReferensiData{}

	f, err := BuildExportFile(rows, ref)
	require.NoError(t, err)
	defer f.Close()

	sheetRows := readSheet(t, f, SheetDataPegawai)
	require.GreaterOrEqual(t, len(sheetRows), 2, "harus ada header + 1 data")

	// Baris 2 = data
	dataRow := sheetRows[1]
	assert.Equal(t, "199001012020011001", dataRow[0], "kolom 0 = NIP")
	assert.Equal(t, "Budi", dataRow[1], "kolom 1 = Nama")
	assert.Equal(t, "Aktif", dataRow[5], "kolom 5 = Status")
	assert.Equal(t, "III/a", dataRow[7], "kolom 7 = Golongan")
	assert.Equal(t, "Kepala Dinas", dataRow[10], "kolom 10 = Jabatan")
	assert.Equal(t, "Dinas Pariwisata", dataRow[11], "kolom 11 = Satker")
}

func TestBuildExportFile_EmptyRows(t *testing.T) {
	rows := []dto.PegawaiExportRow{}
	ref := dto.ReferensiData{
		StatusPegawai: []string{"Aktif"},
	}

	f, err := BuildExportFile(rows, ref)
	require.NoError(t, err)
	defer f.Close()

	sheetRows := readSheet(t, f, SheetDataPegawai)
	// Hanya header, tidak ada data
	assert.Len(t, sheetRows, 1, "tanpa data, hanya header")
}

func TestBuildExportFile_ReferensiColumns(t *testing.T) {
	rows := []dto.PegawaiExportRow{}
	ref := dto.ReferensiData{
		StatusPegawai:    []string{"Aktif", "Cuti"},
		Golongan:         []string{"III/a"},
		GolonganKategori: []string{"PNS"},
		Jabatan:          []string{"Kepala Dinas"},
		SatuanKerja:      []string{"Dinas Pariwisata"},
	}

	f, err := BuildExportFile(rows, ref)
	require.NoError(t, err)
	defer f.Close()

	sheetRows := readSheet(t, f, SheetReferensi)
	require.GreaterOrEqual(t, len(sheetRows), 2, "header + minimal 1 baris")

	// Baris 2 = data pertama
	// Kolom A=status, B=golongan, C=kategori, D=jabatan, E=satker
	assert.Equal(t, "Aktif", sheetRows[1][0], "A = status")
	assert.Equal(t, "III/a", sheetRows[1][1], "B = golongan")
	assert.Equal(t, "PNS", sheetRows[1][2], "C = kategori")
	assert.Equal(t, "Kepala Dinas", sheetRows[1][3], "D = jabatan")
	assert.Equal(t, "Dinas Pariwisata", sheetRows[1][4], "E = satker")
}

func TestBuildExportFile_ReferensiJumlahBarisSama(t *testing.T) {
	// Semua kolom referensi panjangnya sama
	rows := []dto.PegawaiExportRow{}
	ref := dto.ReferensiData{
		StatusPegawai:    []string{"Aktif", "Cuti", "Pensiun"},
		Golongan:         []string{"III/a", "III/b", "IV/a"},
		GolonganKategori: []string{"PNS", "PNS", "PNS"},
		Jabatan:          []string{"Jabatan1", "Jabatan2", "Jabatan3"},
		SatuanKerja:      []string{"Satker1", "Satker2", "Satker3"},
	}

	f, err := BuildExportFile(rows, ref)
	require.NoError(t, err)
	defer f.Close()

	sheetRows := readSheet(t, f, SheetReferensi)
	// Header (1) + 3 data = 4 baris
	assert.Len(t, sheetRows, 4)
}

func TestBuildExportFile_ReferensiPanjangBerbeda(t *testing.T) {
	// Kolom referensi panjangnya beda — harus tetap OK
	rows := []dto.PegawaiExportRow{}
	ref := dto.ReferensiData{
		StatusPegawai:    []string{"Aktif", "Cuti"},
		Golongan:         []string{"III/a"}, // lebih pendek
		GolonganKategori: []string{"PNS"},
		Jabatan:          []string{"Kepala Dinas", "Sekretaris", "Kabid"}, // lebih panjang
		SatuanKerja:      []string{"Dinas Pariwisata"},
	}

	f, err := BuildExportFile(rows, ref)
	require.NoError(t, err)
	defer f.Close()

	sheetRows := readSheet(t, f, SheetReferensi)
	// 1 header + max(2,1,3,1) = 4 baris
	assert.Len(t, sheetRows, 4)
	// Baris 4 kolom A harus kosong (status cuma 2)
	// Baris 4 kolom D harus "Kabid"
	assert.Equal(t, "Kabid", sheetRows[3][3])
}

// ==========================================
// 2. BUILD TEMPLATE FILE
// ==========================================
func TestBuildTemplateFile_HappyPath(t *testing.T) {
	ref := dto.ReferensiData{
		StatusPegawai:    []string{"Aktif", "Cuti"},
		Golongan:         []string{"III/a", "III/b"},
		GolonganKategori: []string{"PNS", "PNS"},
		Jabatan:          []string{"Kepala Dinas"},
		SatuanKerja:      []string{"Dinas Pariwisata"},
	}

	f, err := BuildTemplateFile(ref)
	require.NoError(t, err)
	require.NotNil(t, f)
	defer f.Close()

	sheets := f.GetSheetList()
	assert.Contains(t, sheets, SheetDataPegawai)
	assert.Contains(t, sheets, SheetReferensi)
}

func TestBuildTemplateFile_Header(t *testing.T) {
	ref := dto.ReferensiData{}

	f, err := BuildTemplateFile(ref)
	require.NoError(t, err)
	defer f.Close()

	// Header di baris 1
	sheetRows := readSheet(t, f, SheetDataPegawai)
	assert.Equal(t, HeaderDataPegawai, sheetRows[0])
}

func TestBuildTemplateFile_ContohRow(t *testing.T) {
	ref := dto.ReferensiData{}

	f, err := BuildTemplateFile(ref)
	require.NoError(t, err)
	defer f.Close()

	sheetRows := readSheet(t, f, SheetDataPegawai)
	require.GreaterOrEqual(t, len(sheetRows), 2, "harus ada header + 1 contoh")

	// Baris 2 = contoh
	contoh := sheetRows[1]
	assert.Equal(t, "199001012020011001", contoh[0], "contoh NIP")
	assert.Equal(t, "Contoh Pegawai", contoh[1], "contoh Nama")
	assert.Equal(t, "Aktif", contoh[5], "contoh Status")
	assert.Equal(t, "III/a", contoh[7], "contoh Golongan")
}

func TestBuildTemplateFile_EmptyReferensi(t *testing.T) {
	ref := dto.ReferensiData{}

	f, err := BuildTemplateFile(ref)
	require.NoError(t, err)
	defer f.Close()

	// Harus tetap OK — tidak error
	sheets := f.GetSheetList()
	assert.Contains(t, sheets, SheetDataPegawai)
	assert.Contains(t, sheets, SheetReferensi)
}

func TestBuildTemplateFile_DataValidationExist(t *testing.T) {
	ref := dto.ReferensiData{
		StatusPegawai:    []string{"Aktif"},
		Golongan:         []string{"III/a"},
		GolonganKategori: []string{"PNS"},
		Jabatan:          []string{"Kepala Dinas"},
		SatuanKerja:      []string{"Dinas Pariwisata"},
	}

	f, err := BuildTemplateFile(ref)
	require.NoError(t, err)
	defer f.Close()

	// Cek Data Validation terpasang
	validations, err := f.GetDataValidations(SheetDataPegawai)
	require.NoError(t, err)
	assert.NotEmpty(t, validations, "harus ada Data Validation di sheet Data Pegawai")

	// Harusnya 4 dropdown: status, golongan, jabatan, satker
	assert.Len(t, validations, 4, "4 dropdown: status, golongan, jabatan, satker")
}

func TestBuildTemplateFile_NoDataValidationJikaReferensiKosong(t *testing.T) {
	ref := dto.ReferensiData{}

	f, err := BuildTemplateFile(ref)
	require.NoError(t, err)
	defer f.Close()

	validations, err := f.GetDataValidations(SheetDataPegawai)
	require.NoError(t, err)
	assert.Empty(t, validations, "tanpa referensi, tidak ada dropdown")
}

// ==========================================
// 3. ROUND-TRIP — Build → Write → OpenReader
// ==========================================
func TestBuildExportFile_RoundTrip(t *testing.T) {
	rows := []dto.PegawaiExportRow{
		{NIP: "199001012020011001", Nama: "Budi", StatusPegawai: "Aktif"},
	}
	ref := dto.ReferensiData{StatusPegawai: []string{"Aktif"}}

	f, err := BuildExportFile(rows, ref)
	require.NoError(t, err)

	// Write ke buffer
	buf, err := f.WriteToBuffer()
	require.NoError(t, err)
	f.Close()

	// Baca balik
	f2, err := excelize.OpenReader(bytes.NewReader(buf.Bytes()))
	require.NoError(t, err, "file yang di-generate harus bisa dibaca balik")
	defer f2.Close()

	sheets := f2.GetSheetList()
	assert.Contains(t, sheets, SheetDataPegawai)
	assert.Contains(t, sheets, SheetReferensi)

	// Cek data
	sheetRows, _ := f2.GetRows(SheetDataPegawai)
	require.GreaterOrEqual(t, len(sheetRows), 2)
	assert.Equal(t, "199001012020011001", sheetRows[1][0])
}

func TestBuildTemplateFile_RoundTrip(t *testing.T) {
	ref := dto.ReferensiData{
		StatusPegawai: []string{"Aktif"},
		Golongan:      []string{"III/a"},
	}

	f, err := BuildTemplateFile(ref)
	require.NoError(t, err)

	buf, err := f.WriteToBuffer()
	require.NoError(t, err)
	f.Close()

	f2, err := excelize.OpenReader(bytes.NewReader(buf.Bytes()))
	require.NoError(t, err, "file template harus bisa dibaca balik")
	defer f2.Close()

	sheets := f2.GetSheetList()
	assert.Contains(t, sheets, SheetDataPegawai)
}

// ==========================================
// 4. PARSER INTEGRATION — Build → Parse
// ==========================================
// Ini test paling penting: file yang di-Build harus bisa di-Parse.
func TestBuildTemplateFile_ParseableByParser(t *testing.T) {
	ref := dto.ReferensiData{
		StatusPegawai:    []string{"Aktif"},
		Golongan:         []string{"III/a"},
		GolonganKategori: []string{"PNS"},
		Jabatan:          []string{"Kepala Dinas"},
		SatuanKerja:      []string{"Dinas Pariwisata"},
	}

	f, err := BuildTemplateFile(ref)
	require.NoError(t, err)

	buf, err := f.WriteToBuffer()
	require.NoError(t, err)
	f.Close()

	// Parse file yang di-generate
	parsed, err := ParseImportFile(bytes.NewReader(buf.Bytes()))
	require.NoError(t, err, "file yang di-Build harus bisa di-Parse")
	require.Len(t, parsed, 1, "1 baris contoh")

	r := parsed[0]
	assert.Equal(t, "199001012020011001", r.NIP)
	assert.Equal(t, "Contoh Pegawai", r.Nama)
	assert.Equal(t, "Aktif", r.StatusPegawai)
	assert.Equal(t, "III/a", r.Golongan)
}

func TestBuildExportFile_ParseableByParser(t *testing.T) {
	rows := []dto.PegawaiExportRow{
		{
			NIP: "199001012020011001", Nama: "Budi",
			StatusPegawai: "Aktif", Golongan: "III/a",
			TMTGolongan: "2020-01-15", Jabatan: "Kepala Dinas",
			SatuanKerja: "Dinas Pariwisata", TMTJabatan: "2020-01-15",
		},
	}
	ref := dto.ReferensiData{
		StatusPegawai: []string{"Aktif"},
		Golongan:      []string{"III/a"},
	}

	f, err := BuildExportFile(rows, ref)
	require.NoError(t, err)

	buf, err := f.WriteToBuffer()
	require.NoError(t, err)
	f.Close()

	parsed, err := ParseImportFile(bytes.NewReader(buf.Bytes()))
	require.NoError(t, err, "file export harus bisa di-Parse")
	require.Len(t, parsed, 1)

	r := parsed[0]
	assert.Equal(t, "199001012020011001", r.NIP)
	assert.Equal(t, "Budi", r.Nama)
	assert.Equal(t, "Kepala Dinas", r.Jabatan)
}

package excel

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// ==========================================
// 1. KONSTANTA — Nilai Harus Stabil
// ==========================================
func TestConstants_SheetNames(t *testing.T) {
	// Kalau ini berubah, semua test & parser yang pakai konstanta ini
	// harus diupdate. Test ini "kunci" nilai.
	assert.Equal(t, "Data Pegawai", SheetDataPegawai)
	assert.Equal(t, "Referensi", SheetReferensi)
}

func TestConstants_DataStartRow(t *testing.T) {
	// DataStartRow = 2 → baris pertama data di baris 2 Excel (baris 1 = header)
	assert.Equal(t, 2, DataStartRow)
}

func TestConstants_DateFormat(t *testing.T) {
	assert.Equal(t, "2006-01-02", DateFormat)
}

func TestConstants_FileNames(t *testing.T) {
	assert.Equal(t, "pegawai-export", ContohNamaFileExport)
	assert.Equal(t, "pegawai-template", ContohNamaFileTemplate)
}

func TestConstants_MaxFileSize(t *testing.T) {
	// 5 MB = 5 * 1024 * 1024 = 5242880
	assert.Equal(t, 5*1024*1024, MaxFileSize)
}

// ==========================================
// 2. HEADER DATA PEGAWAI — 14 Kolom
// ==========================================
func TestHeaderDataPegawai_Length(t *testing.T) {
	// Harus 14 kolom — kalau berubah, parser & builder harus diupdate
	assert.Len(t, HeaderDataPegawai, 14, "HeaderDataPegawai harus 14 kolom")
}

func TestHeaderDataPegawai_Order(t *testing.T) {
	// Urutan sesuai index yang dipakai parser.go:
	// 0=nip, 1=nama, 2=gelar_depan, 3=gelar_belakang, 4=nama_panggilan,
	// 5=status_pegawai, 6=pendidikan_akhir, 7=golongan,
	// 8=tmt_golongan, 9=nomor_sk_golongan, 10=jabatan, 11=satuan_kerja,
	// 12=tmt_jabatan, 13=nomor_sk_jabatan
	expected := []string{
		"nip",
		"nama",
		"gelar_depan",
		"gelar_belakang",
		"nama_panggilan",
		"status_pegawai",
		"pendidikan_akhir",
		"golongan",
		"tmt_golongan",
		"nomor_sk_golongan",
		"jabatan",
		"satuan_kerja",
		"tmt_jabatan",
		"nomor_sk_jabatan",
	}
	assert.Equal(t, expected, HeaderDataPegawai, "urutan header harus sesuai parser")
}

// ==========================================
// 3. HEADER REFERENSI — 5 Kolom
// ==========================================
func TestHeaderReferensi_Length(t *testing.T) {
	assert.Len(t, HeaderReferensi, 5, "HeaderReferensi harus 5 kolom")
}

func TestHeaderReferensi_Order(t *testing.T) {
	// Urutan sesuai builder.go:
	// A=status_pegawai, B=golongan, C=kategori, D=jabatan, E=satuan_kerja
	expected := []string{
		"status_pegawai",
		"golongan",
		"kategori",
		"jabatan",
		"satuan_kerja",
	}
	assert.Equal(t, expected, HeaderReferensi, "urutan header referensi harus sesuai builder")
}

// ==========================================
// 4. KONSISTENSI — Header vs Parser Index
// ==========================================
func TestHeaderDataPegawai_MatchesParserIndex(t *testing.T) {
	// Test ini verifikasi bahwa index di parser.go
	// (getCell(row, 0), getCell(row, 1), dst) sesuai dengan header.
	//
	// Kalau ada yang ubah urutan header tanpa ubah parser → test ini gagal.
	type check struct {
		index  int
		header string
	}
	checks := []check{
		{0, "nip"},
		{1, "nama"},
		{2, "gelar_depan"},
		{3, "gelar_belakang"},
		{4, "nama_panggilan"},
		{5, "status_pegawai"},
		{6, "pendidikan_akhir"},
		{7, "golongan"},
		{8, "tmt_golongan"},
		{9, "nomor_sk_golongan"},
		{10, "jabatan"},
		{11, "satuan_kerja"},
		{12, "tmt_jabatan"},
		{13, "nomor_sk_jabatan"},
	}

	for _, c := range checks {
		assert.Equal(t, c.header, HeaderDataPegawai[c.index],
			"header[%d] harus %q (sesuai parser.go index %d)", c.index, c.header, c.index)
	}
}

// ==========================================
// 5. KONSISTENSI — Header vs Builder Ref Columns
// ==========================================
func TestHeaderReferensi_MatchesBuilderRefColumns(t *testing.T) {
	// builder.go tulis 5 kolom di sheet Referensi:
	//   col 0 (A) = StatusPegawai       → header "status_pegawai"
	//   col 1 (B) = Golongan            → header "golongan"
	//   col 2 (C) = GolonganKategori    → header "kategori"
	//   col 3 (D) = Jabatan             → header "jabatan"
	//   col 4 (E) = SatuanKerja         → header "satuan_kerja"
	type check struct {
		index  int
		header string
	}
	checks := []check{
		{0, "status_pegawai"},
		{1, "golongan"},
		{2, "kategori"},
		{3, "jabatan"},
		{4, "satuan_kerja"},
	}

	for _, c := range checks {
		assert.Equal(t, c.header, HeaderReferensi[c.index],
			"header referensi[%d] harus %q", c.index, c.header)
	}
}

// ==========================================
// 6. KONSISTENSI — DataValidation Ref Column Letters
// ==========================================
func TestHeaderReferensi_DataValidationMapping(t *testing.T) {
	// builder.go pakai konfigurasi Data Validation:
	//   {"A", 6, ...} → kolom A = status_pegawai, target kolom 6 di Data Pegawai
	//   {"B", 8, ...} → kolom B = golongan, target kolom 8
	//   {"D", 11, ...} → kolom D = jabatan, target kolom 11
	//   {"E", 12, ...} → kolom E = satuan_kerja, target kolom 12
	//
	// Test: pastikan header referensi di kolom yang dipakai dropdown
	//       memang benar.
	//
	//   Kolom A (index 0) = status_pegawai
	//   Kolom B (index 1) = golongan
	//   Kolom D (index 3) = jabatan (kategori di index 2 di-skip)
	//   Kolom E (index 4) = satuan_kerja

	assert.Equal(t, "status_pegawai", HeaderReferensi[0], "kolom A = status")
	assert.Equal(t, "golongan", HeaderReferensi[1], "kolom B = golongan")
	assert.Equal(t, "kategori", HeaderReferensi[2], "kolom C = kategori (info only)")
	assert.Equal(t, "jabatan", HeaderReferensi[3], "kolom D = jabatan")
	assert.Equal(t, "satuan_kerja", HeaderReferensi[4], "kolom E = satuan_kerja")
}

// ==========================================
// 7. NO DUPLICATE — Header Tidak Boleh Duplikat
// ==========================================
func TestHeaderDataPegawai_NoDuplicate(t *testing.T) {
	seen := make(map[string]bool)
	for _, h := range HeaderDataPegawai {
		assert.False(t, seen[h], "header duplikat: %s", h)
		seen[h] = true
	}
}

func TestHeaderReferensi_NoDuplicate(t *testing.T) {
	seen := make(map[string]bool)
	for _, h := range HeaderReferensi {
		assert.False(t, seen[h], "header duplikat: %s", h)
		seen[h] = true
	}
}

// ==========================================
// 8. NO EMPTY — Header Tidak Boleh Kosong
// ==========================================
func TestHeaderDataPegawai_NoEmpty(t *testing.T) {
	for i, h := range HeaderDataPegawai {
		assert.NotEmpty(t, h, "header[%d] tidak boleh kosong", i)
	}
}

func TestHeaderReferensi_NoEmpty(t *testing.T) {
	for i, h := range HeaderReferensi {
		assert.NotEmpty(t, h, "header[%d] tidak boleh kosong", i)
	}
}

// ==========================================
// 9. NO WHITESPACE — Header Tidak Boleh Ada Spasi
// ==========================================
func TestHeaderDataPegawai_NoWhitespace(t *testing.T) {
	for i, h := range HeaderDataPegawai {
		assert.NotContains(t, h, " ", "header[%d] = %q tidak boleh ada spasi", i, h)
	}
}

func TestHeaderReferensi_NoWhitespace(t *testing.T) {
	for i, h := range HeaderReferensi {
		assert.NotContains(t, h, " ", "header[%d] = %q tidak boleh ada spasi", i, h)
	}
}

// ==========================================
// 10. SNAPSHOT — Full Header
// ==========================================
func TestHeaderDataPegawai_Snapshot(t *testing.T) {
	snapshot := []string{
		"nip", "nama", "gelar_depan", "gelar_belakang", "nama_panggilan",
		"status_pegawai", "pendidikan_akhir", "golongan",
		"tmt_golongan", "nomor_sk_golongan", "jabatan", "satuan_kerja",
		"tmt_jabatan", "nomor_sk_jabatan",
	}
	assert.Equal(t, snapshot, HeaderDataPegawai)
}

func TestHeaderReferensi_Snapshot(t *testing.T) {
	snapshot := []string{
		"status_pegawai", "golongan", "kategori", "jabatan", "satuan_kerja",
	}
	assert.Equal(t, snapshot, HeaderReferensi)
}

package excel

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

// ==========================================
// 1. KONSTANTA — Sheet Names
// ==========================================
func TestKuotaCutiConstants_SheetNames(t *testing.T) {
	// Kalau ini berubah, semua test & parser yang pakai konstanta ini
	// harus diupdate. Test ini "kunci" nilai.
	assert.Equal(t, "Kuota Cuti", SheetKuotaCuti)
	assert.Equal(t, "Referensi", SheetReferensiKuota)
}

func TestBuildHeaderKuotaCuti_NoEmpty(t *testing.T) {
	header := BuildHeaderKuotaCuti(2026)
	for i, h := range header {
		assert.NotEmpty(t, h, "header[%d] tidak boleh kosong", i)
	}
}

func TestBuildHeaderKuotaCuti_NoWhitespace(t *testing.T) {
	header := BuildHeaderKuotaCuti(2026)
	for i, h := range header {
		assert.NotContains(t, h, " ", "header[%d] = %q tidak boleh ada spasi", i, h)
	}
}

func TestBuildHeaderKuotaCuti_NipNamaFirst(t *testing.T) {
	// Kolom 0 & 1 harus "nip" & "nama"
	header := BuildHeaderKuotaCuti(2026)
	assert.Equal(t, "nip", header[0])
	assert.Equal(t, "nama", header[1])
}

func TestBuildHeaderKuotaCuti_AlternatingKuotaTerpakai(t *testing.T) {
	// Setelah nip & nama, pola harus: kuota_X, terpakai_X, kuota_Y, ...
	header := BuildHeaderKuotaCuti(2026)

	for i := 2; i < len(header); i += 2 {
		assert.Contains(t, header[i], "kuota_", "header[%d] harus kuota", i)
		assert.Contains(t, header[i+1], "terpakai_", "header[%d] harus terpakai", i+1)
	}
}

func TestHeaderReferensiKuota_NoDuplicate(t *testing.T) {
	seen := make(map[string]bool)
	for _, h := range HeaderReferensiKuota {
		assert.False(t, seen[h], "header duplikat: %s", h)
		seen[h] = true
	}
}

func TestHeaderReferensiKuota_NoEmpty(t *testing.T) {
	for i, h := range HeaderReferensiKuota {
		assert.NotEmpty(t, h, "header[%d] tidak boleh kosong", i)
	}
}

func TestHeaderReferensiKuota_NoWhitespace(t *testing.T) {
	for i, h := range HeaderReferensiKuota {
		assert.NotContains(t, h, " ", "header[%d] = %q tidak boleh ada spasi", i, h)
	}
}

// ==========================================
// 4. NAMA FILE DEFAULT
// ==========================================
func TestKuotaCutiConstants_FileNames(t *testing.T) {
	assert.Equal(t, "kuota-cuti-export", ContohNamaFileExportKuota)
	assert.Equal(t, "kuota-cuti-template", ContohNamaFileTemplateKuota)
}

func TestKuotaCutiConstants_FileNamesNoSpace(t *testing.T) {
	assert.NotContains(t, ContohNamaFileExportKuota, " ")
	assert.NotContains(t, ContohNamaFileTemplateKuota, " ")
}

func TestKuotaCutiConstants_FileNamesNoExtension(t *testing.T) {
	// Nama file TANPA extension .xlsx — extension ditambah di service
	assert.NotContains(t, ContohNamaFileExportKuota, ".xlsx")
	assert.NotContains(t, ContohNamaFileTemplateKuota, ".xlsx")
}

// ==========================================
// 5. KONSISTENSI — Header vs Konstanta
// ==========================================
func TestKuotaCutiConstants_HeaderConsistency(t *testing.T) {
	// Kolom pertama "nip" & "nama" harus sama di kedua sheet
	assert.Equal(t, HeaderReferensiKuota[0], "nip")
	assert.Equal(t, HeaderReferensiKuota[1], "nama")

	headerKuota := BuildHeaderKuotaCuti(2026)
	assert.Equal(t, headerKuota[0], "nip")
	assert.Equal(t, headerKuota[1], "nama")
}

func TestKuotaCutiConstants_SheetNamesDifferent(t *testing.T) {
	// Sheet "Kuota Cuti" & "Referensi" harus beda
	assert.NotEqual(t, SheetKuotaCuti, SheetReferensiKuota)
}

// ==========================================
// HELPER — itoa untuk nama sub-test
// ==========================================
func itoa(i int) string {
	return fmt.Sprintf("%d", i)
}

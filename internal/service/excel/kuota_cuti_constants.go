package excel

import "fmt"

// ==========================================
// SHEET NAMES
// ==========================================
const (
	SheetKuotaCuti      = "Kuota Cuti"
	SheetReferensiKuota = "Referensi"
)

// ==========================================
// HEADER — Sheet "Kuota Cuti" (DINAMIS)
// ==========================================
//
// Generate header berdasarkan tahun berjalan.
// Opsi B — 8 kolom: kuota + terpakai untuk tiap tahun.
//
// Contoh (tahun 2026):
//
//	["nip", "nama",
//	 "kuota_2024", "terpakai_2024",
//	 "kuota_2025", "terpakai_2025",
//	 "kuota_2026", "terpakai_2026"]
func BuildHeaderKuotaCuti(tahunSekarang int) []string {
	tahunN2 := tahunSekarang - 2 // N-2
	tahunN1 := tahunSekarang - 1 // N-1
	tahunN := tahunSekarang      // N

	return []string{
		"nip",
		"nama",
		fmt.Sprintf("kuota_%d", tahunN2),
		fmt.Sprintf("terpakai_%d", tahunN2),
		fmt.Sprintf("kuota_%d", tahunN1),
		fmt.Sprintf("terpakai_%d", tahunN1),
		fmt.Sprintf("kuota_%d", tahunN),
		fmt.Sprintf("terpakai_%d", tahunN),
	}
}

// ==========================================
// HEADER — Sheet "Referensi"
// ==========================================
var HeaderReferensiKuota = []string{
	"nip",
	"nama",
}

// ==========================================
// NAMA FILE DEFAULT
// ==========================================
const (
	ContohNamaFileExportKuota   = "kuota-cuti-export"
	ContohNamaFileTemplateKuota = "kuota-cuti-template"
)

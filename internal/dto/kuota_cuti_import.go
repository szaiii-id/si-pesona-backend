package dto

// ==========================================
// EXPORT — 1 baris data untuk Excel
// ==========================================

// KuotaCutiExportRow — representasi flat 1 baris kuota cuti untuk Excel export.
//
// Format (Opsi B — 8 kolom, dinamis):
//
//	nip | nama | kuota_N2 | terpakai_N2 | kuota_N1 | terpakai_N1 | kuota_N | terpakai_N
//
// Keterangan:
//   - N  = tahun berjalan (time.Now().Year())
//   - N1 = N - 1
//   - N2 = N - 2
//
// Catatan: Export selalu pakai int (data dari DB pasti ada nilai).
type KuotaCutiExportRow struct {
	NIP        string
	Nama       string
	KuotaN2    int
	TerpakaiN2 int
	KuotaN1    int
	TerpakaiN1 int
	KuotaN     int
	TerpakaiN  int
}

// ==========================================
// IMPORT — 1 baris hasil parsing Excel
// ==========================================

// KuotaCutiImportRow — 1 baris hasil parsing Excel (mentah + hasil resolve).
//
// Aturan "kosong":
//   - Kuota*    → int   : kosong di Excel → default 12 (kuota cuti tahunan)
//   - Terpakai* → *int  : kosong di Excel → nil (artinya "jangan sentuh", pakai nilai DB)
//
// Keterangan tahun:
//   - N  = tahun berjalan
//   - N1 = N - 1
//   - N2 = N - 2
type KuotaCutiImportRow struct {
	RowNumber int // nomor baris di Excel (untuk error report), mulai dari 2

	// Field mentah dari Excel (Opsi B — 8 kolom)
	NIP  string
	Nama string

	// Kuota awal — int (kosong → 12)
	KuotaN2 int
	KuotaN1 int
	KuotaN  int

	// Terpakai — pointer (nil = kosong = jangan sentuh)
	TerpakaiN2 *int
	TerpakaiN1 *int
	TerpakaiN  *int

	// Hasil resolve dari NIP → ID
	PegawaiID *int
}

// ==========================================
// REFERENSI — untuk sheet kedua
// ==========================================

// KuotaCutiReferensiData — data referensi pegawai untuk sheet "Referensi".
type KuotaCutiReferensiData struct {
	NIPs  []string // daftar NIP pegawai
	Namas []string // daftar nama pegawai (paralel dengan NIPs)
}

package dto

// ==========================================
// EXPORT — 1 baris data untuk Excel
// ==========================================

// PegawaiExportRow — representasi flat 1 baris pegawai untuk Excel export.
type PegawaiExportRow struct {
	NIP             string
	Nama            string
	GelarDepan      string
	GelarBelakang   string
	NamaPanggilan   string
	StatusPegawai   string
	PendidikanAkhir string
	Golongan        string
	TMTGolongan     string
	NomorSKGolongan string
	Jabatan         string
	SatuanKerja     string
	TMTJabatan      string
	NomorSKJabatan  string
}

// ==========================================
// IMPORT — 1 baris hasil parsing Excel
// ==========================================

// PegawaiImportRow — 1 baris hasil parsing Excel (mentah + hasil resolve).
type PegawaiImportRow struct {
	RowNumber int // nomor baris di Excel (untuk error report), mulai dari 2

	// Field mentah dari Excel
	NIP             string
	Nama            string
	GelarDepan      string
	GelarBelakang   string
	NamaPanggilan   string
	StatusPegawai   string
	PendidikanAkhir string
	Golongan        string
	TMTGolongan     string
	NomorSKGolongan string
	Jabatan         string
	SatuanKerja     string
	TMTJabatan      string
	NomorSKJabatan  string

	// Hasil resolve dari nama → ID
	StatusPegawaiID *int
	GolonganID      *int
	JabatanID       *int
	SatuanKerjaID   *int
}

// ==========================================
// ERROR PER BARIS
// ==========================================

type ImportRowError struct {
	Row   int    `json:"row"`
	NIP   string `json:"nip,omitempty"`
	Error string `json:"error"`
}

// ==========================================
// RESPONSE
// ==========================================

type ImportPreviewResponse struct {
	Total    int              `json:"total"`
	Inserted int              `json:"inserted"`
	Skipped  int              `json:"skipped"`
	Errors   []ImportRowError `json:"errors"`
}

type ImportCommitResponse struct {
	Total    int              `json:"total"`
	Inserted int              `json:"inserted"`
	Skipped  int              `json:"skipped"`
	Errors   []ImportRowError `json:"errors"`
}

// ==========================================
// REFERENSI
// ==========================================

type ReferensiData struct {
	StatusPegawai    []string
	Golongan         []string
	GolonganKategori []string
	Jabatan          []string
	SatuanKerja      []string
}

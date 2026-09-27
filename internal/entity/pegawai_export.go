package entity

// PegawaiExportView — view khusus export Excel.
// Berisi field flat (sudah resolve relasi) yang dibutuhkan untuk generate Excel.
type PegawaiExportView struct {
	// Field pegawai
	ID              int
	NIP             string
	Nama            string
	GelarDepan      string
	GelarBelakang   string
	NamaPanggilan   string
	StatusPegawaiID int
	PendidikanAkhir string

	// Field relasi (resolved dari join)
	StatusPegawai   string // nama_status, mis. "Aktif"
	GolonganKode    string // kode_ruang, mis. "III/a"
	TMTGolongan     string // format "2006-01-02"
	NomorSKGolongan string
	JabatanNama     string // nama_jabatan
	SatuanKerjaNama string // nama_satuan_kerja
	TMTJabatan      string // format "2006-01-02"
	NomorSKJabatan  string
}

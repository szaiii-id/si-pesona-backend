package entity

// ==========================================
// PegawaiLengkap — pegawai + relasi aktif (untuk cetak surat)
// ==========================================
type PegawaiLengkap struct {
	// Data pegawai
	ID              int
	NIP             string
	Nama            string
	GelarDepan      string
	GelarBelakang   string
	NamaPanggilan   string
	StatusPegawaiID int
	StatusPegawai   string
	PendidikanAkhir string

	// Jabatan aktif
	JabatanID       int
	JabatanNama     string
	JabatanJenisID  int
	JabatanEselonID int
	EselonTingkat   int

	// Golongan aktif
	GolonganID        int
	GolonganKategori  string
	GolonganKodeRuang string
	GolonganPangkat   string

	// Satker aktif
	SatuanKerjaID    int
	SatuanKerjaNama  string
	SatuanKerjaAlias string

	TMTJabatan string
}

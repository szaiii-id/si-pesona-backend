package entity

import "time"

// ==========================================
// PengajuanCuti — transaksi pengajuan cuti pegawai
// ==========================================
type PengajuanCuti struct {
	ID           int    `json:"id"`
	NomorSuratID *int64 `json:"nomor_surat_id,omitempty"`
	PegawaiID    int    `json:"pegawai_id"`
	JenisCutiID  int    `json:"jenis_cuti_id"`

	// Detail cuti
	Alasan            string            `json:"alasan"`
	TanggalMulai      time.Time         `json:"tanggal_mulai"`
	TanggalSelesai    time.Time         `json:"tanggal_selesai"`
	JumlahHariKerja   int               `json:"jumlah_hari_kerja"`
	DataTambahan      map[string]string `json:"data_tambahan"`
	FormSchemaVersion int               `json:"form_schema_version"`
	DurasiNilai       int               `json:"durasi_nilai"`
	SatuanDurasi      string            `json:"satuan_durasi"`

	// Alamat selama cuti
	AlamatSelamaCuti  string `json:"alamat_selama_cuti"`
	TeleponSelamaCuti string `json:"telepon_selama_cuti"`

	// Surat — komponen nomor disimpan terpisah dan dibentuk ulang saat tampil/cetak.
	// CATATAN SEMENTARA (arsitektur): komponen ini adalah jembatan sementara.
	// Nantinya seluruh surat keluar lintas modul memakai tabel pusat `surat_keluar`
	// dan pengajuan_cuti merujuk surat_keluar_id.
	KodeKlasifikasiSurat string    `json:"kode_klasifikasi_surat"`
	NomorSuratKeluar     string    `json:"nomor_surat_keluar"`
	NamaInstansi         string    `json:"nama_instansi"`
	TahunSurat           int       `json:"tahun_surat"`
	TanggalSurat         time.Time `json:"tanggal_surat"`

	// ==========================================
	// Snapshot kuota saat pengajuan dibuat
	// ==========================================
	// Sisa MURNI per tahun (kuota - terpakai, tanpa carry)
	SisaN2 int `json:"sisa_n2"`
	SisaN1 int `json:"sisa_n1"`
	SisaN  int `json:"sisa_n"`

	// Carry over yang dibawa ke tahun N
	// (max carry diatur di service, bukan DB)
	CarryN2 int `json:"carry_n2"`
	CarryN1 int `json:"carry_n1"`

	// Rumus total tersedia di tahun N
	// mis: "12 + 6 + 6 - 4 = 20"
	SisaNRumus string `json:"sisa_n_rumus"`

	// Status
	Status      string `json:"status"`
	AlasanBatal string `json:"alasan_batal"`
	AlasanAudit string `json:"alasan_audit"`

	// Audit
	SubmittedAt   *time.Time `json:"submitted_at"`
	SubmittedBy   *int       `json:"submitted_by"`
	CatatanRevisi string     `json:"catatan_revisi"`
	PublishedAt   *time.Time `json:"published_at"`
	PublishedBy   *int       `json:"published_by"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	CreatedBy     *int       `json:"created_by"`
	DeletedAt     *time.Time `json:"deleted_at"`
	DeletedBy     *int       `json:"deleted_by"`
}

// ==========================================
// PengajuanCutiLibur — tanggal libur per pengajuan
// ==========================================
type PengajuanCutiLibur struct {
	ID              int       `json:"id"`
	PengajuanCutiID int       `json:"pengajuan_cuti_id"`
	Tanggal         time.Time `json:"tanggal"`
	Keterangan      string    `json:"keterangan"`
	CreatedAt       time.Time `json:"created_at"`
}

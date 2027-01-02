package dto

// ==========================================
// REQUEST
// ==========================================

// CreatePengajuanCutiRequest — payload POST /cuti
type CreatePengajuanCutiRequest struct {
	PegawaiID   int `json:"pegawai_id" validate:"required,min=1"`
	JenisCutiID int `json:"jenis_cuti_id" validate:"required,min=1"`

	// Detail cuti
	Alasan         string `json:"alasan" validate:"required,min=3"`
	TanggalMulai   string `json:"tanggal_mulai" validate:"required,datetime=2006-01-02"`
	TanggalSelesai string `json:"tanggal_selesai" validate:"required,datetime=2006-01-02"`

	// Alamat selama cuti
	AlamatSelamaCuti  string `json:"alamat_selama_cuti" validate:"required"`
	TeleponSelamaCuti string `json:"telepon_selama_cuti" validate:"required,max=20"`

	// Surat — komponen nomor. Nama instansi diambil otomatis dari Pengaturan Instansi.
	// CATATAN SEMENTARA: komponen nomor cuti akan dikonsolidasikan ke tabel pusat
	// `surat_keluar` saat modul Surat Keluar dibuat.
	KodeKlasifikasiSurat *string `json:"kode_klasifikasi_surat" validate:"omitempty,max=100"`
	NomorSuratKeluar     string  `json:"nomor_surat_keluar" validate:"omitempty,max=50"`
	TahunSurat           *int    `json:"tahun_surat" validate:"omitempty,min=1900,max=2200"`
	TanggalSurat         string  `json:"tanggal_surat" validate:"required,datetime=2006-01-02"`
	AlasanAudit          string  `json:"alasan_audit" validate:"omitempty,max=2000"`

	// Tanggal libur (weekend + libur nasional) — dipertahankan untuk kompatibilitas.
	TanggalLibur []PengajuanCutiLiburRequest `json:"tanggal_libur" validate:"omitempty,dive"`

	// Data tambahan sesuai jenis cuti + file lampiran (diisi handler untuk multipart).
	DataTambahan map[string]string `json:"data_tambahan"`
	Lampiran     []LampiranUpload  `json:"-"`
}

// UpdatePengajuanCutiRequest — payload PUT /cuti/{id}
type UpdatePengajuanCutiRequest struct {
	JenisCutiID int `json:"jenis_cuti_id" validate:"required,min=1"`

	// Detail cuti
	Alasan         string `json:"alasan" validate:"required,min=3"`
	TanggalMulai   string `json:"tanggal_mulai" validate:"required,datetime=2006-01-02"`
	TanggalSelesai string `json:"tanggal_selesai" validate:"required,datetime=2006-01-02"`

	// Alamat selama cuti
	AlamatSelamaCuti  string `json:"alamat_selama_cuti" validate:"required"`
	TeleponSelamaCuti string `json:"telepon_selama_cuti" validate:"required,max=20"`

	// Surat — komponen nomor. Nama instansi dipertahankan dari snapshot saat dibuat.
	KodeKlasifikasiSurat *string `json:"kode_klasifikasi_surat" validate:"omitempty,max=100"`
	NomorSuratKeluar     string  `json:"nomor_surat_keluar" validate:"omitempty,max=50"`
	TahunSurat           *int    `json:"tahun_surat" validate:"omitempty,min=1900,max=2200"`
	TanggalSurat         string  `json:"tanggal_surat" validate:"required,datetime=2006-01-02"`
	AlasanAudit          string  `json:"alasan_audit" validate:"omitempty,max=2000"`

	// Tanggal libur (replace semua) — dipertahankan untuk kompatibilitas.
	TanggalLibur []PengajuanCutiLiburRequest `json:"tanggal_libur" validate:"omitempty,dive"`

	// Data tambahan sesuai jenis cuti + file lampiran baru (multipart).
	DataTambahan map[string]string `json:"data_tambahan"`
	Lampiran     []LampiranUpload  `json:"-"`
}

// PengajuanCutiLiburRequest — tanggal libur per pengajuan
type PengajuanCutiLiburRequest struct {
	Tanggal    string `json:"tanggal" validate:"required,datetime=2006-01-02"`
	Keterangan string `json:"keterangan" validate:"omitempty,max=100"`
}

// ==========================================
// RESPONSE
// ==========================================

// PengajuanCutiResponse — response 1 pengajuan cuti
type PengajuanCutiResponse struct {
	ID           int    `json:"id"`
	NomorSuratID *int64 `json:"nomor_surat_id,omitempty"`

	// Data pegawai (dari join)
	PegawaiID       int    `json:"pegawai_id"`
	NamaPegawai     string `json:"nama_pegawai"`
	NIP             string `json:"nip"`
	Jabatan         string `json:"jabatan"`
	Golongan        string `json:"golongan"`
	SatuanKerja     string `json:"satuan_kerja"`
	KategoriPegawai string `json:"kategori_pegawai"`
	MasaKerja       string `json:"masa_kerja"`

	// Data jenis cuti (dari join)
	JenisCutiID   int    `json:"jenis_cuti_id"`
	KodeJenisCuti string `json:"kode_jenis_cuti"`
	NamaJenisCuti string `json:"nama_jenis_cuti"`

	// Detail cuti
	Alasan            string            `json:"alasan"`
	TanggalMulai      string            `json:"tanggal_mulai"`
	TanggalSelesai    string            `json:"tanggal_selesai"`
	JumlahHariKerja   int               `json:"jumlah_hari_kerja"`
	DataTambahan      map[string]string `json:"data_tambahan"`
	FormSchemaVersion int               `json:"form_schema_version"`
	DurasiNilai       int               `json:"durasi_nilai"`
	SatuanDurasi      string            `json:"satuan_durasi"`
	DurasiLabel       string            `json:"durasi_label"`

	// Alamat selama cuti
	AlamatSelamaCuti  string `json:"alamat_selama_cuti"`
	TeleponSelamaCuti string `json:"telepon_selama_cuti"`

	// Surat — komponen terpisah + nomor lengkap hasil gabungan
	KodeKlasifikasiSurat string `json:"kode_klasifikasi_surat"`
	NomorSuratKeluar     string `json:"nomor_surat_keluar"`
	NamaInstansi         string `json:"nama_instansi"`
	TahunSurat           int    `json:"tahun_surat"`
	NomorSuratLengkap    string `json:"nomor_surat_lengkap"` // 800.1.11.4/1893/DISPAR/2026
	NomorUrutFormatted   string `json:"nomor_urut_formatted"`
	TanggalSurat         string `json:"tanggal_surat"`

	// ==========================================
	// Snapshot kuota (dihitung saat pengajuan dibuat)
	// ==========================================
	// Sisa MURNI per tahun (kuota - terpakai, tanpa carry)
	SisaN2 int `json:"sisa_n2"`
	SisaN1 int `json:"sisa_n1"`
	SisaN  int `json:"sisa_n"`

	// Carry over ke tahun N (max 6, aturan di service)
	CarryN2 int `json:"carry_n2"`
	CarryN1 int `json:"carry_n1"`

	// Rumus total tersedia di N, mis: "12 + 6 + 6 - 4 = 20"
	SisaNRumus string `json:"sisa_n_rumus"`

	// Status
	Status      string `json:"status"`
	AlasanBatal string `json:"alasan_batal"`
	AlasanAudit string `json:"alasan_audit"`

	// Tanggal libur
	TanggalLibur []PengajuanCutiLiburResponse `json:"tanggal_libur"`
	Lampiran     []LampiranCutiResponse       `json:"lampiran"`

	// Audit
	SubmittedAt   *string `json:"submitted_at"`
	SubmittedBy   *int    `json:"submitted_by"`
	CatatanRevisi string  `json:"catatan_revisi"`
	PublishedAt   *string `json:"published_at"`
	PublishedBy   *int    `json:"published_by"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}

// PengajuanCutiLiburResponse — tanggal libur per pengajuan
type PengajuanCutiLiburResponse struct {
	ID         int    `json:"id"`
	Tanggal    string `json:"tanggal"`
	Keterangan string `json:"keterangan"`
}

// PengajuanCutiListResponse — response list pengajuan cuti
type PengajuanCutiListResponse struct {
	Data       []PengajuanCutiResponse `json:"data"`
	Pagination Pagination              `json:"pagination"`
}

// LampiranUpload adalah file lampiran yang sudah dibaca dari multipart di handler.
type LampiranUpload struct {
	Kategori string
	NamaAsli string
	MimeType string
	Ukuran   int64
	Data     []byte
}

// PreviewDurasiRequest — payload POST /cuti/preview-durasi
type PreviewDurasiRequest struct {
	JenisCutiID    int    `json:"jenis_cuti_id" validate:"required,min=1"`
	TanggalMulai   string `json:"tanggal_mulai" validate:"required,datetime=2006-01-02"`
	TanggalSelesai string `json:"tanggal_selesai" validate:"required,datetime=2006-01-02"`
}

type PreviewDurasiResponse struct {
	JumlahHari         int    `json:"jumlah_hari_kerja"`
	DurasiNilai        int    `json:"durasi_nilai"`
	Satuan             string `json:"satuan_durasi"`
	Label              string `json:"label"`
	Valid              bool   `json:"valid"`
	Error              string `json:"error,omitempty"`
	LiburBelumTersedia bool   `json:"libur_belum_tersedia"`
	TahunTanpaLibur    []int  `json:"tahun_tanpa_libur"`
}

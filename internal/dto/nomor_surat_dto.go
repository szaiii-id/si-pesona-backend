package dto

type CreateNomorSuratRequest struct {
	Tahun            *int   `json:"tahun" validate:"omitempty,min=1900,max=2200"`
	NomorUrut        *int   `json:"nomor_urut" validate:"omitempty,min=1"`
	KodeKlasifikasi  string `json:"kode_klasifikasi" validate:"omitempty,max=100"`
	TanggalSurat     string `json:"tanggal_surat" validate:"required,datetime=2006-01-02"`
	Perihal          string `json:"perihal" validate:"required,max=5000"`
	BidangNama       string `json:"bidang_nama" validate:"omitempty,max=255"`
	PengajuPegawaiID *int   `json:"pengaju_pegawai_id" validate:"omitempty,min=1"`
	PengajuNama      string `json:"pengaju_nama" validate:"omitempty,max=200"`
	Keterangan       string `json:"keterangan" validate:"omitempty,max=5000"`
	Status           string `json:"status" validate:"omitempty,oneof=draft terbit"`
	AlasanAudit      string `json:"alasan_audit" validate:"omitempty,max=2000"`
}

type UpdateNomorSuratRequest struct {
	Tahun            *int   `json:"tahun" validate:"omitempty,min=1900,max=2200"`
	NomorUrut        *int   `json:"nomor_urut" validate:"omitempty,min=1"`
	KodeKlasifikasi  string `json:"kode_klasifikasi" validate:"omitempty,max=100"`
	TanggalSurat     string `json:"tanggal_surat" validate:"required,datetime=2006-01-02"`
	Perihal          string `json:"perihal" validate:"required,max=5000"`
	BidangNama       string `json:"bidang_nama" validate:"omitempty,max=255"`
	PengajuPegawaiID *int   `json:"pengaju_pegawai_id" validate:"omitempty,min=1"`
	PengajuNama      string `json:"pengaju_nama" validate:"omitempty,max=200"`
	Keterangan       string `json:"keterangan" validate:"omitempty,max=5000"`
	AlasanAudit      string `json:"alasan_audit" validate:"omitempty,max=2000"`
}

type BatalNomorSuratRequest struct {
	AlasanBatal string `json:"alasan_batal" validate:"required,max=2000"`
}

type NomorSuratResponse struct {
	ID                 int64   `json:"id"`
	JenisID            int64   `json:"jenis_id"`
	JenisKode          string  `json:"jenis_kode"`
	JenisNama          string  `json:"jenis_nama"`
	Tahun              int     `json:"tahun"`
	NomorUrut          *int    `json:"nomor_urut"`
	KodeKlasifikasi    string  `json:"kode_klasifikasi"`
	KodeInstansi       string  `json:"kode_instansi"`
	NomorLengkap       string  `json:"nomor_lengkap"`
	TanggalSurat       string  `json:"tanggal_surat"`
	Perihal            string  `json:"perihal"`
	BidangNama         string  `json:"bidang_nama"`
	PengajuPegawaiID   *int    `json:"pengaju_pegawai_id"`
	PengajuNama        string  `json:"pengaju_nama"`
	Keterangan         string  `json:"keterangan"`
	SourceType         string  `json:"source_type"`
	SourceID           *int64  `json:"source_id"`
	Status             string  `json:"status"`
	AlasanBatal        string  `json:"alasan_batal"`
	AlasanAudit        string  `json:"alasan_audit"`
	IsBackdate         bool    `json:"is_backdate"`
	IsSusulan          bool    `json:"is_susulan"`
	SubmittedAt        *string `json:"submitted_at"`
	SubmittedBy        *int    `json:"submitted_by"`
	CatatanRevisi      string  `json:"catatan_revisi"`
	PublishedAt        *string `json:"published_at"`
	PublishedBy        *int    `json:"published_by"`
	NomorUrutFormatted string  `json:"nomor_urut_formatted"`
	LampiranNamaAsli   *string `json:"lampiran_nama_asli"`
	LampiranMime       *string `json:"lampiran_mime"`
	LampiranUkuran     *int64  `json:"lampiran_ukuran"`
	LampiranAda        bool    `json:"lampiran_ada"`
	CreatedBy          *int    `json:"created_by"`
	UpdatedBy          *int    `json:"updated_by"`
	CreatedAt          string  `json:"created_at"`
	UpdatedAt          string  `json:"updated_at"`
}

type NomorSuratListResponse struct {
	Data       []NomorSuratResponse `json:"data"`
	Pagination Pagination           `json:"pagination"`
}

type NextNomorSuratResponse struct {
	JenisKode          string `json:"jenis_kode"`
	Tahun              int    `json:"tahun"`
	ModePenomoran      string `json:"mode_penomoran"`
	NomorUrut          *int   `json:"nomor_urut"`
	NomorUrutFormatted string `json:"nomor_urut_formatted"`
	NomorLengkap       string `json:"nomor_lengkap"`
	KodeKlasifikasi    string `json:"kode_klasifikasi"`
	KodeInstansi       string `json:"kode_instansi"`
}

type PublishNomorSuratRequest struct {
	NomorUrut   string `json:"nomor_urut" validate:"omitempty,max=20"`
	AlasanAudit string `json:"alasan_audit" validate:"omitempty,max=2000"`
}

type SubmitDokumenRequest struct {
	AlasanAudit string `json:"alasan_audit" validate:"omitempty,max=2000"`
}

type ReturnDokumenRequest struct {
	CatatanRevisi string `json:"catatan_revisi" validate:"required,max=2000"`
}

type BatalDokumenRequest struct {
	AlasanBatal string `json:"alasan_batal" validate:"required,max=2000"`
}

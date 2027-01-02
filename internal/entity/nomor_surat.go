package entity

import "time"

type NomorSurat struct {
	ID               int64      `json:"id"`
	JenisID          int64      `json:"jenis_id"`
	Tahun            int        `json:"tahun"`
	NomorUrut        *int       `json:"nomor_urut"`
	KodeKlasifikasi  string     `json:"kode_klasifikasi"`
	KodeInstansi     string     `json:"kode_instansi"`
	NomorLengkap     string     `json:"nomor_lengkap"`
	TanggalSurat     time.Time  `json:"tanggal_surat"`
	Perihal          string     `json:"perihal"`
	BidangNama       string     `json:"bidang_nama"`
	PengajuPegawaiID *int       `json:"pengaju_pegawai_id"`
	PengajuNama      string     `json:"pengaju_nama"`
	Keterangan       string     `json:"keterangan"`
	SourceType       string     `json:"source_type"`
	SourceID         *int64     `json:"source_id"`
	Status           string     `json:"status"`
	AlasanBatal      string     `json:"alasan_batal"`
	AlasanAudit      string     `json:"alasan_audit"`
	IsBackdate       bool       `json:"is_backdate"`
	IsSusulan        bool       `json:"is_susulan"`
	SubmittedAt      *time.Time `json:"submitted_at"`
	SubmittedBy      *int       `json:"submitted_by"`
	CatatanRevisi    string     `json:"catatan_revisi"`
	PublishedAt      *time.Time `json:"published_at"`
	PublishedBy      *int       `json:"published_by"`
	LampiranNamaAsli *string    `json:"lampiran_nama_asli"`
	LampiranPath     *string    `json:"lampiran_path"`
	LampiranMime     *string    `json:"lampiran_mime"`
	LampiranUkuran   *int64     `json:"lampiran_ukuran"`
	CreatedBy        *int       `json:"created_by"`
	UpdatedBy        *int       `json:"updated_by"`
	DeletedBy        *int       `json:"deleted_by"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	DeletedAt        *time.Time `json:"deleted_at"`

	JenisKode string `json:"jenis_kode"`
	JenisNama string `json:"jenis_nama"`
}

package dto

import "time"

type SuratTugasPesertaRequest struct {
	PegawaiID int `json:"pegawai_id" validate:"required,min=1"`
}

type SuratTugasRequest struct {
	TanggalSurat       string   `json:"tanggal_surat" validate:"required,datetime=2006-01-02"`
	TahunSurat         *int     `json:"tahun_surat" validate:"omitempty,min=1900,max=2200"`
	KodeKlasifikasiSPT *string  `json:"kode_klasifikasi_spt" validate:"omitempty,max=100"`
	Perihal            string   `json:"perihal" validate:"required,max=255"`
	Dasar              []string `json:"dasar" validate:"omitempty,dive,max=2000"`
	Untuk              string   `json:"untuk" validate:"omitempty,max=5000"`
	UntukItems         []string `json:"untuk_items" validate:"omitempty,dive,max=5000"`
	TujuanDaerah       string   `json:"tujuan_daerah" validate:"required,max=150"`
	TempatTujuan       string   `json:"tempat_tujuan" validate:"required,max=500"`
	TanggalMulai       string   `json:"tanggal_mulai" validate:"required,datetime=2006-01-02"`
	TanggalSelesai     string   `json:"tanggal_selesai" validate:"required,datetime=2006-01-02"`
	PengajuPegawaiID   *int     `json:"pengaju_pegawai_id" validate:"omitempty,min=1"`
	PengajuNama        *string  `json:"pengaju_nama" validate:"omitempty,max=200"`

	DitetapkanDi         *string   `json:"ditetapkan_di" validate:"omitempty,max=200"`
	PenandatanganLabel   *string   `json:"penandatangan_label" validate:"omitempty,max=200"`
	PenandatanganNama    *string   `json:"penandatangan_nama" validate:"omitempty,max=200"`
	PenandatanganPangkat *string   `json:"penandatangan_pangkat" validate:"omitempty,max=200"`
	PenandatanganNIP     *string   `json:"penandatangan_nip" validate:"omitempty,max=100"`
	ParafHierarki        *[]string `json:"paraf_hierarki" validate:"omitempty,dive,max=300"`

	AlasanAudit string                     `json:"alasan_audit" validate:"omitempty,max=2000"`
	Peserta     []SuratTugasPesertaRequest `json:"peserta" validate:"required,min=1,max=100,dive"`
}

type SuratTugasPesertaResponse struct {
	ID               int64   `json:"id"`
	PegawaiID        *int    `json:"pegawai_id"`
	Nama             string  `json:"nama"`
	NamaPanggilan    string  `json:"nama_panggilan"`
	SatuanKerjaAlias string  `json:"satuan_kerja_alias"`
	SatuanKerjaNama  string  `json:"satuan_kerja_nama"`
	NIP              string  `json:"nip"`
	Jabatan          string  `json:"jabatan"`
	PangkatGolongan  *string `json:"pangkat_golongan"`
	Urutan           int     `json:"urutan"`
}

type SuratTugasResponse struct {
	ID                 int64    `json:"id"`
	NomorSuratID       *int64   `json:"nomor_surat_id,omitempty"`
	TahunSurat         int      `json:"tahun_surat"`
	KodeKlasifikasiSPT string   `json:"kode_klasifikasi_spt"`
	NomorUrut          *int     `json:"nomor_urut"`
	NomorUrutFormatted string   `json:"nomor_urut_formatted"`
	Status             string   `json:"status"`
	AlasanBatal        string   `json:"alasan_batal"`
	AlasanAudit        string   `json:"alasan_audit"`
	SubmittedAt        *string  `json:"submitted_at"`
	SubmittedBy        *int     `json:"submitted_by"`
	CatatanRevisi      string   `json:"catatan_revisi"`
	PublishedAt        *string  `json:"published_at"`
	PublishedBy        *int     `json:"published_by"`
	NomorSurat         string   `json:"nomor_surat"`
	TanggalSurat       string   `json:"tanggal_surat"`
	Perihal            string   `json:"perihal"`
	Dasar              []string `json:"dasar"`
	Untuk              string   `json:"untuk"`
	UntukItems         []string `json:"untuk_items"`
	TujuanDaerah       string   `json:"tujuan_daerah"`
	TempatTujuan       string   `json:"tempat_tujuan"`
	TanggalMulai       string   `json:"tanggal_mulai"`
	TanggalSelesai     string   `json:"tanggal_selesai"`
	PengajuPegawaiID   *int     `json:"pengaju_pegawai_id"`
	PengajuNama        string   `json:"pengaju_nama"`
	PengajuNIP         string   `json:"pengaju_nip"`

	DitetapkanDi         string                      `json:"ditetapkan_di"`
	PenandatanganLabel   string                      `json:"penandatangan_label"`
	PenandatanganNama    string                      `json:"penandatangan_nama"`
	PenandatanganPangkat string                      `json:"penandatangan_pangkat"`
	PenandatanganNIP     string                      `json:"penandatangan_nip"`
	ParafHierarki        []string                    `json:"paraf_hierarki"`
	Peserta              []SuratTugasPesertaResponse `json:"peserta"`

	CreatedBy *int   `json:"created_by,omitempty"`
	UpdatedBy *int   `json:"updated_by,omitempty"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type SuratTugasListResponse struct {
	Data       []SuratTugasResponse `json:"data"`
	Pagination Pagination           `json:"pagination"`
}

type NextNomorSuratTugasResponse struct {
	Tahun              int    `json:"tahun"`
	NomorUrut          int    `json:"nomor_urut"`
	NomorUrutFormatted string `json:"nomor_urut_formatted"`
	NomorSurat         string `json:"nomor_surat"`
}

type SuratTugasDefaultsResponse struct {
	DitetapkanDi         string   `json:"ditetapkan_di"`
	PenandatanganLabel   string   `json:"penandatangan_label"`
	PenandatanganNama    string   `json:"penandatangan_nama"`
	PenandatanganPangkat string   `json:"penandatangan_pangkat"`
	PenandatanganNIP     string   `json:"penandatangan_nip"`
	ParafHierarki        []string `json:"paraf_hierarki"`
}

type SuratTugasExportRow struct {
	ID           int64
	Status       string
	NomorUrut    *int
	TanggalSurat time.Time
	Perihal      string
	TujuanDaerah string
	TanggalMulai time.Time
	Peserta      []string
	PengajuNama  string
}

package entity

import "time"

// SuratTugas adalah dokumen Surat Perintah Tugas beserta snapshot datanya.
// Snapshot penandatangan, peserta, dan paraf hierarki disimpan agar cetak
// ulang dokumen lama tidak berubah saat data master diperbarui.
type SuratTugas struct {
	ID                 int64      `json:"id"`
	NomorSuratID       *int64     `json:"nomor_surat_id"`
	Status             string     `json:"status"`
	AlasanBatal        string     `json:"alasan_batal"`
	AlasanAudit        string     `json:"alasan_audit"`
	SubmittedAt        *time.Time `json:"submitted_at"`
	SubmittedBy        *int       `json:"submitted_by"`
	CatatanRevisi      string     `json:"catatan_revisi"`
	PublishedAt        *time.Time `json:"published_at"`
	PublishedBy        *int       `json:"published_by"`
	TahunSurat         int        `json:"tahun_surat"`
	KodeKlasifikasiSPT string     `json:"kode_klasifikasi_spt"`
	NomorUrut          *int       `json:"nomor_urut"`
	NomorSurat         *string    `json:"nomor_surat"`
	TanggalSurat       time.Time  `json:"tanggal_surat"`
	Perihal            string     `json:"perihal"`
	Dasar              []string   `json:"dasar"`
	Untuk              string     `json:"untuk"`       // ringkasan/legacy; dipertahankan untuk kompatibilitas
	UntukItems         []string   `json:"untuk_items"` // poin-poin uraian untuk
	TujuanDaerah       string     `json:"tujuan_daerah"`
	TempatTujuan       string     `json:"tempat_tujuan"`
	TanggalMulai       time.Time  `json:"tanggal_mulai"`
	TanggalSelesai     time.Time  `json:"tanggal_selesai"`
	PengajuPegawaiID   *int       `json:"pengaju_pegawai_id"`
	PengajuNama        *string    `json:"pengaju_nama"`
	PengajuNIP         string     `json:"pengaju_nip"`

	DitetapkanDi         string   `json:"ditetapkan_di"`
	PenandatanganLabel   string   `json:"penandatangan_label"`
	PenandatanganNama    string   `json:"penandatangan_nama"`
	PenandatanganPangkat *string  `json:"penandatangan_pangkat"`
	PenandatanganNIP     string   `json:"penandatangan_nip"`
	ParafHierarki        []string `json:"paraf_hierarki"`

	CreatedBy *int `json:"created_by,omitempty"`
	UpdatedBy *int `json:"updated_by,omitempty"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	DeletedBy *int       `json:"deleted_by,omitempty"`

	Peserta []SuratTugasPeserta `json:"peserta"`
}

// SuratTugasPeserta adalah snapshot pegawai yang ditugaskan dalam SPT.
type SuratTugasPeserta struct {
	ID               int64   `json:"id"`
	SuratTugasID     int64   `json:"surat_tugas_id"`
	PegawaiID        *int    `json:"pegawai_id"`
	Nama             string  `json:"nama"`
	NamaPanggilan    string  `json:"nama_panggilan,omitempty"`
	SatuanKerjaAlias string  `json:"satuan_kerja_alias,omitempty"`
	SatuanKerjaNama  string  `json:"satuan_kerja_nama,omitempty"`
	NIP              string  `json:"nip"`
	Jabatan          string  `json:"jabatan"`
	PangkatGolongan  *string `json:"pangkat_golongan"`
	Urutan           int     `json:"urutan"`
}

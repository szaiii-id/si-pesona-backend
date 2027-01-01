package entity

import "time"

type SppdPengikut struct {
	Nama         string `json:"nama"`
	TanggalLahir string `json:"tanggal_lahir"`
	Keterangan   string `json:"keterangan"`
}

type Sppd struct {
	ID                     int64          `json:"id"`
	NomorSuratID           *int64         `json:"nomor_surat_id"`
	AlasanAudit            string         `json:"alasan_audit"`
	SubmittedAt            *time.Time     `json:"submitted_at"`
	SubmittedBy            *int           `json:"submitted_by"`
	CatatanRevisi          string         `json:"catatan_revisi"`
	PublishedAt            *time.Time     `json:"published_at"`
	PublishedBy            *int           `json:"published_by"`
	SuratTugasID           *int64         `json:"surat_tugas_id"`
	PegawaiID              int            `json:"pegawai_id"`
	PengajuPegawaiID       *int           `json:"pengaju_pegawai_id"`
	TahunSurat             int            `json:"tahun_surat"`
	LembarKe               string         `json:"lembar_ke"`
	TanggalDikeluarkan     time.Time      `json:"tanggal_dikeluarkan"`
	TempatDikeluarkan      string         `json:"tempat_dikeluarkan"`
	PegawaiNama            string         `json:"pegawai_nama"`
	PegawaiLabelIdentitas  string         `json:"pegawai_label_identitas"`
	PegawaiNomorIdentitas  string         `json:"pegawai_nomor_identitas"`
	PegawaiPangkatGolongan *string        `json:"pegawai_pangkat_golongan"`
	PegawaiJabatan         string         `json:"pegawai_jabatan"`
	PegawaiSatuanKerja     string         `json:"pegawai_satuan_kerja"`
	PengajuNama            string         `json:"pengaju_nama"`
	PALabel                string         `json:"pa_label"`
	PemberiPerintah        string         `json:"pemberi_perintah"`
	TingkatBiaya           string         `json:"tingkat_biaya"`
	Perihal                string         `json:"perihal"`
	Maksud                 string         `json:"maksud"`
	AlatAngkut             string         `json:"alat_angkut"`
	TempatBerangkat        string         `json:"tempat_berangkat"`
	TempatTujuan           string         `json:"tempat_tujuan"`
	LokasiTujuanLengkap    string         `json:"lokasi_tujuan_lengkap"`
	TanggalBerangkat       time.Time      `json:"tanggal_berangkat"`
	TanggalKembali         time.Time      `json:"tanggal_kembali"`
	LamaHari               int            `json:"lama_hari"`
	Pengikut               []SppdPengikut `json:"pengikut"`
	PembebananSKPD         string         `json:"pembebanan_skpd"`
	KodeSubKegiatan        string         `json:"kode_sub_kegiatan"`
	NamaSubKegiatan        string         `json:"nama_sub_kegiatan"`
	KodeRekening           string         `json:"kode_rekening"`
	KeteranganLain         string         `json:"keterangan_lain"`
	PenandatanganLabel     string         `json:"penandatangan_label"`
	PenandatanganNama      string         `json:"penandatangan_nama"`
	PenandatanganPangkat   *string        `json:"penandatangan_pangkat"`
	PenandatanganNIP       string         `json:"penandatangan_nip"`
	Status                 string         `json:"status"`
	AlasanBatal            string         `json:"alasan_batal"`
	CreatedBy              *int           `json:"created_by"`
	UpdatedBy              *int           `json:"updated_by"`
	DeletedBy              *int           `json:"deleted_by"`
	CreatedAt              time.Time      `json:"created_at"`
	UpdatedAt              time.Time      `json:"updated_at"`
	DeletedAt              *time.Time     `json:"deleted_at"`

	// Data gabungan dari nomor_surat (tidak disimpan di tabel sppd).
	KodeKlasifikasi string    `json:"kode_klasifikasi"`
	KodeInstansi    string    `json:"kode_instansi,omitempty"`
	TanggalSurat    time.Time `json:"tanggal_surat"`
	NomorUrut       *int      `json:"nomor_urut"`
	NomorLengkap    string    `json:"nomor_lengkap"`
	NomorStatus     string    `json:"nomor_status"`
}

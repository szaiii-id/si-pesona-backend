package dto

type SppdPengikutRequest struct {
	Nama         string `json:"nama" validate:"omitempty,max=200"`
	TanggalLahir string `json:"tanggal_lahir" validate:"omitempty,max=50"`
	Keterangan   string `json:"keterangan" validate:"omitempty,max=500"`
}

type SppdPengikutResponse struct {
	Nama         string `json:"nama"`
	TanggalLahir string `json:"tanggal_lahir"`
	Keterangan   string `json:"keterangan"`
}

type SppdRequest struct {
	PegawaiID       int    `json:"pegawai_id" validate:"required,min=1"`
	SuratTugasID    *int64 `json:"surat_tugas_id" validate:"omitempty,min=1"`
	TahunSurat      *int   `json:"tahun_surat" validate:"omitempty,min=1900,max=2200"`
	KodeKlasifikasi string `json:"kode_klasifikasi" validate:"omitempty,max=100"`
	Perihal         string `json:"perihal" validate:"omitempty,max=5000"`

	LembarKe           string `json:"lembar_ke" validate:"omitempty,max=100"`
	TanggalSurat       string `json:"tanggal_surat" validate:"omitempty,datetime=2006-01-02"`
	TanggalDikeluarkan string `json:"tanggal_dikeluarkan" validate:"required,datetime=2006-01-02"`
	TempatDikeluarkan  string `json:"tempat_dikeluarkan" validate:"omitempty,max=200"`

	PegawaiLabelIdentitas  string  `json:"pegawai_label_identitas" validate:"omitempty,max=100"`
	PegawaiNomorIdentitas  string  `json:"pegawai_nomor_identitas" validate:"omitempty,max=100"`
	PegawaiPangkatGolongan *string `json:"pegawai_pangkat_golongan" validate:"omitempty,max=200"`
	PengajuPegawaiID       *int    `json:"pengaju_pegawai_id" validate:"omitempty,min=1"`
	PengajuNama            string  `json:"pengaju_nama" validate:"omitempty,max=200"`

	PALabel             string `json:"pa_label" validate:"omitempty,max=200"`
	PemberiPerintah     string `json:"pemberi_perintah" validate:"omitempty,max=255"`
	TingkatBiaya        string `json:"tingkat_biaya" validate:"omitempty,max=200"`
	Maksud              string `json:"maksud" validate:"omitempty,max=5000"`
	AlatAngkut          string `json:"alat_angkut" validate:"omitempty,max=200"`
	TempatBerangkat     string `json:"tempat_berangkat" validate:"omitempty,max=255"`
	TempatTujuan        string `json:"tempat_tujuan" validate:"omitempty,max=255"`
	LokasiTujuanLengkap string `json:"lokasi_tujuan_lengkap" validate:"omitempty,max=5000"`

	TanggalBerangkat string                `json:"tanggal_berangkat" validate:"required,datetime=2006-01-02"`
	TanggalKembali   string                `json:"tanggal_kembali" validate:"required,datetime=2006-01-02"`
	Pengikut         []SppdPengikutRequest `json:"pengikut" validate:"omitempty,dive"`

	PembebananSKPD  string `json:"pembebanan_skpd" validate:"omitempty,max=2000"`
	KodeSubKegiatan string `json:"kode_sub_kegiatan" validate:"omitempty,max=100"`
	NamaSubKegiatan string `json:"nama_sub_kegiatan" validate:"omitempty,max=500"`
	KodeRekening    string `json:"kode_rekening" validate:"omitempty,max=100"`
	KeteranganLain  string `json:"keterangan_lain" validate:"omitempty,max=5000"`

	PenandatanganLabel   string  `json:"penandatangan_label" validate:"omitempty,max=200"`
	PenandatanganNama    string  `json:"penandatangan_nama" validate:"omitempty,max=200"`
	PenandatanganPangkat *string `json:"penandatangan_pangkat" validate:"omitempty,max=200"`
	PenandatanganNIP     string  `json:"penandatangan_nip" validate:"omitempty,max=100"`

	AlasanAudit string `json:"alasan_audit" validate:"omitempty,max=2000"`
	Status      string `json:"status" validate:"omitempty,oneof=draft terbit"`
}

type GenerateSppdFromSptRequest struct {
	PegawaiIDs []int `json:"pegawai_ids" validate:"omitempty,dive,min=1"`

	TahunSurat            *int                  `json:"tahun_surat" validate:"omitempty,min=1900,max=2200"`
	KodeKlasifikasi       string                `json:"kode_klasifikasi" validate:"omitempty,max=100"`
	Perihal               string                `json:"perihal" validate:"omitempty,max=5000"`
	LembarKe              string                `json:"lembar_ke" validate:"omitempty,max=100"`
	TanggalDikeluarkan    string                `json:"tanggal_dikeluarkan" validate:"omitempty,datetime=2006-01-02"`
	TanggalSurat          string                `json:"tanggal_surat" validate:"omitempty,datetime=2006-01-02"`
	TempatDikeluarkan     string                `json:"tempat_dikeluarkan" validate:"omitempty,max=200"`
	PengajuPegawaiID      *int                  `json:"pengaju_pegawai_id" validate:"omitempty,min=1"`
	PengajuNama           string                `json:"pengaju_nama" validate:"omitempty,max=200"`
	PALabel               string                `json:"pa_label" validate:"omitempty,max=200"`
	PemberiPerintah       string                `json:"pemberi_perintah" validate:"omitempty,max=255"`
	TingkatBiaya          string                `json:"tingkat_biaya" validate:"omitempty,max=200"`
	Maksud                string                `json:"maksud" validate:"omitempty,max=5000"`
	AlatAngkut            string                `json:"alat_angkut" validate:"omitempty,max=200"`
	TempatBerangkat       string                `json:"tempat_berangkat" validate:"omitempty,max=255"`
	TempatTujuan          string                `json:"tempat_tujuan" validate:"omitempty,max=255"`
	LokasiTujuanLengkap   string                `json:"lokasi_tujuan_lengkap" validate:"omitempty,max=5000"`
	TanggalBerangkat      string                `json:"tanggal_berangkat" validate:"omitempty,datetime=2006-01-02"`
	TanggalKembali        string                `json:"tanggal_kembali" validate:"omitempty,datetime=2006-01-02"`
	Pengikut              []SppdPengikutRequest `json:"pengikut" validate:"omitempty,dive"`
	PembebananSKPD        string                `json:"pembebanan_skpd" validate:"omitempty,max=2000"`
	KodeSubKegiatan       string                `json:"kode_sub_kegiatan" validate:"omitempty,max=100"`
	NamaSubKegiatan       string                `json:"nama_sub_kegiatan" validate:"omitempty,max=500"`
	KodeRekening          string                `json:"kode_rekening" validate:"omitempty,max=100"`
	KeteranganLain        string                `json:"keterangan_lain" validate:"omitempty,max=5000"`
	PegawaiLabelIdentitas string                `json:"pegawai_label_identitas" validate:"omitempty,max=100"`
	PenandatanganLabel    string                `json:"penandatangan_label" validate:"omitempty,max=200"`
	PenandatanganNama     string                `json:"penandatangan_nama" validate:"omitempty,max=200"`
	PenandatanganPangkat  *string               `json:"penandatangan_pangkat" validate:"omitempty,max=200"`
	PenandatanganNIP      string                `json:"penandatangan_nip" validate:"omitempty,max=100"`
}

type BatalSppdRequest struct {
	AlasanBatal string `json:"alasan_batal" validate:"required,max=2000"`
}

type SppdResponse struct {
	ID                     int64                  `json:"id"`
	NomorSuratID           *int64                 `json:"nomor_surat_id"`
	SuratTugasID           *int64                 `json:"surat_tugas_id"`
	PegawaiID              int                    `json:"pegawai_id"`
	PengajuPegawaiID       *int                   `json:"pengaju_pegawai_id"`
	TahunSurat             int                    `json:"tahun_surat"`
	LembarKe               string                 `json:"lembar_ke"`
	TanggalDikeluarkan     string                 `json:"tanggal_dikeluarkan"`
	TempatDikeluarkan      string                 `json:"tempat_dikeluarkan"`
	PegawaiNama            string                 `json:"pegawai_nama"`
	PegawaiLabelIdentitas  string                 `json:"pegawai_label_identitas"`
	PegawaiNomorIdentitas  string                 `json:"pegawai_nomor_identitas"`
	PegawaiPangkatGolongan *string                `json:"pegawai_pangkat_golongan"`
	PegawaiJabatan         string                 `json:"pegawai_jabatan"`
	PegawaiSatuanKerja     string                 `json:"pegawai_satuan_kerja"`
	PengajuNama            string                 `json:"pengaju_nama"`
	PALabel                string                 `json:"pa_label"`
	PemberiPerintah        string                 `json:"pemberi_perintah"`
	TingkatBiaya           string                 `json:"tingkat_biaya"`
	Perihal                string                 `json:"perihal"`
	Maksud                 string                 `json:"maksud"`
	AlatAngkut             string                 `json:"alat_angkut"`
	TempatBerangkat        string                 `json:"tempat_berangkat"`
	TempatTujuan           string                 `json:"tempat_tujuan"`
	LokasiTujuanLengkap    string                 `json:"lokasi_tujuan_lengkap"`
	TanggalBerangkat       string                 `json:"tanggal_berangkat"`
	TanggalKembali         string                 `json:"tanggal_kembali"`
	LamaHari               int                    `json:"lama_hari"`
	Pengikut               []SppdPengikutResponse `json:"pengikut"`
	PembebananSKPD         string                 `json:"pembebanan_skpd"`
	KodeSubKegiatan        string                 `json:"kode_sub_kegiatan"`
	NamaSubKegiatan        string                 `json:"nama_sub_kegiatan"`
	KodeRekening           string                 `json:"kode_rekening"`
	KeteranganLain         string                 `json:"keterangan_lain"`
	PenandatanganLabel     string                 `json:"penandatangan_label"`
	PenandatanganNama      string                 `json:"penandatangan_nama"`
	PenandatanganPangkat   *string                `json:"penandatangan_pangkat"`
	PenandatanganNIP       string                 `json:"penandatangan_nip"`
	Status                 string                 `json:"status"`
	AlasanBatal            string                 `json:"alasan_batal"`
	AlasanAudit            string                 `json:"alasan_audit"`
	SubmittedAt            *string                `json:"submitted_at"`
	SubmittedBy            *int                   `json:"submitted_by"`
	CatatanRevisi          string                 `json:"catatan_revisi"`
	PublishedAt            *string                `json:"published_at"`
	PublishedBy            *int                   `json:"published_by"`
	KodeKlasifikasi        string                 `json:"kode_klasifikasi"`
	KodeInstansi           string                 `json:"kode_instansi,omitempty"`
	TanggalSurat           string                 `json:"tanggal_surat"`
	NomorUrut              *int                   `json:"nomor_urut"`
	NomorUrutFormatted     string                 `json:"nomor_urut_formatted"`
	NomorLengkap           string                 `json:"nomor_lengkap"`
	NomorStatus            string                 `json:"nomor_status"`
	CreatedBy              *int                   `json:"created_by"`
	UpdatedBy              *int                   `json:"updated_by"`
	CreatedAt              string                 `json:"created_at"`
	UpdatedAt              string                 `json:"updated_at"`
	Warnings               []string               `json:"warnings"`
}

type SppdListResponse struct {
	Data       []SppdResponse `json:"data"`
	Pagination Pagination     `json:"pagination"`
}

type SppdBatchResponse struct {
	Data     []SppdResponse `json:"data"`
	Warnings []string       `json:"warnings"`
}

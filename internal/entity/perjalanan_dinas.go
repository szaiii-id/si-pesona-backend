package entity

import "time"

type SppdRincianBiayaItem struct {
	ID                int64   `json:"id"`
	RincianBiayaID    int64   `json:"rincian_biaya_id"`
	Urutan            int     `json:"urutan"`
	UraianBiaya       string  `json:"uraian_biaya"`
	Qty               float64 `json:"qty"`
	Satuan            string  `json:"satuan"`
	TarifSatuan       int64   `json:"tarif_satuan"`
	Jumlah            int64   `json:"jumlah"`
	NilaiBuktiRiil    *int64  `json:"nilai_bukti_riil"`
	Keterangan        string  `json:"keterangan"`
	IsPengeluaranRiil bool    `json:"is_pengeluaran_riil"`
}

type SppdRincianBiaya struct {
	ID                 int64      `json:"id"`
	SPPDID             int64      `json:"sppd_id"`
	KwitansiID         *int64     `json:"kwitansi_id"`
	TanggalLampiran    time.Time  `json:"tanggal_lampiran"`
	TotalBiaya         int64      `json:"total_biaya"`
	UangDibayarSemula  int64      `json:"uang_dibayar_semula"`
	SisaKurangLebih    int64      `json:"sisa_kurang_lebih"`
	KotaTandaTerima    string     `json:"kota_tanda_terima"`
	TanggalTandaTerima *time.Time `json:"tanggal_tanda_terima"`

	BendaharaPegawaiID      *int    `json:"bendahara_pegawai_id"`
	BendaharaNama           string  `json:"bendahara_nama"`
	BendaharaNIP            string  `json:"bendahara_nip"`
	PenerimaPegawaiID       *int    `json:"penerima_pegawai_id"`
	PenerimaNama            string  `json:"penerima_nama"`
	PenerimaLabelIdentitas  string  `json:"penerima_label_identitas"`
	PenerimaNomorIdentitas  string  `json:"penerima_nomor_identitas"`
	PenerimaPangkatGolongan *string `json:"penerima_pangkat_golongan"`
	PALabel                 string  `json:"pa_label"`
	PANama                  string  `json:"pa_nama"`
	PAPangkatGolongan       *string `json:"pa_pangkat_golongan"`
	PANIP                   string  `json:"pa_nip"`

	Status        string    `json:"status"`
	CatatanRevisi string    `json:"catatan_revisi"`
	CreatedBy     *int      `json:"created_by"`
	UpdatedBy     *int      `json:"updated_by"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Items []SppdRincianBiayaItem `json:"items"`
}

type BuktiPerjalanan struct {
	ID              int64      `json:"id"`
	SuratTugasID    *int64     `json:"surat_tugas_id"`
	KeteranganBukti string     `json:"keterangan_bukti"`
	TanggalBukti    *time.Time `json:"tanggal_bukti"`
	NominalBukti    *int64     `json:"nominal_bukti"`
	NomorReferensi  string     `json:"nomor_referensi"`
	NamaAsli        string     `json:"nama_asli"`
	StoragePath     string     `json:"storage_path"`
	MimeType        string     `json:"mime_type"`
	UkuranBytes     int64      `json:"ukuran_bytes"`
	UploadedBy      *int       `json:"uploaded_by"`
	CreatedAt       time.Time  `json:"created_at"`
	DeletedAt       *time.Time `json:"deleted_at"`
	SPPDIDs         []int64    `json:"sppd_ids"`
	RincianItemIDs  []int64    `json:"rincian_biaya_item_ids"`
}

type Kwitansi struct {
	ID               int64      `json:"id"`
	TahunAnggaran    int        `json:"tahun_anggaran"`
	KodeRekening     string     `json:"kode_rekening"`
	KodeSubKegiatan  string     `json:"kode_sub_kegiatan"`
	NamaSubKegiatan  string     `json:"nama_sub_kegiatan"`
	NoBKU            string     `json:"no_bku"`
	TanggalBKU       *time.Time `json:"tanggal_bku"`
	SudahTerimaDari  string     `json:"sudah_terima_dari"`
	Keperluan        string     `json:"keperluan"`
	JumlahUang       int64      `json:"jumlah_uang"`
	PPN              int64      `json:"ppn"`
	Sisa             int64      `json:"sisa"`
	PPh              int64      `json:"pph"`
	JumlahDibayarkan int64      `json:"jumlah_dibayarkan"`
	KotaKwitansi     string     `json:"kota_kwitansi"`
	TanggalKwitansi  *time.Time `json:"tanggal_kwitansi"`
	TanggalLunas     *time.Time `json:"tanggal_lunas"`

	BendaharaPegawaiID      *int    `json:"bendahara_pegawai_id"`
	BendaharaNama           string  `json:"bendahara_nama"`
	BendaharaNIP            string  `json:"bendahara_nip"`
	PenerimaPegawaiID       *int    `json:"penerima_pegawai_id"`
	PenerimaNama            string  `json:"penerima_nama"`
	PenerimaLabelIdentitas  string  `json:"penerima_label_identitas"`
	PenerimaNomorIdentitas  string  `json:"penerima_nomor_identitas"`
	PenerimaPangkatGolongan *string `json:"penerima_pangkat_golongan"`
	PALabel                 string  `json:"pa_label"`
	PANama                  string  `json:"pa_nama"`
	PAPangkatGolongan       *string `json:"pa_pangkat_golongan"`
	PANIP                   string  `json:"pa_nip"`
	PPTKPegawaiID           *int    `json:"pptk_pegawai_id"`
	PPTKNama                string  `json:"pptk_nama"`
	PPTKNIP                 string  `json:"pptk_nip"`
	// Deprecated: dipertahankan untuk kompatibilitas API; generator kwitansi tidak lagi merender kotak paraf PPK-SKPD.
	TampilkanKotakParafPPK bool `json:"tampilkan_kotak_paraf_ppk"`

	Status          string     `json:"status"`
	AlasanBatal     string     `json:"alasan_batal"`
	CreatedBy       *int       `json:"created_by"`
	UpdatedBy       *int       `json:"updated_by"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	DeletedAt       *time.Time `json:"deleted_at"`
	RincianBiayaIDs []int64    `json:"rincian_biaya_ids"`
}

type LaporanPenandatangan struct {
	PegawaiID *int   `json:"pegawai_id,omitempty"`
	Nama      string `json:"nama"`
	NIP       string `json:"nip"`
	Jabatan   string `json:"jabatan"`
	Urutan    int    `json:"urutan,omitempty"`
}

type LaporanPDFoto struct {
	ID             int64     `json:"id"`
	LaporanPDID    int64     `json:"laporan_pd_id"`
	Urutan         int       `json:"urutan"`
	KeteranganFoto string    `json:"keterangan_foto"`
	StoragePath    string    `json:"storage_path"`
	MimeType       string    `json:"mime_type"`
	UkuranBytes    int64     `json:"ukuran_bytes"`
	CreatedAt      time.Time `json:"created_at"`
	Data           []byte    `json:"-"`
}

type LaporanPD struct {
	ID                   int64                  `json:"id"`
	SuratTugasID         int64                  `json:"surat_tugas_id"`
	DasarItems           []string               `json:"dasar_items"`
	TanggalTempat        string                 `json:"tanggal_tempat"`
	Keperluan            string                 `json:"keperluan"`
	HasilLaporan         string                 `json:"hasil_laporan"`
	TindakLanjut         string                 `json:"tindak_lanjut"`
	PenandatanganPeserta []LaporanPenandatangan `json:"penandatangan_peserta"`
	CreatedBy            *int                   `json:"created_by"`
	UpdatedBy            *int                   `json:"updated_by"`
	CreatedAt            time.Time              `json:"created_at"`
	UpdatedAt            time.Time              `json:"updated_at"`
	Foto                 []LaporanPDFoto        `json:"foto"`
}

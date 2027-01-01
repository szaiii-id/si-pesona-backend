package dto

type RincianBiayaItemRequest struct {
	UraianBiaya       string  `json:"uraian_biaya" validate:"required,max=5000"`
	Qty               float64 `json:"qty" validate:"required,gt=0"`
	Satuan            string  `json:"satuan" validate:"omitempty,max=100"`
	TarifSatuan       int64   `json:"tarif_satuan" validate:"min=0"`
	NilaiBuktiRiil    *int64  `json:"nilai_bukti_riil" validate:"omitempty,min=0"`
	Keterangan        string  `json:"keterangan" validate:"omitempty,max=2000"`
	IsPengeluaranRiil bool    `json:"is_pengeluaran_riil"`
}

type RincianBiayaRequest struct {
	TanggalLampiran         string                    `json:"tanggal_lampiran" validate:"required,datetime=2006-01-02"`
	UangDibayarSemula       int64                     `json:"uang_dibayar_semula" validate:"min=0"`
	KotaTandaTerima         string                    `json:"kota_tanda_terima" validate:"omitempty,max=200"`
	TanggalTandaTerima      string                    `json:"tanggal_tanda_terima" validate:"omitempty,datetime=2006-01-02"`
	BendaharaPegawaiID      *int                      `json:"bendahara_pegawai_id" validate:"omitempty,min=1"`
	BendaharaNama           string                    `json:"bendahara_nama" validate:"omitempty,max=200"`
	BendaharaNIP            string                    `json:"bendahara_nip" validate:"omitempty,max=100"`
	PenerimaPegawaiID       *int                      `json:"penerima_pegawai_id" validate:"omitempty,min=1"`
	PenerimaNama            string                    `json:"penerima_nama" validate:"omitempty,max=200"`
	PenerimaLabelIdentitas  string                    `json:"penerima_label_identitas" validate:"omitempty,max=100"`
	PenerimaNomorIdentitas  string                    `json:"penerima_nomor_identitas" validate:"omitempty,max=100"`
	PenerimaPangkatGolongan *string                   `json:"penerima_pangkat_golongan" validate:"omitempty,max=200"`
	PALabel                 string                    `json:"pa_label" validate:"omitempty,max=200"`
	PANama                  string                    `json:"pa_nama" validate:"omitempty,max=200"`
	PAPangkatGolongan       *string                   `json:"pa_pangkat_golongan" validate:"omitempty,max=200"`
	PANIP                   string                    `json:"pa_nip" validate:"omitempty,max=100"`
	Items                   []RincianBiayaItemRequest `json:"items" validate:"omitempty,dive"`
}

type RevisiRincianRequest struct {
	CatatanRevisi string `json:"catatan_revisi" validate:"required,max=5000"`
}

type RincianBiayaItemResponse struct {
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

type RincianBiayaResponse struct {
	ID                        int64                      `json:"id"`
	SPPDID                    int64                      `json:"sppd_id"`
	KwitansiID                *int64                     `json:"kwitansi_id"`
	TanggalLampiran           string                     `json:"tanggal_lampiran"`
	TotalBiaya                int64                      `json:"total_biaya"`
	UangDibayarSemula         int64                      `json:"uang_dibayar_semula"`
	SisaKurangLebih           int64                      `json:"sisa_kurang_lebih"`
	KotaTandaTerima           string                     `json:"kota_tanda_terima"`
	TanggalTandaTerima        string                     `json:"tanggal_tanda_terima"`
	BendaharaPegawaiID        *int                       `json:"bendahara_pegawai_id"`
	BendaharaNama             string                     `json:"bendahara_nama"`
	BendaharaNIP              string                     `json:"bendahara_nip"`
	PenerimaPegawaiID         *int                       `json:"penerima_pegawai_id"`
	PenerimaNama              string                     `json:"penerima_nama"`
	PenerimaLabelIdentitas    string                     `json:"penerima_label_identitas"`
	PenerimaNomorIdentitas    string                     `json:"penerima_nomor_identitas"`
	PenerimaPangkatGolongan   *string                    `json:"penerima_pangkat_golongan"`
	PALabel                   string                     `json:"pa_label"`
	PANama                    string                     `json:"pa_nama"`
	PAPangkatGolongan         *string                    `json:"pa_pangkat_golongan"`
	PANIP                     string                     `json:"pa_nip"`
	Status                    string                     `json:"status"`
	CatatanRevisi             string                     `json:"catatan_revisi"`
	Items                     []RincianBiayaItemResponse `json:"items"`
	JumlahItemPengeluaranRiil int                        `json:"jumlah_item_pengeluaran_riil"`
	CreatedBy                 *int                       `json:"created_by"`
	UpdatedBy                 *int                       `json:"updated_by"`
	CreatedAt                 string                     `json:"created_at"`
	UpdatedAt                 string                     `json:"updated_at"`
	Warnings                  []string                   `json:"warnings"`
}

type BuktiPerjalananResponse struct {
	ID              int64    `json:"id"`
	SuratTugasID    *int64   `json:"surat_tugas_id"`
	KeteranganBukti string   `json:"keterangan_bukti"`
	TanggalBukti    string   `json:"tanggal_bukti"`
	NominalBukti    *int64   `json:"nominal_bukti"`
	NomorReferensi  string   `json:"nomor_referensi"`
	NamaAsli        string   `json:"nama_asli"`
	MimeType        string   `json:"mime_type"`
	UkuranBytes     int64    `json:"ukuran_bytes"`
	UploadedBy      *int     `json:"uploaded_by"`
	CreatedAt       string   `json:"created_at"`
	SPPDIDs         []int64  `json:"sppd_ids"`
	RincianItemIDs  []int64  `json:"rincian_biaya_item_ids"`
	Warnings        []string `json:"warnings"`
}

type TautkanBuktiRequest struct {
	SPPDIDs            []int64 `json:"sppd_ids" validate:"required,min=1,dive,min=1"`
	RincianBiayaItemID *int64  `json:"rincian_biaya_item_id" validate:"omitempty,min=1"`
}

type KwitansiRequest struct {
	TahunAnggaran           int     `json:"tahun_anggaran" validate:"required,min=1900,max=2200"`
	KodeRekening            string  `json:"kode_rekening" validate:"omitempty,max=100"`
	KodeSubKegiatan         string  `json:"kode_sub_kegiatan" validate:"omitempty,max=100"`
	NamaSubKegiatan         string  `json:"nama_sub_kegiatan" validate:"omitempty,max=500"`
	NoBKU                   string  `json:"no_bku" validate:"omitempty,max=200"`
	TanggalBKU              string  `json:"tanggal_bku" validate:"omitempty,datetime=2006-01-02"`
	SudahTerimaDari         string  `json:"sudah_terima_dari" validate:"omitempty,max=500"`
	Keperluan               string  `json:"keperluan" validate:"omitempty,max=5000"`
	JumlahUang              int64   `json:"jumlah_uang" validate:"min=0"`
	PPN                     int64   `json:"ppn" validate:"min=0"`
	PPh                     int64   `json:"pph" validate:"min=0"`
	KotaKwitansi            string  `json:"kota_kwitansi" validate:"omitempty,max=200"`
	TanggalKwitansi         string  `json:"tanggal_kwitansi" validate:"omitempty,datetime=2006-01-02"`
	TanggalLunas            string  `json:"tanggal_lunas" validate:"omitempty,datetime=2006-01-02"`
	BendaharaPegawaiID      *int    `json:"bendahara_pegawai_id" validate:"omitempty,min=1"`
	BendaharaNama           string  `json:"bendahara_nama" validate:"omitempty,max=200"`
	BendaharaNIP            string  `json:"bendahara_nip" validate:"omitempty,max=100"`
	PenerimaPegawaiID       *int    `json:"penerima_pegawai_id" validate:"omitempty,min=1"`
	PenerimaNama            string  `json:"penerima_nama" validate:"omitempty,max=200"`
	PenerimaLabelIdentitas  string  `json:"penerima_label_identitas" validate:"omitempty,max=100"`
	PenerimaNomorIdentitas  string  `json:"penerima_nomor_identitas" validate:"omitempty,max=100"`
	PenerimaPangkatGolongan *string `json:"penerima_pangkat_golongan" validate:"omitempty,max=200"`
	PALabel                 string  `json:"pa_label" validate:"omitempty,max=200"`
	PANama                  string  `json:"pa_nama" validate:"omitempty,max=200"`
	PAPangkatGolongan       *string `json:"pa_pangkat_golongan" validate:"omitempty,max=200"`
	PANIP                   string  `json:"pa_nip" validate:"omitempty,max=100"`
	PPTKPegawaiID           *int    `json:"pptk_pegawai_id" validate:"omitempty,min=1"`
	PPTKNama                string  `json:"pptk_nama" validate:"omitempty,max=200"`
	PPTKNIP                 string  `json:"pptk_nip" validate:"omitempty,max=100"`
	// Deprecated: diterima untuk kompatibilitas klien lama; tidak lagi memengaruhi dokumen.
	TampilkanKotakParafPPK *bool   `json:"tampilkan_kotak_paraf_ppk"`
	RincianBiayaIDs        []int64 `json:"rincian_biaya_ids" validate:"omitempty,dive,min=1"`
}

type SetKwitansiRincianRequest struct {
	RincianBiayaIDs []int64 `json:"rincian_biaya_ids" validate:"omitempty,dive,min=1"`
}

type LunaskanKwitansiRequest struct {
	NoBKU        string `json:"no_bku" validate:"required,max=200"`
	TanggalBKU   string `json:"tanggal_bku" validate:"required,datetime=2006-01-02"`
	TanggalLunas string `json:"tanggal_lunas" validate:"omitempty,datetime=2006-01-02"`
}

type BatalKwitansiRequest struct {
	AlasanBatal string `json:"alasan_batal" validate:"required,max=2000"`
}

type KwitansiResponse struct {
	ID                      int64   `json:"id"`
	TahunAnggaran           int     `json:"tahun_anggaran"`
	KodeRekening            string  `json:"kode_rekening"`
	KodeSubKegiatan         string  `json:"kode_sub_kegiatan"`
	NamaSubKegiatan         string  `json:"nama_sub_kegiatan"`
	NoBKU                   string  `json:"no_bku"`
	TanggalBKU              string  `json:"tanggal_bku"`
	SudahTerimaDari         string  `json:"sudah_terima_dari"`
	Keperluan               string  `json:"keperluan"`
	JumlahUang              int64   `json:"jumlah_uang"`
	PPN                     int64   `json:"ppn"`
	Sisa                    int64   `json:"sisa"`
	PPh                     int64   `json:"pph"`
	JumlahDibayarkan        int64   `json:"jumlah_dibayarkan"`
	KotaKwitansi            string  `json:"kota_kwitansi"`
	TanggalKwitansi         string  `json:"tanggal_kwitansi"`
	TanggalLunas            string  `json:"tanggal_lunas"`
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
	// Deprecated: selalu dipertahankan untuk kompatibilitas respons; dokumen tidak lagi merender kotak paraf PPK-SKPD.
	TampilkanKotakParafPPK bool     `json:"tampilkan_kotak_paraf_ppk"`
	Status                 string   `json:"status"`
	AlasanBatal            string   `json:"alasan_batal"`
	RincianBiayaIDs        []int64  `json:"rincian_biaya_ids"`
	CreatedBy              *int     `json:"created_by"`
	UpdatedBy              *int     `json:"updated_by"`
	CreatedAt              string   `json:"created_at"`
	UpdatedAt              string   `json:"updated_at"`
	Warnings               []string `json:"warnings"`
}

type KwitansiListResponse struct {
	Data       []KwitansiResponse `json:"data"`
	Pagination Pagination         `json:"pagination"`
}

type LaporanPenandatanganRequest struct {
	PegawaiID *int   `json:"pegawai_id" validate:"omitempty,min=1"`
	Nama      string `json:"nama" validate:"required,max=200"`
	NIP       string `json:"nip" validate:"omitempty,max=100"`
	Jabatan   string `json:"jabatan" validate:"omitempty,max=255"`
	Urutan    int    `json:"urutan" validate:"omitempty,min=0"`
}

type LaporanPDRequest struct {
	DasarItems           []string                      `json:"dasar_items" validate:"omitempty,dive,max=2000"`
	TanggalTempat        string                        `json:"tanggal_tempat" validate:"omitempty,max=500"`
	Keperluan            string                        `json:"keperluan" validate:"omitempty,max=5000"`
	HasilLaporan         string                        `json:"hasil_laporan" validate:"omitempty,max=10000"`
	TindakLanjut         string                        `json:"tindak_lanjut" validate:"omitempty,max=5000"`
	PenandatanganPeserta []LaporanPenandatanganRequest `json:"penandatangan_peserta" validate:"omitempty,dive"`
}

type LaporanPDFotoResponse struct {
	ID             int64  `json:"id"`
	LaporanPDID    int64  `json:"laporan_pd_id"`
	Urutan         int    `json:"urutan"`
	KeteranganFoto string `json:"keterangan_foto"`
	MimeType       string `json:"mime_type"`
	UkuranBytes    int64  `json:"ukuran_bytes"`
	CreatedAt      string `json:"created_at"`
}

type LaporanPDResponse struct {
	ID                   int64                         `json:"id"`
	SuratTugasID         int64                         `json:"surat_tugas_id"`
	DasarItems           []string                      `json:"dasar_items"`
	TanggalTempat        string                        `json:"tanggal_tempat"`
	Keperluan            string                        `json:"keperluan"`
	HasilLaporan         string                        `json:"hasil_laporan"`
	TindakLanjut         string                        `json:"tindak_lanjut"`
	PenandatanganPeserta []LaporanPenandatanganRequest `json:"penandatangan_peserta"`
	Foto                 []LaporanPDFotoResponse       `json:"foto"`
	CreatedBy            *int                          `json:"created_by"`
	UpdatedBy            *int                          `json:"updated_by"`
	CreatedAt            string                        `json:"created_at"`
	UpdatedAt            string                        `json:"updated_at"`
}

type LaporanPDFotoRequest struct {
	KeteranganFoto string `json:"keterangan_foto" validate:"required,max=2000"`
	Urutan         int    `json:"urutan" validate:"omitempty,min=1"`
}

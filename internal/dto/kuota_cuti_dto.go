package dto

// ==========================================
// REQUEST
// ==========================================

// UpdateKuotaCutiRequest — payload PUT /kuota-cuti/{id}
// Hanya untuk override manual oleh admin.
type UpdateKuotaCutiRequest struct {
	KuotaAwal   int `json:"kuota_awal" validate:"min=0"`
	CarryOverN1 int `json:"carry_over_n1" validate:"min=0"`
	CarryOverN2 int `json:"carry_over_n2" validate:"min=0"`
	Terpakai    int `json:"terpakai" validate:"min=0"`
}

// TriggerCarryOverRequest — payload POST /kuota-cuti/carry-over
type TriggerCarryOverRequest struct {
	Tahun int `json:"tahun" validate:"required,min=2000,max=2100"`
}

// ==========================================
// RESPONSE
// ==========================================

// KuotaCutiResponse — response untuk 1 kuota cuti
type KuotaCutiResponse struct {
	ID              int    `json:"id"`
	PegawaiID       int    `json:"pegawai_id"`
	NamaPegawai     string `json:"nama_pegawai"`
	NIP             string `json:"nip"`
	SatuanKerja     string `json:"satuan_kerja"`
	KategoriPegawai string `json:"kategori_pegawai"`
	JenisCutiID     int    `json:"jenis_cuti_id"`
	KodeJenisCuti   string `json:"kode_jenis_cuti"`
	NamaJenisCuti   string `json:"nama_jenis_cuti"`
	Tahun           int    `json:"tahun"`

	// Kuota
	KuotaAwal   int `json:"kuota_awal"`
	CarryOverN1 int `json:"carry_over_n1"`
	CarryOverN2 int `json:"carry_over_n2"`
	Terpakai    int `json:"terpakai"`
	Sisa        int `json:"sisa"`

	// Flag
	IsManualOverride bool `json:"is_manual_override"`

	// Audit
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// KuotaCutiListResponse — response untuk list kuota cuti
type KuotaCutiListResponse struct {
	Data       []KuotaCutiResponse `json:"data"`
	Pagination Pagination          `json:"pagination"`
}

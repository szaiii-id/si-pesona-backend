package dto

// ==========================================
// REQUEST
// ==========================================

// CreateJenisCutiRequest — payload POST /jenis-cuti
type CreateJenisCutiRequest struct {
	Kode       string `json:"kode" validate:"required,max=20"`
	Nama       string `json:"nama" validate:"required,max=100"`
	Keterangan string `json:"keterangan" validate:"omitempty"`
	IsActive   *bool  `json:"is_active" validate:"omitempty"`

	// Kuota per kategori (wajib minimal 1)
	Kuota []JenisCutiKuotaRequest `json:"kuota" validate:"required,min=1,dive"`
}

// UpdateJenisCutiRequest — payload PUT /jenis-cuti/{id}
type UpdateJenisCutiRequest struct {
	Kode       string `json:"kode" validate:"required,max=20"`
	Nama       string `json:"nama" validate:"required,max=100"`
	Keterangan string `json:"keterangan" validate:"omitempty"`
	IsActive   *bool  `json:"is_active" validate:"omitempty"`

	Kuota []JenisCutiKuotaRequest `json:"kuota" validate:"required,min=1,dive"`
}

// JenisCutiKuotaRequest — kuota per kategori
type JenisCutiKuotaRequest struct {
	KategoriPegawai          string `json:"kategori_pegawai" validate:"required,oneof=PNS PPPK PJLP"`
	KuotaDefault             int    `json:"kuota_default" validate:"min=0"`
	ButuhMasaKerjaMin        int    `json:"butuh_masa_kerja_min" validate:"min=0"`
	MenghanguskanCutiTahunan bool   `json:"menghanguskan_cuti_tahunan"`
}

// ==========================================
// RESPONSE
// ==========================================

// JenisCutiResponse — response untuk 1 jenis cuti
type JenisCutiResponse struct {
	ID         int                      `json:"id"`
	Kode       string                   `json:"kode"`
	Nama       string                   `json:"nama"`
	Keterangan string                   `json:"keterangan"`
	IsActive   bool                     `json:"is_active"`
	Kuota      []JenisCutiKuotaResponse `json:"kuota"`
	CreatedAt  string                   `json:"created_at"`
	UpdatedAt  string                   `json:"updated_at"`
}

// JenisCutiKuotaResponse — response kuota per kategori
type JenisCutiKuotaResponse struct {
	ID                       int    `json:"id"`
	KategoriPegawai          string `json:"kategori_pegawai"`
	KuotaDefault             int    `json:"kuota_default"`
	ButuhMasaKerjaMin        int    `json:"butuh_masa_kerja_min"`
	MenghanguskanCutiTahunan bool   `json:"menghanguskan_cuti_tahunan"`
}

// JenisCutiListResponse — response untuk list jenis cuti
type JenisCutiListResponse struct {
	Data []JenisCutiResponse `json:"data"`
}

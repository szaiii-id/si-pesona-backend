package dto

// ==========================================
// REQUEST
// ==========================================

// CreateSatuanKerjaRequest — bikin satker baru
type CreateSatuanKerjaRequest struct {
	NamaSatuanKerja string `json:"nama_satuan_kerja" validate:"required,min=3,max=255"`
	Alias           string `json:"alias" validate:"omitempty,max=50"`
	ParentID        *int64 `json:"parent_id" validate:"omitempty,min=1"`
}

// UpdateSatuanKerjaRequest — edit satker
type UpdateSatuanKerjaRequest struct {
	NamaSatuanKerja string `json:"nama_satuan_kerja" validate:"required,min=3,max=255"`
	Alias           string `json:"alias" validate:"omitempty,max=50"`
	ParentID        *int64 `json:"parent_id" validate:"omitempty,min=1"`
}

// ==========================================
// RESPONSE
// ==========================================

// SatuanKerjaResponse — data satker (flat)
type SatuanKerjaResponse struct {
	ID              int64   `json:"id"`
	NamaSatuanKerja string  `json:"nama_satuan_kerja"`
	Alias           *string `json:"alias"`
	ParentID        *int64  `json:"parent_id"`
	ParentNama      *string `json:"parent_nama,omitempty"`
	ParentAlias     *string `json:"parent_alias,omitempty"`
	ChildCount      int     `json:"child_count"`
	PegawaiCount    int     `json:"pegawai_count"`
}

// SatuanKerjaTreeResponse — data satker (tree, dengan children)
type SatuanKerjaTreeResponse struct {
	ID              int64                      `json:"id"`
	NamaSatuanKerja string                     `json:"nama_satuan_kerja"`
	Alias           *string                    `json:"alias"`
	ParentID        *int64                     `json:"parent_id"`
	ChildCount      int                        `json:"child_count"`
	PegawaiCount    int                        `json:"pegawai_count"`
	Children        []*SatuanKerjaTreeResponse `json:"children"`
}

// SatuanKerjaListResponse — list satker (flat)
type SatuanKerjaListResponse struct {
	Data []SatuanKerjaResponse `json:"data"`
}

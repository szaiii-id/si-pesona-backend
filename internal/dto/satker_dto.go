package dto

type CreateSatkerRequest struct {
	NamaSatuanKerja string `json:"nama_satuan_kerja" validate:"required,min=3,max=100"`
	Alias           string `json:"alias" validate:"omitempty,max=50"`
}

type UpdateSatkerRequest struct {
	NamaSatuanKerja string `json:"nama_satuan_kerja" validate:"required,min=3,max=100"`
	Alias           string `json:"alias" validate:"omitempty,max=50"`
}

type SatkerResponse struct {
	ID              int64  `json:"id"`
	NamaSatuanKerja string `json:"nama_satuan_kerja"`
	Alias           string `json:"alias"`
}

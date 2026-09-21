package dto

type JenisRequest struct {
	NamaJenis string `json:"nama_jenis" validate:"required"`
}

type JenisResponse struct {
	ID        int    `json:"id"`
	NamaJenis string `json:"nama_jenis"`
}

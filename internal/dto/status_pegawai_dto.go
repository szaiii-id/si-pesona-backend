package dto

type CreateStatusPegawaiRequest struct {
	NamaStatus string `json:"nama_status" validate:"required"`
}

type UpdateStatusPegawaiRequest struct {
	NamaStatus string `json:"nama_status" validate:"required"`
}

type StatusPegawaiResponse struct {
	ID         int    `json:"id"`
	NamaStatus string `json:"nama_status"`
}

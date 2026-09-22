package dto

type CreateJabatanRequest struct {
	NamaJabatan string `json:"nama_jabatan" validate:"required"`
	JenisID     int    `json:"jenis_id" validate:"required"`
	EselonID    int    `json:"eselon_id" validate:"required"`
}

type UpdateJabatanRequest struct {
	NamaJabatan string `json:"nama_jabatan" validate:"required"`
	JenisID     int    `json:"jenis_id" validate:"required"`
	EselonID    int    `json:"eselon_id" validate:"required"`
}

type JabatanResponse struct {
	ID          int    `json:"id"`
	NamaJabatan string `json:"nama_jabatan"`
	JenisID     int    `json:"jenis_id"`
	EselonID    int    `json:"eselon_id"`
}

package dto

type EselonRequest struct {
	NamaEselon string `json:"nama_eselon" validate:"required"`
}

type EselonResponse struct {
	ID         int    `json:"id"`
	NamaEselon string `json:"nama_eselon"`
}

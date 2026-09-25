package dto

type EselonRequest struct {
	NamaEselon string `json:"nama_eselon" validate:"required,max=100"`
	Tingkat    int    `json:"tingkat" validate:"required,min=1,max=10"`
}

type EselonResponse struct {
	ID         int    `json:"id"`
	NamaEselon string `json:"nama_eselon"`
	Tingkat    int    `json:"tingkat"`
}

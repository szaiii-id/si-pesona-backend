package dto

type CreateGolonganRequest struct {
	Kategori    string `json:"kategori" validate:"required"`
	KodeRuang   string `json:"kode_ruang" validate:"required"`
	NamaPangkat string `json:"nama_pangkat"`
	Keterangan  string `json:"keterangan"`
}

type UpdateGolonganRequest struct {
	Kategori    string `json:"kategori" validate:"required"`
	KodeRuang   string `json:"kode_ruang" validate:"required"`
	NamaPangkat string `json:"nama_pangkat"`
	Keterangan  string `json:"keterangan"`
}

type GolonganResponse struct {
	ID          int    `json:"id"`
	Kategori    string `json:"kategori"`
	KodeRuang   string `json:"kode_ruang"`
	NamaPangkat string `json:"nama_pangkat"`
	Keterangan  string `json:"keterangan"`
}

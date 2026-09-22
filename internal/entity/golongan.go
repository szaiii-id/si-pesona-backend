package entity

type Golongan struct {
	ID          int    `json:"id"`
	Kategori    string `json:"kategori"`
	KodeRuang   string `json:"kode_ruang"`
	NamaPangkat string `json:"nama_pangkat"`
	Keterangan  string `json:"keterangan"`
}

package entity

type Eselon struct {
	ID         int    `json:"id"`
	NamaEselon string `json:"nama_eselon"`
	Tingkat    int    `json:"tingkat"`
}

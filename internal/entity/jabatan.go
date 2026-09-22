package entity

type Jabatan struct {
	ID          int    `json:"id"`
	NamaJabatan string `json:"nama_jabatan"`
	JenisID     int    `json:"jenis_id"`
	EselonID    int    `json:"eselon_id"`
}

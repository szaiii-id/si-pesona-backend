package dto

type BundleSPJCheckItem struct {
	Kode   string `json:"kode"`
	Label  string `json:"label"`
	Status string `json:"status"` // ok | warning | error
	Pesan  string `json:"pesan,omitempty"`
}

type BundleSPJCheckResponse struct {
	Unit     string                `json:"unit"` // sppd | spt
	ID       int64                 `json:"id"`
	Siap     bool                  `json:"siap"`
	Nomor    string                `json:"nomor,omitempty"`
	Tahun    int                   `json:"tahun"`
	NamaFile string                `json:"nama_file"`
	Items    []BundleSPJCheckItem  `json:"items"`
}

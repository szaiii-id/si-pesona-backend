package entity

import "time"

type JenisSurat struct {
	ID                     int64     `json:"id"`
	Kode                   string    `json:"kode"`
	NamaLabel              string    `json:"nama_label"`
	ModePenomoran          string    `json:"mode_penomoran"`
	NomorAwal              int       `json:"nomor_awal"`
	KodeKlasifikasiDefault string    `json:"kode_klasifikasi_default"`
	KodeInstansiOverride   *string   `json:"kode_instansi_override"`
	FormatTemplate         string    `json:"format_template"`
	Aktif                  bool      `json:"aktif"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
	UpdatedBy              *int      `json:"updated_by"`
}

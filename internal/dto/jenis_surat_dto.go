package dto

type JenisSuratResponse struct {
	ID                     int64   `json:"id"`
	Kode                   string  `json:"kode"`
	NamaLabel              string  `json:"nama_label"`
	ModePenomoran          string  `json:"mode_penomoran"`
	NomorAwal              int     `json:"nomor_awal"`
	KodeKlasifikasiDefault string  `json:"kode_klasifikasi_default"`
	KodeInstansiOverride   *string `json:"kode_instansi_override"`
	FormatTemplate         string  `json:"format_template"`
	Aktif                  bool    `json:"aktif"`
	CreatedAt              string  `json:"created_at"`
	UpdatedAt              string  `json:"updated_at"`
}

type JenisSuratListResponse struct {
	Data []JenisSuratResponse `json:"data"`
}

type UpdateJenisSuratRequest struct {
	NamaLabel              string  `json:"nama_label" validate:"required,max=150"`
	ModePenomoran          string  `json:"mode_penomoran" validate:"required,oneof=auto manual"`
	NomorAwal              int     `json:"nomor_awal" validate:"required,min=1"`
	KodeKlasifikasiDefault string  `json:"kode_klasifikasi_default" validate:"omitempty,max=100"`
	KodeInstansiOverride   *string `json:"kode_instansi_override" validate:"omitempty,max=50"`
	FormatTemplate         string  `json:"format_template" validate:"required,max=255"`
	Aktif                  *bool   `json:"aktif"`
}

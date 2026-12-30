package dto

// LampiranCutiResponse — metadata lampiran (tanpa isi file).
type LampiranCutiResponse struct {
	ID              int64  `json:"id"`
	PengajuanCutiID int    `json:"pengajuan_cuti_id"`
	Kategori        string `json:"kategori"`
	NamaAsli        string `json:"nama_asli"`
	MimeType        string `json:"mime_type"`
	Ukuran          int64  `json:"ukuran"`
	CreatedAt       string `json:"created_at"`
}

// FormSchemaResponse — schema form dinamis per jenis cuti.
type FormSchemaResponse struct {
	JenisCutiID   int                 `json:"jenis_cuti_id"`
	Kode          string              `json:"kode"`
	Nama          string              `json:"nama"`
	SchemaVersion int                 `json:"schema_version"`
	SatuanDurasi  string              `json:"satuan_durasi"`
	Fields        []FormFieldResponse `json:"fields"`
	Attachments   []AttachmentRuleDTO `json:"attachments"`
}

type FormFieldResponse struct {
	Key         string           `json:"key"`
	Label       string           `json:"label"`
	Type        string           `json:"type"`
	Required    bool             `json:"required"`
	Options     []FieldOptionDTO `json:"options,omitempty"`
	Placeholder string           `json:"placeholder,omitempty"`
	Help        string           `json:"help,omitempty"`
}

type FieldOptionDTO struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type AttachmentRuleDTO struct {
	Kategori  string   `json:"kategori"`
	Label     string   `json:"label"`
	Required  bool     `json:"required"`
	Accept    []string `json:"accept"`
	MaxSizeMB int      `json:"max_size_mb"`
}

package entity

import "time"

// ==========================================
// ENTITY: SatuanKerja
// ==========================================
// Hierarki: parent_id → self-reference (nullable)
// Soft delete: deleted_at (nullable)
type SatuanKerja struct {
	ID              int64      `json:"id"`
	NamaSatuanKerja string     `json:"nama_satuan_kerja"`
	Alias           *string    `json:"alias"`
	ParentID        *int64     `json:"parent_id"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	DeletedAt       *time.Time `json:"deleted_at"`

	// Field tambahan (dari JOIN / computed)
	ParentNama   *string `json:"parent_nama,omitempty"`
	ParentAlias  *string `json:"parent_alias,omitempty"`
	ChildCount   int     `json:"child_count"`
	PegawaiCount int     `json:"pegawai_count"`
}

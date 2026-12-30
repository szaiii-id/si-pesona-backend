package entity

import "time"

// PengajuanCutiLampiran menyimpan metadata file lampiran pengajuan cuti.
type PengajuanCutiLampiran struct {
	ID              int64     `json:"id"`
	PengajuanCutiID int       `json:"pengajuan_cuti_id"`
	Kategori        string    `json:"kategori"`
	NamaAsli        string    `json:"nama_asli"`
	Path            string    `json:"path"`
	MimeType        string    `json:"mime_type"`
	Ukuran          int64     `json:"ukuran"`
	CreatedBy       *int      `json:"created_by"`
	CreatedAt       time.Time `json:"created_at"`
}

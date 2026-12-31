package entity

import "time"

type Informasi struct {
	ID        int64
	Kategori  string
	Judul     string
	Deskripsi string
	Catatan   string
	CreatedBy *int
	UpdatedBy *int
	Pembuat   string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
	DeletedBy *int
	Lampiran  []*LampiranInformasi
}

type LampiranInformasi struct {
	ID          int64
	InformasiID int64
	NamaAsli    string
	Path        string
	MimeType    string
	Ukuran      int64
	CreatedBy   *int
	CreatedAt   time.Time
}

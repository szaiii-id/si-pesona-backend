package dto

type CreateInformasiRequest struct {
	Kategori  string `json:"kategori" validate:"required,oneof=pengumuman perpustakaan"`
	Judul     string `json:"judul" validate:"required,min=3,max=200"`
	Deskripsi string `json:"deskripsi" validate:"max=5000"`
	Catatan   string `json:"catatan" validate:"max=1000"`
}

type UpdateInformasiRequest struct {
	Kategori  string `json:"kategori" validate:"required,oneof=pengumuman perpustakaan"`
	Judul     string `json:"judul" validate:"required,min=3,max=200"`
	Deskripsi string `json:"deskripsi" validate:"max=5000"`
	Catatan   string `json:"catatan" validate:"max=1000"`
}

type InformasiResponse struct {
	ID        int64                       `json:"id"`
	Kategori  string                      `json:"kategori"`
	Judul     string                      `json:"judul"`
	Deskripsi string                      `json:"deskripsi"`
	Catatan   string                      `json:"catatan"`
	CreatedBy *int                        `json:"created_by,omitempty"`
	UpdatedBy *int                        `json:"updated_by,omitempty"`
	Pembuat   string                      `json:"pembuat"`
	CreatedAt string                      `json:"created_at"`
	UpdatedAt string                      `json:"updated_at"`
	Lampiran  []LampiranInformasiResponse `json:"lampiran"`
}

type InformasiListResponse struct {
	Data       []InformasiResponse `json:"data"`
	Pagination Pagination          `json:"pagination"`
}

type LampiranInformasiResponse struct {
	ID          int64  `json:"id"`
	InformasiID int64  `json:"informasi_id"`
	NamaAsli    string `json:"nama_asli"`
	MimeType    string `json:"mime_type"`
	Ukuran      int64  `json:"ukuran"`
	CreatedAt   string `json:"created_at"`
}

type InformasiLampiranInput struct {
	NamaAsli string
	Data     []byte
}

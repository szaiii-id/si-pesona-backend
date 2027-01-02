package dto

import "time"

// ==========================================
// REQUEST
// ==========================================

type CreatePegawaiRequest struct {
	// Identitas utama
	NIP           string `json:"nip" validate:"required,min=5,max=30,numeric"`
	Nama          string `json:"nama" validate:"required,min=2,max=150"`
	GelarDepan    string `json:"gelar_depan" validate:"omitempty,max=50"`
	GelarBelakang string `json:"gelar_belakang" validate:"omitempty,max=50"`
	NamaPanggilan string `json:"nama_panggilan" validate:"omitempty,max=50"`

	// Status kepegawaian
	StatusPegawaiID int `json:"status_pegawai_id" validate:"required,min=1"`

	// Profil
	PendidikanAkhir string `json:"pendidikan_akhir" validate:"omitempty,max=50"`
	AvatarURL       string `json:"avatar_url" validate:"omitempty,url"`
	TglBerhenti     string `json:"tgl_berhenti" validate:"omitempty,datetime=2006-01-02"`

	// Akun login (opsional — kalau diisi, buat user)
	Password string `json:"password" validate:"omitempty,min=8,max=100"`
	Role     string `json:"role" validate:"omitempty,oneof=admin pegawai pimpinan"`

	// Golongan (riwayat awal)
	GolonganID      int    `json:"golongan_id" validate:"required,min=1"`
	TMTGolongan     string `json:"tmt_golongan" validate:"required"`
	NomorSKGolongan string `json:"nomor_sk_golongan" validate:"omitempty,max=100"`

	// Jabatan (riwayat awal)
	JabatanID      int    `json:"jabatan_id" validate:"required,min=1"`
	SatuanKerjaID  int    `json:"satuan_kerja_id" validate:"required,min=1"`
	TMTJabatan     string `json:"tmt_jabatan" validate:"required"`
	NomorSKJabatan string `json:"nomor_sk_jabatan" validate:"omitempty,max=100"`
}

type UpdatePegawaiRequest struct {
	StatusPegawaiID int    `json:"status_pegawai_id" validate:"required,min=1"`
	GelarDepan      string `json:"gelar_depan" validate:"omitempty,max=50"`
	Nama            string `json:"nama" validate:"required,min=2,max=150"`
	GelarBelakang   string `json:"gelar_belakang" validate:"omitempty,max=50"`
	NamaPanggilan   string `json:"nama_panggilan" validate:"omitempty,max=50"`
	PendidikanAkhir string `json:"pendidikan_akhir" validate:"omitempty,max=50"`
	AvatarURL       string `json:"avatar_url" validate:"omitempty,url"`
	TglBerhenti     string `json:"tgl_berhenti" validate:"omitempty,datetime=2006-01-02"`
}

// ==========================================
// RESPONSE
// ==========================================

type PegawaiResponse struct {
	ID               int       `json:"id"`
	NIP              string    `json:"nip"`
	Nama             string    `json:"nama"`
	GelarDepan       string    `json:"gelar_depan"`
	GelarBelakang    string    `json:"gelar_belakang"`
	NamaPanggilan    string    `json:"nama_panggilan"`
	SatuanKerjaAlias string    `json:"satuan_kerja_alias"`
	SatuanKerjaNama  string    `json:"satuan_kerja_nama"`
	StatusPegawaiID  int       `json:"status_pegawai_id"`
	StatusPegawai    string    `json:"status_pegawai"`
	PendidikanAkhir  string    `json:"pendidikan_akhir"`
	AvatarURL        string    `json:"avatar_url"`
	TglBerhenti      *string   `json:"tgl_berhenti"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type PegawaiListResponse struct {
	Data       []PegawaiResponse `json:"data"`
	Pagination Pagination        `json:"pagination"`
}

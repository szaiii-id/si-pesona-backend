package entity

import "time"

type Pegawai struct {
	ID               int        `json:"id"`
	NIP              string     `json:"nip"`
	Nama             string     `json:"nama"`
	GelarDepan       string     `json:"gelar_depan"`
	GelarBelakang    string     `json:"gelar_belakang"`
	NamaPanggilan    string     `json:"nama_panggilan"`
	SatuanKerjaAlias string     `json:"satuan_kerja_alias"`
	SatuanKerjaNama  string     `json:"satuan_kerja_nama"`
	StatusPegawaiID  int        `json:"status_pegawai_id"`
	StatusPegawai    string     `json:"status_pegawai"`
	PendidikanAkhir  string     `json:"pendidikan_akhir"`
	AvatarURL        string     `json:"avatar_url"`
	TglBerhenti      *time.Time `json:"tgl_berhenti"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	CreatedBy        *int       `json:"created_by"`
	UpdatedBy        *int       `json:"updated_by"`
	DeletedAt        *time.Time `json:"deleted_at"`
	DeletedBy        *int       `json:"deleted_by"`
}

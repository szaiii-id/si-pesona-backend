package entity

import "time"

type Pegawai struct {
	ID              int        `json:"id"`
	UserID          *int       `json:"user_id"`
	StatusPegawaiID int        `json:"status_pegawai_id"`
	GelarDepan      string     `json:"gelar_depan"`
	NIP             string     `json:"nip"`
	StatusPegawai   string     `json:"status_pegawai"`
	Nama            string     `json:"nama"`
	GelarBelakang   string     `json:"gelar_belakang"`
	NamaPanggilan   string     `json:"nama_panggilan"`
	PendidikanAkhir string     `json:"pendidikan_akhir"`
	AvatarURL       string     `json:"avatar_url"`
	TglBerhenti     *time.Time `json:"tgl_berhenti"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

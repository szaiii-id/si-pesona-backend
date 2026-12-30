package entity

import "time"

type User struct {
	ID                 int        `json:"id"`
	PegawaiID          int        `json:"pegawai_id"`
	Password           string     `json:"-"`
	Role               string     `json:"role"`
	IsActive           bool       `json:"is_active"`
	MustChangePassword bool       `json:"must_change_password"`
	TokenVersion       int        `json:"-"`
	LastLoginAt        *time.Time `json:"last_login_at"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	CreatedBy          *int       `json:"created_by"`
	UpdatedBy          *int       `json:"updated_by"`
	DeletedAt          *time.Time `json:"deleted_at"`
	DeletedBy          *int       `json:"deleted_by"`
	NIP                string     `json:"nip"`
	Nama               string     `json:"nama"`
}

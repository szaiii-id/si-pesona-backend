package entity

import "time"

type AuditNIP struct {
	ID         int       `json:"id"`
	PegawaiID  int       `json:"pegawai_id"`
	NIPLama    string    `json:"nip_lama"`
	NIPBaru    string    `json:"nip_baru"`
	Alasan     string    `json:"alasan"`
	DiubahOleh int       `json:"diubah_oleh"`
	CreatedAt  time.Time `json:"created_at"`

	NamaPengubah string `json:"nama_pengubah,omitempty"`
}

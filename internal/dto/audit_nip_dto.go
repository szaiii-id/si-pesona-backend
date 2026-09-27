package dto

import "time"

// ==========================================
// REQUEST
// ==========================================

type UpdateNIPRequest struct {
	NIP    string `json:"nip" validate:"required,min=5,max=30,numeric"`
	Alasan string `json:"alasan" validate:"required,min=10,max=500"`
}

// ==========================================
// RESPONSE
// ==========================================

type AuditNIPResponse struct {
	ID           int       `json:"id"`
	PegawaiID    int       `json:"pegawai_id"`
	NIPLama      string    `json:"nip_lama"`
	NIPBaru      string    `json:"nip_baru"`
	Alasan       string    `json:"alasan"`
	DiubahOleh   int       `json:"diubah_oleh"`
	NamaPengubah string    `json:"nama_pengubah"`
	CreatedAt    time.Time `json:"created_at"`
}

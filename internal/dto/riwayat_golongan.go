package dto

import "time"

// ==========================================
// RIWAYAT GOLONGAN
// ==========================================

type CreateRiwayatGolonganRequest struct {
	GolonganID  int    `json:"golongan_id" validate:"required,min=1"`
	TMTGolongan string `json:"tmt_golongan" validate:"required"` // format: "2026-01-01"
	NomorSK     string `json:"nomor_sk" validate:"omitempty,max=100"`
	IsActive    bool   `json:"is_active"` // true = jadikan aktif
}

type UpdateRiwayatGolonganRequest struct {
	GolonganID  int    `json:"golongan_id" validate:"required,min=1"`
	TMTGolongan string `json:"tmt_golongan" validate:"required"`
	NomorSK     string `json:"nomor_sk" validate:"omitempty,max=100"`
	IsActive    bool   `json:"is_active"`
}

type RiwayatGolonganResponse struct {
	ID                int       `json:"id"`
	PegawaiID         int       `json:"pegawai_id"`
	GolonganID        int       `json:"golongan_id"`
	GolonganKategori  string    `json:"golongan_kategori"`
	GolonganKodeRuang string    `json:"golongan_kode_ruang"`
	GolonganPangkat   string    `json:"golongan_pangkat"`
	TMTGolongan       time.Time `json:"tmt_golongan"`
	NomorSK           string    `json:"nomor_sk"`
	IsActive          bool      `json:"is_active"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

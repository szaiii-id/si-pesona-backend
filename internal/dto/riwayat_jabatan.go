package dto

import "time"

// ==========================================
// RIWAYAT JABATAN
// ==========================================

type CreateRiwayatJabatanRequest struct {
	JabatanID     int    `json:"jabatan_id" validate:"required,min=1"`
	SatuanKerjaID int    `json:"satuan_kerja_id" validate:"required,min=1"`
	TMTJabatan    string `json:"tmt_jabatan" validate:"required"` // format: "2026-01-01"
	NomorSK       string `json:"nomor_sk" validate:"omitempty,max=100"`
	IsActive      bool   `json:"is_active"`
}

type UpdateRiwayatJabatanRequest struct {
	JabatanID     int    `json:"jabatan_id" validate:"required,min=1"`
	SatuanKerjaID int    `json:"satuan_kerja_id" validate:"required,min=1"`
	TMTJabatan    string `json:"tmt_jabatan" validate:"required"`
	NomorSK       string `json:"nomor_sk" validate:"omitempty,max=100"`
	IsActive      bool   `json:"is_active"`
}

type RiwayatJabatanResponse struct {
	ID              int       `json:"id"`
	PegawaiID       int       `json:"pegawai_id"`
	JabatanID       int       `json:"jabatan_id"`
	JabatanNama     string    `json:"jabatan_nama"`
	SatuanKerjaID   int       `json:"satuan_kerja_id"`
	SatuanKerjaNama string    `json:"satuan_kerja_nama"`
	TMTJabatan      time.Time `json:"tmt_jabatan"`
	NomorSK         string    `json:"nomor_sk"`
	IsActive        bool      `json:"is_active"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

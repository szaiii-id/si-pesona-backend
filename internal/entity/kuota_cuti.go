package entity

import "time"

// ==========================================
// KuotaCuti — tracking kuota cuti per pegawai per tahun per jenis cuti
// ==========================================
type KuotaCuti struct {
	ID          int `json:"id"`
	PegawaiID   int `json:"pegawai_id"`
	JenisCutiID int `json:"jenis_cuti_id"`
	Tahun       int `json:"tahun"`

	// Kuota
	KuotaAwal   int `json:"kuota_awal"`
	CarryOverN1 int `json:"carry_over_n1"`
	CarryOverN2 int `json:"carry_over_n2"`
	Terpakai    int `json:"terpakai"`

	// Flag override
	IsManualOverride bool `json:"is_manual_override"`

	// Audit
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

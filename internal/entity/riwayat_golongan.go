package entity

import "time"

type RiwayatGolongan struct {
	ID          int       `json:"id"`
	PegawaiID   int       `json:"pegawai_id"`
	GolonganID  int       `json:"golongan_id"`
	TMTGolongan time.Time `json:"tmt_golongan"`
	NomorSK     string    `json:"nomor_sk"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	GolonganKategori  string `json:"golongan_kategori,omitempty"`
	GolonganKodeRuang string `json:"golongan_kode_ruang,omitempty"`
	GolonganPangkat   string `json:"golongan_pangkat,omitempty"`
}

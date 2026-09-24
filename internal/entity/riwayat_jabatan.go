package entity

import "time"

type RiwayatJabatan struct {
	ID            int       `json:"id"`
	PegawaiID     int       `json:"pegawai_id"`
	JabatanID     int       `json:"jabatan_id"`
	SatuanKerjaID int       `json:"satuan_kerja_id"`
	TMTJabatan    time.Time `json:"tmt_jabatan"`
	NomorSK       string    `json:"nomor_sk"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	JabatanNama     string `json:"jabatan_nama,omitempty"`
	SatuanKerjaNama string `json:"satuan_kerja_nama,omitempty"`
}

package entity

import "time"

type PengaturanInstansi struct {
	ID                   int        `json:"id"`
	Pemprov              string     `json:"pemprov"`
	Dinas                string     `json:"dinas"`
	Alamat               string     `json:"alamat"`
	Telepon              string     `json:"telepon"`
	Website              string     `json:"website"`
	Email                string     `json:"email"`
	Kota                 string     `json:"kota"`
	KodeKlasifikasiSurat string     `json:"kode_klasifikasi_surat"`
	KodeInstansiSurat    string     `json:"kode_instansi_surat"`
	PejabatAtasJabatan   string     `json:"pejabat_atas_jabatan"`
	PejabatAtasNama      string     `json:"pejabat_atas_nama"`
	PejabatAtasNIP       string     `json:"pejabat_atas_nip"`
	FormulirKepada       string     `json:"formulir_kepada"`
	FormulirCq           string     `json:"formulir_cq"`
	FormulirKotaTujuan   string     `json:"formulir_kota_tujuan"`
	LogoPath             string     `json:"-"`
	LogoMime             string     `json:"-"`
	LogoUpdatedAt        *time.Time `json:"logo_updated_at,omitempty"`
	UpdatedBy            *int       `json:"updated_by,omitempty"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

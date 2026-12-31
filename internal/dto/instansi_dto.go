package dto

import "time"

type UpdateInstansiRequest struct {
	Pemprov                 string `json:"pemprov" validate:"required,max=200"`
	Dinas                   string `json:"dinas" validate:"required,max=200"`
	Alamat                  string `json:"alamat" validate:"required,max=500"`
	Telepon                 string `json:"telepon" validate:"omitempty,max=100"`
	Website                 string `json:"website" validate:"omitempty,max=200"`
	Email                   string `json:"email" validate:"omitempty,email,max=150"`
	Kota                    string `json:"kota" validate:"required,max=100"`
	KodeKlasifikasiSurat    string `json:"kode_klasifikasi_surat" validate:"required,max=50"`
	KodeInstansiSurat       string `json:"kode_instansi_surat" validate:"required,max=50"`
	PejabatAtasJabatan      string `json:"pejabat_atas_jabatan" validate:"omitempty,max=200"`
	PejabatAtasNama         string `json:"pejabat_atas_nama" validate:"omitempty,max=150"`
	PejabatAtasNIP          string `json:"pejabat_atas_nip" validate:"omitempty,max=50"`
	FormulirKepada          string `json:"formulir_kepada" validate:"omitempty,max=300"`
	FormulirCq              string `json:"formulir_cq" validate:"omitempty,max=300"`
	FormulirKotaTujuan      string `json:"formulir_kota_tujuan" validate:"omitempty,max=150"`
	KodeKlasifikasiSPT      string `json:"kode_klasifikasi_spt" validate:"omitempty,max=100"`
	SPTNomorAwal            *int   `json:"spt_nomor_awal" validate:"omitempty,min=1"`
	SPTDitetapkanDi         string `json:"spt_ditetapkan_di" validate:"omitempty,max=200"`
	SPTPenandatanganLabel   string `json:"spt_penandatangan_label" validate:"omitempty,max=200"`
	SPTPenandatanganNama    string `json:"spt_penandatangan_nama" validate:"omitempty,max=200"`
	SPTPenandatanganPangkat string `json:"spt_penandatangan_pangkat" validate:"omitempty,max=200"`
	SPTPenandatanganNIP     string `json:"spt_penandatangan_nip" validate:"omitempty,max=100"`

	JudulSPPD              string `json:"judul_sppd" validate:"omitempty,max=100"`
	TampilkanPangkatPASPPD bool   `json:"tampilkan_pangkat_pa_sppd"`
	TeksPerhatianSPPD      string `json:"teks_perhatian_sppd" validate:"omitempty,max=5000"`
	PALabel                string `json:"pa_label" validate:"omitempty,max=200"`
	PPKLabel               string `json:"ppk_label" validate:"omitempty,max=200"`
	BendaharaPegawaiID     *int   `json:"bendahara_pegawai_id" validate:"omitempty,min=1"`
	BendaharaNama          string `json:"bendahara_nama" validate:"omitempty,max=200"`
	BendaharaNIP           string `json:"bendahara_nip" validate:"omitempty,max=100"`
	PPTKPegawaiID          *int   `json:"pptk_pegawai_id" validate:"omitempty,min=1"`
	PPTKNama               string `json:"pptk_nama" validate:"omitempty,max=200"`
	PPTKNIP                string `json:"pptk_nip" validate:"omitempty,max=100"`
}

type InstansiResponse struct {
	ID                      int        `json:"id"`
	Pemprov                 string     `json:"pemprov"`
	Dinas                   string     `json:"dinas"`
	Alamat                  string     `json:"alamat"`
	Telepon                 string     `json:"telepon"`
	Website                 string     `json:"website"`
	Email                   string     `json:"email"`
	Kota                    string     `json:"kota"`
	KodeKlasifikasiSurat    string     `json:"kode_klasifikasi_surat"`
	KodeInstansiSurat       string     `json:"kode_instansi_surat"`
	PejabatAtasJabatan      string     `json:"pejabat_atas_jabatan"`
	PejabatAtasNama         string     `json:"pejabat_atas_nama"`
	PejabatAtasNIP          string     `json:"pejabat_atas_nip"`
	FormulirKepada          string     `json:"formulir_kepada"`
	FormulirCq              string     `json:"formulir_cq"`
	FormulirKotaTujuan      string     `json:"formulir_kota_tujuan"`
	KodeKlasifikasiSPT      string     `json:"kode_klasifikasi_spt"`
	SPTNomorAwal            *int       `json:"spt_nomor_awal"`
	SPTDitetapkanDi         string     `json:"spt_ditetapkan_di"`
	SPTPenandatanganLabel   string     `json:"spt_penandatangan_label"`
	SPTPenandatanganNama    string     `json:"spt_penandatangan_nama"`
	SPTPenandatanganPangkat string     `json:"spt_penandatangan_pangkat"`
	SPTPenandatanganNIP     string     `json:"spt_penandatangan_nip"`
	JudulSPPD               string     `json:"judul_sppd"`
	TampilkanPangkatPASPPD  bool       `json:"tampilkan_pangkat_pa_sppd"`
	TeksPerhatianSPPD       string     `json:"teks_perhatian_sppd"`
	PALabel                 string     `json:"pa_label"`
	PPKLabel                string     `json:"ppk_label"`
	BendaharaPegawaiID      *int       `json:"bendahara_pegawai_id"`
	BendaharaNama           string     `json:"bendahara_nama"`
	BendaharaNIP            string     `json:"bendahara_nip"`
	PPTKPegawaiID           *int       `json:"pptk_pegawai_id"`
	PPTKNama                string     `json:"pptk_nama"`
	PPTKNIP                 string     `json:"pptk_nip"`
	HasLogo                 bool       `json:"has_logo"`
	IsDefaultLogo           bool       `json:"is_default_logo"`
	LogoUpdatedAt           *time.Time `json:"logo_updated_at,omitempty"`
	UpdatedAt               time.Time  `json:"updated_at"`
}

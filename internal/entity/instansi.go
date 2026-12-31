package entity

import "time"

type PengaturanInstansi struct {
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
	LogoPath                string     `json:"-"`
	LogoMime                string     `json:"-"`
	LogoUpdatedAt           *time.Time `json:"logo_updated_at,omitempty"`
	UpdatedBy               *int       `json:"updated_by,omitempty"`
	UpdatedAt               time.Time  `json:"updated_at"`
}

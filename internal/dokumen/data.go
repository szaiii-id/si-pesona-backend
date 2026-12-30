package dokumen

import "si-pesona-backend/internal/entity"

// Data adalah konteks lengkap yang dibutuhkan untuk merender dokumen cuti.
type Data struct {
	Pengajuan      *entity.PengajuanCuti
	Pegawai        *entity.Pegawai
	JenisCuti      *entity.JenisCuti
	JenisCutiList  []*entity.JenisCuti
	Kuota          *entity.KuotaCuti
	PegawaiLengkap *entity.PegawaiLengkap

	NamaLengkap string
	Jabatan     string
	Golongan    string
	SatuanKerja string
	MasaKerja   string

	JabatanAtasan1 string
	NamaAtasan1    string
	NIPAtasan1     string
	JabatanAtasan2 string
	NamaAtasan2    string
	NIPAtasan2     string

	JabatanPejabatBerwenang string
	NamaPejabatBerwenang    string
	PangkatPejabatBerwenang string
	NIPPejabatBerwenang     string

	ParafHierarki []ParafPejabat
}

// ParafPejabat adalah satu baris paraf hierarki pada Surat Izin Cuti.
type ParafPejabat struct {
	Jabatan string
	Nama    string
	NIP     string
}

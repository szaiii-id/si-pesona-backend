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

	NamaKadis    string
	PangkatKadis string
	NIPKadis     string
}

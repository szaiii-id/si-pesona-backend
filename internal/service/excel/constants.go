package excel

const (
	SheetDataPegawai = "Data Pegawai"
	SheetReferensi   = "Referensi"
)

var HeaderDataPegawai = []string{
	"nip",
	"nama",
	"gelar_depan",
	"gelar_belakang",
	"nama_panggilan",
	"status_pegawai",
	"pendidikan_akhir",
	"golongan",
	"tmt_golongan",
	"nomor_sk_golongan",
	"jabatan",
	"satuan_kerja",
	"tmt_jabatan",
	"nomor_sk_jabatan",
}

var HeaderReferensi = []string{
	"status_pegawai",
	"golongan",
	"kategori",
	"jabatan",
	"satuan_kerja",
}

const (
	DateFormat             = "2006-01-02"
	DataStartRow           = 2
	MaxFileSize            = 5 * 1024 * 1024
	SheetIndexData         = 0
	ContohNamaFileExport   = "pegawai-export"
	ContohNamaFileTemplate = "pegawai-template"
)

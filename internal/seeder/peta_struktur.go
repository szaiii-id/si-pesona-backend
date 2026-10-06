package seeder

// ==========================================
// PETA STRUKTUR ORGANISASI
// ==========================================
// Digunakan oleh seeder untuk membangun hierarki satuan_kerja
// (parent_id) dan mengisi alias.

// petaParentSatuanKerja menentukan parent dari tiap satuan kerja.
// Key = nama anak, Value = nama parent.
// Kalau tidak ada di map → parent NULL (root).
//
// Struktur:
//
//	Dinas Pariwisata (root)
//	├── Sekretariat
//	│   ├── Sub Bagian Perencanaan, Keuangan dan Aset
//	│   └── Sub Bagian Umum dan Kepegawaian
//	├── Bidang Pemasaran Pariwisata
//	│   ├── Seksi Promosi Wisata
//	│   ├── Seksi Data dan Informasi Pariwisata
//	│   └── Seksi Kerja Sama dan Kemitraan Pariwisata
//	├── Bidang Pengembangan Destinasi
//	│   ├── Seksi Pengelolaan Kawasan Pariwisata
//	│   ├── Seksi Pemberdayaan Masyarakat Wisata
//	│   └── Seksi Pembinaan Usaha Pariwisata
//	└── Bidang Ekonomi Kreatif, Kelembagaan, dan Pengembangan SDM
//	    ├── Seksi Pengembangan SDM Pariwisata dan Ekraf
//	    ├── Seksi Kelembagaan Pariwisata dan Ekraf
//	    └── Seksi Pengembangan Ekonomi Kreatif
var petaParentSatuanKerja = map[string]string{
	// ── Di bawah Sekretariat ──
	"Sub Bagian Perencanaan, Keuangan dan Aset": "Sekretariat",
	"Sub Bagian Umum dan Kepegawaian":           "Sekretariat",

	// ── Bidang di bawah Dinas ──
	"Bidang Pemasaran Pariwisata":   "Dinas Pariwisata",
	"Bidang Pengembangan Destinasi": "Dinas Pariwisata",
	"Bidang Ekonomi Kreatif, Kelembagaan, dan Pengembangan Sumber Daya Manusia Pariwisata": "Dinas Pariwisata",

	// ── Seksi di bawah Bidang Pemasaran Pariwisata ──
	"Seksi Promosi Wisata":                      "Bidang Pemasaran Pariwisata",
	"Seksi Data dan Informasi Pariwisata":       "Bidang Pemasaran Pariwisata",
	"Seksi Kerja Sama dan Kemitraan Pariwisata": "Bidang Pemasaran Pariwisata",

	// ── Seksi di bawah Bidang Pengembangan Destinasi ──
	"Seksi Pengelolaan Kawasan Pariwisata": "Bidang Pengembangan Destinasi",
	"Seksi Pemberdayaan Masyarakat Wisata": "Bidang Pengembangan Destinasi",
	"Seksi Pembinaan Usaha Pariwisata":     "Bidang Pengembangan Destinasi",

	// ── Seksi di bawah Bidang Ekraf ──
	"Seksi Pengembangan Sumber Daya Manusia Pariwisata dan Ekonomi Kreatif": "Bidang Ekonomi Kreatif, Kelembagaan, dan Pengembangan Sumber Daya Manusia Pariwisata",
	"Seksi Kelembagaan Pariwisata dan Ekonomi Kreatif":                      "Bidang Ekonomi Kreatif, Kelembagaan, dan Pengembangan Sumber Daya Manusia Pariwisata",
	"Seksi Pengembangan Ekonomi Kreatif":                                    "Bidang Ekonomi Kreatif, Kelembagaan, dan Pengembangan Sumber Daya Manusia Pariwisata",
}

// petaAliasSatuanKerja menentukan alias singkat untuk tiap satuan kerja.
// Alias ini UNIQUE (partial: WHERE deleted_at IS NULL AND alias <> ”).
// Maksimal 50 karakter sesuai skema.
var petaAliasSatuanKerja = map[string]string{
	// ── Root ──
	"Dinas Pariwisata": "DISPAR",

	// ── Sekretariat & Sub Bagian ──
	"Sekretariat": "SEK",
	"Sub Bagian Perencanaan, Keuangan dan Aset": "SUBBAG-RENKEU",
	"Sub Bagian Umum dan Kepegawaian":           "SUBBAG-UMUM",

	// ── Bidang ──
	"Bidang Pemasaran Pariwisata":   "BID-PAR",
	"Bidang Pengembangan Destinasi": "BID-DESTINASI",
	"Bidang Ekonomi Kreatif, Kelembagaan, dan Pengembangan Sumber Daya Manusia Pariwisata": "BID-EKRAF",

	// ── Seksi di bawah Bidang Pemasaran ──
	"Seksi Promosi Wisata":                      "SIE-PROMOSI",
	"Seksi Data dan Informasi Pariwisata":       "SIE-DATA",
	"Seksi Kerja Sama dan Kemitraan Pariwisata": "SIE-KS",

	// ── Seksi di bawah Bidang Destinasi ──
	"Seksi Pengelolaan Kawasan Pariwisata": "SIE-KAWASAN",
	"Seksi Pemberdayaan Masyarakat Wisata": "SIE-PEMBERDAYAAN",
	"Seksi Pembinaan Usaha Pariwisata":     "SIE-USAHA",

	// ── Seksi di bawah Bidang Ekraf ──
	"Seksi Pengembangan Sumber Daya Manusia Pariwisata dan Ekonomi Kreatif": "SIE-SDM",
	"Seksi Kelembagaan Pariwisata dan Ekonomi Kreatif":                      "SIE-KELEMBAGAAN",
	"Seksi Pengembangan Ekonomi Kreatif":                                    "SIE-EKRAF",
}

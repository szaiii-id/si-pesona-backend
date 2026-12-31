package dto

type CutiKalenderRequest struct {
	Mulai            string
	Selesai          string
	Bulan            string
	RingkasanMulai   string
	RingkasanSelesai string
	SatuanKerjaID    int
	JenisCutiID      int
	Q                string
}

type CutiKalenderResponse struct {
	Mulai   string              `json:"mulai"`
	Selesai string              `json:"selesai"`
	Summary CutiKalenderSummary `json:"summary"`
	Events  []CutiKalenderEvent `json:"events"`
}

type CutiKalenderSummary struct {
	TotalPegawai   int                         `json:"total_pegawai"`
	TotalPengajuan int                         `json:"total_pengajuan"`
	PerJenis       *[]CutiKalenderSummaryJenis `json:"per_jenis,omitempty"`
}

type CutiKalenderSummaryJenis struct {
	JenisCutiID int    `json:"jenis_cuti_id"`
	Kode        string `json:"kode"`
	Nama        string `json:"nama"`
	Jumlah      int    `json:"jumlah"`
}

type CutiKalenderEvent struct {
	EventKey       string `json:"event_key"`
	ID             *int   `json:"id,omitempty"`
	PegawaiID      *int   `json:"pegawai_id,omitempty"`
	Nama           string `json:"nama"`
	NIP            string `json:"nip,omitempty"`
	Jabatan        string `json:"jabatan,omitempty"`
	SatuanKerja    string `json:"satuan_kerja"`
	JenisCutiID    *int   `json:"jenis_cuti_id,omitempty"`
	JenisCutiKode  string `json:"jenis_cuti_kode"`
	JenisCutiNama  string `json:"jenis_cuti_nama"`
	TanggalMulai   string `json:"tanggal_mulai"`
	TanggalSelesai string `json:"tanggal_selesai"`
	DurasiNilai    int    `json:"durasi_nilai,omitempty"`
	SatuanDurasi   string `json:"satuan_durasi,omitempty"`
	Status         string `json:"status,omitempty"`
	IsMilikSendiri bool   `json:"is_milik_sendiri"`
}

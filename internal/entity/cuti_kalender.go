package entity

import "time"

type CutiKalenderRow struct {
	ID             int
	PegawaiID      int
	Nama           string
	NIP            string
	Jabatan        string
	SatuanKerjaID  int
	SatuanKerja    string
	JenisCutiID    int
	JenisCutiKode  string
	JenisCutiNama  string
	TanggalMulai   time.Time
	TanggalSelesai time.Time
	DurasiNilai    int
	SatuanDurasi   string
	Status         string
}

type CutiKalenderSummaryJenis struct {
	JenisCutiID int
	Kode        string
	Nama        string
	Jumlah      int
}

type CutiKalenderSummary struct {
	TotalPegawai   int
	TotalPengajuan int
	PerJenis       []*CutiKalenderSummaryJenis
}

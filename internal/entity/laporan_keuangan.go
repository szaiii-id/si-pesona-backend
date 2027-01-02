package entity

import "time"

// RekapRincianBiayaRow adalah satu baris item rincian biaya untuk export
// Rekap Rincian Biaya. Semua identitas pegawai memakai snapshot dokumen.
type RekapRincianBiayaRow struct {
	SPPDID      int64
	RincianID   int64
	ItemID      int64
	TanggalSPPD time.Time

	NomorUrut *int
	NomorSPPD string

	PegawaiNama           string
	PegawaiNomorIdentitas string
	SatuanKerja           string

	KodeRekening    string
	KodeSubKegiatan string
	NamaSubKegiatan string

	UraianBiaya string
	Qty         float64
	Satuan      string
	TarifSatuan int64
	Jumlah      int64

	NilaiBuktiRiil *int64

	StatusSPPD     string
	StatusRincian  string
	NoBKU          string
	TanggalLunas   *time.Time
	StatusKwitansi string
}

// BukuPengeluaranSPDRow adalah satu baris kwitansi untuk export Buku
// Pengeluaran Perjalanan Dinas (satu baris = satu kwitansi).
type BukuPengeluaranSPDRow struct {
	KwitansiID       int64
	TanggalBKU       time.Time
	NoBKU            string
	NoKwitansi       string
	NoSPPDTerkait    string
	NomorSPPDTerkait string
	TahunAnggaran    int
	PegawaiNIP       string
	KodeRekening     string
	KodeSubKegiatan  string
	NamaSubKegiatan  string
	Keperluan        string
	Penerima         string
	JumlahUang       int64
	PPN              int64
	PPh              int64
	JumlahDibayarkan int64
	Status           string
}

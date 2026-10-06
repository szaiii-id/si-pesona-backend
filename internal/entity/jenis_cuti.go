package entity

import "time"

// ==========================================
// JenisCuti — master jenis cuti
// ==========================================
type JenisCuti struct {
	ID         int       `json:"id"`
	Kode       string    `json:"kode"`
	Nama       string    `json:"nama"`
	Keterangan string    `json:"keterangan"`
	IsActive   bool      `json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// ==========================================
// JenisCutiKuota — kuota default per kategori pegawai
// ==========================================
type JenisCutiKuota struct {
	ID                       int       `json:"id"`
	JenisCutiID              int       `json:"jenis_cuti_id"`
	KategoriPegawai          string    `json:"kategori_pegawai"`
	KuotaDefault             int       `json:"kuota_default"`
	ButuhMasaKerjaMin        int       `json:"butuh_masa_kerja_min"`
	MenghanguskanCutiTahunan bool      `json:"menghanguskan_cuti_tahunan"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

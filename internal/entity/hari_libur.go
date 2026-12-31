package entity

import "time"

type HariLibur struct {
	ID        int64     `json:"id"`
	Tanggal   time.Time `json:"tanggal"`
	Nama      string    `json:"nama"`
	Jenis     string    `json:"jenis"`
	Sumber    string    `json:"sumber"`
	IsAktif   bool      `json:"is_aktif"`
	UpdatedBy *int      `json:"updated_by,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type HariLiburEntry struct {
	Tanggal time.Time
	Nama    string
	Jenis   string
}

type HariLiburSyncLog struct {
	ID                   int64      `json:"id"`
	Status               string     `json:"status"`
	SumberURL            string     `json:"sumber_url"`
	TahunTarget          []int      `json:"tahun_target"`
	JumlahBaru           int        `json:"jumlah_baru"`
	JumlahDiperbarui     int        `json:"jumlah_diperbarui"`
	JumlahDinonaktifkan  int        `json:"jumlah_dinonaktifkan"`
	JumlahDilewatiManual int        `json:"jumlah_dilewati_manual"`
	PesanError           string     `json:"pesan_error,omitempty"`
	DijalankanOleh       *int       `json:"dijalankan_oleh,omitempty"`
	StartedAt            time.Time  `json:"started_at"`
	FinishedAt           *time.Time `json:"finished_at,omitempty"`
}

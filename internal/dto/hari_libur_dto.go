package dto

type CreateHariLiburRequest struct {
	Tanggal string `json:"tanggal" validate:"required,datetime=2006-01-02"`
	Nama    string `json:"nama" validate:"required,max=150"`
	Jenis   string `json:"jenis" validate:"required,oneof=nasional cuti_bersama"`
}

type UpdateHariLiburRequest struct {
	Tanggal string `json:"tanggal" validate:"required,datetime=2006-01-02"`
	Nama    string `json:"nama" validate:"required,max=150"`
	Jenis   string `json:"jenis" validate:"required,oneof=nasional cuti_bersama"`
	IsAktif *bool  `json:"is_aktif"`
}

type SetHariLiburAktifRequest struct {
	IsAktif *bool `json:"is_aktif" validate:"required"`
}

type HariLiburSyncRequest struct {
	Tahun []int `json:"tahun" validate:"omitempty,min=1,dive,min=2000,max=2100"`
}

type HariLiburResponse struct {
	ID        int64  `json:"id"`
	Tanggal   string `json:"tanggal"`
	Nama      string `json:"nama"`
	Jenis     string `json:"jenis"`
	Sumber    string `json:"sumber"`
	IsAktif   bool   `json:"is_aktif"`
	UpdatedBy *int   `json:"updated_by,omitempty"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type HariLiburSyncLogResponse struct {
	ID                   int64  `json:"id"`
	Status               string `json:"status"`
	SumberURL            string `json:"sumber_url"`
	TahunTarget          []int  `json:"tahun_target"`
	JumlahBaru           int    `json:"jumlah_baru"`
	JumlahDiperbarui     int    `json:"jumlah_diperbarui"`
	JumlahDinonaktifkan  int    `json:"jumlah_dinonaktifkan"`
	JumlahDilewatiManual int    `json:"jumlah_dilewati_manual"`
	PesanError           string `json:"pesan_error"`
	DijalankanOleh       *int   `json:"dijalankan_oleh,omitempty"`
	StartedAt            string `json:"started_at"`
	FinishedAt           string `json:"finished_at"`
}

type HariLiburStatusResponse struct {
	SyncConfigured           bool                      `json:"sync_configured"`
	TahunBerjalan            int                       `json:"tahun_berjalan"`
	TahunDepan               int                       `json:"tahun_depan"`
	JumlahAktifTahunBerjalan int                       `json:"jumlah_aktif_tahun_berjalan"`
	JumlahAktifTahunDepan    int                       `json:"jumlah_aktif_tahun_depan"`
	StatusSync               string                    `json:"status_sync"`
	LastSync                 *HariLiburSyncLogResponse `json:"last_sync"`
}

type HariLiburImportResponse struct {
	JumlahBaru       int      `json:"jumlah_baru"`
	JumlahDiperbarui int      `json:"jumlah_diperbarui"`
	JumlahDuplikat   int      `json:"jumlah_duplikat"`
	JumlahDiproses   int      `json:"jumlah_diproses"`
	Errors           []string `json:"errors"`
}

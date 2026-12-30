package entity

import "time"

type HariLibur struct {
	ID        int64     `json:"id"`
	Tanggal   time.Time `json:"tanggal"`
	Nama      string    `json:"nama"`
	Jenis     string    `json:"jenis"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

package entity

import "time"

type User struct {
	ID        int       `json:"id"`
	NIP       string    `json:"nip"`
	Password  string    `json:"-"`
	Role      string    `json:"role"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

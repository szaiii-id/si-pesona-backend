package entity

import "time"

type RefreshToken struct {
	ID           int64
	UserID       int
	FamilyID     string
	TokenHash    string
	ExpiresAt    time.Time
	RevokedAt    *time.Time
	ReplacedByID *int64
	CreatedAt    time.Time
}

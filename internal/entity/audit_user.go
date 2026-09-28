package entity

import "time"

type AuditUser struct {
	ID           int       `json:"id"`
	UserID       int       `json:"user_id"`
	Action       string    `json:"action"`
	FieldChanged *string   `json:"field_changed"`
	OldValue     *string   `json:"old_value"`
	NewValue     *string   `json:"new_value"`
	ChangedBy    *int      `json:"changed_by"`
	ChangedAt    time.Time `json:"changed_at"`
	Notes        *string   `json:"notes"`
}

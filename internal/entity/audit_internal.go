package entity

import "time"

// AuditInternal menggabungkan audit_dokumen dan audit_nomor_surat untuk
// kebutuhan panel audit internal pada detail dokumen.
type AuditInternal struct {
	ID         int64          `json:"id"`
	Sumber     string         `json:"sumber"`
	Aksi       string         `json:"aksi"`
	ActorID    *int           `json:"actor_id"`
	ActorNama  string         `json:"actor_nama"`
	ServerTime time.Time      `json:"server_time"`
	Alasan     string         `json:"alasan"`
	Metadata   map[string]any `json:"metadata"`
}

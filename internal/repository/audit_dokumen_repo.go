package repository

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AuditDokumenRepository interface {
	Log(ctx context.Context, sourceType string, sourceID int64, nomorSuratID *int64, aksi string, actorID int, alasan string, metadata map[string]any) error
}

type auditDokumenRepository struct {
	db *pgxpool.Pool
}

func NewAuditDokumenRepository(db *pgxpool.Pool) AuditDokumenRepository {
	return &auditDokumenRepository{db: db}
}

func (r *auditDokumenRepository) Log(
	ctx context.Context,
	sourceType string,
	sourceID int64,
	nomorSuratID *int64,
	aksi string,
	actorID int,
	alasan string,
	metadata map[string]any,
) error {
	if metadata == nil {
		metadata = map[string]any{}
	}
	meta, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(ctx, `
		INSERT INTO audit_dokumen (source_type, source_id, nomor_surat_id, aksi, actor_id, alasan, metadata)
		VALUES ($1, $2, $3, $4, NULLIF($5, 0), NULLIF(BTRIM($6), ''), $7::jsonb)
	`, sourceType, sourceID, nomorSuratID, aksi, actorID, alasan, string(meta))
	return err
}

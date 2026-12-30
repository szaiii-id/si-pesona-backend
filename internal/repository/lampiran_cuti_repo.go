package repository

import (
	"context"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type LampiranCutiRepository interface {
	Create(ctx context.Context, lampiran *entity.PengajuanCutiLampiran) error
	FindByPengajuanID(ctx context.Context, pengajuanID int) ([]*entity.PengajuanCutiLampiran, error)
	FindByID(ctx context.Context, pengajuanID, id int) (*entity.PengajuanCutiLampiran, error)
	Delete(ctx context.Context, id int64) error
}

type lampiranCutiRepository struct {
	db *pgxpool.Pool
}

func NewLampiranCutiRepository(db *pgxpool.Pool) LampiranCutiRepository {
	return &lampiranCutiRepository{db: db}
}

func (r *lampiranCutiRepository) Create(ctx context.Context, l *entity.PengajuanCutiLampiran) error {
	return r.db.QueryRow(ctx, `
		INSERT INTO pengajuan_cuti_lampiran (
			pengajuan_cuti_id, kategori, nama_asli, path, mime_type, ukuran, created_by
		) VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING id, created_at
	`, l.PengajuanCutiID, l.Kategori, l.NamaAsli, l.Path, l.MimeType, l.Ukuran, l.CreatedBy).
		Scan(&l.ID, &l.CreatedAt)
}

func (r *lampiranCutiRepository) FindByPengajuanID(ctx context.Context, pengajuanID int) ([]*entity.PengajuanCutiLampiran, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, pengajuan_cuti_id, kategori, nama_asli, path, mime_type, ukuran, created_by, created_at
		FROM pengajuan_cuti_lampiran
		WHERE pengajuan_cuti_id = $1
		ORDER BY created_at ASC, id ASC
	`, pengajuanID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*entity.PengajuanCutiLampiran, 0)
	for rows.Next() {
		var l entity.PengajuanCutiLampiran
		if err := rows.Scan(&l.ID, &l.PengajuanCutiID, &l.Kategori, &l.NamaAsli, &l.Path, &l.MimeType, &l.Ukuran, &l.CreatedBy, &l.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, &l)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}

func (r *lampiranCutiRepository) FindByID(ctx context.Context, pengajuanID, id int) (*entity.PengajuanCutiLampiran, error) {
	var l entity.PengajuanCutiLampiran
	err := r.db.QueryRow(ctx, `
		SELECT id, pengajuan_cuti_id, kategori, nama_asli, path, mime_type, ukuran, created_by, created_at
		FROM pengajuan_cuti_lampiran
		WHERE id = $1 AND pengajuan_cuti_id = $2
	`, id, pengajuanID).Scan(&l.ID, &l.PengajuanCutiID, &l.Kategori, &l.NamaAsli, &l.Path, &l.MimeType, &l.Ukuran, &l.CreatedBy, &l.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *lampiranCutiRepository) Delete(ctx context.Context, id int64) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM pengajuan_cuti_lampiran WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

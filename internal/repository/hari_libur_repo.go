package repository

import (
	"context"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5/pgxpool"
)

type HariLiburRepository interface {
	FindByRentang(ctx context.Context, mulai, selesai time.Time) ([]*entity.HariLibur, error)
}

type hariLiburRepository struct {
	db *pgxpool.Pool
}

func NewHariLiburRepository(db *pgxpool.Pool) HariLiburRepository {
	return &hariLiburRepository{db: db}
}

func (r *hariLiburRepository) FindByRentang(ctx context.Context, mulai, selesai time.Time) ([]*entity.HariLibur, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, tanggal, nama, jenis, created_at, updated_at
		FROM hari_libur
		WHERE tanggal BETWEEN $1 AND $2
		ORDER BY tanggal ASC
	`, mulai.Format("2006-01-02"), selesai.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*entity.HariLibur, 0)
	for rows.Next() {
		var h entity.HariLibur
		if err := rows.Scan(&h.ID, &h.Tanggal, &h.Nama, &h.Jenis, &h.CreatedAt, &h.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, &h)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}

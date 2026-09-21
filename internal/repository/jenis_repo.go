package repository

import (
	"context"
	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ==========================================
// 1. KONTRAK INTERFACE
// ==========================================
type JenisRepository interface {
	Create(ctx context.Context, jenis *entity.Jenis) error
	FindByID(ctx context.Context, id int) (*entity.Jenis, error)
	FindAll(ctx context.Context) ([]*entity.Jenis, error)
	Update(ctx context.Context, jenis *entity.Jenis) error
	Delete(ctx context.Context, id int) error
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type jenisRepository struct {
	db *pgxpool.Pool
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewJenisRepository(db *pgxpool.Pool) JenisRepository {
	return &jenisRepository{
		db: db,
	}
}

// ==========================================
// 4. KUMPULAN FUNGSI (METHOD)
// ==========================================

func (r *jenisRepository) Create(ctx context.Context, jenis *entity.Jenis) error {
	query := `INSERT INTO jenis (nama_jenis) VALUES ($1) RETURNING id`

	err := r.db.QueryRow(ctx, query, jenis.NamaJenis).Scan(&jenis.ID)
	if err != nil {
		return err
	}

	return nil
}

func (r *jenisRepository) FindByID(ctx context.Context, id int) (*entity.Jenis, error) {
	query := `SELECT id, nama_jenis FROM jenis WHERE id = $1`

	var j entity.Jenis
	err := r.db.QueryRow(ctx, query, id).Scan(&j.ID, &j.NamaJenis)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}

	return &j, nil
}

func (r *jenisRepository) FindAll(ctx context.Context) ([]*entity.Jenis, error) {
	query := `SELECT id, nama_jenis FROM jenis ORDER BY id ASC`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var listJenis []*entity.Jenis

	for rows.Next() {
		var j entity.Jenis
		if err := rows.Scan(&j.ID, &j.NamaJenis); err != nil {
			return nil, err
		}
		listJenis = append(listJenis, &j)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return listJenis, nil
}

func (r *jenisRepository) Update(ctx context.Context, jenis *entity.Jenis) error {
	query := `UPDATE jenis SET nama_jenis = $1 WHERE id = $2`

	commandTag, err := r.db.Exec(ctx, query, jenis.NamaJenis, jenis.ID)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *jenisRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM jenis WHERE id = $1`

	commandTag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

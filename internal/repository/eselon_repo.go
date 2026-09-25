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
type EselonRepository interface {
	Create(ctx context.Context, eselon *entity.Eselon) error
	FindByID(ctx context.Context, id int) (*entity.Eselon, error)
	FindAll(ctx context.Context) ([]*entity.Eselon, error)
	Update(ctx context.Context, eselon *entity.Eselon) error
	Delete(ctx context.Context, id int) error
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type eselonRepository struct {
	db *pgxpool.Pool
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewEselonRepository(db *pgxpool.Pool) EselonRepository {
	return &eselonRepository{
		db: db,
	}
}

// ==========================================
// 4. KUMPULAN FUNGSI (METHOD)
// ==========================================

func (r *eselonRepository) Create(ctx context.Context, eselon *entity.Eselon) error {
	query := `INSERT INTO eselon (nama_eselon, tingkat) VALUES ($1, $2) RETURNING id`

	err := r.db.QueryRow(ctx, query, eselon.NamaEselon, eselon.Tingkat).Scan(&eselon.ID)
	if err != nil {
		return err
	}

	return nil
}

func (r *eselonRepository) FindByID(ctx context.Context, id int) (*entity.Eselon, error) {
	query := `SELECT id, nama_eselon, tingkat FROM eselon WHERE id = $1`

	var e entity.Eselon
	err := r.db.QueryRow(ctx, query, id).Scan(&e.ID, &e.NamaEselon, &e.Tingkat)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}

	return &e, nil
}

func (r *eselonRepository) FindAll(ctx context.Context) ([]*entity.Eselon, error) {
	query := `SELECT id, nama_eselon, tingkat FROM eselon ORDER BY tingkat ASC, id ASC`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var listEselon []*entity.Eselon

	for rows.Next() {
		var e entity.Eselon
		if err := rows.Scan(&e.ID, &e.NamaEselon, &e.Tingkat); err != nil {
			return nil, err
		}
		listEselon = append(listEselon, &e)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return listEselon, nil
}

func (r *eselonRepository) Update(ctx context.Context, eselon *entity.Eselon) error {
	query := `UPDATE eselon SET nama_eselon = $1, tingkat = $2 WHERE id = $3`

	commandTag, err := r.db.Exec(ctx, query, eselon.NamaEselon, eselon.Tingkat, eselon.ID)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *eselonRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM eselon WHERE id = $1`

	commandTag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

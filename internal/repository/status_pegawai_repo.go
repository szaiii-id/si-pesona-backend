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
type StatusPegawaiRepository interface {
	Create(ctx context.Context, status *entity.StatusPegawai) error
	FindByID(ctx context.Context, id int) (*entity.StatusPegawai, error)
	FindAll(ctx context.Context) ([]*entity.StatusPegawai, error)
	Update(ctx context.Context, status *entity.StatusPegawai) error
	Delete(ctx context.Context, id int) error
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type statusPegawaiRepository struct {
	db *pgxpool.Pool
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewStatusPegawaiRepository(db *pgxpool.Pool) StatusPegawaiRepository {
	return &statusPegawaiRepository{
		db: db,
	}
}

// ==========================================
// 4. KUMPULAN FUNGSI (METHOD)
// ==========================================

func (r *statusPegawaiRepository) Create(ctx context.Context, status *entity.StatusPegawai) error {
	query := `INSERT INTO status_pegawai (nama_status) VALUES ($1) RETURNING id`

	err := r.db.QueryRow(ctx, query, status.NamaStatus).Scan(&status.ID)
	if err != nil {
		return err
	}

	return nil
}

func (r *statusPegawaiRepository) FindByID(ctx context.Context, id int) (*entity.StatusPegawai, error) {
	query := `SELECT id, nama_status FROM status_pegawai WHERE id = $1`

	var s entity.StatusPegawai
	err := r.db.QueryRow(ctx, query, id).Scan(&s.ID, &s.NamaStatus)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}

	return &s, nil
}

func (r *statusPegawaiRepository) FindAll(ctx context.Context) ([]*entity.StatusPegawai, error) {
	query := `SELECT id, nama_status FROM status_pegawai ORDER BY id ASC`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var listStatus []*entity.StatusPegawai

	for rows.Next() {
		var s entity.StatusPegawai
		if err := rows.Scan(&s.ID, &s.NamaStatus); err != nil {
			return nil, err
		}
		listStatus = append(listStatus, &s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return listStatus, nil
}

func (r *statusPegawaiRepository) Update(ctx context.Context, status *entity.StatusPegawai) error {
	query := `UPDATE status_pegawai SET nama_status = $1 WHERE id = $2`

	commandTag, err := r.db.Exec(ctx, query, status.NamaStatus, status.ID)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *statusPegawaiRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM status_pegawai WHERE id = $1`

	commandTag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

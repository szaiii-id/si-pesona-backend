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
type JabatanRepository interface {
	Create(ctx context.Context, jabatan *entity.Jabatan) error
	FindByID(ctx context.Context, id int) (*entity.Jabatan, error)
	FindAll(ctx context.Context) ([]*entity.Jabatan, error)
	Update(ctx context.Context, jabatan *entity.Jabatan) error
	Delete(ctx context.Context, id int) error
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type jabatanRepository struct {
	db *pgxpool.Pool
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewJabatanRepository(db *pgxpool.Pool) JabatanRepository {
	return &jabatanRepository{
		db: db,
	}
}

// ==========================================
// 4. KUMPULAN FUNGSI (METHOD)
// ==========================================

func (r *jabatanRepository) Create(ctx context.Context, jabatan *entity.Jabatan) error {
	query := `INSERT INTO jabatan (nama_jabatan, jenis_id, eselon_id) VALUES ($1, $2, $3) RETURNING id`

	err := r.db.QueryRow(ctx, query, jabatan.NamaJabatan, jabatan.JenisID, jabatan.EselonID).Scan(&jabatan.ID)
	if err != nil {
		return err
	}

	return nil
}

func (r *jabatanRepository) FindByID(ctx context.Context, id int) (*entity.Jabatan, error) {
	query := `SELECT id, nama_jabatan, jenis_id, eselon_id FROM jabatan WHERE id = $1`

	var j entity.Jabatan
	err := r.db.QueryRow(ctx, query, id).Scan(&j.ID, &j.NamaJabatan, &j.JenisID, &j.EselonID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}

	return &j, nil
}

func (r *jabatanRepository) FindAll(ctx context.Context) ([]*entity.Jabatan, error) {
	query := `SELECT id, nama_jabatan, jenis_id, eselon_id FROM jabatan ORDER BY id ASC`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var listJabatan []*entity.Jabatan

	for rows.Next() {
		var j entity.Jabatan
		if err := rows.Scan(&j.ID, &j.NamaJabatan, &j.JenisID, &j.EselonID); err != nil {
			return nil, err
		}
		listJabatan = append(listJabatan, &j)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return listJabatan, nil
}

func (r *jabatanRepository) Update(ctx context.Context, jabatan *entity.Jabatan) error {
	query := `UPDATE jabatan SET nama_jabatan = $1, jenis_id = $2, eselon_id = $3 WHERE id = $4`

	commandTag, err := r.db.Exec(ctx, query, jabatan.NamaJabatan, jabatan.JenisID, jabatan.EselonID, jabatan.ID)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *jabatanRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM jabatan WHERE id = $1`

	commandTag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

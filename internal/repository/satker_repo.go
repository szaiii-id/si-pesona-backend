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
type SatkerRepository interface {
	Create(ctx context.Context, satker *entity.SatuanKerja) error
	FindByID(ctx context.Context, id int64) (*entity.SatuanKerja, error)
	FindAll(ctx context.Context) ([]*entity.SatuanKerja, error)
	Update(ctx context.Context, satker *entity.SatuanKerja) error
	Delete(ctx context.Context, id int64) error
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type satkerRepository struct {
	db *pgxpool.Pool
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewSatkerRepository(db *pgxpool.Pool) SatkerRepository {
	return &satkerRepository{
		db: db,
	}
}

// ==========================================
// 4. KUMPULAN FUNGSI (METHOD)
// ==========================================

func (r *satkerRepository) Create(ctx context.Context, satker *entity.SatuanKerja) error {
	query := `INSERT INTO satuan_kerja (nama_satuan_kerja) VALUES ($1) RETURNING id`

	err := r.db.QueryRow(ctx, query, satker.NamaSatuanKerja).Scan(&satker.ID)
	if err != nil {
		return err
	}

	return nil
}

func (r *satkerRepository) FindByID(ctx context.Context, id int64) (*entity.SatuanKerja, error) {
	query := `SELECT id, nama_satuan_kerja FROM satuan_kerja WHERE id = $1`

	var satker entity.SatuanKerja
	err := r.db.QueryRow(ctx, query, id).Scan(&satker.ID, &satker.NamaSatuanKerja)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}

	return &satker, nil
}

func (r *satkerRepository) FindAll(ctx context.Context) ([]*entity.SatuanKerja, error) {
	query := `SELECT id, nama_satuan_kerja FROM satuan_kerja ORDER BY nama_satuan_kerja ASC`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var listSatker []*entity.SatuanKerja

	for rows.Next() {
		var satker entity.SatuanKerja
		if err := rows.Scan(&satker.ID, &satker.NamaSatuanKerja); err != nil {
			return nil, err
		}
		listSatker = append(listSatker, &satker)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return listSatker, nil
}

func (r *satkerRepository) Update(ctx context.Context, satker *entity.SatuanKerja) error {
	query := `UPDATE satuan_kerja SET nama_satuan_kerja = $1 WHERE id = $2`

	commandTag, err := r.db.Exec(ctx, query, satker.NamaSatuanKerja, satker.ID)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *satkerRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM satuan_kerja WHERE id = $1`

	commandTag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

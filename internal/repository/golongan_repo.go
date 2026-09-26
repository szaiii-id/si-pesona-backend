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
type GolonganRepository interface {
	Create(ctx context.Context, golongan *entity.Golongan) error
	FindByID(ctx context.Context, id int) (*entity.Golongan, error)
	FindAll(ctx context.Context) ([]*entity.Golongan, error)
	Update(ctx context.Context, golongan *entity.Golongan) error
	Delete(ctx context.Context, id int) error
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type golonganRepository struct {
	db *pgxpool.Pool
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewGolonganRepository(db *pgxpool.Pool) GolonganRepository {
	return &golonganRepository{
		db: db,
	}
}

// ==========================================
// 4. KUMPULAN FUNGSI (METHOD)
// ==========================================

func (r *golonganRepository) Create(ctx context.Context, golongan *entity.Golongan) error {
	query := `
		INSERT INTO golongan (kategori, kode_ruang, nama_pangkat, keterangan)
		VALUES ($1, $2, $3, NULLIF($4, ''))
		RETURNING id
	`

	err := r.db.QueryRow(ctx, query,
		golongan.Kategori,
		golongan.KodeRuang,
		golongan.NamaPangkat,
		golongan.Keterangan,
	).Scan(&golongan.ID)
	if err != nil {
		return err
	}

	return nil
}

func (r *golonganRepository) FindByID(ctx context.Context, id int) (*entity.Golongan, error) {
	query := `
		SELECT
			id,
			kategori,
			kode_ruang,
			nama_pangkat,
			COALESCE(keterangan, '') AS keterangan
		FROM golongan
		WHERE id = $1
	`

	var g entity.Golongan
	err := r.db.QueryRow(ctx, query, id).Scan(
		&g.ID,
		&g.Kategori,
		&g.KodeRuang,
		&g.NamaPangkat,
		&g.Keterangan,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}

	return &g, nil
}

func (r *golonganRepository) FindAll(ctx context.Context) ([]*entity.Golongan, error) {
	query := `
		SELECT
			id,
			kategori,
			kode_ruang,
			nama_pangkat,
			COALESCE(keterangan, '') AS keterangan
		FROM golongan
		ORDER BY id ASC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var listGolongan []*entity.Golongan

	for rows.Next() {
		var g entity.Golongan
		if err := rows.Scan(
			&g.ID,
			&g.Kategori,
			&g.KodeRuang,
			&g.NamaPangkat,
			&g.Keterangan,
		); err != nil {
			return nil, err
		}
		listGolongan = append(listGolongan, &g)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return listGolongan, nil
}

func (r *golonganRepository) Update(ctx context.Context, golongan *entity.Golongan) error {
	query := `
		UPDATE golongan
		SET
			kategori = $1,
			kode_ruang = $2,
			nama_pangkat = $3,
			keterangan = NULLIF($4, '')
		WHERE id = $5
	`

	commandTag, err := r.db.Exec(ctx, query,
		golongan.Kategori,
		golongan.KodeRuang,
		golongan.NamaPangkat,
		golongan.Keterangan,
		golongan.ID,
	)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *golonganRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM golongan WHERE id = $1`

	commandTag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

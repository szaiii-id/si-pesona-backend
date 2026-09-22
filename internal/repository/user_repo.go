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
type UserRepository interface {
	Create(ctx context.Context, user *entity.User) error
	FindByID(ctx context.Context, id int) (*entity.User, error)
	FindByNIP(ctx context.Context, nip string) (*entity.User, error)
	FindAll(ctx context.Context, search string, limit, offset int) ([]*entity.User, int, error)
	Update(ctx context.Context, user *entity.User) error
	Delete(ctx context.Context, id int) error
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type userRepository struct {
	db *pgxpool.Pool
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewUserRepository(db *pgxpool.Pool) UserRepository {
	return &userRepository{
		db: db,
	}
}

// ==========================================
// 4. KUMPULAN FUNGSI (METHOD)
// ==========================================

func (r *userRepository) Create(ctx context.Context, user *entity.User) error {
	query := `
		INSERT INTO users (nip, password, role, is_active)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query,
		user.NIP,
		user.Password,
		user.Role,
		user.IsActive,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return err
	}

	return nil
}

func (r *userRepository) FindByID(ctx context.Context, id int) (*entity.User, error) {
	query := `
		SELECT id, nip, password, role, is_active, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	var u entity.User
	err := r.db.QueryRow(ctx, query, id).Scan(
		&u.ID, &u.NIP, &u.Password, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}

	return &u, nil
}

func (r *userRepository) FindByNIP(ctx context.Context, nip string) (*entity.User, error) {
	query := `
		SELECT id, nip, password, role, is_active, created_at, updated_at
		FROM users
		WHERE nip = $1
	`

	var u entity.User
	err := r.db.QueryRow(ctx, query, nip).Scan(
		&u.ID, &u.NIP, &u.Password, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}

	return &u, nil
}

func (r *userRepository) FindAll(ctx context.Context, search string, limit, offset int) ([]*entity.User, int, error) {
	// Default limit kalau 0 atau negatif
	if limit <= 0 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	// ==========================================
	// 1. Hitung total data (untuk pagination)
	// ==========================================
	countQuery := `
		SELECT COUNT(*)
		FROM users
		WHERE 
			($1 = '' OR nip ILIKE '%' || $1 || '%' OR role ILIKE '%' || $1 || '%')
	`

	var total int
	if err := r.db.QueryRow(ctx, countQuery, search).Scan(&total); err != nil {
		return nil, 0, err
	}

	// ==========================================
	// 2. Ambil data halaman yang diminta
	// ==========================================
	dataQuery := `
		SELECT id, nip, password, role, is_active, created_at, updated_at
		FROM users
		WHERE 
			($1 = '' OR nip ILIKE '%' || $1 || '%' OR role ILIKE '%' || $1 || '%')
		ORDER BY id ASC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(ctx, dataQuery, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var listUser []*entity.User

	for rows.Next() {
		var u entity.User
		if err := rows.Scan(
			&u.ID, &u.NIP, &u.Password, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		listUser = append(listUser, &u)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return listUser, total, nil
}

func (r *userRepository) Update(ctx context.Context, user *entity.User) error {
	query := `
		UPDATE users
		SET nip = $1, password = $2, role = $3, is_active = $4, updated_at = NOW()
		WHERE id = $5
	`

	commandTag, err := r.db.Exec(ctx, query,
		user.NIP,
		user.Password,
		user.Role,
		user.IsActive,
		user.ID,
	)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *userRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM users WHERE id = $1`

	commandTag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

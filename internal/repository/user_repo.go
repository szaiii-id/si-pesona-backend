package repository

import (
	"context"
	"fmt"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ==========================================
// 1. KONTRAK INTERFACE
// ==========================================
type UserRepository interface {
	// === Existing ===
	Create(ctx context.Context, user *entity.User) error
	FindByID(ctx context.Context, id int) (*entity.User, error)
	FindByPegawaiID(ctx context.Context, pegawaiID int) (*entity.User, error)
	FindByNIP(ctx context.Context, nip string) (*entity.User, error)
	FindAll(ctx context.Context, search string, limit, offset int) ([]*entity.User, int, error)
	Update(ctx context.Context, user *entity.User) error
	UpdatePassword(ctx context.Context, id int, hashedPassword string, mustChange bool) error
	UpdateLastLogin(ctx context.Context, id int) error
	SoftDelete(ctx context.Context, id, deletedBy int) error

	// === BARU — untuk User Management ===
	FindAllWithFilter(ctx context.Context, search, role string, isActive *bool, limit, offset int) ([]*entity.User, int, error)
	UpdateRole(ctx context.Context, id int, role string, updatedBy int) error
	UpdateStatus(ctx context.Context, id int, isActive bool, updatedBy int) error
	ResetPassword(ctx context.Context, id int, hashedPassword string, mustChange bool, updatedBy int) error
	FindPegawaiWithoutUser(ctx context.Context, search string, limit int) ([]*entity.Pegawai, error)
	CountByRole(ctx context.Context, role string) (int, error)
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
// 4. HELPER QUERY (SELECT BASE)
// ==========================================
// Join ke pegawai untuk dapat NIP & nama.
//
// ⚠️ PENTING:
// Filter `u.deleted_at IS NULL` (user soft-deleted) DAN
//
//	`p.deleted_at IS NULL` (pegawai soft-deleted).
//
// Jadi kalau pegawai di-soft-delete → user TIDAK BISA login,
// meski user-nya sendiri belum dihapus.
const userBaseSelect = `
	SELECT
		u.id,
		u.pegawai_id,
		p.nip,
		p.nama,
		u.password,
		u.role,
		u.is_active,
		u.must_change_password,
		u.last_login_at,
		u.created_at,
		u.updated_at,
		u.created_by,
		u.updated_by,
		u.deleted_at,
		u.deleted_by,
		u.token_version
	FROM users u
	INNER JOIN pegawai p ON p.id = u.pegawai_id
`

// ==========================================
// 5. METHOD IMPLEMENTASI (EXISTING)
// ==========================================

func (r *userRepository) Create(ctx context.Context, user *entity.User) error {
	query := `
		INSERT INTO users (
			pegawai_id, password, role, is_active,
			must_change_password,
			created_by, updated_by
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`

	var createdByVal any
	if user.CreatedBy != nil {
		createdByVal = *user.CreatedBy
	}

	var updatedByVal any
	if user.UpdatedBy != nil {
		updatedByVal = *user.UpdatedBy
	}

	err := r.db.QueryRow(ctx, query,
		user.PegawaiID,
		user.Password,
		user.Role,
		user.IsActive,
		user.MustChangePassword,
		createdByVal,
		updatedByVal,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return fmt.Errorf("gagal insert user: %w", err)
	}

	return nil
}

func (r *userRepository) FindByID(ctx context.Context, id int) (*entity.User, error) {
	query := userBaseSelect + `
		WHERE u.id = $1
			AND u.deleted_at IS NULL
			AND p.deleted_at IS NULL
	`

	var u entity.User
	err := r.db.QueryRow(ctx, query, id).Scan(
		&u.ID,
		&u.PegawaiID,
		&u.NIP,
		&u.Nama,
		&u.Password,
		&u.Role,
		&u.IsActive,
		&u.MustChangePassword,
		&u.LastLoginAt,
		&u.CreatedAt,
		&u.UpdatedAt,
		&u.CreatedBy,
		&u.UpdatedBy,
		&u.DeletedAt,
		&u.DeletedBy,
		&u.TokenVersion,
	)
	if err != nil {
		return nil, err
	}

	return &u, nil
}

func (r *userRepository) FindByPegawaiID(ctx context.Context, pegawaiID int) (*entity.User, error) {
	query := userBaseSelect + `
		WHERE u.pegawai_id = $1
			AND u.deleted_at IS NULL
			AND p.deleted_at IS NULL
	`

	var u entity.User
	err := r.db.QueryRow(ctx, query, pegawaiID).Scan(
		&u.ID,
		&u.PegawaiID,
		&u.NIP,
		&u.Nama,
		&u.Password,
		&u.Role,
		&u.IsActive,
		&u.MustChangePassword,
		&u.LastLoginAt,
		&u.CreatedAt,
		&u.UpdatedAt,
		&u.CreatedBy,
		&u.UpdatedBy,
		&u.DeletedAt,
		&u.DeletedBy,
		&u.TokenVersion,
	)
	if err != nil {
		return nil, err
	}

	return &u, nil
}

// FindByNIP mencari user berdasarkan NIP (dari tabel pegawai).
func (r *userRepository) FindByNIP(ctx context.Context, nip string) (*entity.User, error) {
	query := userBaseSelect + `
		WHERE p.nip = $1
			AND u.deleted_at IS NULL
			AND p.deleted_at IS NULL
	`

	var u entity.User
	err := r.db.QueryRow(ctx, query, nip).Scan(
		&u.ID,
		&u.PegawaiID,
		&u.NIP,
		&u.Nama,
		&u.Password,
		&u.Role,
		&u.IsActive,
		&u.MustChangePassword,
		&u.LastLoginAt,
		&u.CreatedAt,
		&u.UpdatedAt,
		&u.CreatedBy,
		&u.UpdatedBy,
		&u.DeletedAt,
		&u.DeletedBy,
		&u.TokenVersion,
	)
	if err != nil {
		return nil, err
	}

	return &u, nil
}

// FindAll mengambil daftar user dengan search + pagination.
// Search by NIP, nama, atau role. Exclude soft-deleted (user & pegawai).
func (r *userRepository) FindAll(ctx context.Context, search string, limit, offset int) ([]*entity.User, int, error) {
	if limit <= 0 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	// Hitung total
	countQuery := `
		SELECT COUNT(*)
		FROM users u
		INNER JOIN pegawai p ON p.id = u.pegawai_id
		WHERE u.deleted_at IS NULL
			AND p.deleted_at IS NULL
			AND ($1 = ''
				OR p.nip ILIKE '%' || $1 || '%'
				OR p.nama ILIKE '%' || $1 || '%'
				OR u.role ILIKE '%' || $1 || '%')
	`

	var total int
	if err := r.db.QueryRow(ctx, countQuery, search).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("gagal count users: %w", err)
	}

	// Ambil data halaman
	dataQuery := userBaseSelect + `
		WHERE u.deleted_at IS NULL
			AND p.deleted_at IS NULL
			AND ($1 = ''
				OR p.nip ILIKE '%' || $1 || '%'
				OR p.nama ILIKE '%' || $1 || '%'
				OR u.role ILIKE '%' || $1 || '%')
		ORDER BY u.id ASC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(ctx, dataQuery, search, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal query users: %w", err)
	}
	defer rows.Close()

	var listUser []*entity.User
	for rows.Next() {
		var u entity.User
		if err := rows.Scan(
			&u.ID,
			&u.PegawaiID,
			&u.NIP,
			&u.Nama,
			&u.Password,
			&u.Role,
			&u.IsActive,
			&u.MustChangePassword,
			&u.LastLoginAt,
			&u.CreatedAt,
			&u.UpdatedAt,
			&u.CreatedBy,
			&u.UpdatedBy,
			&u.DeletedAt,
			&u.DeletedBy,
			&u.TokenVersion,
		); err != nil {
			return nil, 0, fmt.Errorf("gagal scan user: %w", err)
		}
		listUser = append(listUser, &u)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterasi rows: %w", err)
	}

	return listUser, total, nil
}

// Update memperbarui data user (password, role, is_active).
func (r *userRepository) Update(ctx context.Context, user *entity.User) error {
	query := `
		UPDATE users SET
			password = $1,
			role = $2,
			is_active = $3,
			must_change_password = $4,
			updated_by = $5,
			updated_at = NOW()
		WHERE id = $6 AND deleted_at IS NULL
	`

	var updatedByVal any
	if user.UpdatedBy != nil {
		updatedByVal = *user.UpdatedBy
	}

	commandTag, err := r.db.Exec(ctx, query,
		user.Password,
		user.Role,
		user.IsActive,
		user.MustChangePassword,
		updatedByVal,
		user.ID,
	)
	if err != nil {
		return fmt.Errorf("gagal update user: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

// UpdatePassword mengganti password, menaikkan token_version, dan mencabut
// seluruh refresh token dalam satu transaksi.
func (r *userRepository) UpdatePassword(
	ctx context.Context,
	id int,
	hashedPassword string,
	mustChange bool,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("gagal mulai transaksi ganti password: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		UPDATE users SET
			password = $1,
			must_change_password = $2,
			token_version = token_version + 1,
			updated_at = NOW()
		WHERE id = $3 AND deleted_at IS NULL
	`, hashedPassword, mustChange, id)
	if err != nil {
		return fmt.Errorf("gagal update password: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	if _, err := tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, id); err != nil {
		return fmt.Errorf("gagal mencabut refresh token: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("gagal commit ganti password: %w", err)
	}
	return nil
}

// UpdateLastLogin update waktu login terakhir.
func (r *userRepository) UpdateLastLogin(ctx context.Context, id int) error {
	query := `
		UPDATE users SET
			last_login_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`

	commandTag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("gagal update last login: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

// SoftDelete menandai user sebagai deleted (tidak menghapus permanen).
func (r *userRepository) SoftDelete(ctx context.Context, id, deletedBy int) error {
	query := `
		UPDATE users SET
			deleted_at = NOW(),
			deleted_by = $1,
			updated_at = NOW(),
			token_version = token_version + 1
		WHERE id = $2 AND deleted_at IS NULL
	`

	commandTag, err := r.db.Exec(ctx, query, deletedBy, id)
	if err != nil {
		return fmt.Errorf("gagal soft delete user: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

// ==========================================
// 6. METHOD BARU — USER MANAGEMENT
// ==========================================

// FindAllWithFilter — list user dengan filter search, role, is_active.
func (r *userRepository) FindAllWithFilter(
	ctx context.Context,
	search, role string,
	isActive *bool,
	limit, offset int,
) ([]*entity.User, int, error) {
	if limit <= 0 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	// WHERE clause dengan filter dinamis
	where := `
		WHERE u.deleted_at IS NULL
			AND p.deleted_at IS NULL
			AND ($1 = ''
				OR p.nip ILIKE '%' || $1 || '%'
				OR p.nama ILIKE '%' || $1 || '%')
			AND ($2 = '' OR u.role = $2)
			AND ($3::bool IS NULL OR u.is_active = $3)
	`

	// Hitung total
	var total int
	countQuery := `
		SELECT COUNT(*)
		FROM users u
		INNER JOIN pegawai p ON p.id = u.pegawai_id
	` + where

	if err := r.db.QueryRow(ctx, countQuery, search, role, isActive).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("gagal count users: %w", err)
	}

	// Ambil data
	dataQuery := userBaseSelect + where + `
		ORDER BY u.id ASC
		LIMIT $4 OFFSET $5
	`

	rows, err := r.db.Query(ctx, dataQuery, search, role, isActive, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal query users: %w", err)
	}
	defer rows.Close()

	var listUser []*entity.User
	for rows.Next() {
		var u entity.User
		if err := rows.Scan(
			&u.ID,
			&u.PegawaiID,
			&u.NIP,
			&u.Nama,
			&u.Password,
			&u.Role,
			&u.IsActive,
			&u.MustChangePassword,
			&u.LastLoginAt,
			&u.CreatedAt,
			&u.UpdatedAt,
			&u.CreatedBy,
			&u.UpdatedBy,
			&u.DeletedAt,
			&u.DeletedBy,
			&u.TokenVersion,
		); err != nil {
			return nil, 0, fmt.Errorf("gagal scan user: %w", err)
		}
		listUser = append(listUser, &u)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterasi rows: %w", err)
	}

	return listUser, total, nil
}

// UpdateRole — update role user saja.
func (r *userRepository) UpdateRole(ctx context.Context, id int, role string, updatedBy int) error {
	query := `
		UPDATE users SET
			role = $1,
			updated_by = $2,
			updated_at = NOW(),
			token_version = token_version + 1
		WHERE id = $3 AND deleted_at IS NULL
	`

	commandTag, err := r.db.Exec(ctx, query, role, updatedBy, id)
	if err != nil {
		return fmt.Errorf("gagal update role user: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

// UpdateStatus — update is_active user saja.
func (r *userRepository) UpdateStatus(ctx context.Context, id int, isActive bool, updatedBy int) error {
	query := `
		UPDATE users SET
			is_active = $1,
			updated_by = $2,
			updated_at = NOW(),
			token_version = token_version + 1
		WHERE id = $3 AND deleted_at IS NULL
	`

	commandTag, err := r.db.Exec(ctx, query, isActive, updatedBy, id)
	if err != nil {
		return fmt.Errorf("gagal update status user: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

// ResetPassword — update password + must_change_password.
func (r *userRepository) ResetPassword(
	ctx context.Context,
	id int,
	hashedPassword string,
	mustChange bool,
	updatedBy int,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("gagal mulai transaksi reset password: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	query := `
		UPDATE users SET
			password = $1,
			must_change_password = $2,
			updated_by = $3,
			updated_at = NOW(),
			token_version = token_version + 1
		WHERE id = $4 AND deleted_at IS NULL
	`
	commandTag, err := tx.Exec(ctx, query, hashedPassword, mustChange, updatedBy, id)
	if err != nil {
		return fmt.Errorf("gagal reset password: %w", err)
	}
	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	if _, err := tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, id); err != nil {
		return fmt.Errorf("gagal mencabut refresh token: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("gagal commit reset password: %w", err)
	}
	return nil
}

// FindPegawaiWithoutUser — cari pegawai yang BELUM punya user aktif.
// Dipakai untuk dropdown "Pilih Pegawai" saat create user.
func (r *userRepository) FindPegawaiWithoutUser(
	ctx context.Context,
	search string,
	limit int,
) ([]*entity.Pegawai, error) {
	if limit <= 0 {
		limit = 50
	}

	query := `
		SELECT
			p.id,
			p.nip,
			p.nama
		FROM pegawai p
		LEFT JOIN users u ON u.pegawai_id = p.id AND u.deleted_at IS NULL
		WHERE p.deleted_at IS NULL
			AND u.id IS NULL
			AND ($1 = ''
				OR p.nip ILIKE '%' || $1 || '%'
				OR p.nama ILIKE '%' || $1 || '%')
		ORDER BY p.nama ASC
		LIMIT $2
	`

	rows, err := r.db.Query(ctx, query, search, limit)
	if err != nil {
		return nil, fmt.Errorf("gagal query pegawai tanpa user: %w", err)
	}
	defer rows.Close()

	var list []*entity.Pegawai
	for rows.Next() {
		var p entity.Pegawai
		if err := rows.Scan(&p.ID, &p.NIP, &p.Nama); err != nil {
			return nil, fmt.Errorf("gagal scan pegawai: %w", err)
		}
		list = append(list, &p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterasi rows: %w", err)
	}

	return list, nil
}

// CountByRole — hitung jumlah user aktif dengan role tertentu.
// Dipakai untuk proteksi "admin terakhir".
func (r *userRepository) CountByRole(ctx context.Context, role string) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM users u
		INNER JOIN pegawai p ON p.id = u.pegawai_id
		WHERE u.role = $1
			AND u.is_active = true
			AND u.deleted_at IS NULL
			AND p.deleted_at IS NULL
	`

	var total int
	if err := r.db.QueryRow(ctx, query, role).Scan(&total); err != nil {
		return 0, fmt.Errorf("gagal count by role: %w", err)
	}

	return total, nil
}

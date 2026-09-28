package repository

import (
	"context"
	"fmt"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ==========================================
// 1. KONTRAK INTERFACE
// ==========================================
type AuditUserRepository interface {
	// Create — insert 1 baris audit log (append-only)
	Create(ctx context.Context, audit *entity.AuditUser) error

	// FindByUserID — ambil semua audit log untuk 1 user, terbaru dulu
	FindByUserID(ctx context.Context, userID int) ([]*entity.AuditUser, error)

	// FindAll — ambil semua audit log (pagination), terbaru dulu
	FindAll(ctx context.Context, limit, offset int) ([]*entity.AuditUser, int, error)
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type auditUserRepository struct {
	db *pgxpool.Pool
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewAuditUserRepository(db *pgxpool.Pool) AuditUserRepository {
	return &auditUserRepository{
		db: db,
	}
}

// ==========================================
// 4. HELPER QUERY (SELECT BASE)
// ==========================================
const auditUserBaseSelect = `
	SELECT
		id,
		user_id,
		action,
		field_changed,
		old_value,
		new_value,
		changed_by,
		changed_at,
		notes
	FROM audit_user
`

// ==========================================
// 5. METHOD IMPLEMENTASI
// ==========================================

// Create — insert 1 baris audit log.
// Append-only: tidak ada update/delete.
func (r *auditUserRepository) Create(ctx context.Context, audit *entity.AuditUser) error {
	query := `
		INSERT INTO audit_user (
			user_id, action, field_changed,
			old_value, new_value,
			changed_by, notes
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, changed_at
	`

	err := r.db.QueryRow(ctx, query,
		audit.UserID,
		audit.Action,
		audit.FieldChanged,
		audit.OldValue,
		audit.NewValue,
		audit.ChangedBy,
		audit.Notes,
	).Scan(&audit.ID, &audit.ChangedAt)

	if err != nil {
		return fmt.Errorf("gagal insert audit user: %w", err)
	}

	return nil
}

// FindByUserID — ambil semua audit log untuk 1 user, terbaru dulu.
func (r *auditUserRepository) FindByUserID(ctx context.Context, userID int) ([]*entity.AuditUser, error) {
	query := auditUserBaseSelect + `
		WHERE user_id = $1
		ORDER BY changed_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("gagal query audit user: %w", err)
	}
	defer rows.Close()

	var list []*entity.AuditUser
	for rows.Next() {
		var a entity.AuditUser
		if err := rows.Scan(
			&a.ID,
			&a.UserID,
			&a.Action,
			&a.FieldChanged,
			&a.OldValue,
			&a.NewValue,
			&a.ChangedBy,
			&a.ChangedAt,
			&a.Notes,
		); err != nil {
			return nil, fmt.Errorf("gagal scan audit user: %w", err)
		}
		list = append(list, &a)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterasi rows: %w", err)
	}

	return list, nil
}

// FindAll — ambil semua audit log dengan pagination, terbaru dulu.
func (r *auditUserRepository) FindAll(ctx context.Context, limit, offset int) ([]*entity.AuditUser, int, error) {
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	// Hitung total
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM audit_user`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("gagal count audit user: %w", err)
	}

	// Ambil data
	query := auditUserBaseSelect + `
		ORDER BY changed_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal query audit user: %w", err)
	}
	defer rows.Close()

	var list []*entity.AuditUser
	for rows.Next() {
		var a entity.AuditUser
		if err := rows.Scan(
			&a.ID,
			&a.UserID,
			&a.Action,
			&a.FieldChanged,
			&a.OldValue,
			&a.NewValue,
			&a.ChangedBy,
			&a.ChangedAt,
			&a.Notes,
		); err != nil {
			return nil, 0, fmt.Errorf("gagal scan audit user: %w", err)
		}
		list = append(list, &a)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterasi rows: %w", err)
	}

	return list, total, nil
}

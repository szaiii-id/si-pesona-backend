package repository

import (
	"context"
	"errors"
	"fmt"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ==========================================
// 1. KONTRAK INTERFACE
// ==========================================
type SatkerRepository interface {
	// === CRUD ===
	Create(ctx context.Context, satker *entity.SatuanKerja) error
	FindByID(ctx context.Context, id int64) (*entity.SatuanKerja, error)
	FindAll(ctx context.Context) ([]*entity.SatuanKerja, error)
	FindAllWithParent(ctx context.Context) ([]*entity.SatuanKerja, error)
	Update(ctx context.Context, satker *entity.SatuanKerja) error
	Delete(ctx context.Context, id int64) error

	// === Hierarki ===
	CountChildren(ctx context.Context, id int64) (int, error)
	CountPegawai(ctx context.Context, id int64) (int, error)
	FindDescendantIDs(ctx context.Context, id int64) ([]int64, error)
	IsDescendant(ctx context.Context, ancestorID, descendantID int64) (bool, error)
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
// 4. HELPER QUERY
// ==========================================
// Base SELECT dengan JOIN ke parent + computed count
const satkerBaseSelect = `
	SELECT
		sk.id,
		sk.nama_satuan_kerja,
		sk.alias,
		sk.parent_id,
		sk.created_at,
		sk.updated_at,
		sk.deleted_at,
		parent.nama_satuan_kerja AS parent_nama,
		parent.alias             AS parent_alias,
		(SELECT COUNT(*) FROM satuan_kerja c 
		 WHERE c.parent_id = sk.id AND c.deleted_at IS NULL) AS child_count,
		(SELECT COUNT(DISTINCT rj.pegawai_id) 
		 FROM riwayat_jabatan rj 
		 WHERE rj.satuan_kerja_id = sk.id AND rj.is_active = true) AS pegawai_count
	FROM satuan_kerja sk
	LEFT JOIN satuan_kerja parent ON parent.id = sk.parent_id
`

// scanSatker — helper untuk scan 1 row
func scanSatker(row pgx.Row) (*entity.SatuanKerja, error) {
	var s entity.SatuanKerja
	err := row.Scan(
		&s.ID,
		&s.NamaSatuanKerja,
		&s.Alias,
		&s.ParentID,
		&s.CreatedAt,
		&s.UpdatedAt,
		&s.DeletedAt,
		&s.ParentNama,
		&s.ParentAlias,
		&s.ChildCount,
		&s.PegawaiCount,
	)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// ==========================================
// 5. METHOD: CREATE
// ==========================================
func (r *satkerRepository) Create(ctx context.Context, satker *entity.SatuanKerja) error {
	query := `
		INSERT INTO satuan_kerja (nama_satuan_kerja, alias, parent_id)
		VALUES ($1, NULLIF($2, ''), $3)
		RETURNING id, created_at, updated_at
	`

	var aliasVal any
	if satker.Alias != nil && *satker.Alias != "" {
		aliasVal = *satker.Alias
	}

	var parentVal any
	if satker.ParentID != nil {
		parentVal = *satker.ParentID
	}

	err := r.db.QueryRow(ctx, query,
		satker.NamaSatuanKerja,
		aliasVal,
		parentVal,
	).Scan(&satker.ID, &satker.CreatedAt, &satker.UpdatedAt)

	if err != nil {
		return fmt.Errorf("gagal insert satuan_kerja: %w", err)
	}

	return nil
}

// ==========================================
// 6. METHOD: FIND BY ID
// ==========================================
func (r *satkerRepository) FindByID(ctx context.Context, id int64) (*entity.SatuanKerja, error) {
	query := satkerBaseSelect + `
		WHERE sk.id = $1 AND sk.deleted_at IS NULL
	`

	s, err := scanSatker(r.db.QueryRow(ctx, query, id))
	if err != nil {
		return nil, err
	}

	return s, nil
}

// ==========================================
// 7. METHOD: FIND ALL (simple, tanpa parent info)
// ==========================================
func (r *satkerRepository) FindAll(ctx context.Context) ([]*entity.SatuanKerja, error) {
	query := satkerBaseSelect + `
		WHERE sk.deleted_at IS NULL
		ORDER BY sk.nama_satuan_kerja ASC
	`

	return r.scanSatkerRows(ctx, query)
}

// ==========================================
// 8. METHOD: FIND ALL WITH PARENT (flat + parent info)
// ==========================================
func (r *satkerRepository) FindAllWithParent(ctx context.Context) ([]*entity.SatuanKerja, error) {
	query := satkerBaseSelect + `
		WHERE sk.deleted_at IS NULL
		ORDER BY sk.parent_id NULLS FIRST, sk.nama_satuan_kerja ASC
	`

	return r.scanSatkerRows(ctx, query)
}

// scanSatkerRows — helper untuk scan multiple rows
func (r *satkerRepository) scanSatkerRows(ctx context.Context, query string, args ...any) ([]*entity.SatuanKerja, error) {
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal query satuan_kerja: %w", err)
	}
	defer rows.Close()

	var list []*entity.SatuanKerja
	for rows.Next() {
		var s entity.SatuanKerja
		if err := rows.Scan(
			&s.ID,
			&s.NamaSatuanKerja,
			&s.Alias,
			&s.ParentID,
			&s.CreatedAt,
			&s.UpdatedAt,
			&s.DeletedAt,
			&s.ParentNama,
			&s.ParentAlias,
			&s.ChildCount,
			&s.PegawaiCount,
		); err != nil {
			return nil, fmt.Errorf("gagal scan satuan_kerja: %w", err)
		}
		list = append(list, &s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterasi rows: %w", err)
	}

	return list, nil
}

// ==========================================
// 9. METHOD: UPDATE
// ==========================================
func (r *satkerRepository) Update(ctx context.Context, satker *entity.SatuanKerja) error {
	query := `
		UPDATE satuan_kerja SET
			nama_satuan_kerja = $1,
			alias = NULLIF($2, ''),
			parent_id = $3,
			updated_at = NOW()
		WHERE id = $4 AND deleted_at IS NULL
	`

	var aliasVal any
	if satker.Alias != nil && *satker.Alias != "" {
		aliasVal = *satker.Alias
	}

	var parentVal any
	if satker.ParentID != nil {
		parentVal = *satker.ParentID
	}

	commandTag, err := r.db.Exec(ctx, query,
		satker.NamaSatuanKerja,
		aliasVal,
		parentVal,
		satker.ID,
	)
	if err != nil {
		return fmt.Errorf("gagal update satuan_kerja: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

// ==========================================
// 10. METHOD: DELETE (soft delete)
// ==========================================
func (r *satkerRepository) Delete(ctx context.Context, id int64) error {
	query := `
		UPDATE satuan_kerja SET
			deleted_at = NOW(),
			updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`

	commandTag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("gagal soft delete satuan_kerja: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

// ==========================================
// 11. METHOD: HIERARKI — CountChildren
// ==========================================
func (r *satkerRepository) CountChildren(ctx context.Context, id int64) (int, error) {
	query := `
		SELECT COUNT(*) FROM satuan_kerja
		WHERE parent_id = $1 AND deleted_at IS NULL
	`

	var count int
	if err := r.db.QueryRow(ctx, query, id).Scan(&count); err != nil {
		return 0, fmt.Errorf("gagal count children: %w", err)
	}

	return count, nil
}

// ==========================================
// 12. METHOD: HIERARKI — CountPegawai
// ==========================================
func (r *satkerRepository) CountPegawai(ctx context.Context, id int64) (int, error) {
	query := `
		SELECT COUNT(DISTINCT rj.pegawai_id)
		FROM riwayat_jabatan rj
		WHERE rj.satuan_kerja_id = $1 AND rj.is_active = true
	`

	var count int
	if err := r.db.QueryRow(ctx, query, id).Scan(&count); err != nil {
		return 0, fmt.Errorf("gagal count pegawai: %w", err)
	}

	return count, nil
}

// ==========================================
// 13. METHOD: HIERARKI — FindDescendantIDs
// ==========================================
// Ambil semua descendant (child, grandchild, dst) dari 1 satker.
// Pakai recursive CTE.
func (r *satkerRepository) FindDescendantIDs(ctx context.Context, id int64) ([]int64, error) {
	query := `
		WITH RECURSIVE descendants AS (
			SELECT id FROM satuan_kerja WHERE parent_id = $1 AND deleted_at IS NULL
			UNION ALL
			SELECT sk.id FROM satuan_kerja sk
			INNER JOIN descendants d ON sk.parent_id = d.id
			WHERE sk.deleted_at IS NULL
		)
		SELECT id FROM descendants
	`

	rows, err := r.db.Query(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("gagal query descendants: %w", err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var descendantID int64
		if err := rows.Scan(&descendantID); err != nil {
			return nil, fmt.Errorf("gagal scan descendant: %w", err)
		}
		ids = append(ids, descendantID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterasi descendants: %w", err)
	}

	return ids, nil
}

// ==========================================
// 14. METHOD: HIERARKI — IsDescendant
// ==========================================
// Cek apakah `descendantID` adalah descendant dari `ancestorID`.
// Dipakai untuk validasi circular reference (tidak boleh set parent
// ke descendant diri sendiri).
func (r *satkerRepository) IsDescendant(ctx context.Context, ancestorID, descendantID int64) (bool, error) {
	query := `
		WITH RECURSIVE descendants AS (
			SELECT id FROM satuan_kerja WHERE parent_id = $1 AND deleted_at IS NULL
			UNION ALL
			SELECT sk.id FROM satuan_kerja sk
			INNER JOIN descendants d ON sk.parent_id = d.id
			WHERE sk.deleted_at IS NULL
		)
		SELECT EXISTS(SELECT 1 FROM descendants WHERE id = $2)
	`

	var exists bool
	if err := r.db.QueryRow(ctx, query, ancestorID, descendantID).Scan(&exists); err != nil {
		return false, fmt.Errorf("gagal cek descendant: %w", err)
	}

	return exists, nil
}

// ==========================================
// 15. HANDLE ERROR — pgx.ErrNoRows
// ==========================================
var _ = errors.Is // biar import errors kepakai

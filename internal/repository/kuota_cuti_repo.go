package repository

import (
	"context"
	"strconv"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ==========================================
// 1. KONTRAK INTERFACE
// ==========================================
type KuotaCutiRepository interface {
	// --- CRUD ---
	FindByID(ctx context.Context, id int) (*entity.KuotaCuti, error)
	FindByPegawaiJenisTahun(ctx context.Context, pegawaiID, jenisCutiID, tahun int) (*entity.KuotaCuti, error)
	FindAll(ctx context.Context, filter KuotaCutiFilter) ([]*entity.KuotaCuti, int, error)
	Update(ctx context.Context, kuota *entity.KuotaCuti) error

	// --- Operasi khusus ---
	CreateBatch(ctx context.Context, list []*entity.KuotaCuti) error
	IncrementTerpakai(ctx context.Context, pegawaiID, jenisCutiID, tahun, jumlah int) error
	DecrementTerpakai(ctx context.Context, pegawaiID, jenisCutiID, tahun, jumlah int) error
	FindByPegawaiTahun(ctx context.Context, pegawaiID, tahun int) ([]*entity.KuotaCuti, error)
}

// ==========================================
// 2. FILTER STRUCT
// ==========================================
type KuotaCutiFilter struct {
	Tahun       int
	PegawaiID   int
	JenisCutiID int
	Search      string
	Limit       int
	Offset      int
}

// ==========================================
// 3. IMPLEMENTASI STRUCT
// ==========================================
type kuotaCutiRepository struct {
	db *pgxpool.Pool
}

// ==========================================
// 4. CONSTRUCTOR
// ==========================================
func NewKuotaCutiRepository(db *pgxpool.Pool) KuotaCutiRepository {
	return &kuotaCutiRepository{
		db: db,
	}
}

// ==========================================
// 5. BASE SELECT
// ==========================================
const kuotaCutiBaseSelect = `
	SELECT
		id,
		pegawai_id,
		jenis_cuti_id,
		tahun,
		kuota_awal,
		carry_over_n1,
		carry_over_n2,
		terpakai,
		is_manual_override,
		created_at,
		updated_at
	FROM kuota_cuti
`

// ==========================================
// 6. FIND BY ID
// ==========================================
func (r *kuotaCutiRepository) FindByID(ctx context.Context, id int) (*entity.KuotaCuti, error) {
	query := kuotaCutiBaseSelect + ` WHERE id = $1`

	var k entity.KuotaCuti
	err := r.db.QueryRow(ctx, query, id).Scan(
		&k.ID,
		&k.PegawaiID,
		&k.JenisCutiID,
		&k.Tahun,
		&k.KuotaAwal,
		&k.CarryOverN1,
		&k.CarryOverN2,
		&k.Terpakai,
		&k.IsManualOverride,
		&k.CreatedAt,
		&k.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &k, nil
}

// ==========================================
// 7. FIND BY PEGAWAI + JENIS + TAHUN
// ==========================================
func (r *kuotaCutiRepository) FindByPegawaiJenisTahun(
	ctx context.Context,
	pegawaiID, jenisCutiID, tahun int,
) (*entity.KuotaCuti, error) {
	query := kuotaCutiBaseSelect + `
		WHERE pegawai_id = $1
		  AND jenis_cuti_id = $2
		  AND tahun = $3
	`

	var k entity.KuotaCuti
	err := r.db.QueryRow(ctx, query, pegawaiID, jenisCutiID, tahun).Scan(
		&k.ID,
		&k.PegawaiID,
		&k.JenisCutiID,
		&k.Tahun,
		&k.KuotaAwal,
		&k.CarryOverN1,
		&k.CarryOverN2,
		&k.Terpakai,
		&k.IsManualOverride,
		&k.CreatedAt,
		&k.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &k, nil
}

// ==========================================
// 8. FIND ALL (dengan filter + pagination)
// ==========================================
func (r *kuotaCutiRepository) FindAll(
	ctx context.Context,
	filter KuotaCutiFilter,
) ([]*entity.KuotaCuti, int, error) {
	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}

	// Build WHERE clause
	where := ` WHERE 1=1`
	args := []any{}
	argIdx := 1

	if filter.Tahun > 0 {
		where += ` AND kc.tahun = $` + itoa(argIdx)
		args = append(args, filter.Tahun)
		argIdx++
	}
	if filter.PegawaiID > 0 {
		where += ` AND kc.pegawai_id = $` + itoa(argIdx)
		args = append(args, filter.PegawaiID)
		argIdx++
	}
	if filter.JenisCutiID > 0 {
		where += ` AND kc.jenis_cuti_id = $` + itoa(argIdx)
		args = append(args, filter.JenisCutiID)
		argIdx++
	}
	if filter.Search != "" {
		where += ` AND (p.nama ILIKE $` + itoa(argIdx) + ` OR p.nip ILIKE $` + itoa(argIdx) + `)`
		args = append(args, "%"+filter.Search+"%")
		argIdx++
	}

	// Count query
	countQuery := `
		SELECT COUNT(*)
		FROM kuota_cuti kc
		JOIN pegawai p ON p.id = kc.pegawai_id
	` + where

	var total int
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Data query
	dataQuery := `
		SELECT
			kc.id,
			kc.pegawai_id,
			kc.jenis_cuti_id,
			kc.tahun,
			kc.kuota_awal,
			kc.carry_over_n1,
			kc.carry_over_n2,
			kc.terpakai,
			kc.is_manual_override,
			kc.created_at,
			kc.updated_at
		FROM kuota_cuti kc
		JOIN pegawai p ON p.id = kc.pegawai_id
	` + where + `
		ORDER BY p.nama ASC, kc.tahun DESC, kc.jenis_cuti_id ASC
		LIMIT $` + itoa(argIdx) + ` OFFSET $` + itoa(argIdx+1)

	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []*entity.KuotaCuti
	for rows.Next() {
		var k entity.KuotaCuti
		if err := rows.Scan(
			&k.ID,
			&k.PegawaiID,
			&k.JenisCutiID,
			&k.Tahun,
			&k.KuotaAwal,
			&k.CarryOverN1,
			&k.CarryOverN2,
			&k.Terpakai,
			&k.IsManualOverride,
			&k.CreatedAt,
			&k.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		list = append(list, &k)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

// ==========================================
// 9. UPDATE (override manual)
// ==========================================
func (r *kuotaCutiRepository) Update(ctx context.Context, kuota *entity.KuotaCuti) error {
	query := `
		UPDATE kuota_cuti SET
			kuota_awal = $1,
			carry_over_n1 = $2,
			carry_over_n2 = $3,
			terpakai = $4,
			is_manual_override = true,
			updated_at = NOW()
		WHERE id = $5
	`

	commandTag, err := r.db.Exec(ctx, query,
		kuota.KuotaAwal,
		kuota.CarryOverN1,
		kuota.CarryOverN2,
		kuota.Terpakai,
		kuota.ID,
	)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

// ==========================================
// 10. CREATE BATCH (upsert — untuk import idempotent)
// ==========================================
//
// ⚠️ PERUBAHAN: DO NOTHING → DO UPDATE
//
// Dengan DO UPDATE:
//   - Import #1: insert data baru
//   - Import #2 (file sama): update nilai (idempotent, hasil sama)
//   - Import #3 (file koreksi): update nilai
//
// Ini penting untuk Opsi B — import bisa diulang tanpa merusak data.
func (r *kuotaCutiRepository) CreateBatch(ctx context.Context, list []*entity.KuotaCuti) error {
	if len(list) == 0 {
		return nil
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	query := `
		INSERT INTO kuota_cuti (
			pegawai_id, jenis_cuti_id, tahun,
			kuota_awal, carry_over_n1, carry_over_n2, terpakai
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (pegawai_id, jenis_cuti_id, tahun)
		DO UPDATE SET
			kuota_awal    = EXCLUDED.kuota_awal,
			carry_over_n1 = EXCLUDED.carry_over_n1,
			carry_over_n2 = EXCLUDED.carry_over_n2,
			terpakai      = EXCLUDED.terpakai,
			updated_at    = NOW()
	`

	for _, k := range list {
		_, err := tx.Exec(ctx, query,
			k.PegawaiID,
			k.JenisCutiID,
			k.Tahun,
			k.KuotaAwal,
			k.CarryOverN1,
			k.CarryOverN2,
			k.Terpakai,
		)
		if err != nil {
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}

// ==========================================
// 11. INCREMENT TERPAKAI
// ==========================================
func (r *kuotaCutiRepository) IncrementTerpakai(
	ctx context.Context,
	pegawaiID, jenisCutiID, tahun, jumlah int,
) error {
	query := `
		UPDATE kuota_cuti SET
			terpakai = terpakai + $1,
			updated_at = NOW()
		WHERE pegawai_id = $2
		  AND jenis_cuti_id = $3
		  AND tahun = $4
	`

	commandTag, err := r.db.Exec(ctx, query, jumlah, pegawaiID, jenisCutiID, tahun)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

// ==========================================
// 12. DECREMENT TERPAKAI
// ==========================================
func (r *kuotaCutiRepository) DecrementTerpakai(
	ctx context.Context,
	pegawaiID, jenisCutiID, tahun, jumlah int,
) error {
	query := `
		UPDATE kuota_cuti SET
			terpakai = GREATEST(terpakai - $1, 0),
			updated_at = NOW()
		WHERE pegawai_id = $2
		  AND jenis_cuti_id = $3
		  AND tahun = $4
	`

	commandTag, err := r.db.Exec(ctx, query, jumlah, pegawaiID, jenisCutiID, tahun)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

// ==========================================
// 13. FIND BY PEGAWAI + TAHUN
// ==========================================
func (r *kuotaCutiRepository) FindByPegawaiTahun(
	ctx context.Context,
	pegawaiID, tahun int,
) ([]*entity.KuotaCuti, error) {
	query := kuotaCutiBaseSelect + `
		WHERE pegawai_id = $1 AND tahun = $2
		ORDER BY jenis_cuti_id ASC
	`

	rows, err := r.db.Query(ctx, query, pegawaiID, tahun)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*entity.KuotaCuti
	for rows.Next() {
		var k entity.KuotaCuti
		if err := rows.Scan(
			&k.ID,
			&k.PegawaiID,
			&k.JenisCutiID,
			&k.Tahun,
			&k.KuotaAwal,
			&k.CarryOverN1,
			&k.CarryOverN2,
			&k.Terpakai,
			&k.IsManualOverride,
			&k.CreatedAt,
			&k.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, &k)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

// ==========================================
// 14. HELPER: int to string (untuk dynamic query)
// ==========================================
func itoa(i int) string {
	return strconv.Itoa(i)
}

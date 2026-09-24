package repository

import (
	"context"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ==========================================
// 1. KONTRAK INTERFACE
// ==========================================
type RiwayatJabatanRepository interface {
	// ── Standalone methods (pakai pool langsung) ──
	Create(ctx context.Context, riwayat *entity.RiwayatJabatan) error
	FindByID(ctx context.Context, id int) (*entity.RiwayatJabatan, error)
	FindByPegawaiID(ctx context.Context, pegawaiID int) ([]*entity.RiwayatJabatan, error)
	Update(ctx context.Context, riwayat *entity.RiwayatJabatan) error
	Delete(ctx context.Context, id int) error
	DeactivateAllByPegawaiID(ctx context.Context, pegawaiID int) error

	// ── Transaction support ──
	// WithTransaction jalankan fn dalam transaction, auto commit/rollback.
	// Method di dalam fn akan pakai transaction yang sama.
	WithTransaction(ctx context.Context, fn func(r RiwayatJabatanRepository) error) error
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type riwayatJabatanRepository struct {
	db *pgxpool.Pool // pool untuk standalone ops
	tx pgx.Tx        // transaction (kalau ada) — kalau nil, pakai db
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewRiwayatJabatanRepository(db *pgxpool.Pool) RiwayatJabatanRepository {
	return &riwayatJabatanRepository{
		db: db,
		tx: nil,
	}
}

// ==========================================
// 4. TRANSACTION SUPPORT
// ==========================================
func (r *riwayatJabatanRepository) WithTransaction(
	ctx context.Context,
	fn func(r RiwayatJabatanRepository) error,
) error {
	if r.tx != nil {
		return fn(r)
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		}
	}()

	txRepo := &riwayatJabatanRepository{
		db: r.db,
		tx: tx,
	}

	if err := fn(txRepo); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}

	return tx.Commit(ctx)
}

// ==========================================
// 5. HELPER INTERNAL
// ==========================================
func (r *riwayatJabatanRepository) querier() interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
} {
	if r.tx != nil {
		return r.tx
	}
	return r.db
}

// ==========================================
// 6. BASE SELECT (JOIN)
// ==========================================
const riwayatJabatanBaseSelect = `
	SELECT
		rj.id,
		rj.pegawai_id,
		rj.jabatan_id,
		rj.satuan_kerja_id,
		rj.tmt_jabatan,
		COALESCE(rj.nomor_sk, '') AS nomor_sk,
		rj.is_active,
		rj.created_at,
		rj.updated_at,
		j.nama_jabatan        AS jabatan_nama,
		sk.nama_satuan_kerja  AS satuan_kerja_nama
	FROM riwayat_jabatan rj
	JOIN jabatan j       ON j.id = rj.jabatan_id
	JOIN satuan_kerja sk ON sk.id = rj.satuan_kerja_id
`

// ==========================================
// 7. CREATE — 1 QUERY (CTE + RETURNING + JOIN)
// ==========================================
func (r *riwayatJabatanRepository) Create(ctx context.Context, riwayat *entity.RiwayatJabatan) error {
	query := `
		WITH inserted AS (
			INSERT INTO riwayat_jabatan
				(pegawai_id, jabatan_id, satuan_kerja_id, tmt_jabatan, nomor_sk, is_active)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING *
		)
		SELECT
			i.id,
			i.pegawai_id,
			i.jabatan_id,
			i.satuan_kerja_id,
			i.tmt_jabatan,
			COALESCE(i.nomor_sk, '') AS nomor_sk,
			i.is_active,
			i.created_at,
			i.updated_at,
			j.nama_jabatan        AS jabatan_nama,
			sk.nama_satuan_kerja  AS satuan_kerja_nama
		FROM inserted i
		JOIN jabatan j       ON j.id = i.jabatan_id
		JOIN satuan_kerja sk ON sk.id = i.satuan_kerja_id
	`

	err := r.querier().QueryRow(ctx, query,
		riwayat.PegawaiID,
		riwayat.JabatanID,
		riwayat.SatuanKerjaID,
		riwayat.TMTJabatan,
		riwayat.NomorSK,
		riwayat.IsActive,
	).Scan(
		&riwayat.ID,
		&riwayat.PegawaiID,
		&riwayat.JabatanID,
		&riwayat.SatuanKerjaID,
		&riwayat.TMTJabatan,
		&riwayat.NomorSK,
		&riwayat.IsActive,
		&riwayat.CreatedAt,
		&riwayat.UpdatedAt,
		&riwayat.JabatanNama,
		&riwayat.SatuanKerjaNama,
	)

	return err
}

// ==========================================
// 8. FIND BY ID
// ==========================================
func (r *riwayatJabatanRepository) FindByID(ctx context.Context, id int) (*entity.RiwayatJabatan, error) {
	query := riwayatJabatanBaseSelect + ` WHERE rj.id = $1`

	var rj entity.RiwayatJabatan
	err := r.querier().QueryRow(ctx, query, id).Scan(
		&rj.ID,
		&rj.PegawaiID,
		&rj.JabatanID,
		&rj.SatuanKerjaID,
		&rj.TMTJabatan,
		&rj.NomorSK,
		&rj.IsActive,
		&rj.CreatedAt,
		&rj.UpdatedAt,
		&rj.JabatanNama,
		&rj.SatuanKerjaNama,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}

	return &rj, nil
}

// ==========================================
// 9. FIND BY PEGAWAI ID
// ==========================================
func (r *riwayatJabatanRepository) FindByPegawaiID(ctx context.Context, pegawaiID int) ([]*entity.RiwayatJabatan, error) {
	query := riwayatJabatanBaseSelect + `
		WHERE rj.pegawai_id = $1
		ORDER BY rj.is_active DESC, rj.tmt_jabatan DESC, rj.id DESC
	`

	rows, err := r.querier().Query(ctx, query, pegawaiID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*entity.RiwayatJabatan
	for rows.Next() {
		var rj entity.RiwayatJabatan
		if err := rows.Scan(
			&rj.ID,
			&rj.PegawaiID,
			&rj.JabatanID,
			&rj.SatuanKerjaID,
			&rj.TMTJabatan,
			&rj.NomorSK,
			&rj.IsActive,
			&rj.CreatedAt,
			&rj.UpdatedAt,
			&rj.JabatanNama,
			&rj.SatuanKerjaNama,
		); err != nil {
			return nil, err
		}
		list = append(list, &rj)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

// ==========================================
// 10. UPDATE
// ==========================================
func (r *riwayatJabatanRepository) Update(ctx context.Context, riwayat *entity.RiwayatJabatan) error {
	query := `
		UPDATE riwayat_jabatan SET
			jabatan_id = $1,
			satuan_kerja_id = $2,
			tmt_jabatan = $3,
			nomor_sk = $4,
			is_active = $5,
			updated_at = NOW()
		WHERE id = $6
	`

	commandTag, err := r.querier().Exec(ctx, query,
		riwayat.JabatanID,
		riwayat.SatuanKerjaID,
		riwayat.TMTJabatan,
		riwayat.NomorSK,
		riwayat.IsActive,
		riwayat.ID,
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
// 11. DELETE — ATOMIC
// ==========================================
func (r *riwayatJabatanRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM riwayat_jabatan WHERE id = $1 AND is_active = false`

	commandTag, err := r.querier().Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

// ==========================================
// 12. DEACTIVATE ALL
// ==========================================
func (r *riwayatJabatanRepository) DeactivateAllByPegawaiID(ctx context.Context, pegawaiID int) error {
	query := `
		UPDATE riwayat_jabatan 
		SET is_active = false, updated_at = NOW()
		WHERE pegawai_id = $1 AND is_active = true
	`

	_, err := r.querier().Exec(ctx, query, pegawaiID)
	return err
}

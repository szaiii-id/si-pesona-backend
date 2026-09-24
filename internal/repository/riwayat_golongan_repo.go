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
type RiwayatGolonganRepository interface {
	// ── Standalone methods (pakai pool langsung) ──
	Create(ctx context.Context, riwayat *entity.RiwayatGolongan) error
	FindByID(ctx context.Context, id int) (*entity.RiwayatGolongan, error)
	FindByPegawaiID(ctx context.Context, pegawaiID int) ([]*entity.RiwayatGolongan, error)
	Update(ctx context.Context, riwayat *entity.RiwayatGolongan) error
	Delete(ctx context.Context, id int) error
	DeactivateAllByPegawaiID(ctx context.Context, pegawaiID int) error

	// ── Transaction support ──
	// WithTransaction jalankan fn dalam transaction, auto commit/rollback.
	// Method di dalam fn akan pakai transaction yang sama.
	WithTransaction(ctx context.Context, fn func(r RiwayatGolonganRepository) error) error
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type riwayatGolonganRepository struct {
	db *pgxpool.Pool // pool untuk standalone ops
	tx pgx.Tx        // transaction (kalau ada) — kalau nil, pakai db
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewRiwayatGolonganRepository(db *pgxpool.Pool) RiwayatGolonganRepository {
	return &riwayatGolonganRepository{
		db: db,
		tx: nil,
	}
}

// ==========================================
// 4. TRANSACTION SUPPORT
// ==========================================
// WithTransaction buka transaction, jalankan fn dengan repository yang
// di-inject tx, commit kalau sukses, rollback kalau error.
func (r *riwayatGolonganRepository) WithTransaction(
	ctx context.Context,
	fn func(r RiwayatGolonganRepository) error,
) error {
	// Kalau sudah di dalam transaction, langsung jalankan fn
	if r.tx != nil {
		return fn(r)
	}

	// Buka transaction baru
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}

	// Pastikan rollback kalau panic atau error
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		}
	}()

	// Buat repo dengan tx
	txRepo := &riwayatGolonganRepository{
		db: r.db,
		tx: tx,
	}

	// Jalankan fn
	if err := fn(txRepo); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}

	// Commit
	return tx.Commit(ctx)
}

// ==========================================
// 5. HELPER INTERNAL
// ==========================================
// querier return pgx.Tx kalau di dalam transaction, atau pool kalau standalone.
// Ini memungkinkan method yang sama dipakai standalone maupun dalam transaction.
func (r *riwayatGolonganRepository) querier() interface {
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
const riwayatGolonganBaseSelect = `
	SELECT
		rg.id,
		rg.pegawai_id,
		rg.golongan_id,
		rg.tmt_golongan,
		COALESCE(rg.nomor_sk, '') AS nomor_sk,
		rg.is_active,
		rg.created_at,
		rg.updated_at,
		g.kategori    AS golongan_kategori,
		g.kode_ruang  AS golongan_kode_ruang,
		COALESCE(g.nama_pangkat, '') AS golongan_pangkat
	FROM riwayat_golongan rg
	JOIN golongan g ON g.id = rg.golongan_id
`

// ==========================================
// 7. CREATE — 1 QUERY (CTE + RETURNING + JOIN)
// ==========================================
// Sebelumnya: INSERT + SELECT terpisah = 2 round-trip DB.
// Sekarang: 1 query dengan CTE — atomic & lebih cepat.
func (r *riwayatGolonganRepository) Create(ctx context.Context, riwayat *entity.RiwayatGolongan) error {
	query := `
		WITH inserted AS (
			INSERT INTO riwayat_golongan
				(pegawai_id, golongan_id, tmt_golongan, nomor_sk, is_active)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING *
		)
		SELECT
			i.id,
			i.pegawai_id,
			i.golongan_id,
			i.tmt_golongan,
			COALESCE(i.nomor_sk, '') AS nomor_sk,
			i.is_active,
			i.created_at,
			i.updated_at,
			g.kategori    AS golongan_kategori,
			g.kode_ruang  AS golongan_kode_ruang,
			COALESCE(g.nama_pangkat, '') AS golongan_pangkat
		FROM inserted i
		JOIN golongan g ON g.id = i.golongan_id
	`

	err := r.querier().QueryRow(ctx, query,
		riwayat.PegawaiID,
		riwayat.GolonganID,
		riwayat.TMTGolongan,
		riwayat.NomorSK,
		riwayat.IsActive,
	).Scan(
		&riwayat.ID,
		&riwayat.PegawaiID,
		&riwayat.GolonganID,
		&riwayat.TMTGolongan,
		&riwayat.NomorSK,
		&riwayat.IsActive,
		&riwayat.CreatedAt,
		&riwayat.UpdatedAt,
		&riwayat.GolonganKategori,
		&riwayat.GolonganKodeRuang,
		&riwayat.GolonganPangkat,
	)

	return err
}

// ==========================================
// 8. FIND BY ID
// ==========================================
func (r *riwayatGolonganRepository) FindByID(ctx context.Context, id int) (*entity.RiwayatGolongan, error) {
	query := riwayatGolonganBaseSelect + ` WHERE rg.id = $1`

	var rg entity.RiwayatGolongan
	err := r.querier().QueryRow(ctx, query, id).Scan(
		&rg.ID,
		&rg.PegawaiID,
		&rg.GolonganID,
		&rg.TMTGolongan,
		&rg.NomorSK,
		&rg.IsActive,
		&rg.CreatedAt,
		&rg.UpdatedAt,
		&rg.GolonganKategori,
		&rg.GolonganKodeRuang,
		&rg.GolonganPangkat,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}

	return &rg, nil
}

// ==========================================
// 9. FIND BY PEGAWAI ID
// ==========================================
// Ambil semua riwayat golongan milik pegawai.
// Urut: aktif dulu (is_active DESC), lalu TMT DESC (terbaru dulu).
func (r *riwayatGolonganRepository) FindByPegawaiID(ctx context.Context, pegawaiID int) ([]*entity.RiwayatGolongan, error) {
	query := riwayatGolonganBaseSelect + `
		WHERE rg.pegawai_id = $1
		ORDER BY rg.is_active DESC, rg.tmt_golongan DESC, rg.id DESC
	`

	rows, err := r.querier().Query(ctx, query, pegawaiID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*entity.RiwayatGolongan
	for rows.Next() {
		var rg entity.RiwayatGolongan
		if err := rows.Scan(
			&rg.ID,
			&rg.PegawaiID,
			&rg.GolonganID,
			&rg.TMTGolongan,
			&rg.NomorSK,
			&rg.IsActive,
			&rg.CreatedAt,
			&rg.UpdatedAt,
			&rg.GolonganKategori,
			&rg.GolonganKodeRuang,
			&rg.GolonganPangkat,
		); err != nil {
			return nil, err
		}
		list = append(list, &rg)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

// ==========================================
// 10. UPDATE
// ==========================================
func (r *riwayatGolonganRepository) Update(ctx context.Context, riwayat *entity.RiwayatGolongan) error {
	query := `
		UPDATE riwayat_golongan SET
			golongan_id = $1,
			tmt_golongan = $2,
			nomor_sk = $3,
			is_active = $4,
			updated_at = NOW()
		WHERE id = $5
	`

	commandTag, err := r.querier().Exec(ctx, query,
		riwayat.GolonganID,
		riwayat.TMTGolongan,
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
// 11. DELETE — ATOMIC (WHERE is_active = false)
// ==========================================
// ⚠️ FIX KRITIS: Sebelumnya di service ada alur:
//
//	  SELECT (cek is_active) → DELETE
//	Yang tidak atomik — bisa race condition.
//
// Sekarang: DELETE langsung dengan kondisi is_active = false.
// Atomic — PostgreSQL menjamin kondisi WHERE dicek & DELETE dalam 1 statement.
func (r *riwayatGolonganRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM riwayat_golongan WHERE id = $1 AND is_active = false`

	commandTag, err := r.querier().Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		// Bisa jadi:
		// 1. ID tidak ada → not found
		// 2. ID ada tapi is_active = true → tidak boleh hapus
		// Service akan handle dengan FindByID untuk pesan error yang tepat.
		return pgx.ErrNoRows
	}

	return nil
}

// ==========================================
// 12. DEACTIVATE ALL
// ==========================================
// DeactivateAllByPegawaiID matikan semua riwayat golongan milik pegawai.
// Dipakai sebelum men-set riwayat baru jadi aktif (single active).
func (r *riwayatGolonganRepository) DeactivateAllByPegawaiID(ctx context.Context, pegawaiID int) error {
	query := `
		UPDATE riwayat_golongan 
		SET is_active = false, updated_at = NOW()
		WHERE pegawai_id = $1 AND is_active = true
	`

	_, err := r.querier().Exec(ctx, query, pegawaiID)
	return err
}

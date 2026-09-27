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
type AuditNIPRepository interface {
	Create(ctx context.Context, audit *entity.AuditNIP) error
	FindByPegawaiID(ctx context.Context, pegawaiID int) ([]*entity.AuditNIP, error)
	FindByID(ctx context.Context, id int) (*entity.AuditNIP, error)
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type auditNIPRepository struct {
	db *pgxpool.Pool
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewAuditNIPRepository(db *pgxpool.Pool) AuditNIPRepository {
	return &auditNIPRepository{
		db: db,
	}
}

// ==========================================
// 4. HELPER QUERY (SELECT BASE)
// ==========================================
const auditNIPBaseSelect = `
	SELECT
		an.id,
		an.pegawai_id,
		an.nip_lama,
		an.nip_baru,
		an.alasan,
		an.diubah_oleh,
		an.created_at,
		COALESCE(p.nama, '') AS nama_pengubah
	FROM audit_nip an
	LEFT JOIN users u    ON u.id = an.diubah_oleh
	LEFT JOIN pegawai p  ON p.id = u.pegawai_id
`

// ==========================================
// 5. METHOD IMPLEMENTASI
// ==========================================

func (r *auditNIPRepository) Create(ctx context.Context, audit *entity.AuditNIP) error {
	query := `
		INSERT INTO audit_nip (
			pegawai_id, nip_lama, nip_baru, alasan, diubah_oleh
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(ctx, query,
		audit.PegawaiID,
		audit.NIPLama,
		audit.NIPBaru,
		audit.Alasan,
		audit.DiubahOleh,
	).Scan(&audit.ID, &audit.CreatedAt)
	if err != nil {
		return fmt.Errorf("gagal insert audit_nip: %w", err)
	}

	return nil
}

func (r *auditNIPRepository) FindByPegawaiID(ctx context.Context, pegawaiID int) ([]*entity.AuditNIP, error) {
	query := auditNIPBaseSelect + `
		WHERE an.pegawai_id = $1
		ORDER BY an.created_at DESC, an.id DESC
	`

	rows, err := r.db.Query(ctx, query, pegawaiID)
	if err != nil {
		return nil, fmt.Errorf("gagal query audit_nip: %w", err)
	}
	defer rows.Close()

	var list []*entity.AuditNIP
	for rows.Next() {
		var an entity.AuditNIP
		if err := rows.Scan(
			&an.ID,
			&an.PegawaiID,
			&an.NIPLama,
			&an.NIPBaru,
			&an.Alasan,
			&an.DiubahOleh,
			&an.CreatedAt,
			&an.NamaPengubah,
		); err != nil {
			return nil, fmt.Errorf("gagal scan audit_nip: %w", err)
		}
		list = append(list, &an)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterasi rows: %w", err)
	}

	return list, nil
}

func (r *auditNIPRepository) FindByID(ctx context.Context, id int) (*entity.AuditNIP, error) {
	query := auditNIPBaseSelect + ` WHERE an.id = $1`

	var an entity.AuditNIP
	err := r.db.QueryRow(ctx, query, id).Scan(
		&an.ID,
		&an.PegawaiID,
		&an.NIPLama,
		&an.NIPBaru,
		&an.Alasan,
		&an.DiubahOleh,
		&an.CreatedAt,
		&an.NamaPengubah,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}

	return &an, nil
}

package repository

import (
	"context"
	"fmt"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type InstansiRepository interface {
	Get(ctx context.Context) (*entity.PengaturanInstansi, error)
	Update(ctx context.Context, instansi *entity.PengaturanInstansi, updatedBy int) error
	UpdateLogo(ctx context.Context, logoPath, logoMime string, updatedBy int) error
	DeleteLogo(ctx context.Context, updatedBy int) error
}

type instansiRepository struct {
	db *pgxpool.Pool
}

func NewInstansiRepository(db *pgxpool.Pool) InstansiRepository {
	return &instansiRepository{db: db}
}

const instansiSelect = `
	SELECT id, pemprov, dinas, alamat, telepon, website, email, kota,
	       kode_klasifikasi_surat, kode_instansi_surat,
	       pejabat_atas_jabatan, pejabat_atas_nama, pejabat_atas_nip,
	       formulir_kepada, formulir_cq, formulir_kota_tujuan,
	       logo_path, logo_mime, logo_updated_at, updated_by, updated_at
	FROM pengaturan_instansi
	WHERE id = 1
`

func scanInstansi(row pgx.Row) (*entity.PengaturanInstansi, error) {
	var i entity.PengaturanInstansi
	err := row.Scan(
		&i.ID, &i.Pemprov, &i.Dinas, &i.Alamat, &i.Telepon, &i.Website, &i.Email, &i.Kota,
		&i.KodeKlasifikasiSurat, &i.KodeInstansiSurat,
		&i.PejabatAtasJabatan, &i.PejabatAtasNama, &i.PejabatAtasNIP,
		&i.FormulirKepada, &i.FormulirCq, &i.FormulirKotaTujuan,
		&i.LogoPath, &i.LogoMime, &i.LogoUpdatedAt, &i.UpdatedBy, &i.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

func (r *instansiRepository) Get(ctx context.Context) (*entity.PengaturanInstansi, error) {
	instansi, err := scanInstansi(r.db.QueryRow(ctx, instansiSelect))
	if err != nil {
		return nil, err
	}
	return instansi, nil
}

func (r *instansiRepository) Update(ctx context.Context, i *entity.PengaturanInstansi, updatedBy int) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE pengaturan_instansi SET
			pemprov = $1,
			dinas = $2,
			alamat = $3,
			telepon = $4,
			website = $5,
			email = $6,
			kota = $7,
			kode_klasifikasi_surat = $8,
			kode_instansi_surat = $9,
			pejabat_atas_jabatan = $10,
			pejabat_atas_nama = $11,
			pejabat_atas_nip = $12,
			formulir_kepada = $13,
			formulir_cq = $14,
			formulir_kota_tujuan = $15,
			updated_by = $16,
			updated_at = NOW()
		WHERE id = 1
	`, i.Pemprov, i.Dinas, i.Alamat, i.Telepon, i.Website, i.Email, i.Kota,
		i.KodeKlasifikasiSurat, i.KodeInstansiSurat,
		i.PejabatAtasJabatan, i.PejabatAtasNama, i.PejabatAtasNIP,
		i.FormulirKepada, i.FormulirCq, i.FormulirKotaTujuan, updatedBy)
	if err != nil {
		return fmt.Errorf("gagal update pengaturan instansi: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *instansiRepository) UpdateLogo(ctx context.Context, logoPath, logoMime string, updatedBy int) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE pengaturan_instansi SET
			logo_path = $1,
			logo_mime = $2,
			logo_updated_at = CASE WHEN $1 = '' THEN NULL ELSE NOW() END,
			updated_by = $3,
			updated_at = NOW()
		WHERE id = 1
	`, logoPath, logoMime, updatedBy)
	if err != nil {
		return fmt.Errorf("gagal update logo instansi: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *instansiRepository) DeleteLogo(ctx context.Context, updatedBy int) error {
	return r.UpdateLogo(ctx, "", "", updatedBy)
}

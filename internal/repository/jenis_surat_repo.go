package repository

import (
	"context"
	"fmt"
	"strings"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type JenisSuratRepository interface {
	FindAll(ctx context.Context) ([]*entity.JenisSurat, error)
	FindByKode(ctx context.Context, kode string) (*entity.JenisSurat, error)
	Update(ctx context.Context, jenis *entity.JenisSurat) error
}

type jenisSuratRepository struct {
	db *pgxpool.Pool
}

func NewJenisSuratRepository(db *pgxpool.Pool) JenisSuratRepository {
	return &jenisSuratRepository{db: db}
}

const jenisSuratSelect = `
	SELECT id, kode, nama_label, mode_penomoran, nomor_awal,
	       kode_klasifikasi_default, kode_instansi_override, format_template,
	       aktif, created_at, updated_at, updated_by
	FROM jenis_surat
`

func scanJenisSurat(row pgx.Row) (*entity.JenisSurat, error) {
	var j entity.JenisSurat
	if err := row.Scan(
		&j.ID, &j.Kode, &j.NamaLabel, &j.ModePenomoran, &j.NomorAwal,
		&j.KodeKlasifikasiDefault, &j.KodeInstansiOverride, &j.FormatTemplate,
		&j.Aktif, &j.CreatedAt, &j.UpdatedAt, &j.UpdatedBy,
	); err != nil {
		return nil, err
	}
	return &j, nil
}

func (r *jenisSuratRepository) FindAll(ctx context.Context) ([]*entity.JenisSurat, error) {
	rows, err := r.db.Query(ctx, jenisSuratSelect+` ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]*entity.JenisSurat, 0)
	for rows.Next() {
		j, err := scanJenisSurat(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, j)
	}
	return list, rows.Err()
}

func (r *jenisSuratRepository) FindByKode(ctx context.Context, kode string) (*entity.JenisSurat, error) {
	kode = strings.ToLower(strings.TrimSpace(kode))
	return scanJenisSurat(r.db.QueryRow(ctx, jenisSuratSelect+` WHERE kode = $1`, kode))
}

func (r *jenisSuratRepository) Update(ctx context.Context, jenis *entity.JenisSurat) error {
	if strings.TrimSpace(jenis.FormatTemplate) == "" {
		jenis.FormatTemplate = "{klasifikasi}/{urut}/{instansi}/{tahun}"
	}
	if jenis.NomorAwal < 1 {
		return fmt.Errorf("nomor_awal minimal 1")
	}
	tag, err := r.db.Exec(ctx, `
		UPDATE jenis_surat SET
			nama_label = $1,
			mode_penomoran = $2,
			nomor_awal = $3,
			kode_klasifikasi_default = $4,
			kode_instansi_override = $5,
			format_template = $6,
			aktif = $7,
			updated_by = $8,
			updated_at = NOW()
		WHERE kode = $9
	`, jenis.NamaLabel, jenis.ModePenomoran, jenis.NomorAwal,
		jenis.KodeKlasifikasiDefault, jenis.KodeInstansiOverride,
		jenis.FormatTemplate, jenis.Aktif, jenis.UpdatedBy, strings.ToLower(strings.TrimSpace(jenis.Kode)))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

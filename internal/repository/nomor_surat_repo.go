package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrInvalidNomorSuratState = errors.New("status nomor surat tidak valid")

type NomorSuratFilter struct {
	JenisID      int64
	Tahun        *int
	Bulan        int
	Status       string
	Search       string
	IncludeBatal bool
	Limit        int
	Offset       int
}

type NomorSuratRepository interface {
	FindAll(ctx context.Context, filter NomorSuratFilter) ([]*entity.NomorSurat, int, error)
	FindAllForExport(ctx context.Context, filter NomorSuratFilter) ([]*entity.NomorSurat, error)
	FindByID(ctx context.Context, jenisID, id int64) (*entity.NomorSurat, error)
	NextNomor(ctx context.Context, jenis *entity.JenisSurat, tahun int, nomorSisipan string) (int, error)
	Create(ctx context.Context, ns *entity.NomorSurat, jenis *entity.JenisSurat, format func(*entity.NomorSurat) string) error
	Update(ctx context.Context, ns *entity.NomorSurat, format func(*entity.NomorSurat) string) error
	SoftDelete(ctx context.Context, jenisID, id int64, deletedBy int) error
	Publish(ctx context.Context, id, jenisID int64, jenis *entity.JenisSurat, format func(*entity.NomorSurat) string, updatedBy int) error
	Cancel(ctx context.Context, id, jenisID int64, alasan string, updatedBy int) error
	UpdateLampiran(ctx context.Context, id, jenisID int64, namaAsli, path, mime string, ukuran int64, updatedBy int) error
	DeleteLampiran(ctx context.Context, id, jenisID int64, updatedBy int) error
}

type nomorSuratRepository struct {
	db *pgxpool.Pool
}

func NewNomorSuratRepository(db *pgxpool.Pool) NomorSuratRepository {
	return &nomorSuratRepository{db: db}
}

const nomorSuratSelect = `
	SELECT
		n.id, n.jenis_id, COALESCE(j.kode, ''), COALESCE(j.nama_label, ''),
		n.tahun, n.nomor_urut, n.nomor_sisipan,
		COALESCE(n.kode_klasifikasi, ''), COALESCE(n.kode_instansi, ''),
		COALESCE(n.nomor_lengkap, ''), n.tanggal_surat,
		COALESCE(n.perihal, ''), COALESCE(n.bidang_nama, ''),
		n.pengaju_pegawai_id, COALESCE(n.pengaju_nama, ''),
		COALESCE(n.keterangan, ''), COALESCE(n.source_type, 'standalone'), n.source_id,
		COALESCE(n.status, 'draft'), COALESCE(n.alasan_batal, ''),
		n.lampiran_nama_asli, n.lampiran_path, n.lampiran_mime, n.lampiran_ukuran,
		n.created_by, n.updated_by, n.deleted_by,
		n.created_at, n.updated_at, n.deleted_at
	FROM nomor_surat n
	JOIN jenis_surat j ON j.id = n.jenis_id
`

func scanNomorSurat(row pgx.Row) (*entity.NomorSurat, error) {
	var n entity.NomorSurat
	if err := row.Scan(
		&n.ID, &n.JenisID, &n.JenisKode, &n.JenisNama,
		&n.Tahun, &n.NomorUrut, &n.NomorSisipan,
		&n.KodeKlasifikasi, &n.KodeInstansi,
		&n.NomorLengkap, &n.TanggalSurat,
		&n.Perihal, &n.BidangNama,
		&n.PengajuPegawaiID, &n.PengajuNama,
		&n.Keterangan, &n.SourceType, &n.SourceID,
		&n.Status, &n.AlasanBatal,
		&n.LampiranNamaAsli, &n.LampiranPath, &n.LampiranMime, &n.LampiranUkuran,
		&n.CreatedBy, &n.UpdatedBy, &n.DeletedBy,
		&n.CreatedAt, &n.UpdatedAt, &n.DeletedAt,
	); err != nil {
		return nil, err
	}
	return &n, nil
}

func buildNomorSuratWhere(filter NomorSuratFilter, export bool) (string, []any) {
	where := []string{"n.deleted_at IS NULL", "n.jenis_id = $1"}
	args := []any{filter.JenisID}
	if filter.Tahun != nil {
		args = append(args, *filter.Tahun)
		where = append(where, fmt.Sprintf("n.tahun = $%d", len(args)))
	}
	if filter.Bulan > 0 {
		args = append(args, filter.Bulan)
		where = append(where, fmt.Sprintf("EXTRACT(MONTH FROM n.tanggal_surat)::int = $%d", len(args)))
	}
	if strings.TrimSpace(filter.Status) != "" {
		args = append(args, strings.TrimSpace(filter.Status))
		where = append(where, fmt.Sprintf("n.status = $%d", len(args)))
	}
	if export && !filter.IncludeBatal {
		where = append(where, "n.status <> 'batal'")
	}
	if q := strings.TrimSpace(filter.Search); q != "" {
		args = append(args, "%"+escapeLike(q)+"%")
		idx := len(args)
		where = append(where, fmt.Sprintf(`(
			n.nomor_lengkap ILIKE $%d ESCAPE '\'
			OR n.perihal ILIKE $%d ESCAPE '\'
			OR n.bidang_nama ILIKE $%d ESCAPE '\'
			OR n.pengaju_nama ILIKE $%d ESCAPE '\'
			OR n.keterangan ILIKE $%d ESCAPE '\'
			OR COALESCE(n.nomor_sisipan, '') ILIKE $%d ESCAPE '\'
		)`, idx, idx, idx, idx, idx, idx))
	}
	return strings.Join(where, " AND "), args
}

func (r *nomorSuratRepository) FindAll(ctx context.Context, filter NomorSuratFilter) ([]*entity.NomorSurat, int, error) {
	where, args := buildNomorSuratWhere(filter, false)
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM nomor_surat n WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 10
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}
	args = append(args, limit, offset)
	query := nomorSuratSelect + ` WHERE ` + where +
		fmt.Sprintf(` ORDER BY n.tanggal_surat DESC, n.id DESC LIMIT $%d OFFSET $%d`, len(args)-1, len(args))
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]*entity.NomorSurat, 0)
	for rows.Next() {
		n, err := scanNomorSurat(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, n)
	}
	return list, total, rows.Err()
}

func (r *nomorSuratRepository) FindAllForExport(ctx context.Context, filter NomorSuratFilter) ([]*entity.NomorSurat, error) {
	where, args := buildNomorSuratWhere(filter, true)
	query := nomorSuratSelect + ` WHERE ` + where + ` ORDER BY n.tanggal_surat ASC, n.id ASC`
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]*entity.NomorSurat, 0)
	for rows.Next() {
		n, err := scanNomorSurat(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, n)
	}
	return list, rows.Err()
}

func (r *nomorSuratRepository) FindByID(ctx context.Context, jenisID, id int64) (*entity.NomorSurat, error) {
	return scanNomorSurat(r.db.QueryRow(ctx, nomorSuratSelect+
		` WHERE n.id = $1 AND n.jenis_id = $2 AND n.deleted_at IS NULL`, id, jenisID))
}

func (r *nomorSuratRepository) NextNomor(ctx context.Context, jenis *entity.JenisSurat, tahun int, nomorSisipan string) (int, error) {
	return peekNextNomor(ctx, r.db, jenis.ID, tahun, nomorSisipan, jenis.NomorAwal)
}

type queryRower interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func peekNextNomor(ctx context.Context, db queryRower, jenisID int64, tahun int, nomorSisipan string, nomorAwal int) (int, error) {
	if nomorAwal < 1 {
		nomorAwal = 1
	}
	var maxNomor int
	err := db.QueryRow(ctx, `
		SELECT COALESCE(MAX(nomor_urut), 0)
		FROM nomor_surat
		WHERE jenis_id = $1 AND tahun = $2
		  AND deleted_at IS NULL
		  AND nomor_urut IS NOT NULL
		  AND COALESCE(nomor_sisipan, '') = $3
	`, jenisID, tahun, strings.TrimSpace(nomorSisipan)).Scan(&maxNomor)
	if err != nil {
		return 0, err
	}
	if maxNomor < nomorAwal {
		return nomorAwal, nil
	}
	return maxNomor + 1, nil
}

func lockNomorSurat(ctx context.Context, tx pgx.Tx, jenisKode string, tahun int) error {
	key := fmt.Sprintf("nomor_surat_%s_%d", jenisKode, tahun)
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, key)
	if err != nil {
		return fmt.Errorf("gagal mengunci nomor surat: %w", err)
	}
	return nil
}

func (r *nomorSuratRepository) Create(ctx context.Context, ns *entity.NomorSurat, jenis *entity.JenisSurat, format func(*entity.NomorSurat) string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if ns.Status == "terbit" && jenis.ModePenomoran == "auto" {
		if err := lockNomorSurat(ctx, tx, jenis.Kode, ns.Tahun); err != nil {
			return err
		}
		urut, err := peekNextNomor(ctx, tx, jenis.ID, ns.Tahun, ptrStringValue(ns.NomorSisipan), jenis.NomorAwal)
		if err != nil {
			return err
		}
		ns.NomorUrut = &urut
	}
	if format != nil {
		ns.NomorLengkap = format(ns)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO nomor_surat (
			jenis_id, tahun, nomor_urut, nomor_sisipan,
			kode_klasifikasi, kode_instansi, nomor_lengkap, tanggal_surat,
			perihal, bidang_nama, pengaju_pegawai_id, pengaju_nama, keterangan,
			source_type, source_id, status, alasan_batal,
			created_by, updated_by
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, $7, $8,
			$9, $10, $11, $12, $13,
			$14, $15, $16, $17,
			$18, $18
		)
		RETURNING id, created_at, updated_at
	`, ns.JenisID, ns.Tahun, ns.NomorUrut, ns.NomorSisipan,
		ns.KodeKlasifikasi, ns.KodeInstansi, ns.NomorLengkap, ns.TanggalSurat,
		ns.Perihal, ns.BidangNama, ns.PengajuPegawaiID, ns.PengajuNama, ns.Keterangan,
		ns.SourceType, ns.SourceID, ns.Status, ns.AlasanBatal,
		ns.CreatedBy,
	).Scan(&ns.ID, &ns.CreatedAt, &ns.UpdatedAt)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func ptrStringValue(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func (r *nomorSuratRepository) Update(ctx context.Context, ns *entity.NomorSurat, format func(*entity.NomorSurat) string) error {
	if format != nil {
		ns.NomorLengkap = format(ns)
	}
	tag, err := r.db.Exec(ctx, `
		UPDATE nomor_surat SET
			tahun = $1,
			nomor_urut = $2,
			nomor_sisipan = $3,
			kode_klasifikasi = $4,
			kode_instansi = $5,
			nomor_lengkap = $6,
			tanggal_surat = $7,
			perihal = $8,
			bidang_nama = $9,
			pengaju_pegawai_id = $10,
			pengaju_nama = $11,
			keterangan = $12,
			updated_by = $13,
			updated_at = NOW()
		WHERE id = $14 AND jenis_id = $15 AND deleted_at IS NULL
	`, ns.Tahun, ns.NomorUrut, ns.NomorSisipan, ns.KodeKlasifikasi,
		ns.KodeInstansi, ns.NomorLengkap, ns.TanggalSurat, ns.Perihal,
		ns.BidangNama, ns.PengajuPegawaiID, ns.PengajuNama, ns.Keterangan,
		ns.UpdatedBy, ns.ID, ns.JenisID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *nomorSuratRepository) SoftDelete(ctx context.Context, jenisID, id int64, deletedBy int) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE nomor_surat SET
			deleted_at = NOW(),
			deleted_by = NULLIF($3, 0),
			updated_by = NULLIF($3, 0),
			updated_at = NOW()
		WHERE id = $1 AND jenis_id = $2 AND deleted_at IS NULL AND status = 'draft'
	`, id, jenisID, deletedBy)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrInvalidNomorSuratState
	}
	return nil
}

func (r *nomorSuratRepository) Publish(ctx context.Context, id, jenisID int64, jenis *entity.JenisSurat, format func(*entity.NomorSurat) string, updatedBy int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	existing, err := scanNomorSurat(tx.QueryRow(ctx, nomorSuratSelect+
		` WHERE n.id = $1 AND n.jenis_id = $2 AND n.deleted_at IS NULL FOR UPDATE OF n`, id, jenisID))
	if err != nil {
		return err
	}
	if existing.Status != "draft" {
		return ErrInvalidNomorSuratState
	}
	if jenis.ModePenomoran == "auto" {
		if err := lockNomorSurat(ctx, tx, jenis.Kode, existing.Tahun); err != nil {
			return err
		}
		urut, err := peekNextNomor(ctx, tx, jenis.ID, existing.Tahun, ptrStringValue(existing.NomorSisipan), jenis.NomorAwal)
		if err != nil {
			return err
		}
		existing.NomorUrut = &urut
	}
	if existing.NomorUrut == nil {
		return ErrInvalidNomorSuratState
	}
	if format != nil {
		existing.NomorLengkap = format(existing)
	}
	tag, err := tx.Exec(ctx, `
		UPDATE nomor_surat SET
			nomor_urut = $1,
			kode_klasifikasi = $2,
			kode_instansi = $3,
			nomor_lengkap = $4,
			status = 'terbit',
			updated_by = $5,
			updated_at = NOW()
		WHERE id = $6 AND jenis_id = $7 AND deleted_at IS NULL AND status = 'draft'
	`, existing.NomorUrut, existing.KodeKlasifikasi, existing.KodeInstansi,
		existing.NomorLengkap, updatedBy, id, jenisID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrInvalidNomorSuratState
	}
	return tx.Commit(ctx)
}

func (r *nomorSuratRepository) Cancel(ctx context.Context, id, jenisID int64, alasan string, updatedBy int) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE nomor_surat SET
			status = 'batal',
			alasan_batal = $1,
			updated_by = $2,
			updated_at = NOW()
		WHERE id = $3 AND jenis_id = $4 AND deleted_at IS NULL AND status <> 'batal'
	`, alasan, updatedBy, id, jenisID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrInvalidNomorSuratState
	}
	return nil
}

func (r *nomorSuratRepository) UpdateLampiran(ctx context.Context, id, jenisID int64, namaAsli, path, mime string, ukuran int64, updatedBy int) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE nomor_surat SET
			lampiran_nama_asli = $1,
			lampiran_path = $2,
			lampiran_mime = $3,
			lampiran_ukuran = $4,
			updated_by = $5,
			updated_at = NOW()
		WHERE id = $6 AND jenis_id = $7 AND deleted_at IS NULL
	`, namaAsli, path, mime, ukuran, updatedBy, id, jenisID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *nomorSuratRepository) DeleteLampiran(ctx context.Context, id, jenisID int64, updatedBy int) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE nomor_surat SET
			lampiran_nama_asli = NULL,
			lampiran_path = NULL,
			lampiran_mime = NULL,
			lampiran_ukuran = NULL,
			updated_by = $1,
			updated_at = NOW()
		WHERE id = $2 AND jenis_id = $3 AND deleted_at IS NULL
	`, updatedBy, id, jenisID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

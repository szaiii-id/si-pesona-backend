package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalidNomorSuratState = errors.New("status nomor surat tidak valid")
	ErrNomorManualWajib       = errors.New("nomor urut manual wajib diisi")
)

type NomorSuratFilter struct {
	JenisID          int64
	Tahun            *int
	Bulan            int
	Status           string
	Search           string
	IncludeBatal     bool
	IncludeDraft     bool
	VisibleUserID    int
	VisiblePegawaiID int
	Limit            int
	Offset           int
}

type NomorSuratRepository interface {
	FindAll(ctx context.Context, filter NomorSuratFilter) ([]*entity.NomorSurat, int, error)
	FindAllForExport(ctx context.Context, filter NomorSuratFilter) ([]*entity.NomorSurat, error)
	FindByID(ctx context.Context, jenisID, id int64) (*entity.NomorSurat, error)
	NextNomor(ctx context.Context, jenis *entity.JenisSurat, tahun int) (int, error)
	Create(ctx context.Context, ns *entity.NomorSurat, jenis *entity.JenisSurat, format func(*entity.NomorSurat) string) error
	Update(ctx context.Context, ns *entity.NomorSurat, format func(*entity.NomorSurat) string) error
	SoftDelete(ctx context.Context, jenisID, id int64, deletedBy int) error
	Submit(ctx context.Context, jenisID, id int64, actorID int, alasanAudit string) error
	ReturnToDraft(ctx context.Context, jenisID, id int64, actorID int, catatan string) error
	Publish(ctx context.Context, id, jenisID int64, jenis *entity.JenisSurat, format func(*entity.NomorSurat) string, updatedBy int) error
	PublishDraft(ctx context.Context, id, jenisID int64, jenis *entity.JenisSurat, format func(*entity.NomorSurat) string, updatedBy int, manualNomor *int, alasanAudit string, isBackdate, isSusulan bool) error
	Cancel(ctx context.Context, id, jenisID int64, alasan string, updatedBy int) error
	UpdateLampiran(ctx context.Context, id, jenisID int64, namaAsli, path, mime string, ukuran int64, updatedBy int) error
	DeleteLampiran(ctx context.Context, id, jenisID int64, updatedBy int) error
	LogAuditNomorSurat(ctx context.Context, id int64, aksi string, actorID int, alasan string, metadata map[string]any) error
	AuditInternal(ctx context.Context, nomorSuratID int64) ([]*entity.AuditInternal, error)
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
		n.tahun, n.nomor_urut,
		COALESCE(n.kode_klasifikasi, ''), COALESCE(n.kode_instansi, ''),
		COALESCE(n.nomor_lengkap, ''), n.tanggal_surat,
		COALESCE(n.perihal, ''), COALESCE(n.bidang_nama, ''),
		n.pengaju_pegawai_id, COALESCE(n.pengaju_nama, ''),
		COALESCE(n.keterangan, ''), COALESCE(n.source_type, 'standalone'), n.source_id,
		COALESCE(n.status, 'draft'), COALESCE(n.alasan_batal, ''),
		COALESCE(n.alasan_audit, ''), n.is_backdate, n.is_susulan,
		n.submitted_at, n.submitted_by, COALESCE(n.catatan_revisi, ''),
		n.published_at, n.published_by,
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
		&n.Tahun, &n.NomorUrut,
		&n.KodeKlasifikasi, &n.KodeInstansi,
		&n.NomorLengkap, &n.TanggalSurat,
		&n.Perihal, &n.BidangNama,
		&n.PengajuPegawaiID, &n.PengajuNama,
		&n.Keterangan, &n.SourceType, &n.SourceID,
		&n.Status, &n.AlasanBatal,
		&n.AlasanAudit, &n.IsBackdate, &n.IsSusulan,
		&n.SubmittedAt, &n.SubmittedBy, &n.CatatanRevisi,
		&n.PublishedAt, &n.PublishedBy,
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
	if export && !filter.IncludeDraft {
		where = append(where, "n.status <> 'draft'")
	}
	if filter.VisibleUserID > 0 || filter.VisiblePegawaiID > 0 {
		args = append(args, filter.VisibleUserID, filter.VisiblePegawaiID)
		where = append(where, fmt.Sprintf("(n.created_by = $%d OR n.pengaju_pegawai_id = $%d)", len(args)-1, len(args)))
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
		)`, idx, idx, idx, idx, idx))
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

func (r *nomorSuratRepository) NextNomor(ctx context.Context, jenis *entity.JenisSurat, tahun int) (int, error) {
	return peekNextNomor(ctx, r.db, jenis.ID, tahun, jenis.NomorAwal)
}

type queryRower interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func peekNextNomor(ctx context.Context, db queryRower, jenisID int64, tahun int, nomorAwal int) (int, error) {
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
	`, jenisID, tahun).Scan(&maxNomor)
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
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, key)
	if err != nil {
		return fmt.Errorf("gagal mengunci nomor surat: %w", err)
	}
	return nil
}

func insertAuditDokumenTx(ctx context.Context, tx pgx.Tx, sourceType string, sourceID int64, nomorSuratID *int64, aksi string, actorID int, alasan string, metadata map[string]any) error {
	if metadata == nil {
		metadata = map[string]any{}
	}
	meta, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO audit_dokumen (source_type, source_id, nomor_surat_id, aksi, actor_id, alasan, metadata)
		VALUES ($1, $2, $3, $4, NULLIF($5, 0), NULLIF(BTRIM($6), ''), $7::jsonb)
	`, sourceType, sourceID, nomorSuratID, aksi, actorID, alasan, string(meta))
	return err
}

func insertAuditNomorSuratTx(ctx context.Context, tx pgx.Tx, nomorSuratID int64, aksi string, actorID int, alasan string, metadata map[string]any) error {
	if metadata == nil {
		metadata = map[string]any{}
	}
	meta, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO audit_nomor_surat (nomor_surat_id, aksi, actor_id, alasan, metadata)
		VALUES ($1, $2, NULLIF($3, 0), NULLIF(BTRIM($4), ''), $5::jsonb)
	`, nomorSuratID, aksi, actorID, alasan, string(meta))
	return err
}

func (r *nomorSuratRepository) Create(ctx context.Context, ns *entity.NomorSurat, jenis *entity.JenisSurat, format func(*entity.NomorSurat) string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if ns.Status == "" {
		ns.Status = "draft"
	}
	if ns.Status == "terbit" && jenis.ModePenomoran == "auto" {
		if err := lockNomorSurat(ctx, tx, jenis.Kode, ns.Tahun); err != nil {
			return err
		}
		urut, err := peekNextNomor(ctx, tx, jenis.ID, ns.Tahun, jenis.NomorAwal)
		if err != nil {
			return err
		}
		ns.NomorUrut = &urut
	}
	if ns.Status == "draft" && jenis.ModePenomoran == "auto" {
		ns.NomorUrut = nil
	}
	if format != nil {
		ns.NomorLengkap = format(ns)
	}
	var publishedAt any
	var publishedBy any
	if ns.Status == "terbit" || ns.Status == "batal" {
		publishedAt = "NOW()"
		if ns.CreatedBy != nil {
			publishedBy = *ns.CreatedBy
		}
	}
	_ = publishedAt
	_ = publishedBy
	err = tx.QueryRow(ctx, `
		INSERT INTO nomor_surat (
			jenis_id, tahun, nomor_urut,
			kode_klasifikasi, kode_instansi, nomor_lengkap, tanggal_surat,
			perihal, bidang_nama, pengaju_pegawai_id, pengaju_nama, keterangan,
			source_type, source_id, status, alasan_batal, alasan_audit,
			published_at, published_by,
			created_by, updated_by
		) VALUES (
			$1, $2, $3,
			$4, $5, $6, $7,
			$8, $9, $10, $11, $12,
			$13, $14, $15, $16, NULLIF(BTRIM($17), ''),
			CASE WHEN $15 IN ('terbit','batal') THEN NOW() ELSE NULL END,
			CASE WHEN $15 IN ('terbit','batal') THEN $18::int ELSE NULL::int END,
			$18::int, $18::int
		)
		RETURNING id, created_at, updated_at, published_at
	`, ns.JenisID, ns.Tahun, ns.NomorUrut,
		ns.KodeKlasifikasi, ns.KodeInstansi, ns.NomorLengkap, ns.TanggalSurat,
		ns.Perihal, ns.BidangNama, ns.PengajuPegawaiID, ns.PengajuNama, ns.Keterangan,
		ns.SourceType, ns.SourceID, ns.Status, ns.AlasanBatal, ns.AlasanAudit,
		ns.CreatedBy,
	).Scan(&ns.ID, &ns.CreatedAt, &ns.UpdatedAt, &ns.PublishedAt)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *nomorSuratRepository) Update(ctx context.Context, ns *entity.NomorSurat, format func(*entity.NomorSurat) string) error {
	if format != nil {
		ns.NomorLengkap = format(ns)
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockNomorSurat(ctx, tx, "update", ns.Tahun); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `
		UPDATE nomor_surat SET
			tahun = $1,
			nomor_urut = $2,
			kode_klasifikasi = $3,
			kode_instansi = $4,
			nomor_lengkap = $5,
			tanggal_surat = $6,
			perihal = $7,
			bidang_nama = $8,
			pengaju_pegawai_id = $9,
			pengaju_nama = $10,
			keterangan = $11,
			alasan_audit = NULLIF(BTRIM($12), ''),
			updated_by = $13,
			updated_at = NOW()
		WHERE id = $14 AND jenis_id = $15 AND deleted_at IS NULL
	`, ns.Tahun, ns.NomorUrut, ns.KodeKlasifikasi,
		ns.KodeInstansi, ns.NomorLengkap, ns.TanggalSurat, ns.Perihal,
		ns.BidangNama, ns.PengajuPegawaiID, ns.PengajuNama, ns.Keterangan,
		ns.AlasanAudit, ns.UpdatedBy, ns.ID, ns.JenisID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return tx.Commit(ctx)
}

func (r *nomorSuratRepository) Submit(ctx context.Context, jenisID, id int64, actorID int, alasanAudit string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `
		UPDATE nomor_surat SET
			submitted_at = NOW(),
			submitted_by = NULLIF($3, 0),
			alasan_audit = COALESCE(NULLIF(BTRIM($4), ''), alasan_audit),
			catatan_revisi = NULL,
			updated_by = NULLIF($3, 0),
			updated_at = NOW()
		WHERE id = $1 AND jenis_id = $2 AND deleted_at IS NULL AND status = 'draft' AND submitted_at IS NULL
	`, id, jenisID, actorID, alasanAudit)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrInvalidNomorSuratState
	}
	if err := insertAuditDokumenTx(ctx, tx, "nomor_surat", id, &id, "submit_draft", actorID, alasanAudit, nil); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *nomorSuratRepository) ReturnToDraft(ctx context.Context, jenisID, id int64, actorID int, catatan string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `
		UPDATE nomor_surat SET
			submitted_at = NULL,
			submitted_by = NULL,
			catatan_revisi = $4,
			updated_by = NULLIF($3, 0),
			updated_at = NOW()
		WHERE id = $1 AND jenis_id = $2 AND deleted_at IS NULL AND status = 'draft' AND submitted_at IS NOT NULL
	`, id, jenisID, actorID, catatan)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrInvalidNomorSuratState
	}
	if err := insertAuditDokumenTx(ctx, tx, "nomor_surat", id, &id, "return_draft", actorID, catatan, nil); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *nomorSuratRepository) SoftDelete(ctx context.Context, jenisID, id int64, deletedBy int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `
		UPDATE nomor_surat SET
			deleted_at = NOW(),
			deleted_by = NULLIF($3, 0),
			updated_by = NULLIF($3, 0),
			updated_at = NOW()
		WHERE id = $1 AND jenis_id = $2 AND deleted_at IS NULL AND status = 'draft' AND submitted_at IS NULL
	`, id, jenisID, deletedBy)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrInvalidNomorSuratState
	}
	if err := insertAuditDokumenTx(ctx, tx, "nomor_surat", id, nil, "delete_draft", deletedBy, "", nil); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *nomorSuratRepository) Publish(ctx context.Context, id, jenisID int64, jenis *entity.JenisSurat, format func(*entity.NomorSurat) string, updatedBy int) error {
	return r.PublishDraft(ctx, id, jenisID, jenis, format, updatedBy, nil, "", false, false)
}

func (r *nomorSuratRepository) PublishDraft(ctx context.Context, id, jenisID int64, jenis *entity.JenisSurat, format func(*entity.NomorSurat) string, updatedBy int, manualNomor *int, alasanAudit string, isBackdate, isSusulan bool) error {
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
		urut, err := peekNextNomor(ctx, tx, jenis.ID, existing.Tahun, jenis.NomorAwal)
		if err != nil {
			return err
		}
		existing.NomorUrut = &urut
	} else {
		if manualNomor == nil || *manualNomor < 1 {
			return ErrInvalidNomorSuratState
		}
		existing.NomorUrut = manualNomor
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
			alasan_audit = NULLIF(BTRIM($5), ''),
			is_backdate = $6,
			is_susulan = $7,
			submitted_at = NULL,
			submitted_by = NULL,
			published_at = NOW(),
			published_by = NULLIF($8, 0),
			updated_by = NULLIF($8, 0),
			updated_at = NOW()
		WHERE id = $9 AND jenis_id = $10 AND deleted_at IS NULL AND status = 'draft'
	`, existing.NomorUrut, existing.KodeKlasifikasi, existing.KodeInstansi,
		existing.NomorLengkap, alasanAudit, isBackdate, isSusulan,
		updatedBy, id, jenisID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrInvalidNomorSuratState
	}
	if err := insertAuditNomorSuratTx(ctx, tx, id, "publish", updatedBy, alasanAudit, map[string]any{
		"nomor_urut":  existing.NomorUrut,
		"is_backdate": isBackdate,
		"is_susulan":  isSusulan,
	}); err != nil {
		return err
	}
	if isBackdate {
		if err := insertAuditNomorSuratTx(ctx, tx, id, "backdate_override", updatedBy, alasanAudit, nil); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *nomorSuratRepository) Cancel(ctx context.Context, id, jenisID int64, alasan string, updatedBy int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `
		UPDATE nomor_surat SET
			status = 'batal',
			alasan_batal = $1,
			updated_by = $2,
			updated_at = NOW()
		WHERE id = $3 AND jenis_id = $4 AND deleted_at IS NULL AND status = 'terbit'
	`, alasan, updatedBy, id, jenisID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrInvalidNomorSuratState
	}
	if err := insertAuditNomorSuratTx(ctx, tx, id, "cancel", updatedBy, alasan, nil); err != nil {
		return err
	}
	return tx.Commit(ctx)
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

func (r *nomorSuratRepository) LogAuditNomorSurat(ctx context.Context, id int64, aksi string, actorID int, alasan string, metadata map[string]any) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := insertAuditNomorSuratTx(ctx, tx, id, aksi, actorID, alasan, metadata); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *nomorSuratRepository) AuditInternal(ctx context.Context, nomorSuratID int64) ([]*entity.AuditInternal, error) {
	rows, err := r.db.Query(ctx, `
		SELECT ad.id, 'dokumen', ad.aksi, ad.actor_id,
		       COALESCE(p.nama, ''), ad.server_time, COALESCE(ad.alasan, ''), ad.metadata
		FROM audit_dokumen ad
		LEFT JOIN users u ON u.id = ad.actor_id
		LEFT JOIN pegawai p ON p.id = u.pegawai_id
		WHERE ad.source_type = 'nomor_surat' AND ad.source_id = $1
		UNION ALL
		SELECT ans.id, 'nomor_surat', ans.aksi, ans.actor_id,
		       COALESCE(p.nama, ''), ans.server_time, COALESCE(ans.alasan, ''), ans.metadata
		FROM audit_nomor_surat ans
		LEFT JOIN users u ON u.id = ans.actor_id
		LEFT JOIN pegawai p ON p.id = u.pegawai_id
		WHERE ans.nomor_surat_id = $1
		ORDER BY server_time ASC, id ASC
	`, nomorSuratID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*entity.AuditInternal, 0)
	for rows.Next() {
		var a entity.AuditInternal
		var metaRaw []byte
		if err := rows.Scan(&a.ID, &a.Sumber, &a.Aksi, &a.ActorID, &a.ActorNama, &a.ServerTime, &a.Alasan, &metaRaw); err != nil {
			return nil, err
		}
		if len(metaRaw) > 0 {
			_ = json.Unmarshal(metaRaw, &a.Metadata)
		}
		if a.Metadata == nil {
			a.Metadata = map[string]any{}
		}
		out = append(out, &a)
	}
	return out, rows.Err()
}

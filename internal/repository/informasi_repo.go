package repository

import (
	"context"
	"fmt"
	"strings"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type InformasiFilter struct {
	Kategori string
	Search   string
	Limit    int
	Offset   int
}

type InformasiRepository interface {
	Create(ctx context.Context, informasi *entity.Informasi) error
	Update(ctx context.Context, informasi *entity.Informasi) error
	SoftDelete(ctx context.Context, id int64, deletedBy int) error
	FindByID(ctx context.Context, id int64) (*entity.Informasi, error)
	FindAll(ctx context.Context, filter InformasiFilter) ([]*entity.Informasi, int, error)
	FindLampiranByInformasiID(ctx context.Context, informasiID int64) ([]*entity.LampiranInformasi, error)
	FindLampiranByInformasiIDs(ctx context.Context, informasiIDs []int64) (map[int64][]*entity.LampiranInformasi, error)
	CreateLampiranBatch(ctx context.Context, lampiran []*entity.LampiranInformasi) error
	FindLampiranByID(ctx context.Context, informasiID, id int64) (*entity.LampiranInformasi, error)
	DeleteLampiran(ctx context.Context, id int64) error
}

type informasiRepository struct {
	db *pgxpool.Pool
}

func NewInformasiRepository(db *pgxpool.Pool) InformasiRepository {
	return &informasiRepository{db: db}
}

const informasiSelect = `
	SELECT
		i.id,
		i.kategori,
		i.judul,
		COALESCE(i.deskripsi, ''),
		COALESCE(i.catatan, ''),
		i.created_by,
		i.updated_by,
		COALESCE(p.nama, ''),
		i.created_at,
		i.updated_at
	FROM informasi i
	LEFT JOIN users u ON u.id = i.created_by
	LEFT JOIN pegawai p ON p.id = u.pegawai_id AND p.deleted_at IS NULL
`

func scanInformasi(row pgx.Row) (*entity.Informasi, error) {
	var info entity.Informasi
	if err := row.Scan(
		&info.ID, &info.Kategori, &info.Judul, &info.Deskripsi, &info.Catatan,
		&info.CreatedBy, &info.UpdatedBy, &info.Pembuat, &info.CreatedAt, &info.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return &info, nil
}

func escapeLike(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(value)
}

func buildInformasiWhere(filter InformasiFilter) (string, []any) {
	where := []string{"i.deleted_at IS NULL"}
	args := make([]any, 0, 3)
	if kategori := strings.TrimSpace(filter.Kategori); kategori != "" {
		args = append(args, kategori)
		where = append(where, fmt.Sprintf("i.kategori = $%d", len(args)))
	}
	if search := strings.TrimSpace(filter.Search); search != "" {
		args = append(args, "%"+escapeLike(search)+"%")
		idx := len(args)
		where = append(where, fmt.Sprintf(
			"(i.judul ILIKE $%d ESCAPE '\\' OR COALESCE(i.deskripsi, '') ILIKE $%d ESCAPE '\\' OR COALESCE(i.catatan, '') ILIKE $%d ESCAPE '\\')",
			idx, idx, idx,
		))
	}
	return strings.Join(where, " AND "), args
}

func (r *informasiRepository) Create(ctx context.Context, informasi *entity.Informasi) error {
	return r.db.QueryRow(ctx, `
		INSERT INTO informasi (kategori, judul, deskripsi, catatan, created_by, updated_by)
		VALUES ($1, $2, $3, $4, $5, $5)
		RETURNING id, created_at, updated_at
	`, informasi.Kategori, informasi.Judul, informasi.Deskripsi, informasi.Catatan, informasi.CreatedBy).
		Scan(&informasi.ID, &informasi.CreatedAt, &informasi.UpdatedAt)
}

func (r *informasiRepository) Update(ctx context.Context, informasi *entity.Informasi) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE informasi SET
			kategori = $1,
			judul = $2,
			deskripsi = $3,
			catatan = $4,
			updated_by = $5,
			updated_at = NOW()
		WHERE id = $6 AND deleted_at IS NULL
	`, informasi.Kategori, informasi.Judul, informasi.Deskripsi, informasi.Catatan, informasi.UpdatedBy, informasi.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *informasiRepository) SoftDelete(ctx context.Context, id int64, deletedBy int) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE informasi SET
			deleted_at = NOW(),
			deleted_by = NULLIF($2, 0),
			updated_by = NULLIF($2, 0),
			updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`, id, deletedBy)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *informasiRepository) FindByID(ctx context.Context, id int64) (*entity.Informasi, error) {
	info, err := scanInformasi(r.db.QueryRow(ctx, informasiSelect+` WHERE i.id = $1 AND i.deleted_at IS NULL`, id))
	if err != nil {
		return nil, err
	}
	lampiran, err := r.FindLampiranByInformasiID(ctx, info.ID)
	if err != nil {
		return nil, err
	}
	info.Lampiran = lampiran
	return info, nil
}

func (r *informasiRepository) FindAll(ctx context.Context, filter InformasiFilter) ([]*entity.Informasi, int, error) {
	where, args := buildInformasiWhere(filter)
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM informasi i WHERE `+where, args...).Scan(&total); err != nil {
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
	query := informasiSelect + ` WHERE ` + where +
		fmt.Sprintf(` ORDER BY i.created_at DESC, i.id DESC LIMIT $%d OFFSET $%d`, len(args)-1, len(args))
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]*entity.Informasi, 0)
	for rows.Next() {
		info, err := scanInformasi(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, info)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func scanLampiranInformasi(rows pgx.Rows) (*entity.LampiranInformasi, error) {
	var l entity.LampiranInformasi
	if err := rows.Scan(&l.ID, &l.InformasiID, &l.NamaAsli, &l.Path, &l.MimeType, &l.Ukuran, &l.CreatedBy, &l.CreatedAt); err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *informasiRepository) FindLampiranByInformasiID(ctx context.Context, informasiID int64) ([]*entity.LampiranInformasi, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, informasi_id, nama_asli, path, mime_type, ukuran, created_by, created_at
		FROM lampiran_informasi
		WHERE informasi_id = $1
		ORDER BY created_at ASC, id ASC
	`, informasiID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*entity.LampiranInformasi, 0)
	for rows.Next() {
		l, err := scanLampiranInformasi(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (r *informasiRepository) FindLampiranByInformasiIDs(ctx context.Context, informasiIDs []int64) (map[int64][]*entity.LampiranInformasi, error) {
	out := make(map[int64][]*entity.LampiranInformasi, len(informasiIDs))
	if len(informasiIDs) == 0 {
		return out, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, informasi_id, nama_asli, path, mime_type, ukuran, created_by, created_at
		FROM lampiran_informasi
		WHERE informasi_id = ANY($1)
		ORDER BY created_at ASC, id ASC
	`, informasiIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		l, err := scanLampiranInformasi(rows)
		if err != nil {
			return nil, err
		}
		out[l.InformasiID] = append(out[l.InformasiID], l)
	}
	return out, rows.Err()
}

func (r *informasiRepository) CreateLampiranBatch(ctx context.Context, lampiran []*entity.LampiranInformasi) error {
	if len(lampiran) == 0 {
		return nil
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for _, l := range lampiran {
		if err := tx.QueryRow(ctx, `
			INSERT INTO lampiran_informasi (informasi_id, nama_asli, path, mime_type, ukuran, created_by)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id, created_at
		`, l.InformasiID, l.NamaAsli, l.Path, l.MimeType, l.Ukuran, l.CreatedBy).
			Scan(&l.ID, &l.CreatedAt); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *informasiRepository) FindLampiranByID(ctx context.Context, informasiID, id int64) (*entity.LampiranInformasi, error) {
	var l entity.LampiranInformasi
	err := r.db.QueryRow(ctx, `
		SELECT l.id, l.informasi_id, l.nama_asli, l.path, l.mime_type, l.ukuran, l.created_by, l.created_at
		FROM lampiran_informasi l
		JOIN informasi i ON i.id = l.informasi_id AND i.deleted_at IS NULL
		WHERE l.id = $1 AND l.informasi_id = $2
	`, id, informasiID).Scan(&l.ID, &l.InformasiID, &l.NamaAsli, &l.Path, &l.MimeType, &l.Ukuran, &l.CreatedBy, &l.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *informasiRepository) DeleteLampiran(ctx context.Context, id int64) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM lampiran_informasi WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

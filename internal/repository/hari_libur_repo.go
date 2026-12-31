package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type HariLiburFilter struct {
	Tahun   int
	Jenis   string
	Sumber  string
	IsAktif *bool
	Search  string
}

type HariLiburSyncStats struct {
	Baru           int
	Diperbarui     int
	Dinonaktifkan  int
	DilewatiManual int
}

type HariLiburRepository interface {
	// FindByRentang hanya mengembalikan hari libur aktif untuk perhitungan cuti.
	FindByRentang(ctx context.Context, mulai, selesai time.Time) ([]*entity.HariLibur, error)
	FindAll(ctx context.Context, filter HariLiburFilter) ([]*entity.HariLibur, error)
	FindByID(ctx context.Context, id int64) (*entity.HariLibur, error)
	Create(ctx context.Context, hariLibur *entity.HariLibur) error
	Update(ctx context.Context, hariLibur *entity.HariLibur) error
	Delete(ctx context.Context, id int64) error
	CountAktifByYears(ctx context.Context, years []int) (map[int]int, error)
	UpsertManualBatch(ctx context.Context, entries []entity.HariLiburEntry, updatedBy *int) (inserted, updated int, err error)
	ApplySync(ctx context.Context, entries []entity.HariLiburEntry, targetYears []int, updatedBy *int) (HariLiburSyncStats, error)
	CreateSyncLog(ctx context.Context, log *entity.HariLiburSyncLog) error
	LatestSyncLog(ctx context.Context) (*entity.HariLiburSyncLog, error)
}

type hariLiburRepository struct {
	db *pgxpool.Pool
}

func NewHariLiburRepository(db *pgxpool.Pool) HariLiburRepository {
	return &hariLiburRepository{db: db}
}

const hariLiburSelect = `
	SELECT id, tanggal, nama, jenis, sumber, is_aktif, updated_by, created_at, updated_at
	FROM hari_libur
`

func scanHariLibur(row pgx.Row) (*entity.HariLibur, error) {
	var h entity.HariLibur
	if err := row.Scan(
		&h.ID, &h.Tanggal, &h.Nama, &h.Jenis, &h.Sumber, &h.IsAktif,
		&h.UpdatedBy, &h.CreatedAt, &h.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return &h, nil
}

func (r *hariLiburRepository) FindByRentang(ctx context.Context, mulai, selesai time.Time) ([]*entity.HariLibur, error) {
	rows, err := r.db.Query(ctx, hariLiburSelect+`
		WHERE tanggal BETWEEN $1 AND $2 AND is_aktif = true
		ORDER BY tanggal ASC
	`, mulai.Format("2006-01-02"), selesai.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*entity.HariLibur, 0)
	for rows.Next() {
		h, err := scanHariLibur(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, h)
	}
	return list, rows.Err()
}

func (r *hariLiburRepository) FindAll(ctx context.Context, filter HariLiburFilter) ([]*entity.HariLibur, error) {
	where := []string{"1=1"}
	args := make([]any, 0, 6)
	argIdx := 1
	if filter.Tahun > 0 {
		where = append(where, fmt.Sprintf("EXTRACT(YEAR FROM tanggal)::int = $%d", argIdx))
		args = append(args, filter.Tahun)
		argIdx++
	}
	if v := strings.TrimSpace(filter.Jenis); v != "" {
		where = append(where, fmt.Sprintf("jenis = $%d", argIdx))
		args = append(args, v)
		argIdx++
	}
	if v := strings.TrimSpace(filter.Sumber); v != "" {
		where = append(where, fmt.Sprintf("sumber = $%d", argIdx))
		args = append(args, v)
		argIdx++
	}
	if filter.IsAktif != nil {
		where = append(where, fmt.Sprintf("is_aktif = $%d", argIdx))
		args = append(args, *filter.IsAktif)
		argIdx++
	}
	if v := strings.TrimSpace(filter.Search); v != "" {
		where = append(where, fmt.Sprintf("nama ILIKE $%d", argIdx))
		args = append(args, "%"+v+"%")
		argIdx++
	}
	query := hariLiburSelect + " WHERE " + strings.Join(where, " AND ") + " ORDER BY tanggal ASC, id ASC"
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]*entity.HariLibur, 0)
	for rows.Next() {
		h, err := scanHariLibur(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, h)
	}
	return list, rows.Err()
}

func (r *hariLiburRepository) FindByID(ctx context.Context, id int64) (*entity.HariLibur, error) {
	return scanHariLibur(r.db.QueryRow(ctx, hariLiburSelect+` WHERE id = $1`, id))
}

func (r *hariLiburRepository) Create(ctx context.Context, h *entity.HariLibur) error {
	if h.Sumber == "" {
		h.Sumber = "manual"
	}
	return r.db.QueryRow(ctx, `
		INSERT INTO hari_libur (tanggal, nama, jenis, sumber, is_aktif, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`, h.Tanggal.Format("2006-01-02"), h.Nama, h.Jenis, h.Sumber, h.IsAktif, h.UpdatedBy).
		Scan(&h.ID, &h.CreatedAt, &h.UpdatedAt)
}

func (r *hariLiburRepository) Update(ctx context.Context, h *entity.HariLibur) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE hari_libur SET
			tanggal = $1, nama = $2, jenis = $3, sumber = $4,
			is_aktif = $5, updated_by = $6, updated_at = NOW()
		WHERE id = $7
	`, h.Tanggal.Format("2006-01-02"), h.Nama, h.Jenis, h.Sumber, h.IsAktif, h.UpdatedBy, h.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *hariLiburRepository) Delete(ctx context.Context, id int64) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM hari_libur WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *hariLiburRepository) CountAktifByYears(ctx context.Context, years []int) (map[int]int, error) {
	out := make(map[int]int, len(years))
	for _, year := range years {
		var count int
		if err := r.db.QueryRow(ctx, `
			SELECT COUNT(*) FROM hari_libur
			WHERE is_aktif = true AND EXTRACT(YEAR FROM tanggal)::int = $1
		`, year).Scan(&count); err != nil {
			return nil, err
		}
		out[year] = count
	}
	return out, nil
}

func (r *hariLiburRepository) UpsertManualBatch(ctx context.Context, entries []entity.HariLiburEntry, updatedBy *int) (int, int, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	inserted, updated := 0, 0
	for _, e := range entries {
		var wasInsert bool
		err := tx.QueryRow(ctx, `
			INSERT INTO hari_libur (tanggal, nama, jenis, sumber, is_aktif, updated_by)
			VALUES ($1, $2, $3, 'manual', true, $4)
			ON CONFLICT (tanggal) DO UPDATE SET
				nama = EXCLUDED.nama,
				jenis = EXCLUDED.jenis,
				sumber = 'manual',
				is_aktif = true,
				updated_by = EXCLUDED.updated_by,
				updated_at = NOW()
			RETURNING (xmax = 0)
		`, e.Tanggal.Format("2006-01-02"), e.Nama, e.Jenis, updatedBy).Scan(&wasInsert)
		if err != nil {
			return 0, 0, err
		}
		if wasInsert {
			inserted++
		} else {
			updated++
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, 0, err
	}
	return inserted, updated, nil
}

func (r *hariLiburRepository) ApplySync(ctx context.Context, entries []entity.HariLiburEntry, targetYears []int, updatedBy *int) (HariLiburSyncStats, error) {
	var stats HariLiburSyncStats
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return stats, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	entryDates := make(map[string]bool, len(entries))
	for _, e := range entries {
		tgl := e.Tanggal.Format("2006-01-02")
		entryDates[tgl] = true
		var id int64
		var sumber, nama, jenis string
		var aktif bool
		err := tx.QueryRow(ctx, `
			SELECT id, sumber, nama, jenis, is_aktif
			FROM hari_libur WHERE tanggal = $1 FOR UPDATE
		`, tgl).Scan(&id, &sumber, &nama, &jenis, &aktif)
		if errors.Is(err, pgx.ErrNoRows) {
			if _, err := tx.Exec(ctx, `
				INSERT INTO hari_libur (tanggal, nama, jenis, sumber, is_aktif, updated_by)
				VALUES ($1, $2, $3, 'sync', true, $4)
			`, tgl, e.Nama, e.Jenis, updatedBy); err != nil {
				return stats, err
			}
			stats.Baru++
			continue
		}
		if err != nil {
			return stats, err
		}
		if sumber == "manual" {
			stats.DilewatiManual++
			continue
		}
		if nama != e.Nama || jenis != e.Jenis || !aktif {
			if _, err := tx.Exec(ctx, `
				UPDATE hari_libur SET
					nama = $1, jenis = $2, sumber = 'sync', is_aktif = true,
					updated_by = $3, updated_at = NOW()
				WHERE id = $4
			`, e.Nama, e.Jenis, updatedBy, id); err != nil {
				return stats, err
			}
			stats.Diperbarui++
		}
	}

	for _, year := range targetYears {
		rows, err := tx.Query(ctx, `
			SELECT id, tanggal FROM hari_libur
			WHERE sumber = 'sync' AND is_aktif = true AND EXTRACT(YEAR FROM tanggal)::int = $1
		`, year)
		if err != nil {
			return stats, err
		}
		var ids []int64
		for rows.Next() {
			var id int64
			var tgl time.Time
			if err := rows.Scan(&id, &tgl); err != nil {
				rows.Close()
				return stats, err
			}
			if !entryDates[tgl.Format("2006-01-02")] {
				ids = append(ids, id)
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return stats, err
		}
		for _, id := range ids {
			if _, err := tx.Exec(ctx, `
				UPDATE hari_libur SET is_aktif = false, updated_by = $1, updated_at = NOW()
				WHERE id = $2
			`, updatedBy, id); err != nil {
				return stats, err
			}
			stats.Dinonaktifkan++
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return stats, err
	}
	return stats, nil
}

func (r *hariLiburRepository) CreateSyncLog(ctx context.Context, log *entity.HariLiburSyncLog) error {
	tahunJSON, _ := json.Marshal(log.TahunTarget)
	return r.db.QueryRow(ctx, `
		INSERT INTO hari_libur_sync_log (
			status, sumber_url, tahun_target, jumlah_baru, jumlah_diperbarui,
			jumlah_dinonaktifkan, jumlah_dilewati_manual, pesan_error,
			dijalankan_oleh, started_at, finished_at
		) VALUES ($1,$2,$3::jsonb,$4,$5,$6,$7,NULLIF($8,''),$9,$10,$11)
		RETURNING id
	`, log.Status, log.SumberURL, string(tahunJSON), log.JumlahBaru, log.JumlahDiperbarui,
		log.JumlahDinonaktifkan, log.JumlahDilewatiManual, log.PesanError,
		log.DijalankanOleh, log.StartedAt, log.FinishedAt).Scan(&log.ID)
}

func (r *hariLiburRepository) LatestSyncLog(ctx context.Context) (*entity.HariLiburSyncLog, error) {
	var l entity.HariLiburSyncLog
	var tahunRaw []byte
	var pesan *string
	err := r.db.QueryRow(ctx, `
		SELECT id, status, sumber_url, tahun_target, jumlah_baru, jumlah_diperbarui,
		       jumlah_dinonaktifkan, jumlah_dilewati_manual, pesan_error,
		       dijalankan_oleh, started_at, finished_at
		FROM hari_libur_sync_log
		ORDER BY started_at DESC, id DESC
		LIMIT 1
	`).Scan(&l.ID, &l.Status, &l.SumberURL, &tahunRaw, &l.JumlahBaru, &l.JumlahDiperbarui,
		&l.JumlahDinonaktifkan, &l.JumlahDilewatiManual, &pesan,
		&l.DijalankanOleh, &l.StartedAt, &l.FinishedAt)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(tahunRaw, &l.TahunTarget)
	if pesan != nil {
		l.PesanError = *pesan
	}
	if l.TahunTarget == nil {
		l.TahunTarget = []int{}
	}
	return &l, nil
}

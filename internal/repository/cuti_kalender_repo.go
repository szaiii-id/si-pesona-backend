package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5/pgxpool"
)

type CutiKalenderFilter struct {
	Mulai            time.Time
	Selesai          time.Time
	RingkasanMulai   time.Time
	RingkasanSelesai time.Time
	SatuanKerjaID    int
	JenisCutiID      int
	Search           string
	SearchNIP        bool
	IncludePerJenis  bool
}

type CutiKalenderRepository interface {
	FindEvents(ctx context.Context, filter CutiKalenderFilter) ([]*entity.CutiKalenderRow, error)
	Summarize(ctx context.Context, filter CutiKalenderFilter) (*entity.CutiKalenderSummary, error)
}

type cutiKalenderRepository struct {
	db *pgxpool.Pool
}

func NewCutiKalenderRepository(db *pgxpool.Pool) CutiKalenderRepository {
	return &cutiKalenderRepository{db: db}
}

const cutiKalenderFrom = `
	FROM pengajuan_cuti pc
	JOIN pegawai p ON p.id = pc.pegawai_id AND p.deleted_at IS NULL
	JOIN jenis_cuti jc ON jc.id = pc.jenis_cuti_id
	LEFT JOIN LATERAL (
		SELECT rj.jabatan_id, rj.satuan_kerja_id
		FROM riwayat_jabatan rj
		WHERE rj.pegawai_id = p.id AND rj.is_active = true
		ORDER BY rj.tmt_jabatan DESC
		LIMIT 1
	) cur ON true
	LEFT JOIN jabatan j ON j.id = cur.jabatan_id
	LEFT JOIN satuan_kerja sk ON sk.id = cur.satuan_kerja_id AND sk.deleted_at IS NULL
`

func buildCutiKalenderWhere(filter CutiKalenderFilter, dateStart, dateEnd time.Time) (string, []any) {
	where := []string{
		"pc.deleted_at IS NULL",
		"pc.status = 'aktif'",
		"pc.tanggal_mulai <= $2",
		"pc.tanggal_selesai >= $1",
	}
	args := []any{dateStart.Format("2006-01-02"), dateEnd.Format("2006-01-02")}
	idx := 3
	if filter.SatuanKerjaID > 0 {
		where = append(where, fmt.Sprintf("cur.satuan_kerja_id = $%d", idx))
		args = append(args, filter.SatuanKerjaID)
		idx++
	}
	if filter.JenisCutiID > 0 {
		where = append(where, fmt.Sprintf("pc.jenis_cuti_id = $%d", idx))
		args = append(args, filter.JenisCutiID)
		idx++
	}
	if q := strings.TrimSpace(filter.Search); q != "" {
		if filter.SearchNIP {
			where = append(where, fmt.Sprintf("(p.nama ILIKE $%d OR p.nip ILIKE $%d)", idx, idx))
		} else {
			where = append(where, fmt.Sprintf("p.nama ILIKE $%d", idx))
		}
		args = append(args, "%"+q+"%")
	}
	return strings.Join(where, " AND "), args
}

func (r *cutiKalenderRepository) FindEvents(ctx context.Context, filter CutiKalenderFilter) ([]*entity.CutiKalenderRow, error) {
	where, args := buildCutiKalenderWhere(filter, filter.Mulai, filter.Selesai)
	query := `
		SELECT
			pc.id,
			pc.pegawai_id,
			TRIM(CONCAT_WS(' ', NULLIF(p.gelar_depan, ''), p.nama, NULLIF(p.gelar_belakang, ''))) AS nama,
			p.nip,
			COALESCE(j.nama_jabatan, ''),
			COALESCE(sk.id, 0),
			COALESCE(sk.nama_satuan_kerja, ''),
			pc.jenis_cuti_id,
			jc.kode,
			jc.nama,
			pc.tanggal_mulai,
			pc.tanggal_selesai,
			COALESCE(pc.durasi_nilai, pc.jumlah_hari_kerja, 0),
			COALESCE(pc.satuan_durasi, ''),
			pc.status
		` + cutiKalenderFrom + `
		WHERE ` + where + `
		ORDER BY pc.tanggal_mulai ASC, LOWER(p.nama) ASC, pc.id ASC
	`
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*entity.CutiKalenderRow, 0)
	for rows.Next() {
		var row entity.CutiKalenderRow
		if err := rows.Scan(
			&row.ID, &row.PegawaiID, &row.Nama, &row.NIP, &row.Jabatan,
			&row.SatuanKerjaID, &row.SatuanKerja, &row.JenisCutiID,
			&row.JenisCutiKode, &row.JenisCutiNama, &row.TanggalMulai,
			&row.TanggalSelesai, &row.DurasiNilai, &row.SatuanDurasi, &row.Status,
		); err != nil {
			return nil, err
		}
		out = append(out, &row)
	}
	return out, rows.Err()
}

func (r *cutiKalenderRepository) Summarize(ctx context.Context, filter CutiKalenderFilter) (*entity.CutiKalenderSummary, error) {
	summaryStart := filter.RingkasanMulai
	summaryEnd := filter.RingkasanSelesai
	if summaryStart.IsZero() {
		summaryStart = filter.Mulai
	}
	if summaryEnd.IsZero() {
		summaryEnd = filter.Selesai
	}

	where, args := buildCutiKalenderWhere(filter, summaryStart, summaryEnd)
	var summary entity.CutiKalenderSummary
	if err := r.db.QueryRow(ctx, `
		SELECT COUNT(DISTINCT pc.pegawai_id), COUNT(*)
		`+cutiKalenderFrom+`
		WHERE `+where, args...).Scan(&summary.TotalPegawai, &summary.TotalPengajuan); err != nil {
		return nil, err
	}

	if filter.IncludePerJenis {
		groupQuery := `
			SELECT pc.jenis_cuti_id, jc.kode, jc.nama, COUNT(*)
			` + cutiKalenderFrom + `
			WHERE ` + where + `
			GROUP BY pc.jenis_cuti_id, jc.kode, jc.nama
			ORDER BY jc.nama ASC, pc.jenis_cuti_id ASC
		`
		rows, err := r.db.Query(ctx, groupQuery, args...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		summary.PerJenis = make([]*entity.CutiKalenderSummaryJenis, 0)
		for rows.Next() {
			var item entity.CutiKalenderSummaryJenis
			if err := rows.Scan(&item.JenisCutiID, &item.Kode, &item.Nama, &item.Jumlah); err != nil {
				return nil, err
			}
			summary.PerJenis = append(summary.PerJenis, &item)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return &summary, nil
}

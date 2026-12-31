package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SuratTugasFilter struct {
	Tahun     *int
	Search    string
	PegawaiID *int
	Limit     int
	Offset    int
}

type SuratTugasCreateOptions struct {
	AutoNomor   bool
	NomorAwal   int
	FormatNomor func(nomorUrut int, tahun int) string
	ExcludeID   int64
}

type SuratTugasRepository interface {
	Create(ctx context.Context, surat *entity.SuratTugas, opts SuratTugasCreateOptions) error
	Update(ctx context.Context, surat *entity.SuratTugas, opts SuratTugasCreateOptions) error
	FindByID(ctx context.Context, id int64) (*entity.SuratTugas, error)
	FindAll(ctx context.Context, filter SuratTugasFilter) ([]*entity.SuratTugas, int, error)
	FindAllForExport(ctx context.Context, filter SuratTugasFilter) ([]*entity.SuratTugas, error)
	SoftDelete(ctx context.Context, id int64, deletedBy int) error
	NextNomorUrut(ctx context.Context, tahun, nomorAwal int) (int, error)
}

type suratTugasRepository struct {
	db *pgxpool.Pool
}

func NewSuratTugasRepository(db *pgxpool.Pool) SuratTugasRepository {
	return &suratTugasRepository{db: db}
}

const suratTugasSelect = `
	SELECT
		s.id,
		s.tahun_surat,
		COALESCE(s.kode_klasifikasi_spt, ''),
		s.nomor_urut,
		s.nomor_surat,
		s.tanggal_surat,
		s.perihal,
		s.dasar,
		s.untuk,
		s.untuk_items,
		s.tujuan_daerah,
		s.tempat_tujuan,
		s.tanggal_mulai,
		s.tanggal_selesai,
		s.pengaju_pegawai_id,
		s.pengaju_nama,
		COALESCE(s.pengaju_nip, ''),
		COALESCE(s.ditetapkan_di, ''),
		COALESCE(s.penandatangan_label, ''),
		COALESCE(s.penandatangan_nama, ''),
		s.penandatangan_pangkat,
		COALESCE(s.penandatangan_nip, ''),
		s.paraf_hierarki,
		s.created_by,
		s.updated_by,
		s.created_at,
		s.updated_at
	FROM surat_tugas s
`

func scanSuratTugas(row pgx.Row) (*entity.SuratTugas, error) {
	var (
		st            entity.SuratTugas
		dasarRaw      []byte
		untukItemsRaw []byte
		parafRaw      []byte
	)
	err := row.Scan(
		&st.ID,
		&st.TahunSurat,
		&st.KodeKlasifikasiSPT,
		&st.NomorUrut,
		&st.NomorSurat,
		&st.TanggalSurat,
		&st.Perihal,
		&dasarRaw,
		&st.Untuk,
		&untukItemsRaw,
		&st.TujuanDaerah,
		&st.TempatTujuan,
		&st.TanggalMulai,
		&st.TanggalSelesai,
		&st.PengajuPegawaiID,
		&st.PengajuNama,
		&st.PengajuNIP,
		&st.DitetapkanDi,
		&st.PenandatanganLabel,
		&st.PenandatanganNama,
		&st.PenandatanganPangkat,
		&st.PenandatanganNIP,
		&parafRaw,
		&st.CreatedBy,
		&st.UpdatedBy,
		&st.CreatedAt,
		&st.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if len(dasarRaw) > 0 {
		if err := json.Unmarshal(dasarRaw, &st.Dasar); err != nil {
			return nil, fmt.Errorf("gagal membaca dasar surat tugas: %w", err)
		}
	}
	if st.Dasar == nil {
		st.Dasar = []string{}
	}
	if len(untukItemsRaw) > 0 {
		if err := json.Unmarshal(untukItemsRaw, &st.UntukItems); err != nil {
			return nil, fmt.Errorf("gagal membaca poin untuk surat tugas: %w", err)
		}
	}
	if st.UntukItems == nil {
		st.UntukItems = []string{}
	}
	if len(st.UntukItems) == 0 {
		if legacy := strings.TrimSpace(st.Untuk); legacy != "" {
			st.UntukItems = []string{legacy}
		}
	} else if strings.TrimSpace(st.Untuk) == "" {
		st.Untuk = strings.Join(st.UntukItems, "; ")
	}
	if len(parafRaw) > 0 {
		if err := json.Unmarshal(parafRaw, &st.ParafHierarki); err != nil {
			return nil, fmt.Errorf("gagal membaca paraf hierarki: %w", err)
		}
	}
	if st.ParafHierarki == nil {
		st.ParafHierarki = []string{}
	}
	st.Peserta = []entity.SuratTugasPeserta{}
	return &st, nil
}

func buildSuratTugasWhere(filter SuratTugasFilter) (string, []any) {
	where := []string{"s.deleted_at IS NULL"}
	args := make([]any, 0, 6)
	if filter.Tahun != nil {
		args = append(args, *filter.Tahun)
		where = append(where, fmt.Sprintf("s.tahun_surat = $%d", len(args)))
	}
	if filter.PegawaiID != nil {
		args = append(args, *filter.PegawaiID)
		idx := len(args)
		where = append(where, fmt.Sprintf(
			"EXISTS (SELECT 1 FROM surat_tugas_peserta stp WHERE stp.surat_tugas_id = s.id AND stp.pegawai_id = $%d)",
			idx,
		))
	}
	if search := strings.TrimSpace(filter.Search); search != "" {
		args = append(args, "%"+escapeLike(search)+"%")
		idx := len(args)
		where = append(where, fmt.Sprintf(`(
			COALESCE(s.nomor_surat, '') ILIKE $%d ESCAPE '\'
			OR s.perihal ILIKE $%d ESCAPE '\'
			OR s.tujuan_daerah ILIKE $%d ESCAPE '\'
			OR s.tempat_tujuan ILIKE $%d ESCAPE '\'
			OR COALESCE(s.pengaju_nama, '') ILIKE $%d ESCAPE '\'
			OR EXISTS (
				SELECT 1 FROM surat_tugas_peserta sp2
				WHERE sp2.surat_tugas_id = s.id
				  AND (sp2.nama ILIKE $%d ESCAPE '\' OR sp2.nip ILIKE $%d ESCAPE '\')
			)
		)`, idx, idx, idx, idx, idx, idx, idx))
	}
	return strings.Join(where, " AND "), args
}

func (r *suratTugasRepository) NextNomorUrut(ctx context.Context, tahun, nomorAwal int) (int, error) {
	if nomorAwal < 1 {
		nomorAwal = 1
	}
	var count, maxNomor int
	if err := r.db.QueryRow(ctx, `
		SELECT COUNT(*), COALESCE(MAX(nomor_urut), 0)
		FROM surat_tugas
		WHERE tahun_surat = $1 AND deleted_at IS NULL AND nomor_urut IS NOT NULL
	`, tahun).Scan(&count, &maxNomor); err != nil {
		return 0, err
	}
	if count == 0 {
		return nomorAwal, nil
	}
	return maxNomor + 1, nil
}

func (r *suratTugasRepository) nextNomorUrutTx(ctx context.Context, tx pgx.Tx, tahun, nomorAwal int, excludeID int64) (int, error) {
	if nomorAwal < 1 {
		nomorAwal = 1
	}
	var count, maxNomor int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*), COALESCE(MAX(nomor_urut), 0)
		FROM surat_tugas
		WHERE tahun_surat = $1
		  AND deleted_at IS NULL
		  AND nomor_urut IS NOT NULL
		  AND ($2 = 0 OR id <> $2)
	`, tahun, excludeID).Scan(&count, &maxNomor); err != nil {
		return 0, err
	}
	if count == 0 {
		return nomorAwal, nil
	}
	return maxNomor + 1, nil
}

func prepareAutoNomor(ctx context.Context, tx pgx.Tx, surat *entity.SuratTugas, opts SuratTugasCreateOptions, repo *suratTugasRepository) error {
	if !opts.AutoNomor {
		return nil
	}
	// Kunci advisory transaksi per tahun agar dua operator tidak memperoleh
	// nomor urut yang sama saat menyimpan bersamaan.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(424242, $1)`, surat.TahunSurat); err != nil {
		return fmt.Errorf("gagal mengunci nomor surat tugas: %w", err)
	}
	urut, err := repo.nextNomorUrutTx(ctx, tx, surat.TahunSurat, opts.NomorAwal, opts.ExcludeID)
	if err != nil {
		return err
	}
	surat.NomorUrut = &urut
	if opts.FormatNomor != nil {
		nomor := opts.FormatNomor(urut, surat.TahunSurat)
		surat.NomorSurat = &nomor
	}
	return nil
}

func marshalStringArray(value []string) ([]byte, error) {
	if value == nil {
		value = []string{}
	}
	return json.Marshal(value)
}

func siapkanUntukSuratTugas(surat *entity.SuratTugas) ([]byte, error) {
	if len(surat.UntukItems) == 0 {
		if legacy := strings.TrimSpace(surat.Untuk); legacy != "" {
			surat.UntukItems = []string{legacy}
		}
	}
	if strings.TrimSpace(surat.Untuk) == "" && len(surat.UntukItems) > 0 {
		surat.Untuk = strings.Join(surat.UntukItems, "; ")
	}
	return marshalStringArray(surat.UntukItems)
}

func insertSuratTugasPeserta(ctx context.Context, tx pgx.Tx, suratID int64, peserta []entity.SuratTugasPeserta) error {
	for i := range peserta {
		p := &peserta[i]
		urutan := p.Urutan
		if urutan <= 0 {
			urutan = i + 1
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO surat_tugas_peserta (
				surat_tugas_id, pegawai_id, nama, nip, jabatan, pangkat_golongan, urutan
			) VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id
		`, suratID, p.PegawaiID, p.Nama, p.NIP, p.Jabatan, p.PangkatGolongan, urutan).Scan(&p.ID); err != nil {
			return fmt.Errorf("gagal menyimpan peserta surat tugas: %w", err)
		}
		p.SuratTugasID = suratID
		p.Urutan = urutan
	}
	return nil
}

func (r *suratTugasRepository) Create(ctx context.Context, surat *entity.SuratTugas, opts SuratTugasCreateOptions) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := prepareAutoNomor(ctx, tx, surat, opts, r); err != nil {
		return err
	}
	dasarRaw, err := marshalStringArray(surat.Dasar)
	if err != nil {
		return err
	}
	untukItemsRaw, err := siapkanUntukSuratTugas(surat)
	if err != nil {
		return err
	}
	parafRaw, err := marshalStringArray(surat.ParafHierarki)
	if err != nil {
		return err
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO surat_tugas (
			tahun_surat, kode_klasifikasi_spt, nomor_urut, nomor_surat, tanggal_surat, perihal, dasar, untuk, untuk_items,
			tujuan_daerah, tempat_tujuan, tanggal_mulai, tanggal_selesai,
			pengaju_pegawai_id, pengaju_nama, pengaju_nip,
			ditetapkan_di, penandatangan_label, penandatangan_nama, penandatangan_pangkat,
			penandatangan_nip, paraf_hierarki, created_by, updated_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9,
			$10, $11, $12, $13,
			$14, $15, $16,
			$17, $18, $19, $20,
			$21, $22, $23, $23
		)
		RETURNING id, created_at, updated_at
	`,
		surat.TahunSurat, surat.KodeKlasifikasiSPT, surat.NomorUrut, surat.NomorSurat, surat.TanggalSurat, surat.Perihal,
		dasarRaw, surat.Untuk, untukItemsRaw, surat.TujuanDaerah, surat.TempatTujuan, surat.TanggalMulai,
		surat.TanggalSelesai, surat.PengajuPegawaiID, surat.PengajuNama, surat.PengajuNIP,
		surat.DitetapkanDi, surat.PenandatanganLabel,
		surat.PenandatanganNama, surat.PenandatanganPangkat, surat.PenandatanganNIP, parafRaw,
		surat.CreatedBy,
	).Scan(&surat.ID, &surat.CreatedAt, &surat.UpdatedAt); err != nil {
		return err
	}
	if err := insertSuratTugasPeserta(ctx, tx, surat.ID, surat.Peserta); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *suratTugasRepository) Update(ctx context.Context, surat *entity.SuratTugas, opts SuratTugasCreateOptions) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := prepareAutoNomor(ctx, tx, surat, opts, r); err != nil {
		return err
	}
	dasarRaw, err := marshalStringArray(surat.Dasar)
	if err != nil {
		return err
	}
	untukItemsRaw, err := siapkanUntukSuratTugas(surat)
	if err != nil {
		return err
	}
	parafRaw, err := marshalStringArray(surat.ParafHierarki)
	if err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `
		UPDATE surat_tugas SET
			tahun_surat = $1,
			kode_klasifikasi_spt = $2,
			nomor_urut = $3,
			nomor_surat = $4,
			tanggal_surat = $5,
			perihal = $6,
			dasar = $7,
			untuk = $8,
			untuk_items = $9,
			tujuan_daerah = $10,
			tempat_tujuan = $11,
			tanggal_mulai = $12,
			tanggal_selesai = $13,
			pengaju_pegawai_id = $14,
			pengaju_nama = $15,
			pengaju_nip = $16,
			ditetapkan_di = $17,
			penandatangan_label = $18,
			penandatangan_nama = $19,
			penandatangan_pangkat = $20,
			penandatangan_nip = $21,
			paraf_hierarki = $22,
			updated_by = $23,
			updated_at = NOW()
		WHERE id = $24 AND deleted_at IS NULL
	`,
		surat.TahunSurat, surat.KodeKlasifikasiSPT, surat.NomorUrut, surat.NomorSurat, surat.TanggalSurat, surat.Perihal,
		dasarRaw, surat.Untuk, untukItemsRaw, surat.TujuanDaerah, surat.TempatTujuan, surat.TanggalMulai,
		surat.TanggalSelesai, surat.PengajuPegawaiID, surat.PengajuNama, surat.PengajuNIP,
		surat.DitetapkanDi, surat.PenandatanganLabel,
		surat.PenandatanganNama, surat.PenandatanganPangkat, surat.PenandatanganNIP, parafRaw,
		surat.UpdatedBy, surat.ID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	if _, err := tx.Exec(ctx, `DELETE FROM surat_tugas_peserta WHERE surat_tugas_id = $1`, surat.ID); err != nil {
		return err
	}
	if err := insertSuratTugasPeserta(ctx, tx, surat.ID, surat.Peserta); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *suratTugasRepository) FindByID(ctx context.Context, id int64) (*entity.SuratTugas, error) {
	st, err := scanSuratTugas(r.db.QueryRow(ctx, suratTugasSelect+` WHERE s.id = $1 AND s.deleted_at IS NULL`, id))
	if err != nil {
		return nil, err
	}
	peserta, err := r.findPesertaBySuratIDs(ctx, []int64{id})
	if err != nil {
		return nil, err
	}
	st.Peserta = peserta[id]
	if st.Peserta == nil {
		st.Peserta = []entity.SuratTugasPeserta{}
	}
	return st, nil
}

func (r *suratTugasRepository) findPesertaBySuratIDs(ctx context.Context, ids []int64) (map[int64][]entity.SuratTugasPeserta, error) {
	result := make(map[int64][]entity.SuratTugasPeserta, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, surat_tugas_id, pegawai_id, nama, nip, jabatan, pangkat_golongan, urutan
		FROM surat_tugas_peserta
		WHERE surat_tugas_id = ANY($1)
		ORDER BY surat_tugas_id ASC, urutan ASC, id ASC
	`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p entity.SuratTugasPeserta
		if err := rows.Scan(
			&p.ID, &p.SuratTugasID, &p.PegawaiID, &p.Nama, &p.NIP,
			&p.Jabatan, &p.PangkatGolongan, &p.Urutan,
		); err != nil {
			return nil, err
		}
		result[p.SuratTugasID] = append(result[p.SuratTugasID], p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *suratTugasRepository) findMany(ctx context.Context, filter SuratTugasFilter, paginated bool) ([]*entity.SuratTugas, int, error) {
	where, args := buildSuratTugasWhere(filter)
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM surat_tugas s WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	query := suratTugasSelect + ` WHERE ` + where + ` ORDER BY s.tanggal_surat DESC, s.id DESC`
	if paginated {
		limit := filter.Limit
		if limit <= 0 {
			limit = 10
		}
		offset := filter.Offset
		if offset < 0 {
			offset = 0
		}
		args = append(args, limit, offset)
		query += fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)-1, len(args))
	}
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]*entity.SuratTugas, 0)
	ids := make([]int64, 0)
	for rows.Next() {
		st, err := scanSuratTugas(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, st)
		ids = append(ids, st.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	pesertaMap, err := r.findPesertaBySuratIDs(ctx, ids)
	if err != nil {
		return nil, 0, err
	}
	for _, st := range list {
		st.Peserta = pesertaMap[st.ID]
		if st.Peserta == nil {
			st.Peserta = []entity.SuratTugasPeserta{}
		}
	}
	return list, total, nil
}

func (r *suratTugasRepository) FindAll(ctx context.Context, filter SuratTugasFilter) ([]*entity.SuratTugas, int, error) {
	return r.findMany(ctx, filter, true)
}

func (r *suratTugasRepository) FindAllForExport(ctx context.Context, filter SuratTugasFilter) ([]*entity.SuratTugas, error) {
	list, _, err := r.findMany(ctx, filter, false)
	return list, err
}

func (r *suratTugasRepository) SoftDelete(ctx context.Context, id int64, deletedBy int) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE surat_tugas SET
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

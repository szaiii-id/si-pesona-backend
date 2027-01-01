package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/utils/nomorurut"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SuratTugasFilter struct {
	Tahun            *int
	Search           string
	PegawaiID        *int
	IncludeBatal     bool
	IncludeDraft     bool
	VisibleUserID    int
	VisiblePegawaiID int
	Limit            int
	Offset           int
}

type SuratTugasCreateOptions struct {
	AutoNomor           bool
	NomorAwal           int
	FormatNomor         func(nomorUrut int, tahun int) string
	ExcludeID           int64
	IntegrasiNomorSurat bool
	KodeInstansi        string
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
		s.nomor_surat_id,
		COALESCE(s.status, 'draft'),
		COALESCE(s.alasan_batal, ''),
		COALESCE(s.alasan_audit, ''),
		s.submitted_at, s.submitted_by, COALESCE(s.catatan_revisi, ''),
		s.published_at, s.published_by,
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
		&st.NomorSuratID,
		&st.Status,
		&st.AlasanBatal,
		&st.AlasanAudit,
		&st.SubmittedAt, &st.SubmittedBy, &st.CatatanRevisi,
		&st.PublishedAt, &st.PublishedBy,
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
	if filter.VisibleUserID > 0 || filter.VisiblePegawaiID > 0 {
		args = append(args, filter.VisibleUserID, filter.VisiblePegawaiID)
		u, p := len(args)-1, len(args)
		where = append(where, fmt.Sprintf(`(
			s.created_by = $%d OR s.pengaju_pegawai_id = $%d OR EXISTS (
				SELECT 1 FROM surat_tugas_peserta vp
				WHERE vp.surat_tugas_id = s.id AND vp.pegawai_id = $%d
			)
		)`, u, p, p))
	}
	if !filter.IncludeDraft {
		where = append(where, "s.status <> 'draft'")
	}
	if !filter.IncludeBatal {
		where = append(where, "s.status <> 'batal'")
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
	jenis, err := findJenisSuratTx(ctx, r.db, "spt")
	if err == nil {
		return peekNextNomor(ctx, r.db, jenis.ID, tahun, effectiveNomorAwal(jenis, nomorAwal))
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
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
	var plan *sptNomorPlan
	if opts.AutoNomor {
		var err error
		plan, err = allocateNomorSptTx(ctx, tx, surat, opts)
		if err != nil {
			return err
		}
	}
	status := strings.TrimSpace(surat.Status)
	if status == "" {
		if surat.NomorUrut != nil || (surat.NomorSurat != nil && strings.TrimSpace(*surat.NomorSurat) != "") {
			status = "terbit"
		} else {
			status = "draft"
		}
	}
	if opts.AutoNomor {
		status = "terbit"
	}
	surat.Status = status
	if err := tx.QueryRow(ctx, `
		INSERT INTO surat_tugas (
			tahun_surat, kode_klasifikasi_spt, nomor_urut, nomor_surat, tanggal_surat, perihal, dasar, untuk, untuk_items,
			tujuan_daerah, tempat_tujuan, tanggal_mulai, tanggal_selesai,
			pengaju_pegawai_id, pengaju_nama, pengaju_nip,
			ditetapkan_di, penandatangan_label, penandatangan_nama, penandatangan_pangkat,
			penandatangan_nip, paraf_hierarki, status, alasan_audit, created_by, updated_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9,
			$10, $11, $12, $13,
			$14, $15, $16,
			$17, $18, $19, $20,
			$21, $22, $23, NULLIF(BTRIM($24), ''), $25, $25
		)
		RETURNING id, created_at, updated_at
	`,
		surat.TahunSurat, surat.KodeKlasifikasiSPT, surat.NomorUrut, surat.NomorSurat, surat.TanggalSurat, surat.Perihal,
		dasarRaw, surat.Untuk, untukItemsRaw, surat.TujuanDaerah, surat.TempatTujuan, surat.TanggalMulai,
		surat.TanggalSelesai, surat.PengajuPegawaiID, surat.PengajuNama, surat.PengajuNIP,
		surat.DitetapkanDi, surat.PenandatanganLabel,
		surat.PenandatanganNama, surat.PenandatanganPangkat, surat.PenandatanganNIP, parafRaw,
		surat.Status, surat.AlasanAudit, surat.CreatedBy,
	).Scan(&surat.ID, &surat.CreatedAt, &surat.UpdatedAt); err != nil {
		return err
	}
	if err := insertSuratTugasPeserta(ctx, tx, surat.ID, surat.Peserta); err != nil {
		return err
	}
	if plan != nil {
		if _, err := insertNomorSuratSptTx(ctx, tx, surat, plan); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *suratTugasRepository) Update(ctx context.Context, surat *entity.SuratTugas, opts SuratTugasCreateOptions) error {
	_ = opts
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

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
	var existingStatus string
	var submittedAt *time.Time
	if err := tx.QueryRow(ctx, `SELECT status, submitted_at FROM surat_tugas WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, surat.ID).Scan(&existingStatus, &submittedAt); err != nil {
		return err
	}
	if submittedAt != nil {
		return ErrInvalidNomorSuratState
	}
	if existingStatus != "draft" {
		// Edit pasca-terbit hanya non-kunci; kunci divalidasi service.
	}
	tag, err := tx.Exec(ctx, `
		UPDATE surat_tugas SET
			tahun_surat = $1,
			kode_klasifikasi_spt = $2,
			tanggal_surat = $3,
			perihal = $4,
			dasar = $5,
			untuk = $6,
			untuk_items = $7,
			tujuan_daerah = $8,
			tempat_tujuan = $9,
			tanggal_mulai = $10,
			tanggal_selesai = $11,
			pengaju_pegawai_id = $12,
			pengaju_nama = $13,
			pengaju_nip = $14,
			ditetapkan_di = $15,
			penandatangan_label = $16,
			penandatangan_nama = $17,
			penandatangan_pangkat = $18,
			penandatangan_nip = $19,
			paraf_hierarki = $20,
			alasan_audit = NULLIF(BTRIM($21), ''),
			updated_by = $22,
			updated_at = NOW()
		WHERE id = $23 AND deleted_at IS NULL
	`,
		surat.TahunSurat, surat.KodeKlasifikasiSPT, surat.TanggalSurat, surat.Perihal,
		dasarRaw, surat.Untuk, untukItemsRaw, surat.TujuanDaerah, surat.TempatTujuan, surat.TanggalMulai,
		surat.TanggalSelesai, surat.PengajuPegawaiID, surat.PengajuNama, surat.PengajuNIP,
		surat.DitetapkanDi, surat.PenandatanganLabel,
		surat.PenandatanganNama, surat.PenandatanganPangkat, surat.PenandatanganNIP, parafRaw,
		surat.AlasanAudit, surat.UpdatedBy, surat.ID,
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
	if surat.NomorSuratID != nil && existingStatus == "terbit" {
		_, err = tx.Exec(ctx, `
			UPDATE nomor_surat SET
				perihal = $1, pengaju_pegawai_id = $2, pengaju_nama = $3,
				alasan_audit = COALESCE(NULLIF(BTRIM($4), ''), alasan_audit),
				updated_by = $5, updated_at = NOW()
			WHERE id = $6 AND deleted_at IS NULL
		`, surat.Perihal, surat.PengajuPegawaiID, surat.PengajuNama, surat.AlasanAudit, surat.UpdatedBy, *surat.NomorSuratID)
		if err != nil {
			return err
		}
		if err := insertAuditNomorSuratTx(ctx, tx, *surat.NomorSuratID, "update_post_publish", derefInt(surat.UpdatedBy), surat.AlasanAudit, map[string]any{"source": "surat_tugas"}); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func derefInt(v *int) int {
	if v == nil {
		return 0
	}
	return *v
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
		SELECT sp.id, sp.surat_tugas_id, sp.pegawai_id, sp.nama, sp.nip,
		       sp.jabatan, sp.pangkat_golongan, sp.urutan,
		       COALESCE(NULLIF(BTRIM(p.nama_panggilan), ''), NULLIF(BTRIM(p.nama), ''), sp.nama),
		       COALESCE(skp.alias, ''),
		       COALESCE(skp.nama_satuan_kerja, '')
		FROM surat_tugas_peserta sp
		LEFT JOIN pegawai p ON p.id = sp.pegawai_id AND p.deleted_at IS NULL
		LEFT JOIN LATERAL (
			SELECT rjp.satuan_kerja_id
			FROM riwayat_jabatan rjp
			WHERE rjp.pegawai_id = sp.pegawai_id AND rjp.is_active = true
			ORDER BY rjp.tmt_jabatan DESC
			LIMIT 1
		) rjp ON true
		LEFT JOIN satuan_kerja skp ON skp.id = rjp.satuan_kerja_id AND skp.deleted_at IS NULL
		WHERE sp.surat_tugas_id = ANY($1)
		ORDER BY sp.surat_tugas_id ASC, sp.urutan ASC, sp.id ASC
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
			&p.NamaPanggilan, &p.SatuanKerjaAlias, &p.SatuanKerjaNama,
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
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var nsID *int64
	var status string
	var submittedAt *time.Time
	if err := tx.QueryRow(ctx, `
		SELECT nomor_surat_id, status, submitted_at FROM surat_tugas
		WHERE id = $1 AND deleted_at IS NULL FOR UPDATE
	`, id).Scan(&nsID, &status, &submittedAt); err != nil {
		return err
	}
	if submittedAt != nil {
		return ErrInvalidNomorSuratState
	}
	tag, err := tx.Exec(ctx, `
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
		return ErrInvalidNomorSuratState
	}
	if nsID != nil {
		if err := cancelNomorSuratSumberTx(ctx, tx, nsID, "surat_tugas", id, "Surat tugas dihapus", deletedBy); err != nil {
			return err
		}
	}
	if err := insertAuditDokumenTx(ctx, tx, "surat_tugas", id, nsID, "delete_draft", deletedBy, "", nil); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *suratTugasRepository) Submit(ctx context.Context, id int64, actorID int, alasan string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `
		UPDATE surat_tugas SET
			submitted_at = NOW(), submitted_by = NULLIF($2, 0),
			alasan_audit = COALESCE(NULLIF(BTRIM($3), ''), alasan_audit),
			catatan_revisi = NULL, updated_by = NULLIF($2, 0), updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL AND status = 'draft' AND submitted_at IS NULL
	`, id, actorID, alasan)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrInvalidNomorSuratState
	}
	if err := insertAuditDokumenTx(ctx, tx, "surat_tugas", id, nil, "submit_draft", actorID, alasan, nil); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *suratTugasRepository) ReturnToDraft(ctx context.Context, id int64, actorID int, catatan string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `
		UPDATE surat_tugas SET
			submitted_at = NULL, submitted_by = NULL, catatan_revisi = $3,
			updated_by = NULLIF($2, 0), updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL AND status = 'draft' AND submitted_at IS NOT NULL
	`, id, actorID, catatan)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrInvalidNomorSuratState
	}
	if err := insertAuditDokumenTx(ctx, tx, "surat_tugas", id, nil, "return_draft", actorID, catatan, nil); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *suratTugasRepository) Publish(ctx context.Context, id int64, actorID int, alasanAudit string, isBackdate, isSusulan bool, nomorAwal int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var status string
	var surat entity.SuratTugas
	var dasarRaw, untukItemsRaw, parafRaw []byte
	err = tx.QueryRow(ctx, suratTugasSelect+` WHERE s.id = $1 AND s.deleted_at IS NULL FOR UPDATE OF s`, id).Scan(
		&surat.ID, &surat.NomorSuratID, &surat.Status, &surat.AlasanBatal, &surat.AlasanAudit,
		&surat.SubmittedAt, &surat.SubmittedBy, &surat.CatatanRevisi, &surat.PublishedAt, &surat.PublishedBy,
		&surat.TahunSurat, &surat.KodeKlasifikasiSPT, &surat.NomorUrut, &surat.NomorSurat, &surat.TanggalSurat,
		&surat.Perihal, &dasarRaw, &surat.Untuk, &untukItemsRaw, &surat.TujuanDaerah, &surat.TempatTujuan,
		&surat.TanggalMulai, &surat.TanggalSelesai, &surat.PengajuPegawaiID, &surat.PengajuNama, &surat.PengajuNIP,
		&surat.DitetapkanDi, &surat.PenandatanganLabel, &surat.PenandatanganNama, &surat.PenandatanganPangkat,
		&surat.PenandatanganNIP, &parafRaw, &surat.CreatedBy, &surat.UpdatedBy, &surat.CreatedAt, &surat.UpdatedAt,
	)
	if err != nil {
		return err
	}
	status = surat.Status
	if status != "draft" {
		return ErrInvalidNomorSuratState
	}
	jenis, err := findJenisSuratTx(ctx, tx, "spt")
	if err != nil {
		return err
	}
	tahun := surat.TanggalSurat.Year()
	if err := lockNomorSurat(ctx, tx, jenis.Kode, tahun); err != nil {
		return err
	}
	urut, err := peekNextNomor(ctx, tx, jenis.ID, tahun, effectiveNomorAwal(jenis, nomorAwal))
	if err != nil {
		return err
	}
	kodeInstansi := resolveKodeInstansiIntegrasi(jenis, "")
	if kodeInstansi == "" {
		var instKode string
		_ = tx.QueryRow(ctx, `SELECT COALESCE(BTRIM(kode_instansi_surat), '') FROM pengaturan_instansi WHERE id = 1`).Scan(&instKode)
		kodeInstansi = resolveKodeInstansiIntegrasi(jenis, instKode)
	}
	kodeKlasifikasi := resolveKodeKlasifikasiIntegrasi(jenis, surat.KodeKlasifikasiSPT, "")
	nomor := formatNomorSuratIntegrasi(jenis, kodeKlasifikasi, kodeInstansi, nomorurut.Format(urut), tahun)
	pengaju := ""
	if surat.PengajuNama != nil {
		pengaju = *surat.PengajuNama
	}
	var nsID int64
	err = tx.QueryRow(ctx, `
		INSERT INTO nomor_surat (
			jenis_id, tahun, nomor_urut, kode_klasifikasi, kode_instansi, nomor_lengkap, tanggal_surat,
			perihal, bidang_nama, pengaju_pegawai_id, pengaju_nama, keterangan,
			source_type, source_id, status, alasan_batal, alasan_audit,
			is_backdate, is_susulan, published_at, published_by, created_by, updated_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, '', $9, $10, '',
			'surat_tugas', $11, 'terbit', '', NULLIF(BTRIM($12), ''),
			$13, $14, NOW(), NULLIF($15, 0), $15, $15
		) RETURNING id
	`, jenis.ID, tahun, urut, kodeKlasifikasi, kodeInstansi, nomor, surat.TanggalSurat,
		surat.Perihal, surat.PengajuPegawaiID, pengaju, surat.ID, alasanAudit,
		isBackdate, isSusulan, actorID).Scan(&nsID)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE surat_tugas SET
			status = 'terbit', nomor_surat_id = $1, nomor_urut = $2, nomor_surat = $3,
			tahun_surat = $4, alasan_audit = NULLIF(BTRIM($5), ''),
			submitted_at = NULL, submitted_by = NULL,
			published_at = NOW(), published_by = NULLIF($6, 0),
			updated_by = NULLIF($6, 0), updated_at = NOW()
		WHERE id = $7 AND deleted_at IS NULL
	`, nsID, urut, nomor, tahun, alasanAudit, actorID, id); err != nil {
		return err
	}
	if err := insertAuditNomorSuratTx(ctx, tx, nsID, "publish", actorID, alasanAudit, map[string]any{
		"nomor_urut": urut, "is_backdate": isBackdate, "is_susulan": isSusulan,
	}); err != nil {
		return err
	}
	if isBackdate {
		if err := insertAuditNomorSuratTx(ctx, tx, nsID, "backdate_override", actorID, alasanAudit, nil); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *suratTugasRepository) Cancel(ctx context.Context, id int64, actorID int, alasan string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var status string
	var nsID *int64
	if err := tx.QueryRow(ctx, `SELECT status, nomor_surat_id FROM surat_tugas WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, id).Scan(&status, &nsID); err != nil {
		return err
	}
	if status != "terbit" {
		return ErrInvalidNomorSuratState
	}
	if _, err := tx.Exec(ctx, `UPDATE surat_tugas SET status = 'batal', alasan_batal = $2, updated_by = NULLIF($3, 0), updated_at = NOW() WHERE id = $1`, id, alasan, actorID); err != nil {
		return err
	}
	if err := cancelNomorSuratSumberTx(ctx, tx, nsID, "surat_tugas", id, alasan, actorID); err != nil {
		return err
	}
	if nsID != nil {
		if err := insertAuditNomorSuratTx(ctx, tx, *nsID, "cancel", actorID, alasan, nil); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *suratTugasRepository) HasActiveSppd(ctx context.Context, id int64) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM sppd
			WHERE surat_tugas_id = $1 AND deleted_at IS NULL AND status <> 'batal'
		)
	`, id).Scan(&exists)
	return exists, err
}

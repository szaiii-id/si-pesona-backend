package repository

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ==========================================
// 1. KONTRAK INTERFACE
// ==========================================
type PengajuanCutiRepository interface {
	// --- CRUD Pengajuan ---
	Create(ctx context.Context, pengajuan *entity.PengajuanCuti, liburList []*entity.PengajuanCutiLibur) error
	FindByID(ctx context.Context, id int) (*entity.PengajuanCuti, error)
	FindAll(ctx context.Context, filter PengajuanCutiFilter) ([]*entity.PengajuanCuti, int, error)
	Update(ctx context.Context, pengajuan *entity.PengajuanCuti, liburList []*entity.PengajuanCutiLibur) error
	SoftDelete(ctx context.Context, id, deletedBy int) error

	// --- Operasi khusus ---
	FindLiburByPengajuanID(ctx context.Context, pengajuanID int) ([]*entity.PengajuanCutiLibur, error)
	DeleteLiburByPengajuanID(ctx context.Context, pengajuanID int) error
	CountOverlap(ctx context.Context, pegawaiID int, tanggalMulai, tanggalSelesai string, excludeID int) (int, error)
}

// ==========================================
// 2. FILTER STRUCT
// ==========================================
type PengajuanCutiFilter struct {
	PegawaiID     int
	JenisCutiID   int
	Status        string
	TanggalDari   string
	TanggalSampai string
	Search        string
	Limit         int
	Offset        int
}

// ==========================================
// 3. IMPLEMENTASI STRUCT
// ==========================================
type pengajuanCutiRepository struct {
	db *pgxpool.Pool
}

// ==========================================
// 4. CONSTRUCTOR
// ==========================================
func NewPengajuanCutiRepository(db *pgxpool.Pool) PengajuanCutiRepository {
	return &pengajuanCutiRepository{
		db: db,
	}
}

// normalizeTahunSurat melengkapi tahun surat untuk pemanggil lama yang belum
// mengisi field ini secara eksplisit, dengan fallback tahun tanggal surat.
func normalizeTahunSurat(p *entity.PengajuanCuti) int {
	if p.TahunSurat >= 1900 && p.TahunSurat <= 2200 {
		return p.TahunSurat
	}
	if !p.TanggalSurat.IsZero() {
		return p.TanggalSurat.Year()
	}
	return time.Now().Year()
}

// ==========================================
// 5. BASE SELECT
// ==========================================
const pengajuanCutiBaseSelect = `
	SELECT
		id,
		nomor_surat_id,
		pegawai_id,
		jenis_cuti_id,
		alasan,
		tanggal_mulai,
		tanggal_selesai,
		jumlah_hari_kerja,
		COALESCE(data_tambahan, '{}'::jsonb)::text AS data_tambahan,
		form_schema_version,
		durasi_nilai,
		COALESCE(satuan_durasi, '')         AS satuan_durasi,
		COALESCE(alamat_selama_cuti, '')   AS alamat_selama_cuti,
		COALESCE(telepon_selama_cuti, '')  AS telepon_selama_cuti,
		COALESCE(kode_klasifikasi_surat, '') AS kode_klasifikasi_surat,
		COALESCE(nomor_surat_keluar, '')   AS nomor_surat_keluar,
		COALESCE(nama_instansi, '')        AS nama_instansi,
		tahun_surat,
		tanggal_surat,
		sisa_n2,
		sisa_n1,
		sisa_n,
		carry_n2,
		carry_n1,
		COALESCE(sisa_n_rumus, '')         AS sisa_n_rumus,
		status,
		COALESCE(alasan_batal, ''),
		COALESCE(alasan_audit, ''),
		submitted_at, submitted_by, COALESCE(catatan_revisi, ''),
		published_at, published_by,
		created_at,
		updated_at,
		created_by,
		deleted_at,
		deleted_by
	FROM pengajuan_cuti
`

// ==========================================
// 6. CREATE (Pengajuan + Libur) — ATOMIC
// ==========================================
func (r *pengajuanCutiRepository) Create(
	ctx context.Context,
	pengajuan *entity.PengajuanCuti,
	liburList []*entity.PengajuanCutiLibur,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var plan *cutiNomorPlan
	if pengajuan.Status != "draft" {
		// Kompatibilitas data/lama: baris non-draft dapat dialokasikan nomor.
		// Alur baru selalu membuat draft terlebih dahulu.
		plan, err = prepareNomorSuratCutiBaruTx(ctx, tx, pengajuan)
		if err != nil {
			return err
		}
	}

	// --- 1. Insert pengajuan ---
	insertQuery := `
		INSERT INTO pengajuan_cuti (
			pegawai_id, jenis_cuti_id, alasan,
			tanggal_mulai, tanggal_selesai, jumlah_hari_kerja,
			data_tambahan, form_schema_version, durasi_nilai, satuan_durasi,
			alamat_selama_cuti, telepon_selama_cuti,
			kode_klasifikasi_surat, nomor_surat_keluar, nama_instansi, tahun_surat,
			tanggal_surat,
			sisa_n2, sisa_n1, sisa_n,
			carry_n2, carry_n1, sisa_n_rumus,
			status, created_by
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7::jsonb,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25)
		RETURNING id, created_at, updated_at
	`

	var createdByVal any
	if pengajuan.CreatedBy != nil {
		createdByVal = *pengajuan.CreatedBy
	}
	tahunSurat := normalizeTahunSurat(pengajuan)
	pengajuan.TahunSurat = tahunSurat

	err = tx.QueryRow(ctx, insertQuery,
		pengajuan.PegawaiID,
		pengajuan.JenisCutiID,
		pengajuan.Alasan,
		pengajuan.TanggalMulai,
		pengajuan.TanggalSelesai,
		pengajuan.JumlahHariKerja,
		marshalDataTambahan(pengajuan.DataTambahan),
		pengajuan.FormSchemaVersion,
		pengajuan.DurasiNilai,
		pengajuan.SatuanDurasi,
		pengajuan.AlamatSelamaCuti,
		pengajuan.TeleponSelamaCuti,
		pengajuan.KodeKlasifikasiSurat,
		nullableString(pengajuan.NomorSuratKeluar),
		pengajuan.NamaInstansi,
		tahunSurat,
		pengajuan.TanggalSurat,
		pengajuan.SisaN2,
		pengajuan.SisaN1,
		pengajuan.SisaN,
		pengajuan.CarryN2,
		pengajuan.CarryN1,
		pengajuan.SisaNRumus,
		pengajuan.Status,
		createdByVal,
	).Scan(&pengajuan.ID, &pengajuan.CreatedAt, &pengajuan.UpdatedAt)
	if err != nil {
		return err
	}

	// --- 2. Insert libur (kalau ada) ---
	if len(liburList) > 0 {
		insertLiburQuery := `
			INSERT INTO pengajuan_cuti_libur (pengajuan_cuti_id, tanggal, keterangan)
			VALUES ($1, $2, NULLIF($3, ''))
		`
		for _, l := range liburList {
			_, err := tx.Exec(ctx, insertLiburQuery, pengajuan.ID, l.Tanggal, l.Keterangan)
			if err != nil {
				return err
			}
		}
	}

	if err := insertNomorSuratCutiTx(ctx, tx, pengajuan, plan); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}

// ==========================================
// 7. FIND BY ID
// ==========================================
func (r *pengajuanCutiRepository) FindByID(ctx context.Context, id int) (*entity.PengajuanCuti, error) {
	query := pengajuanCutiBaseSelect + ` WHERE id = $1 AND deleted_at IS NULL`

	var p entity.PengajuanCuti
	var dataTambahanRaw []byte
	err := r.db.QueryRow(ctx, query, id).Scan(
		&p.ID,
		&p.NomorSuratID,
		&p.PegawaiID,
		&p.JenisCutiID,
		&p.Alasan,
		&p.TanggalMulai,
		&p.TanggalSelesai,
		&p.JumlahHariKerja,
		&dataTambahanRaw,
		&p.FormSchemaVersion,
		&p.DurasiNilai,
		&p.SatuanDurasi,
		&p.AlamatSelamaCuti,
		&p.TeleponSelamaCuti,
		&p.KodeKlasifikasiSurat,
		&p.NomorSuratKeluar,
		&p.NamaInstansi,
		&p.TahunSurat,
		&p.TanggalSurat,
		&p.SisaN2,
		&p.SisaN1,
		&p.SisaN,
		&p.CarryN2,
		&p.CarryN1,
		&p.SisaNRumus,
		&p.Status,
		&p.AlasanBatal,
		&p.AlasanAudit,
		&p.SubmittedAt, &p.SubmittedBy, &p.CatatanRevisi,
		&p.PublishedAt, &p.PublishedBy,
		&p.CreatedAt,
		&p.UpdatedAt,
		&p.CreatedBy,
		&p.DeletedAt,
		&p.DeletedBy,
	)
	if err != nil {
		return nil, err
	}
	p.DataTambahan = unmarshalDataTambahan(dataTambahanRaw)

	return &p, nil
}

// ==========================================
// 8. FIND ALL (filter + pagination)
// ==========================================
func (r *pengajuanCutiRepository) FindAll(
	ctx context.Context,
	filter PengajuanCutiFilter,
) ([]*entity.PengajuanCuti, int, error) {
	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}

	where := ` WHERE pc.deleted_at IS NULL`
	args := []any{}
	argIdx := 1

	if filter.PegawaiID > 0 {
		where += ` AND pc.pegawai_id = $` + strconv.Itoa(argIdx)
		args = append(args, filter.PegawaiID)
		argIdx++
	}
	if filter.JenisCutiID > 0 {
		where += ` AND pc.jenis_cuti_id = $` + strconv.Itoa(argIdx)
		args = append(args, filter.JenisCutiID)
		argIdx++
	}
	if filter.Status != "" {
		where += ` AND pc.status = $` + strconv.Itoa(argIdx)
		args = append(args, filter.Status)
		argIdx++
	}
	if filter.TanggalDari != "" {
		where += ` AND pc.tanggal_mulai >= $` + strconv.Itoa(argIdx)
		args = append(args, filter.TanggalDari)
		argIdx++
	}
	if filter.TanggalSampai != "" {
		where += ` AND pc.tanggal_mulai <= $` + strconv.Itoa(argIdx)
		args = append(args, filter.TanggalSampai)
		argIdx++
	}
	if filter.Search != "" {
		where += ` AND (p.nama ILIKE $` + strconv.Itoa(argIdx) + ` OR p.nip ILIKE $` + strconv.Itoa(argIdx) + `)`
		args = append(args, "%"+filter.Search+"%")
		argIdx++
	}

	// Count
	countQuery := `
		SELECT COUNT(*)
		FROM pengajuan_cuti pc
		JOIN pegawai p ON p.id = pc.pegawai_id
	` + where

	var total int
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Data
	dataQuery := `
		SELECT
			pc.id,
			pc.nomor_surat_id,
			pc.pegawai_id,
			pc.jenis_cuti_id,
			pc.alasan,
			pc.tanggal_mulai,
			pc.tanggal_selesai,
			pc.jumlah_hari_kerja,
			COALESCE(pc.data_tambahan, '{}'::jsonb)::text AS data_tambahan,
			pc.form_schema_version,
			pc.durasi_nilai,
			COALESCE(pc.satuan_durasi, '')         AS satuan_durasi,
			COALESCE(pc.alamat_selama_cuti, '')   AS alamat_selama_cuti,
			COALESCE(pc.telepon_selama_cuti, '')  AS telepon_selama_cuti,
			COALESCE(pc.kode_klasifikasi_surat, '') AS kode_klasifikasi_surat,
			COALESCE(pc.nomor_surat_keluar, '')   AS nomor_surat_keluar,
			COALESCE(pc.nama_instansi, '')        AS nama_instansi,
			pc.tahun_surat,
			pc.tanggal_surat,
			pc.sisa_n2,
			pc.sisa_n1,
			pc.sisa_n,
			pc.carry_n2,
			pc.carry_n1,
			COALESCE(pc.sisa_n_rumus, '')         AS sisa_n_rumus,
			pc.status,
			COALESCE(pc.alasan_batal, ''),
			COALESCE(pc.alasan_audit, ''),
			pc.submitted_at, pc.submitted_by, COALESCE(pc.catatan_revisi, ''),
			pc.published_at, pc.published_by,
			pc.created_at,
			pc.updated_at,
			pc.created_by,
			pc.deleted_at,
			pc.deleted_by
		FROM pengajuan_cuti pc
		JOIN pegawai p ON p.id = pc.pegawai_id
	` + where + `
		ORDER BY pc.tanggal_mulai DESC, pc.id DESC
		LIMIT $` + strconv.Itoa(argIdx) + ` OFFSET $` + strconv.Itoa(argIdx+1)

	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []*entity.PengajuanCuti
	for rows.Next() {
		var p entity.PengajuanCuti
		var dataTambahanRaw []byte
		if err := rows.Scan(
			&p.ID,
			&p.NomorSuratID,
			&p.PegawaiID,
			&p.JenisCutiID,
			&p.Alasan,
			&p.TanggalMulai,
			&p.TanggalSelesai,
			&p.JumlahHariKerja,
			&dataTambahanRaw,
			&p.FormSchemaVersion,
			&p.DurasiNilai,
			&p.SatuanDurasi,
			&p.AlamatSelamaCuti,
			&p.TeleponSelamaCuti,
			&p.KodeKlasifikasiSurat,
			&p.NomorSuratKeluar,
			&p.NamaInstansi,
			&p.TahunSurat,
			&p.TanggalSurat,
			&p.SisaN2,
			&p.SisaN1,
			&p.SisaN,
			&p.CarryN2,
			&p.CarryN1,
			&p.SisaNRumus,
			&p.Status,
			&p.AlasanBatal,
			&p.AlasanAudit,
			&p.SubmittedAt, &p.SubmittedBy, &p.CatatanRevisi,
			&p.PublishedAt, &p.PublishedBy,
			&p.CreatedAt,
			&p.UpdatedAt,
			&p.CreatedBy,
			&p.DeletedAt,
			&p.DeletedBy,
		); err != nil {
			return nil, 0, err
		}
		p.DataTambahan = unmarshalDataTambahan(dataTambahanRaw)
		list = append(list, &p)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

// ==========================================
// 9. UPDATE (Pengajuan + Libur) — ATOMIC
// ==========================================
func (r *pengajuanCutiRepository) Update(
	ctx context.Context,
	pengajuan *entity.PengajuanCuti,
	liburList []*entity.PengajuanCutiLibur,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Draft cuti tidak memiliki nomor yang perlu disinkronkan.

	// --- 1. Update pengajuan ---
	updateQuery := `
		UPDATE pengajuan_cuti SET
			jenis_cuti_id = $1,
			alasan = $2,
			tanggal_mulai = $3,
			tanggal_selesai = $4,
			jumlah_hari_kerja = $5,
			data_tambahan = $6::jsonb,
			form_schema_version = $7,
			durasi_nilai = $8,
			satuan_durasi = $9,
			alamat_selama_cuti = $10,
			telepon_selama_cuti = $11,
			kode_klasifikasi_surat = $12,
			nomor_surat_keluar = $13,
			nama_instansi = $14,
			tahun_surat = $15,
			tanggal_surat = $16,
			sisa_n2 = $17,
			sisa_n1 = $18,
			sisa_n = $19,
			carry_n2 = $20,
			carry_n1 = $21,
			sisa_n_rumus = $22,
			status = $23,
			nomor_surat_id = $24,
			alasan_audit = NULLIF(BTRIM($26), ''),
			updated_at = NOW()
		WHERE id = $25 AND deleted_at IS NULL
	`

	tahunSurat := normalizeTahunSurat(pengajuan)
	pengajuan.TahunSurat = tahunSurat
	commandTag, err := tx.Exec(ctx, updateQuery,
		pengajuan.JenisCutiID,
		pengajuan.Alasan,
		pengajuan.TanggalMulai,
		pengajuan.TanggalSelesai,
		pengajuan.JumlahHariKerja,
		marshalDataTambahan(pengajuan.DataTambahan),
		pengajuan.FormSchemaVersion,
		pengajuan.DurasiNilai,
		pengajuan.SatuanDurasi,
		pengajuan.AlamatSelamaCuti,
		pengajuan.TeleponSelamaCuti,
		pengajuan.KodeKlasifikasiSurat,
		nullableString(pengajuan.NomorSuratKeluar),
		pengajuan.NamaInstansi,
		tahunSurat,
		pengajuan.TanggalSurat,
		pengajuan.SisaN2,
		pengajuan.SisaN1,
		pengajuan.SisaN,
		pengajuan.CarryN2,
		pengajuan.CarryN1,
		pengajuan.SisaNRumus,
		pengajuan.Status,
		pengajuan.NomorSuratID,
		pengajuan.ID,
		pengajuan.AlasanAudit,
	)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	// --- 2. Hapus libur lama ---
	_, err = tx.Exec(ctx, `DELETE FROM pengajuan_cuti_libur WHERE pengajuan_cuti_id = $1`, pengajuan.ID)
	if err != nil {
		return err
	}

	// --- 3. Insert libur baru ---
	if len(liburList) > 0 {
		insertLiburQuery := `
			INSERT INTO pengajuan_cuti_libur (pengajuan_cuti_id, tanggal, keterangan)
			VALUES ($1, $2, NULLIF($3, ''))
		`
		for _, l := range liburList {
			_, err := tx.Exec(ctx, insertLiburQuery, pengajuan.ID, l.Tanggal, l.Keterangan)
			if err != nil {
				return err
			}
		}
	}

	if pengajuan.Status == "dibatalkan" && pengajuan.NomorSuratID != nil {
		if err := cancelNomorSuratCutiTx(ctx, tx, pengajuan.ID, pengajuan.NomorSuratID, 0); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}

// ==========================================
// 10. SOFT DELETE
// ==========================================
func (r *pengajuanCutiRepository) SoftDelete(ctx context.Context, id, deletedBy int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var status string
	var nsID *int64
	if err := tx.QueryRow(ctx, `
		SELECT status, nomor_surat_id FROM pengajuan_cuti
		WHERE id = $1 AND deleted_at IS NULL FOR UPDATE
	`, id).Scan(&status, &nsID); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `
		UPDATE pengajuan_cuti SET
			deleted_at = NOW(),
			deleted_by = $1,
			updated_at = NOW()
		WHERE id = $2 AND deleted_at IS NULL
	`, deletedBy, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	if status != "draft" {
		if err := cancelNomorSuratCutiTx(ctx, tx, id, nsID, deletedBy); err != nil {
			return err
		}
	} else if err := insertAuditDokumenTx(ctx, tx, "pengajuan_cuti", int64(id), nsID, "delete_draft", deletedBy, "", nil); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ==========================================
// 11. FIND LIBUR BY PENGAJUAN ID
// ==========================================
func (r *pengajuanCutiRepository) FindLiburByPengajuanID(
	ctx context.Context,
	pengajuanID int,
) ([]*entity.PengajuanCutiLibur, error) {
	query := `
		SELECT
			id,
			pengajuan_cuti_id,
			tanggal,
			COALESCE(keterangan, '') AS keterangan,
			created_at
		FROM pengajuan_cuti_libur
		WHERE pengajuan_cuti_id = $1
		ORDER BY tanggal ASC
	`

	rows, err := r.db.Query(ctx, query, pengajuanID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*entity.PengajuanCutiLibur
	for rows.Next() {
		var l entity.PengajuanCutiLibur
		if err := rows.Scan(
			&l.ID,
			&l.PengajuanCutiID,
			&l.Tanggal,
			&l.Keterangan,
			&l.CreatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, &l)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

// ==========================================
// 12. DELETE LIBUR BY PENGAJUAN ID
// ==========================================
func (r *pengajuanCutiRepository) DeleteLiburByPengajuanID(ctx context.Context, pengajuanID int) error {
	_, err := r.db.Exec(ctx, `DELETE FROM pengajuan_cuti_libur WHERE pengajuan_cuti_id = $1`, pengajuanID)
	return err
}

// ==========================================
// 13. COUNT OVERLAP (cek cuti yang bertabrakan)
// ==========================================
func (r *pengajuanCutiRepository) CountOverlap(
	ctx context.Context,
	pegawaiID int,
	tanggalMulai, tanggalSelesai string,
	excludeID int,
) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM pengajuan_cuti
		WHERE pegawai_id = $1
		  AND deleted_at IS NULL
		  AND status = 'aktif'
		  AND id != $4
		  AND tanggal_mulai <= $3
		  AND tanggal_selesai >= $2
	`

	var count int
	err := r.db.QueryRow(ctx, query, pegawaiID, tanggalMulai, tanggalSelesai, excludeID).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func marshalDataTambahan(m map[string]string) []byte {
	if len(m) == 0 {
		return []byte("{}")
	}
	b, err := json.Marshal(m)
	if err != nil {
		return []byte("{}")
	}
	return b
}

func unmarshalDataTambahan(raw []byte) map[string]string {
	out := map[string]string{}
	if len(raw) == 0 {
		return out
	}
	_ = json.Unmarshal(raw, &out)
	if out == nil {
		out = map[string]string{}
	}
	return out
}

func nullableString(v string) any {
	if v == "" {
		return nil
	}
	return v
}

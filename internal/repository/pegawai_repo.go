package repository

import (
	"context"
	"fmt"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ==========================================
// 1. KONTRAK INTERFACE
// ==========================================
type PegawaiRepository interface {
	// --- Operasi transaction (Create dengan riwayat awal) ---
	CreateWithRiwayat(
		ctx context.Context,
		pegawai *entity.Pegawai,
		golonganID, jabatanID, satuanKerjaID int,
		tmtGolongan, nomorSKGolongan string,
		tmtJabatan, nomorSKJabatan string,
	) error

	CreateWithRiwayatAndUser(
		ctx context.Context,
		pegawai *entity.Pegawai,
		user *entity.User,
		golonganID, jabatanID, satuanKerjaID int,
		tmtGolongan, nomorSKGolongan string,
		tmtJabatan, nomorSKJabatan string,
	) error

	// --- Operasi CRUD standar ---
	FindByID(ctx context.Context, id int) (*entity.Pegawai, error)
	FindByNIP(ctx context.Context, nip string) (*entity.Pegawai, error)
	FindAll(ctx context.Context, search string, limit, offset int) ([]*entity.Pegawai, int, error)
	Update(ctx context.Context, pegawai *entity.Pegawai) error
	SoftDelete(ctx context.Context, id, deletedBy int) error

	// --- UpdateNIP (F1 — khusus admin, via endpoint PATCH) ---
	UpdateNIP(ctx context.Context, id int, newNIP string) error

	// --- F3: Import/Export Excel ---

	// FindAllForExport — ambil semua pegawai + relasi (status, golongan aktif,
	// jabatan aktif, satker) untuk export Excel. Tanpa pagination.
	FindAllForExport(ctx context.Context, search string) ([]*entity.PegawaiExportView, error)

	// FindAllNIPs — ambil semua NIP (untuk cek duplikat saat import).
	FindAllNIPs(ctx context.Context) (map[string]bool, error)

	// BulkInsertWithRiwayat — insert banyak pegawai + riwayat awal
	// (golongan & jabatan) dalam 1 transaction. Atomic.
	BulkInsertWithRiwayat(ctx context.Context, items []*BulkInsertPegawaiItem) error

	FindPejabatByEselon(ctx context.Context, satkerID int64, eselonTingkat int, excludeID int) (*entity.Pegawai, error)
	FindSatkerHierarchy(ctx context.Context, satkerID int64) (selfID, parentID, rootID int64, err error)
	FindPegawaiLengkap(ctx context.Context, pegawaiID int) (*entity.PegawaiLengkap, error)
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type pegawaiRepository struct {
	db *pgxpool.Pool
}

// ==========================================
// 3. STRUCT UNTUK BULK INSERT
// ==========================================

// BulkInsertPegawaiItem — 1 item bundle untuk bulk insert.
// Berisi pegawai + riwayat awal (golongan & jabatan) + referensi ID.
type BulkInsertPegawaiItem struct {
	// Data pegawai
	Pegawai *entity.Pegawai

	// Riwayat golongan awal
	GolonganID      int
	TMTGolongan     string // format "2006-01-02"
	NomorSKGolongan string

	// Riwayat jabatan awal
	JabatanID      int
	SatuanKerjaID  int
	TMTJabatan     string // format "2006-01-02"
	NomorSKJabatan string
}

// ==========================================
// 4. CONSTRUCTOR
// ==========================================
func NewPegawaiRepository(db *pgxpool.Pool) PegawaiRepository {
	return &pegawaiRepository{
		db: db,
	}
}

// ==========================================
// 5. HELPER QUERY (SELECT BASE)
// ==========================================
const pegawaiBaseSelect = `
	SELECT
		p.id,
		p.nip,
		p.nama,
		COALESCE(p.gelar_depan, '')      AS gelar_depan,
		COALESCE(p.gelar_belakang, '')   AS gelar_belakang,
		COALESCE(p.nama_panggilan, '')   AS nama_panggilan,
		p.status_pegawai_id,
		COALESCE(s.nama_status, '')      AS nama_status,
		COALESCE(p.pendidikan_akhir, '') AS pendidikan_akhir,
		COALESCE(p.avatar_url, '')       AS avatar_url,
		p.tgl_berhenti,
		p.created_at,
		p.updated_at,
		p.created_by,
		p.updated_by,
		p.deleted_at,
		p.deleted_by,
		COALESCE(skp.alias, '')              AS satuan_kerja_alias,
		COALESCE(skp.nama_satuan_kerja, '')  AS satuan_kerja_nama
	FROM pegawai p
	LEFT JOIN status_pegawai s ON s.id = p.status_pegawai_id
	LEFT JOIN LATERAL (
		SELECT rjp.satuan_kerja_id
		FROM riwayat_jabatan rjp
		WHERE rjp.pegawai_id = p.id AND rjp.is_active = true
		ORDER BY rjp.tmt_jabatan DESC
		LIMIT 1
	) rjp ON true
	LEFT JOIN satuan_kerja skp ON skp.id = rjp.satuan_kerja_id AND skp.deleted_at IS NULL
`

// ==========================================
// 6. METHOD IMPLEMENTASI
// ==========================================

// CreateWithRiwayat membuat pegawai + riwayat golongan + riwayat jabatan
// dalam 1 transaction. Backward compatibility.
func (r *pegawaiRepository) CreateWithRiwayat(
	ctx context.Context,
	pegawai *entity.Pegawai,
	golonganID, jabatanID, satuanKerjaID int,
	tmtGolongan, nomorSKGolongan string,
	tmtJabatan, nomorSKJabatan string,
) error {
	return r.CreateWithRiwayatAndUser(
		ctx,
		pegawai,
		nil,
		golonganID, jabatanID, satuanKerjaID,
		tmtGolongan, nomorSKGolongan,
		tmtJabatan, nomorSKJabatan,
	)
}

// CreateWithRiwayatAndUser membuat pegawai + riwayat golongan + riwayat jabatan
// + user (opsional) dalam SATU transaction (atomic).
func (r *pegawaiRepository) CreateWithRiwayatAndUser(
	ctx context.Context,
	pegawai *entity.Pegawai,
	user *entity.User,
	golonganID, jabatanID, satuanKerjaID int,
	tmtGolongan, nomorSKGolongan string,
	tmtJabatan, nomorSKJabatan string,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("gagal begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// --- 1. Insert pegawai ---
	insertPegawaiQuery := `
		INSERT INTO pegawai (
			nip, nama, status_pegawai_id,
			gelar_depan, gelar_belakang, nama_panggilan,
			pendidikan_akhir, avatar_url,
			tgl_berhenti,
			created_by, updated_by
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at, updated_at
	`

	var tglBerhentiVal any
	if pegawai.TglBerhenti != nil {
		tglBerhentiVal = *pegawai.TglBerhenti
	}

	var createdByVal any
	if pegawai.CreatedBy != nil {
		createdByVal = *pegawai.CreatedBy
	}

	var updatedByVal any
	if pegawai.UpdatedBy != nil {
		updatedByVal = *pegawai.UpdatedBy
	}

	err = tx.QueryRow(ctx, insertPegawaiQuery,
		pegawai.NIP,
		pegawai.Nama,
		pegawai.StatusPegawaiID,
		pegawai.GelarDepan,
		pegawai.GelarBelakang,
		pegawai.NamaPanggilan,
		pegawai.PendidikanAkhir,
		pegawai.AvatarURL,
		tglBerhentiVal,
		createdByVal,
		updatedByVal,
	).Scan(&pegawai.ID, &pegawai.CreatedAt, &pegawai.UpdatedAt)
	if err != nil {
		return fmt.Errorf("gagal insert pegawai: %w", err)
	}

	// --- 2. Insert riwayat_golongan (aktif) ---
	insertGolonganQuery := `
		INSERT INTO riwayat_golongan (pegawai_id, golongan_id, tmt_golongan, nomor_sk, is_active)
		VALUES ($1, $2, $3, $4, true)
	`
	_, err = tx.Exec(ctx, insertGolonganQuery,
		pegawai.ID, golonganID, tmtGolongan, nomorSKGolongan,
	)
	if err != nil {
		return fmt.Errorf("gagal insert riwayat_golongan: %w", err)
	}

	// --- 3. Insert riwayat_jabatan (aktif) ---
	insertJabatanQuery := `
		INSERT INTO riwayat_jabatan (pegawai_id, jabatan_id, satuan_kerja_id, tmt_jabatan, nomor_sk, is_active)
		VALUES ($1, $2, $3, $4, $5, true)
	`
	_, err = tx.Exec(ctx, insertJabatanQuery,
		pegawai.ID, jabatanID, satuanKerjaID, tmtJabatan, nomorSKJabatan,
	)
	if err != nil {
		return fmt.Errorf("gagal insert riwayat_jabatan: %w", err)
	}

	// --- 4. Insert user (KALAU user != nil) ---
	if user != nil {
		user.PegawaiID = pegawai.ID

		insertUserQuery := `
			INSERT INTO users (
				pegawai_id, password, role, is_active,
				must_change_password,
				created_by, updated_by
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id, created_at, updated_at
		`

		var userCreatedByVal any
		if user.CreatedBy != nil {
			userCreatedByVal = *user.CreatedBy
		}

		var userUpdatedByVal any
		if user.UpdatedBy != nil {
			userUpdatedByVal = *user.UpdatedBy
		}

		err = tx.QueryRow(ctx, insertUserQuery,
			user.PegawaiID,
			user.Password,
			user.Role,
			user.IsActive,
			user.MustChangePassword,
			userCreatedByVal,
			userUpdatedByVal,
		).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			return fmt.Errorf("gagal insert user: %w", err)
		}
	}

	// --- 5. Commit ---
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("gagal commit transaction: %w", err)
	}

	return nil
}

// FindByID mencari pegawai berdasarkan ID (exclude soft-deleted).
func (r *pegawaiRepository) FindByID(ctx context.Context, id int) (*entity.Pegawai, error) {
	query := pegawaiBaseSelect + ` WHERE p.id = $1 AND p.deleted_at IS NULL`

	var p entity.Pegawai
	err := r.db.QueryRow(ctx, query, id).Scan(
		&p.ID,
		&p.NIP,
		&p.Nama,
		&p.GelarDepan,
		&p.GelarBelakang,
		&p.NamaPanggilan,
		&p.StatusPegawaiID,
		&p.StatusPegawai,
		&p.PendidikanAkhir,
		&p.AvatarURL,
		&p.TglBerhenti,
		&p.CreatedAt,
		&p.UpdatedAt,
		&p.CreatedBy,
		&p.UpdatedBy,
		&p.DeletedAt,
		&p.DeletedBy,
		&p.SatuanKerjaAlias,
		&p.SatuanKerjaNama,
	)
	if err != nil {
		return nil, err
	}

	return &p, nil
}

// FindByNIP mencari pegawai berdasarkan NIP (exclude soft-deleted).
func (r *pegawaiRepository) FindByNIP(ctx context.Context, nip string) (*entity.Pegawai, error) {
	query := pegawaiBaseSelect + ` WHERE p.nip = $1 AND p.deleted_at IS NULL`

	var p entity.Pegawai
	err := r.db.QueryRow(ctx, query, nip).Scan(
		&p.ID,
		&p.NIP,
		&p.Nama,
		&p.GelarDepan,
		&p.GelarBelakang,
		&p.NamaPanggilan,
		&p.StatusPegawaiID,
		&p.StatusPegawai,
		&p.PendidikanAkhir,
		&p.AvatarURL,
		&p.TglBerhenti,
		&p.CreatedAt,
		&p.UpdatedAt,
		&p.CreatedBy,
		&p.UpdatedBy,
		&p.DeletedAt,
		&p.DeletedBy,
		&p.SatuanKerjaAlias,
		&p.SatuanKerjaNama,
	)
	if err != nil {
		return nil, err
	}

	return &p, nil
}

// FindAll mengambil daftar pegawai dengan search + pagination.
func (r *pegawaiRepository) FindAll(
	ctx context.Context,
	search string,
	limit, offset int,
) ([]*entity.Pegawai, int, error) {
	if limit <= 0 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	countQuery := `
		SELECT COUNT(*)
		FROM pegawai p
		WHERE p.deleted_at IS NULL
			AND ($1 = ''
				OR p.nama ILIKE '%' || $1 || '%'
				OR p.nip ILIKE '%' || $1 || '%')
	`

	var total int
	if err := r.db.QueryRow(ctx, countQuery, search).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("gagal count pegawai: %w", err)
	}

	dataQuery := pegawaiBaseSelect + `
		WHERE p.deleted_at IS NULL
			AND ($1 = ''
				OR p.nama ILIKE '%' || $1 || '%'
				OR p.nip ILIKE '%' || $1 || '%')
		ORDER BY p.id ASC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(ctx, dataQuery, search, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal query pegawai: %w", err)
	}
	defer rows.Close()

	var list []*entity.Pegawai
	for rows.Next() {
		var p entity.Pegawai
		if err := rows.Scan(
			&p.ID,
			&p.NIP,
			&p.Nama,
			&p.GelarDepan,
			&p.GelarBelakang,
			&p.NamaPanggilan,
			&p.StatusPegawaiID,
			&p.StatusPegawai,
			&p.PendidikanAkhir,
			&p.AvatarURL,
			&p.TglBerhenti,
			&p.CreatedAt,
			&p.UpdatedAt,
			&p.CreatedBy,
			&p.UpdatedBy,
			&p.DeletedAt,
			&p.DeletedBy,
			&p.SatuanKerjaAlias,
			&p.SatuanKerjaNama,
		); err != nil {
			return nil, 0, fmt.Errorf("gagal scan pegawai: %w", err)
		}
		list = append(list, &p)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterasi rows: %w", err)
	}

	return list, total, nil
}

// Update memperbarui data pegawai. Exclude soft-deleted.
func (r *pegawaiRepository) Update(ctx context.Context, pegawai *entity.Pegawai) error {
	query := `
		UPDATE pegawai SET
			nama = $1,
			status_pegawai_id = $2,
			gelar_depan = $3,
			gelar_belakang = $4,
			nama_panggilan = $5,
			pendidikan_akhir = $6,
			avatar_url = $7,
			tgl_berhenti = $8,
			updated_by = $9,
			updated_at = NOW()
		WHERE id = $10 AND deleted_at IS NULL
	`

	var tglBerhentiVal any
	if pegawai.TglBerhenti != nil {
		tglBerhentiVal = *pegawai.TglBerhenti
	}

	var updatedByVal any
	if pegawai.UpdatedBy != nil {
		updatedByVal = *pegawai.UpdatedBy
	}

	commandTag, err := r.db.Exec(ctx, query,
		pegawai.Nama,
		pegawai.StatusPegawaiID,
		pegawai.GelarDepan,
		pegawai.GelarBelakang,
		pegawai.NamaPanggilan,
		pegawai.PendidikanAkhir,
		pegawai.AvatarURL,
		tglBerhentiVal,
		updatedByVal,
		pegawai.ID,
	)
	if err != nil {
		return fmt.Errorf("gagal update pegawai: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

// SoftDelete menandai pegawai sebagai deleted (tidak menghapus permanen).
func (r *pegawaiRepository) SoftDelete(ctx context.Context, id, deletedBy int) error {
	query := `
		UPDATE pegawai SET
			deleted_at = NOW(),
			deleted_by = $1,
			updated_at = NOW()
		WHERE id = $2 AND deleted_at IS NULL
	`

	commandTag, err := r.db.Exec(ctx, query, deletedBy, id)
	if err != nil {
		return fmt.Errorf("gagal soft delete pegawai: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

// UpdateNIP memperbarui NIP pegawai.
// Endpoint ini khusus admin — validasi role dilakukan di layer service.
func (r *pegawaiRepository) UpdateNIP(ctx context.Context, id int, newNIP string) error {
	query := `
		UPDATE pegawai SET
			nip = $1,
			updated_at = NOW()
		WHERE id = $2 AND deleted_at IS NULL
	`

	commandTag, err := r.db.Exec(ctx, query, newNIP, id)
	if err != nil {
		return fmt.Errorf("gagal update NIP: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

// ==========================================
// 7. F3 — IMPORT/EXPORT EXCEL
// ==========================================

// FindAllForExport — ambil semua pegawai + relasi (status, golongan aktif,
// jabatan aktif, satker) untuk export Excel. Tanpa pagination.
func (r *pegawaiRepository) FindAllForExport(
	ctx context.Context,
	search string,
) ([]*entity.PegawaiExportView, error) {
	query := `
		SELECT
			p.id,
			p.nip,
			p.nama,
			COALESCE(p.gelar_depan, '')     AS gelar_depan,
			COALESCE(p.gelar_belakang, '')  AS gelar_belakang,
			COALESCE(p.nama_panggilan, '')  AS nama_panggilan,
			p.status_pegawai_id,
			COALESCE(sp.nama_status, '')    AS status_pegawai,
			COALESCE(p.pendidikan_akhir, '') AS pendidikan_akhir,

			COALESCE(g.kode_ruang, '')      AS golongan_kode,
			COALESCE(rg.tmt_golongan::text, '') AS tmt_golongan,
			COALESCE(rg.nomor_sk, '')       AS nomor_sk_golongan,

			COALESCE(j.nama_jabatan, '')    AS jabatan_nama,
			COALESCE(sk.nama_satuan_kerja, '') AS satuan_kerja_nama,
			COALESCE(rj.tmt_jabatan::text, '') AS tmt_jabatan,
			COALESCE(rj.nomor_sk, '')       AS nomor_sk_jabatan

		FROM pegawai p
		LEFT JOIN status_pegawai sp ON sp.id = p.status_pegawai_id

		LEFT JOIN LATERAL (
			SELECT golongan_id, tmt_golongan, nomor_sk
			FROM riwayat_golongan
			WHERE pegawai_id = p.id AND is_active = true
			ORDER BY tmt_golongan DESC
			LIMIT 1
		) rg ON true
		LEFT JOIN golongan g ON g.id = rg.golongan_id

		LEFT JOIN LATERAL (
			SELECT jabatan_id, satuan_kerja_id, tmt_jabatan, nomor_sk
			FROM riwayat_jabatan
			WHERE pegawai_id = p.id AND is_active = true
			ORDER BY tmt_jabatan DESC
			LIMIT 1
		) rj ON true
		LEFT JOIN jabatan j ON j.id = rj.jabatan_id
		LEFT JOIN satuan_kerja sk ON sk.id = rj.satuan_kerja_id

		WHERE p.deleted_at IS NULL
	`

	args := []any{}
	if search != "" {
		query += ` AND (p.nama ILIKE $1 OR p.nip ILIKE $1)`
		args = append(args, "%"+search+"%")
	}

	query += ` ORDER BY p.nama ASC`

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal query export: %w", err)
	}
	defer rows.Close()

	var result []*entity.PegawaiExportView
	for rows.Next() {
		var v entity.PegawaiExportView
		err := rows.Scan(
			&v.ID,
			&v.NIP,
			&v.Nama,
			&v.GelarDepan,
			&v.GelarBelakang,
			&v.NamaPanggilan,
			&v.StatusPegawaiID,
			&v.StatusPegawai,
			&v.PendidikanAkhir,
			&v.GolonganKode,
			&v.TMTGolongan,
			&v.NomorSKGolongan,
			&v.JabatanNama,
			&v.SatuanKerjaNama,
			&v.TMTJabatan,
			&v.NomorSKJabatan,
		)
		if err != nil {
			return nil, fmt.Errorf("gagal scan export: %w", err)
		}
		result = append(result, &v)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterasi export: %w", err)
	}

	return result, nil
}

// FindAllNIPs — ambil semua NIP (exclude soft-deleted) untuk cek duplikat import.
func (r *pegawaiRepository) FindAllNIPs(ctx context.Context) (map[string]bool, error) {
	query := `SELECT nip FROM pegawai WHERE deleted_at IS NULL`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("gagal query semua NIP: %w", err)
	}
	defer rows.Close()

	result := make(map[string]bool)
	for rows.Next() {
		var nip string
		if err := rows.Scan(&nip); err != nil {
			return nil, fmt.Errorf("gagal scan NIP: %w", err)
		}
		result[nip] = true
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterasi NIP: %w", err)
	}

	return result, nil
}

// BulkInsertWithRiwayat — insert banyak pegawai + riwayat awal
// (golongan & jabatan) dalam 1 transaction. Atomic — semua atau tidak sama sekali.
func (r *pegawaiRepository) BulkInsertWithRiwayat(
	ctx context.Context,
	items []*BulkInsertPegawaiItem,
) error {
	if len(items) == 0 {
		return nil
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("gagal begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	insertPegawaiQuery := `
		INSERT INTO pegawai (
			nip, nama, status_pegawai_id,
			gelar_depan, gelar_belakang, nama_panggilan,
			pendidikan_akhir, avatar_url,
			tgl_berhenti,
			created_by, updated_by
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id
	`

	insertGolonganQuery := `
		INSERT INTO riwayat_golongan (pegawai_id, golongan_id, tmt_golongan, nomor_sk, is_active)
		VALUES ($1, $2, $3, $4, true)
	`

	insertJabatanQuery := `
		INSERT INTO riwayat_jabatan (pegawai_id, jabatan_id, satuan_kerja_id, tmt_jabatan, nomor_sk, is_active)
		VALUES ($1, $2, $3, $4, $5, true)
	`

	for _, item := range items {
		p := item.Pegawai

		var tglBerhentiVal any
		if p.TglBerhenti != nil {
			tglBerhentiVal = *p.TglBerhenti
		}

		var createdByVal any
		if p.CreatedBy != nil {
			createdByVal = *p.CreatedBy
		}

		var updatedByVal any
		if p.UpdatedBy != nil {
			updatedByVal = *p.UpdatedBy
		}

		// 1. Insert pegawai
		err := tx.QueryRow(ctx, insertPegawaiQuery,
			p.NIP,
			p.Nama,
			p.StatusPegawaiID,
			p.GelarDepan,
			p.GelarBelakang,
			p.NamaPanggilan,
			p.PendidikanAkhir,
			p.AvatarURL,
			tglBerhentiVal,
			createdByVal,
			updatedByVal,
		).Scan(&p.ID)
		if err != nil {
			return fmt.Errorf("gagal insert pegawai %s: %w", p.NIP, err)
		}

		// 2. Insert riwayat golongan
		_, err = tx.Exec(ctx, insertGolonganQuery,
			p.ID, item.GolonganID, item.TMTGolongan, item.NomorSKGolongan,
		)
		if err != nil {
			return fmt.Errorf("gagal insert riwayat_golongan %s: %w", p.NIP, err)
		}

		// 3. Insert riwayat jabatan
		_, err = tx.Exec(ctx, insertJabatanQuery,
			p.ID, item.JabatanID, item.SatuanKerjaID, item.TMTJabatan, item.NomorSKJabatan,
		)
		if err != nil {
			return fmt.Errorf("gagal insert riwayat_jabatan %s: %w", p.NIP, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("gagal commit bulk insert: %w", err)
	}

	return nil

}

// ==========================================
// 8. CARI PEJABAT (untuk cetak surat)
// ==========================================

// FindPejabatByEselon mencari pejabat dengan eselon tertentu di satker tertentu.
//
// Parameter:
//   - satkerID       : ID satker tempat mencari
//   - eselonTingkat  : tingkat eselon (1=JPT, 2=Administrator, 3=Pengawas)
//   - excludeID      : pegawai ID yang di-exclude (untuk hindari diri sendiri)
//
// Query:
//   - Join riwayat_jabatan (is_active = true)
//   - Join jabatan → eselon
//   - Filter by satker_id, eselon.tingkat, dan exclude ID
func (r *pegawaiRepository) FindPejabatByEselon(
	ctx context.Context,
	satkerID int64,
	eselonTingkat int,
	excludeID int,
) (*entity.Pegawai, error) {
	query := pegawaiBaseSelect + `
		WHERE p.deleted_at IS NULL
		  AND p.tgl_berhenti IS NULL
		  AND p.id != $1
		  AND EXISTS (
			SELECT 1 FROM riwayat_jabatan rj
			JOIN jabatan j ON j.id = rj.jabatan_id
			JOIN eselon e ON e.id = j.eselon_id
			WHERE rj.pegawai_id = p.id
			  AND rj.is_active = true
			  AND rj.satuan_kerja_id = $2
			  AND e.tingkat = $3
		  )
		ORDER BY p.id ASC
		LIMIT 1
	`

	var p entity.Pegawai
	err := r.db.QueryRow(ctx, query, excludeID, satkerID, eselonTingkat).Scan(
		&p.ID,
		&p.NIP,
		&p.Nama,
		&p.GelarDepan,
		&p.GelarBelakang,
		&p.NamaPanggilan,
		&p.StatusPegawaiID,
		&p.StatusPegawai,
		&p.PendidikanAkhir,
		&p.AvatarURL,
		&p.TglBerhenti,
		&p.CreatedAt,
		&p.UpdatedAt,
		&p.CreatedBy,
		&p.UpdatedBy,
		&p.DeletedAt,
		&p.DeletedBy,
		&p.SatuanKerjaAlias,
		&p.SatuanKerjaNama,
	)
	if err != nil {
		return nil, err
	}

	return &p, nil
}

// FindSatkerHierarchy mencari self, parent, dan root dari satker.
//
// Return:
//   - selfID   : ID satker itu sendiri
//   - parentID : ID parent (langsung). 0 kalau tidak ada
//   - rootID   : ID root (paling atas). 0 kalau tidak ada
func (r *pegawaiRepository) FindSatkerHierarchy(
	ctx context.Context,
	satkerID int64,
) (selfID, parentID, rootID int64, err error) {
	query := `
		WITH RECURSIVE parents AS (
			-- Anchor: satker itu sendiri
			SELECT id, parent_id FROM satuan_kerja
			WHERE id = $1 AND deleted_at IS NULL

			UNION ALL

			-- Recursive: naik ke parent
			SELECT sk.id, sk.parent_id FROM satuan_kerja sk
			INNER JOIN parents p ON sk.id = p.parent_id
			WHERE sk.deleted_at IS NULL
		)
		SELECT
			$1::bigint AS self_id,
			COALESCE(
				(SELECT parent_id FROM satuan_kerja WHERE id = $1 AND deleted_at IS NULL),
				0
			) AS parent_id,
			COALESCE(
				(SELECT id FROM parents WHERE parent_id IS NULL ORDER BY id ASC LIMIT 1),
				0
			) AS root_id
	`

	var selfIDVal, parentIDVal, rootIDVal int64
	err = r.db.QueryRow(ctx, query, satkerID).Scan(
		&selfIDVal,
		&parentIDVal,
		&rootIDVal,
	)
	if err != nil {
		return 0, 0, 0, err
	}

	return selfIDVal, parentIDVal, rootIDVal, nil
}

// ==========================================
// 9. FIND PEGAWAI LENGKAP (untuk cetak surat)
// ==========================================

// FindPegawaiLengkap mengambil pegawai + jabatan aktif + golongan aktif + satker aktif.
//
// Query pakai LATERAL JOIN untuk ambil data aktif dari riwayat.
func (r *pegawaiRepository) FindPegawaiLengkap(
	ctx context.Context,
	pegawaiID int,
) (*entity.PegawaiLengkap, error) {
	query := `
		SELECT
			p.id,
			p.nip,
			p.nama,
			COALESCE(p.gelar_depan, '')      AS gelar_depan,
			COALESCE(p.gelar_belakang, '')   AS gelar_belakang,
			COALESCE(p.nama_panggilan, '')   AS nama_panggilan,
			p.status_pegawai_id,
			COALESCE(sp.nama_status, '')     AS status_pegawai,
			COALESCE(p.pendidikan_akhir, '') AS pendidikan_akhir,

			COALESCE(j.id, 0)                AS jabatan_id,
			COALESCE(j.nama_jabatan, '')     AS jabatan_nama,
			COALESCE(j.jenis_id, 0)          AS jabatan_jenis_id,
			COALESCE(j.eselon_id, 0)         AS jabatan_eselon_id,
			COALESCE(e.tingkat, 0)           AS eselon_tingkat,

			COALESCE(g.id, 0)                AS golongan_id,
			COALESCE(g.kategori, '')         AS golongan_kategori,
			COALESCE(g.kode_ruang, '')       AS golongan_kode_ruang,
			COALESCE(g.nama_pangkat, '')     AS golongan_pangkat,

			COALESCE(sk.id, 0)               AS satuan_kerja_id,
			COALESCE(sk.nama_satuan_kerja, '') AS satuan_kerja_nama,
			COALESCE(sk.alias, '')           AS satuan_kerja_alias,

			COALESCE(rj.tmt_jabatan::text, '') AS tmt_jabatan  -- ← TAMBAH

		FROM pegawai p
		LEFT JOIN status_pegawai sp ON sp.id = p.status_pegawai_id

		LEFT JOIN LATERAL (
			SELECT jabatan_id, satuan_kerja_id, tmt_jabatan  -- ← TAMBAH tmt_jabatan
			FROM riwayat_jabatan
			WHERE pegawai_id = p.id AND is_active = true
			ORDER BY tmt_jabatan DESC
			LIMIT 1
		) rj ON true
		LEFT JOIN jabatan j ON j.id = rj.jabatan_id
		LEFT JOIN eselon e ON e.id = j.eselon_id
		LEFT JOIN satuan_kerja sk ON sk.id = rj.satuan_kerja_id

		LEFT JOIN LATERAL (
			SELECT golongan_id
			FROM riwayat_golongan
			WHERE pegawai_id = p.id AND is_active = true
			ORDER BY tmt_golongan DESC
			LIMIT 1
		) rg ON true
		LEFT JOIN golongan g ON g.id = rg.golongan_id

		WHERE p.id = $1 AND p.deleted_at IS NULL
	`

	var pl entity.PegawaiLengkap
	err := r.db.QueryRow(ctx, query, pegawaiID).Scan(
		&pl.ID,
		&pl.NIP,
		&pl.Nama,
		&pl.GelarDepan,
		&pl.GelarBelakang,
		&pl.NamaPanggilan,
		&pl.StatusPegawaiID,
		&pl.StatusPegawai,
		&pl.PendidikanAkhir,
		&pl.JabatanID,
		&pl.JabatanNama,
		&pl.JabatanJenisID,
		&pl.JabatanEselonID,
		&pl.EselonTingkat,
		&pl.GolonganID,
		&pl.GolonganKategori,
		&pl.GolonganKodeRuang,
		&pl.GolonganPangkat,
		&pl.SatuanKerjaID,
		&pl.SatuanKerjaNama,
		&pl.SatuanKerjaAlias,
		&pl.TMTJabatan, // ← TAMBAH
	)
	if err != nil {
		return nil, err
	}

	return &pl, nil
}

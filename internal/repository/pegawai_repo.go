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
	// CreateWithRiwayat: tanpa user (backward compat / dipakai kalau tidak ada akun login)
	CreateWithRiwayat(
		ctx context.Context,
		pegawai *entity.Pegawai,
		golonganID, jabatanID, satuanKerjaID int,
		tmtGolongan, nomorSKGolongan string,
		tmtJabatan, nomorSKJabatan string,
	) error

	// CreateWithRiwayatAndUser: pegawai + riwayat + user dalam 1 transaction.
	// Kalau user == nil → skip insert user (sama seperti CreateWithRiwayat).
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
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type pegawaiRepository struct {
	db *pgxpool.Pool
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewPegawaiRepository(db *pgxpool.Pool) PegawaiRepository {
	return &pegawaiRepository{
		db: db,
	}
}

// ==========================================
// 4. HELPER QUERY (SELECT BASE)
// ==========================================
// NIP sekarang di pegawai, bukan di users.
// Filter deleted_at IS NULL untuk soft delete.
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
		p.deleted_by
	FROM pegawai p
	LEFT JOIN status_pegawai s ON s.id = p.status_pegawai_id
`

// ==========================================
// 5. METHOD IMPLEMENTASI
// ==========================================

// CreateWithRiwayat membuat pegawai + riwayat golongan + riwayat jabatan
// dalam 1 transaction. Kalau salah satu gagal → semua di-rollback.
//
// Method ini dipertahankan untuk backward compatibility.
// Untuk create + user sekaligus, gunakan CreateWithRiwayatAndUser.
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
		nil, // ← tidak ada user
		golonganID, jabatanID, satuanKerjaID,
		tmtGolongan, nomorSKGolongan,
		tmtJabatan, nomorSKJabatan,
	)
}

// CreateWithRiwayatAndUser membuat pegawai + riwayat golongan + riwayat jabatan
// + user (opsional) dalam SATU transaction.
//
// Kalau user != nil → insert user setelah pegawai berhasil di-insert.
// Kalau ada step yang gagal → SEMUA di-rollback (atomic).
//
// Parameter:
//   - pegawai      : entity pegawai (ID akan di-set setelah insert)
//   - user         : entity user (nullable) — kalau nil, skip insert user
//   - golonganID   : ID golongan untuk riwayat_golongan
//   - jabatanID    : ID jabatan untuk riwayat_jabatan
//   - satuanKerjaID: ID satuan kerja untuk riwayat_jabatan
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
		user.PegawaiID = pegawai.ID // ← set FK ke pegawai yang baru di-insert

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
	)
	if err != nil {
		return nil, err
	}

	return &p, nil
}

// FindAll mengambil daftar pegawai dengan search + pagination.
// Search by nama atau NIP. Exclude soft-deleted.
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

	// Hitung total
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

	// Ambil data halaman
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

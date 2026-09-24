package repository

import (
	"context"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ==========================================
// 1. KONTRAK INTERFACE
// ==========================================
type PegawaiRepository interface {
	// --- Operasi transaction (Create dengan riwayat awal) ---
	// tmtGolongan & nomorSKGolongan → untuk riwayat_golongan
	// tmtJabatan  & nomorSKJabatan  → untuk riwayat_jabatan
	CreateWithRiwayat(
		ctx context.Context,
		pegawai *entity.Pegawai,
		golonganID, jabatanID, satuanKerjaID int,
		tmtGolongan, nomorSKGolongan string,
		tmtJabatan, nomorSKJabatan string,
	) error

	// --- Operasi CRUD standar ---
	FindByID(ctx context.Context, id int) (*entity.Pegawai, error)
	FindAll(ctx context.Context, search string, limit, offset int) ([]*entity.Pegawai, int, error)
	Update(ctx context.Context, pegawai *entity.Pegawai) error
	Delete(ctx context.Context, id int) error

	// --- Helper query terkait user ---
	FindByNIP(ctx context.Context, nip string) (*entity.Pegawai, error)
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
// Catatan: u.nip pakai COALESCE karena pegawai bisa ada tanpa user_id (NULL).
// Kalau LEFT JOIN menghasilkan NULL, scan ke string biasa akan error.
const pegawaiBaseSelect = `
	SELECT
		p.id,
		p.user_id,
		p.status_pegawai_id,
		COALESCE(u.nip, '')              AS nip,
		COALESCE(s.nama_status, '')      AS nama_status,
		COALESCE(p.gelar_depan, '')      AS gelar_depan,
		p.nama,
		COALESCE(p.gelar_belakang, '')   AS gelar_belakang,
		COALESCE(p.nama_panggilan, '')   AS nama_panggilan,
		COALESCE(p.pendidikan_akhir, '') AS pendidikan_akhir,
		COALESCE(p.avatar_url, '')       AS avatar_url,
		p.tgl_berhenti,
		p.created_at,
		p.updated_at
	FROM pegawai p
	LEFT JOIN users u ON u.id = p.user_id
	LEFT JOIN status_pegawai s ON s.id = p.status_pegawai_id
`

// ==========================================
// 5. METHOD IMPLEMENTASI
// ==========================================

// CreateWithRiwayat membuat pegawai + riwayat golongan + riwayat jabatan
// dalam 1 transaction.
//
// Parameter:
//   - tmtGolongan & nomorSKGolongan → untuk riwayat_golongan
//   - tmtJabatan  & nomorSKJabatan  → untuk riwayat_jabatan
//
// Kalau salah satu step gagal → semua di-rollback.
func (r *pegawaiRepository) CreateWithRiwayat(
	ctx context.Context,
	pegawai *entity.Pegawai,
	golonganID, jabatanID, satuanKerjaID int,
	tmtGolongan, nomorSKGolongan string,
	tmtJabatan, nomorSKJabatan string,
) error {
	// Mulai transaction
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// --- 1. Insert pegawai ---
	insertPegawaiQuery := `
		INSERT INTO pegawai (
			user_id, status_pegawai_id,
			gelar_depan, nama, gelar_belakang,
			nama_panggilan, pendidikan_akhir, avatar_url,
			tgl_berhenti
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at, updated_at
	`

	// Konversi *int nil → interface{} nil untuk pgx
	var userIDVal interface{}
	if pegawai.UserID != nil {
		userIDVal = *pegawai.UserID
	}

	// Konversi *time.Time nil → interface{} nil
	var tglBerhentiVal interface{}
	if pegawai.TglBerhenti != nil {
		tglBerhentiVal = *pegawai.TglBerhenti
	}

	err = tx.QueryRow(ctx, insertPegawaiQuery,
		userIDVal,
		pegawai.StatusPegawaiID,
		pegawai.GelarDepan,
		pegawai.Nama,
		pegawai.GelarBelakang,
		pegawai.NamaPanggilan,
		pegawai.PendidikanAkhir,
		pegawai.AvatarURL,
		tglBerhentiVal,
	).Scan(&pegawai.ID, &pegawai.CreatedAt, &pegawai.UpdatedAt)
	if err != nil {
		return err
	}

	// --- 2. Insert riwayat_golongan (aktif) ---
	// Pakai tmtGolongan & nomorSKGolongan
	insertGolonganQuery := `
		INSERT INTO riwayat_golongan (pegawai_id, golongan_id, tmt_golongan, nomor_sk, is_active)
		VALUES ($1, $2, $3, $4, true)
	`
	_, err = tx.Exec(ctx, insertGolonganQuery,
		pegawai.ID, golonganID, tmtGolongan, nomorSKGolongan,
	)
	if err != nil {
		return err
	}

	// --- 3. Insert riwayat_jabatan (aktif) ---
	// Pakai tmtJabatan & nomorSKJabatan
	insertJabatanQuery := `
		INSERT INTO riwayat_jabatan (pegawai_id, jabatan_id, satuan_kerja_id, tmt_jabatan, nomor_sk, is_active)
		VALUES ($1, $2, $3, $4, $5, true)
	`
	_, err = tx.Exec(ctx, insertJabatanQuery,
		pegawai.ID, jabatanID, satuanKerjaID, tmtJabatan, nomorSKJabatan,
	)
	if err != nil {
		return err
	}

	// Commit transaction
	return tx.Commit(ctx)
}

// FindByID mencari pegawai berdasarkan ID.
func (r *pegawaiRepository) FindByID(ctx context.Context, id int) (*entity.Pegawai, error) {
	query := pegawaiBaseSelect + ` WHERE p.id = $1`

	var p entity.Pegawai
	err := r.db.QueryRow(ctx, query, id).Scan(
		&p.ID,
		&p.UserID,
		&p.StatusPegawaiID,
		&p.NIP,
		&p.StatusPegawai,
		&p.GelarDepan,
		&p.Nama,
		&p.GelarBelakang,
		&p.NamaPanggilan,
		&p.PendidikanAkhir,
		&p.AvatarURL,
		&p.TglBerhenti,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}

	return &p, nil
}

// FindByNIP mencari pegawai berdasarkan NIP user.
func (r *pegawaiRepository) FindByNIP(ctx context.Context, nip string) (*entity.Pegawai, error) {
	query := pegawaiBaseSelect + ` WHERE u.nip = $1`

	var p entity.Pegawai
	err := r.db.QueryRow(ctx, query, nip).Scan(
		&p.ID,
		&p.UserID,
		&p.StatusPegawaiID,
		&p.NIP,
		&p.StatusPegawai,
		&p.GelarDepan,
		&p.Nama,
		&p.GelarBelakang,
		&p.NamaPanggilan,
		&p.PendidikanAkhir,
		&p.AvatarURL,
		&p.TglBerhenti,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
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

	// Hitung total
	countQuery := `
		SELECT COUNT(*)
		FROM pegawai p
		LEFT JOIN users u ON u.id = p.user_id
		WHERE
			($1 = ''
			 OR p.nama ILIKE '%' || $1 || '%'
			 OR COALESCE(u.nip, '') ILIKE '%' || $1 || '%')
	`

	var total int
	if err := r.db.QueryRow(ctx, countQuery, search).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Ambil data halaman
	dataQuery := pegawaiBaseSelect + `
		WHERE
			($1 = ''
			 OR p.nama ILIKE '%' || $1 || '%'
			 OR COALESCE(u.nip, '') ILIKE '%' || $1 || '%')
		ORDER BY p.id ASC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(ctx, dataQuery, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []*entity.Pegawai
	for rows.Next() {
		var p entity.Pegawai
		if err := rows.Scan(
			&p.ID,
			&p.UserID,
			&p.StatusPegawaiID,
			&p.NIP,
			&p.StatusPegawai,
			&p.GelarDepan,
			&p.Nama,
			&p.GelarBelakang,
			&p.NamaPanggilan,
			&p.PendidikanAkhir,
			&p.AvatarURL,
			&p.TglBerhenti,
			&p.CreatedAt,
			&p.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		list = append(list, &p)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

// Update memperbarui data pegawai.
func (r *pegawaiRepository) Update(ctx context.Context, pegawai *entity.Pegawai) error {
	query := `
		UPDATE pegawai SET
			status_pegawai_id = $1,
			gelar_depan = $2,
			nama = $3,
			gelar_belakang = $4,
			nama_panggilan = $5,
			pendidikan_akhir = $6,
			avatar_url = $7,
			tgl_berhenti = $8,
			updated_at = NOW()
		WHERE id = $9
	`

	// Konversi *time.Time nil → interface{} nil
	var tglBerhentiVal interface{}
	if pegawai.TglBerhenti != nil {
		tglBerhentiVal = *pegawai.TglBerhenti
	}

	commandTag, err := r.db.Exec(ctx, query,
		pegawai.StatusPegawaiID,
		pegawai.GelarDepan,
		pegawai.Nama,
		pegawai.GelarBelakang,
		pegawai.NamaPanggilan,
		pegawai.PendidikanAkhir,
		pegawai.AvatarURL,
		tglBerhentiVal,
		pegawai.ID,
	)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

// Delete menghapus pegawai.
func (r *pegawaiRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM pegawai WHERE id = $1`

	commandTag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

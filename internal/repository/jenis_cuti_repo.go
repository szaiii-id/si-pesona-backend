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
type JenisCutiRepository interface {
	// --- Operasi CRUD jenis cuti ---
	Create(ctx context.Context, jenisCuti *entity.JenisCuti) error
	FindByID(ctx context.Context, id int) (*entity.JenisCuti, error)
	FindByKode(ctx context.Context, kode string) (*entity.JenisCuti, error)
	FindAll(ctx context.Context) ([]*entity.JenisCuti, error)
	Update(ctx context.Context, jenisCuti *entity.JenisCuti) error
	Delete(ctx context.Context, id int) error

	// --- Operasi CRUD kuota (nested) ---
	FindKuotaByJenisCutiID(ctx context.Context, jenisCutiID int) ([]*entity.JenisCutiKuota, error)
	CreateKuota(ctx context.Context, kuota *entity.JenisCutiKuota) error
	UpdateKuota(ctx context.Context, kuota *entity.JenisCutiKuota) error
	DeleteKuotaByJenisCutiID(ctx context.Context, jenisCutiID int) error

	// --- Operasi atomic (transaction) ---
	// CreateWithKuota — insert jenis cuti + semua kuotanya dalam 1 transaction.
	CreateWithKuota(
		ctx context.Context,
		jenisCuti *entity.JenisCuti,
		kuotaList []*entity.JenisCutiKuota,
	) error

	// UpdateWithKuota — update jenis cuti + replace semua kuotanya dalam 1 transaction.
	UpdateWithKuota(
		ctx context.Context,
		jenisCuti *entity.JenisCuti,
		kuotaList []*entity.JenisCutiKuota,
	) error
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type jenisCutiRepository struct {
	db *pgxpool.Pool
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewJenisCutiRepository(db *pgxpool.Pool) JenisCutiRepository {
	return &jenisCutiRepository{
		db: db,
	}
}

// ==========================================
// 4. JENIS CUTI — CREATE
// ==========================================
func (r *jenisCutiRepository) Create(ctx context.Context, jenisCuti *entity.JenisCuti) error {
	query := `
		INSERT INTO jenis_cuti (kode, nama, keterangan, is_active)
		VALUES ($1, $2, NULLIF($3, ''), $4)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query,
		jenisCuti.Kode,
		jenisCuti.Nama,
		jenisCuti.Keterangan,
		jenisCuti.IsActive,
	).Scan(&jenisCuti.ID, &jenisCuti.CreatedAt, &jenisCuti.UpdatedAt)
	if err != nil {
		return err
	}

	return nil
}

// ==========================================
// 5. JENIS CUTI — FIND BY ID
// ==========================================
func (r *jenisCutiRepository) FindByID(ctx context.Context, id int) (*entity.JenisCuti, error) {
	query := `
		SELECT
			id,
			kode,
			nama,
			COALESCE(keterangan, '') AS keterangan,
			is_active,
			created_at,
			updated_at
		FROM jenis_cuti
		WHERE id = $1
	`

	var jc entity.JenisCuti
	err := r.db.QueryRow(ctx, query, id).Scan(
		&jc.ID,
		&jc.Kode,
		&jc.Nama,
		&jc.Keterangan,
		&jc.IsActive,
		&jc.CreatedAt,
		&jc.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &jc, nil
}

// ==========================================
// 6. JENIS CUTI — FIND BY KODE
// ==========================================
func (r *jenisCutiRepository) FindByKode(ctx context.Context, kode string) (*entity.JenisCuti, error) {
	query := `
		SELECT
			id,
			kode,
			nama,
			COALESCE(keterangan, '') AS keterangan,
			is_active,
			created_at,
			updated_at
		FROM jenis_cuti
		WHERE kode = $1
	`

	var jc entity.JenisCuti
	err := r.db.QueryRow(ctx, query, kode).Scan(
		&jc.ID,
		&jc.Kode,
		&jc.Nama,
		&jc.Keterangan,
		&jc.IsActive,
		&jc.CreatedAt,
		&jc.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &jc, nil
}

// ==========================================
// 7. JENIS CUTI — FIND ALL
// ==========================================
func (r *jenisCutiRepository) FindAll(ctx context.Context) ([]*entity.JenisCuti, error) {
	query := `
		SELECT
			id,
			kode,
			nama,
			COALESCE(keterangan, '') AS keterangan,
			is_active,
			created_at,
			updated_at
		FROM jenis_cuti
		ORDER BY id ASC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*entity.JenisCuti
	for rows.Next() {
		var jc entity.JenisCuti
		if err := rows.Scan(
			&jc.ID,
			&jc.Kode,
			&jc.Nama,
			&jc.Keterangan,
			&jc.IsActive,
			&jc.CreatedAt,
			&jc.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, &jc)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

// ==========================================
// 8. JENIS CUTI — UPDATE
// ==========================================
func (r *jenisCutiRepository) Update(ctx context.Context, jenisCuti *entity.JenisCuti) error {
	query := `
		UPDATE jenis_cuti SET
			kode = $1,
			nama = $2,
			keterangan = NULLIF($3, ''),
			is_active = $4,
			updated_at = NOW()
		WHERE id = $5
	`

	commandTag, err := r.db.Exec(ctx, query,
		jenisCuti.Kode,
		jenisCuti.Nama,
		jenisCuti.Keterangan,
		jenisCuti.IsActive,
		jenisCuti.ID,
	)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

// ==========================================
// 9. JENIS CUTI — DELETE
// ==========================================
func (r *jenisCutiRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM jenis_cuti WHERE id = $1`

	commandTag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

// ==========================================
// 10. KUOTA — FIND BY JENIS CUTI ID
// ==========================================
func (r *jenisCutiRepository) FindKuotaByJenisCutiID(ctx context.Context, jenisCutiID int) ([]*entity.JenisCutiKuota, error) {
	query := `
		SELECT
			id,
			jenis_cuti_id,
			kategori_pegawai,
			kuota_default,
			butuh_masa_kerja_min,
			menghanguskan_cuti_tahunan,
			created_at,
			updated_at
		FROM jenis_cuti_kuota
		WHERE jenis_cuti_id = $1
		ORDER BY kategori_pegawai ASC
	`

	rows, err := r.db.Query(ctx, query, jenisCutiID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*entity.JenisCutiKuota
	for rows.Next() {
		var k entity.JenisCutiKuota
		if err := rows.Scan(
			&k.ID,
			&k.JenisCutiID,
			&k.KategoriPegawai,
			&k.KuotaDefault,
			&k.ButuhMasaKerjaMin,
			&k.MenghanguskanCutiTahunan,
			&k.CreatedAt,
			&k.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, &k)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

// ==========================================
// 11. KUOTA — CREATE
// ==========================================
func (r *jenisCutiRepository) CreateKuota(ctx context.Context, kuota *entity.JenisCutiKuota) error {
	query := `
		INSERT INTO jenis_cuti_kuota (
			jenis_cuti_id, kategori_pegawai, kuota_default,
			butuh_masa_kerja_min, menghanguskan_cuti_tahunan
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query,
		kuota.JenisCutiID,
		kuota.KategoriPegawai,
		kuota.KuotaDefault,
		kuota.ButuhMasaKerjaMin,
		kuota.MenghanguskanCutiTahunan,
	).Scan(&kuota.ID, &kuota.CreatedAt, &kuota.UpdatedAt)
	if err != nil {
		return err
	}

	return nil
}

// ==========================================
// 12. KUOTA — UPDATE
// ==========================================
func (r *jenisCutiRepository) UpdateKuota(ctx context.Context, kuota *entity.JenisCutiKuota) error {
	query := `
		UPDATE jenis_cuti_kuota SET
			kuota_default = $1,
			butuh_masa_kerja_min = $2,
			menghanguskan_cuti_tahunan = $3,
			updated_at = NOW()
		WHERE id = $4
	`

	commandTag, err := r.db.Exec(ctx, query,
		kuota.KuotaDefault,
		kuota.ButuhMasaKerjaMin,
		kuota.MenghanguskanCutiTahunan,
		kuota.ID,
	)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

// ==========================================
// 13. KUOTA — DELETE BY JENIS CUTI ID
// ==========================================
func (r *jenisCutiRepository) DeleteKuotaByJenisCutiID(ctx context.Context, jenisCutiID int) error {
	query := `DELETE FROM jenis_cuti_kuota WHERE jenis_cuti_id = $1`

	_, err := r.db.Exec(ctx, query, jenisCutiID)
	if err != nil {
		return err
	}

	return nil
}

// ==========================================
// 14. CREATE WITH KUOTA — ATOMIC
// ==========================================
//
// Insert jenis_cuti + semua kuota dalam 1 transaction.
// Kalau ada yang gagal, semuanya di-rollback.
func (r *jenisCutiRepository) CreateWithKuota(
	ctx context.Context,
	jenisCuti *entity.JenisCuti,
	kuotaList []*entity.JenisCutiKuota,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// 1. Insert jenis cuti
	queryJC := `
		INSERT INTO jenis_cuti (kode, nama, keterangan, is_active)
		VALUES ($1, $2, NULLIF($3, ''), $4)
		RETURNING id, created_at, updated_at
	`
	if err := tx.QueryRow(ctx, queryJC,
		jenisCuti.Kode,
		jenisCuti.Nama,
		jenisCuti.Keterangan,
		jenisCuti.IsActive,
	).Scan(&jenisCuti.ID, &jenisCuti.CreatedAt, &jenisCuti.UpdatedAt); err != nil {
		return err
	}

	// 2. Insert semua kuota
	queryKuota := `
		INSERT INTO jenis_cuti_kuota (
			jenis_cuti_id, kategori_pegawai, kuota_default,
			butuh_masa_kerja_min, menghanguskan_cuti_tahunan
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`
	for _, k := range kuotaList {
		k.JenisCutiID = jenisCuti.ID
		if err := tx.QueryRow(ctx, queryKuota,
			k.JenisCutiID,
			k.KategoriPegawai,
			k.KuotaDefault,
			k.ButuhMasaKerjaMin,
			k.MenghanguskanCutiTahunan,
		).Scan(&k.ID, &k.CreatedAt, &k.UpdatedAt); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

// ==========================================
// 15. UPDATE WITH KUOTA — ATOMIC
// ==========================================
//
// Update jenis_cuti + replace semua kuota dalam 1 transaction.
func (r *jenisCutiRepository) UpdateWithKuota(
	ctx context.Context,
	jenisCuti *entity.JenisCuti,
	kuotaList []*entity.JenisCutiKuota,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// 1. Update jenis cuti
	queryUpdate := `
		UPDATE jenis_cuti SET
			kode = $1,
			nama = $2,
			keterangan = NULLIF($3, ''),
			is_active = $4,
			updated_at = NOW()
		WHERE id = $5
	`
	commandTag, err := tx.Exec(ctx, queryUpdate,
		jenisCuti.Kode,
		jenisCuti.Nama,
		jenisCuti.Keterangan,
		jenisCuti.IsActive,
		jenisCuti.ID,
	)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	// 2. Hapus semua kuota lama
	if _, err := tx.Exec(ctx,
		`DELETE FROM jenis_cuti_kuota WHERE jenis_cuti_id = $1`,
		jenisCuti.ID,
	); err != nil {
		return err
	}

	// 3. Insert kuota baru
	queryInsert := `
		INSERT INTO jenis_cuti_kuota (
			jenis_cuti_id, kategori_pegawai, kuota_default,
			butuh_masa_kerja_min, menghanguskan_cuti_tahunan
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`
	for _, k := range kuotaList {
		k.JenisCutiID = jenisCuti.ID
		if err := tx.QueryRow(ctx, queryInsert,
			k.JenisCutiID,
			k.KategoriPegawai,
			k.KuotaDefault,
			k.ButuhMasaKerjaMin,
			k.MenghanguskanCutiTahunan,
		).Scan(&k.ID, &k.CreatedAt, &k.UpdatedAt); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

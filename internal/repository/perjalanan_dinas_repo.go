package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrKwitansiStatus          = errors.New("status kwitansi tidak mengizinkan aksi ini")
	ErrKwitansiRincianTerpakai = errors.New("rincian biaya sudah tertaut kwitansi lain")
)

// ==========================================
// Rincian Biaya
// ==========================================

type RincianBiayaRepository interface {
	FindBySPPDID(ctx context.Context, sppdID int64) (*entity.SppdRincianBiaya, error)
	FindByID(ctx context.Context, id int64) (*entity.SppdRincianBiaya, error)
	FindByIDs(ctx context.Context, ids []int64) ([]*entity.SppdRincianBiaya, error)
	Save(ctx context.Context, r *entity.SppdRincianBiaya) error
	UpdateStatus(ctx context.Context, id int64, status, catatanRevisi string, updatedBy int) error
}

type rincianBiayaRepository struct{ db *pgxpool.Pool }

func NewRincianBiayaRepository(db *pgxpool.Pool) RincianBiayaRepository {
	return &rincianBiayaRepository{db: db}
}

const rincianBiayaSelect = `
	SELECT id, sppd_id, kwitansi_id, tanggal_lampiran, total_biaya,
	       uang_dibayar_semula, sisa_kurang_lebih, COALESCE(kota_tanda_terima, ''),
	       tanggal_tanda_terima,
	       bendahara_pegawai_id, COALESCE(bendahara_nama, ''), COALESCE(bendahara_nip, ''),
	       penerima_pegawai_id, COALESCE(penerima_nama, ''), COALESCE(penerima_label_identitas, 'NIP'),
	       COALESCE(penerima_nomor_identitas, ''), penerima_pangkat_golongan,
	       COALESCE(pa_label, ''), COALESCE(pa_nama, ''), pa_pangkat_golongan, COALESCE(pa_nip, ''),
	       status, COALESCE(catatan_revisi, ''), created_by, updated_by, created_at, updated_at
	FROM sppd_rincian_biaya
`

func scanRincian(row pgx.Row) (*entity.SppdRincianBiaya, error) {
	var r entity.SppdRincianBiaya
	err := row.Scan(
		&r.ID, &r.SPPDID, &r.KwitansiID, &r.TanggalLampiran, &r.TotalBiaya,
		&r.UangDibayarSemula, &r.SisaKurangLebih, &r.KotaTandaTerima,
		&r.TanggalTandaTerima,
		&r.BendaharaPegawaiID, &r.BendaharaNama, &r.BendaharaNIP,
		&r.PenerimaPegawaiID, &r.PenerimaNama, &r.PenerimaLabelIdentitas,
		&r.PenerimaNomorIdentitas, &r.PenerimaPangkatGolongan,
		&r.PALabel, &r.PANama, &r.PAPangkatGolongan, &r.PANIP,
		&r.Status, &r.CatatanRevisi, &r.CreatedBy, &r.UpdatedBy, &r.CreatedAt, &r.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if r.Items == nil {
		r.Items = []entity.SppdRincianBiayaItem{}
	}
	return &r, nil
}

func (r *rincianBiayaRepository) loadItems(ctx context.Context, parentID int64) ([]entity.SppdRincianBiayaItem, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, rincian_biaya_id, urutan, uraian_biaya, qty::float8, COALESCE(satuan, ''),
		       tarif_satuan, jumlah, nilai_bukti_riil, COALESCE(keterangan, ''), is_pengeluaran_riil
		FROM sppd_rincian_biaya_item
		WHERE rincian_biaya_id = $1
		ORDER BY urutan ASC, id ASC
	`, parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]entity.SppdRincianBiayaItem, 0)
	for rows.Next() {
		var it entity.SppdRincianBiayaItem
		if err := rows.Scan(&it.ID, &it.RincianBiayaID, &it.Urutan, &it.UraianBiaya, &it.Qty,
			&it.Satuan, &it.TarifSatuan, &it.Jumlah, &it.NilaiBuktiRiil, &it.Keterangan, &it.IsPengeluaranRiil); err != nil {
			return nil, err
		}
		list = append(list, it)
	}
	return list, rows.Err()
}

func (r *rincianBiayaRepository) FindBySPPDID(ctx context.Context, sppdID int64) (*entity.SppdRincianBiaya, error) {
	item, err := scanRincian(r.db.QueryRow(ctx, rincianBiayaSelect+` WHERE sppd_id = $1`, sppdID))
	if err != nil {
		return nil, err
	}
	items, err := r.loadItems(ctx, item.ID)
	if err != nil {
		return nil, err
	}
	item.Items = items
	return item, nil
}

func (r *rincianBiayaRepository) FindByID(ctx context.Context, id int64) (*entity.SppdRincianBiaya, error) {
	item, err := scanRincian(r.db.QueryRow(ctx, rincianBiayaSelect+` WHERE id = $1`, id))
	if err != nil {
		return nil, err
	}
	items, err := r.loadItems(ctx, item.ID)
	if err != nil {
		return nil, err
	}
	item.Items = items
	return item, nil
}

func (r *rincianBiayaRepository) FindByIDs(ctx context.Context, ids []int64) ([]*entity.SppdRincianBiaya, error) {
	if len(ids) == 0 {
		return []*entity.SppdRincianBiaya{}, nil
	}
	rows, err := r.db.Query(ctx, rincianBiayaSelect+` WHERE id = ANY($1) ORDER BY id ASC`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]*entity.SppdRincianBiaya, 0)
	for rows.Next() {
		item, err := scanRincian(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, item := range list {
		items, err := r.loadItems(ctx, item.ID)
		if err != nil {
			return nil, err
		}
		item.Items = items
	}
	return list, nil
}

func (r *rincianBiayaRepository) Save(ctx context.Context, rb *entity.SppdRincianBiaya) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Hitung ulang jumlah item & total di server.
	rb.TotalBiaya = 0
	for i := range rb.Items {
		it := &rb.Items[i]
		it.Urutan = i + 1
		it.Jumlah = int64(math.Round(it.Qty * float64(it.TarifSatuan)))
		if it.Jumlah < 0 {
			it.Jumlah = 0
		}
		rb.TotalBiaya += it.Jumlah
	}
	rb.SisaKurangLebih = rb.TotalBiaya - rb.UangDibayarSemula

	var existingID int64
	err = tx.QueryRow(ctx, `SELECT id FROM sppd_rincian_biaya WHERE sppd_id = $1 FOR UPDATE`, rb.SPPDID).Scan(&existingID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if errors.Is(err, pgx.ErrNoRows) {
		if rb.Status == "" {
			rb.Status = "draft"
		}
		err = tx.QueryRow(ctx, `
			INSERT INTO sppd_rincian_biaya (
				sppd_id, tanggal_lampiran, total_biaya, uang_dibayar_semula, sisa_kurang_lebih,
				kota_tanda_terima, tanggal_tanda_terima,
				bendahara_pegawai_id, bendahara_nama, bendahara_nip,
				penerima_pegawai_id, penerima_nama, penerima_label_identitas,
				penerima_nomor_identitas, penerima_pangkat_golongan,
				pa_label, pa_nama, pa_pangkat_golongan, pa_nip,
				status, catatan_revisi, created_by, updated_by
			) VALUES (
				$1, $2, $3, $4, $5,
				$6, $7,
				$8, $9, $10,
				$11, $12, $13,
				$14, $15,
				$16, $17, $18, $19,
				$20, $21, $22, $22
			)
			RETURNING id, created_at, updated_at
		`, rb.SPPDID, rb.TanggalLampiran, rb.TotalBiaya, rb.UangDibayarSemula, rb.SisaKurangLebih,
			rb.KotaTandaTerima, rb.TanggalTandaTerima,
			rb.BendaharaPegawaiID, rb.BendaharaNama, rb.BendaharaNIP,
			rb.PenerimaPegawaiID, rb.PenerimaNama, rb.PenerimaLabelIdentitas,
			rb.PenerimaNomorIdentitas, rb.PenerimaPangkatGolongan,
			rb.PALabel, rb.PANama, rb.PAPangkatGolongan, rb.PANIP,
			rb.Status, rb.CatatanRevisi, rb.CreatedBy,
		).Scan(&rb.ID, &rb.CreatedAt, &rb.UpdatedAt)
		if err != nil {
			return err
		}
	} else {
		rb.ID = existingID
		_, err = tx.Exec(ctx, `
			UPDATE sppd_rincian_biaya SET
				tanggal_lampiran = $1, total_biaya = $2, uang_dibayar_semula = $3,
				sisa_kurang_lebih = $4, kota_tanda_terima = $5, tanggal_tanda_terima = $6,
				bendahara_pegawai_id = $7, bendahara_nama = $8, bendahara_nip = $9,
				penerima_pegawai_id = $10, penerima_nama = $11, penerima_label_identitas = $12,
				penerima_nomor_identitas = $13, penerima_pangkat_golongan = $14,
				pa_label = $15, pa_nama = $16, pa_pangkat_golongan = $17, pa_nip = $18,
				status = $19, catatan_revisi = $20, updated_by = $21, updated_at = NOW()
			WHERE id = $22
		`, rb.TanggalLampiran, rb.TotalBiaya, rb.UangDibayarSemula,
			rb.SisaKurangLebih, rb.KotaTandaTerima, rb.TanggalTandaTerima,
			rb.BendaharaPegawaiID, rb.BendaharaNama, rb.BendaharaNIP,
			rb.PenerimaPegawaiID, rb.PenerimaNama, rb.PenerimaLabelIdentitas,
			rb.PenerimaNomorIdentitas, rb.PenerimaPangkatGolongan,
			rb.PALabel, rb.PANama, rb.PAPangkatGolongan, rb.PANIP,
			rb.Status, rb.CatatanRevisi, rb.UpdatedBy, rb.ID)
		if err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT created_at, updated_at FROM sppd_rincian_biaya WHERE id = $1`, rb.ID).Scan(&rb.CreatedAt, &rb.UpdatedAt); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(ctx, `DELETE FROM sppd_rincian_biaya_item WHERE rincian_biaya_id = $1`, rb.ID); err != nil {
		return err
	}
	for i := range rb.Items {
		it := &rb.Items[i]
		err := tx.QueryRow(ctx, `
			INSERT INTO sppd_rincian_biaya_item (
				rincian_biaya_id, urutan, uraian_biaya, qty, satuan, tarif_satuan,
				jumlah, nilai_bukti_riil, keterangan, is_pengeluaran_riil
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
			RETURNING id
		`, rb.ID, it.Urutan, it.UraianBiaya, it.Qty, it.Satuan, it.TarifSatuan,
			it.Jumlah, it.NilaiBuktiRiil, it.Keterangan, it.IsPengeluaranRiil).Scan(&it.ID)
		if err != nil {
			return err
		}
		it.RincianBiayaID = rb.ID
	}
	return tx.Commit(ctx)
}

func (r *rincianBiayaRepository) UpdateStatus(ctx context.Context, id int64, status, catatanRevisi string, updatedBy int) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE sppd_rincian_biaya SET
			status = $1,
			catatan_revisi = CASE WHEN $2 = '' THEN catatan_revisi ELSE $2 END,
			updated_by = NULLIF($3, 0),
			updated_at = NOW()
		WHERE id = $4
	`, status, catatanRevisi, updatedBy, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

// ==========================================
// Bukti Perjalanan
// ==========================================

type BuktiPerjalananRepository interface {
	Create(ctx context.Context, b *entity.BuktiPerjalanan, sppdIDs []int64, rincianItemID *int64, saveFile func(id int64) (string, error)) error
	FindByID(ctx context.Context, id int64) (*entity.BuktiPerjalanan, error)
	FindBySPPDID(ctx context.Context, sppdID int64) ([]*entity.BuktiPerjalanan, error)
	Tautkan(ctx context.Context, buktiID int64, sppdIDs []int64, rincianItemID *int64) error
	SoftDelete(ctx context.Context, id int64) error
}

type buktiPerjalananRepository struct{ db *pgxpool.Pool }

func NewBuktiPerjalananRepository(db *pgxpool.Pool) BuktiPerjalananRepository {
	return &buktiPerjalananRepository{db: db}
}

const buktiSelect = `
	SELECT id, surat_tugas_id, keterangan_bukti, tanggal_bukti, nominal_bukti,
	       COALESCE(nomor_referensi, ''), nama_asli, storage_path, mime_type,
	       ukuran_bytes, uploaded_by, created_at, deleted_at
	FROM bukti_perjalanan
`

func (r *buktiPerjalananRepository) scan(row pgx.Row) (*entity.BuktiPerjalanan, error) {
	var b entity.BuktiPerjalanan
	err := row.Scan(&b.ID, &b.SuratTugasID, &b.KeteranganBukti, &b.TanggalBukti, &b.NominalBukti,
		&b.NomorReferensi, &b.NamaAsli, &b.StoragePath, &b.MimeType,
		&b.UkuranBytes, &b.UploadedBy, &b.CreatedAt, &b.DeletedAt)
	if err != nil {
		return nil, err
	}
	b.SPPDIDs = []int64{}
	b.RincianItemIDs = []int64{}
	return &b, nil
}

func (r *buktiPerjalananRepository) loadLinks(ctx context.Context, b *entity.BuktiPerjalanan) error {
	rows, err := r.db.Query(ctx, `
		SELECT sppd_id, rincian_biaya_item_id FROM bukti_perjalanan_sppd
		WHERE bukti_id = $1 ORDER BY sppd_id ASC
	`, b.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	b.SPPDIDs = []int64{}
	b.RincianItemIDs = []int64{}
	for rows.Next() {
		var sppdID int64
		var itemID *int64
		if err := rows.Scan(&sppdID, &itemID); err != nil {
			return err
		}
		b.SPPDIDs = append(b.SPPDIDs, sppdID)
		if itemID != nil {
			b.RincianItemIDs = append(b.RincianItemIDs, *itemID)
		}
	}
	return rows.Err()
}

func (r *buktiPerjalananRepository) Create(
	ctx context.Context,
	b *entity.BuktiPerjalanan,
	sppdIDs []int64,
	rincianItemID *int64,
	saveFile func(id int64) (string, error),
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	err = tx.QueryRow(ctx, `
		INSERT INTO bukti_perjalanan (
			surat_tugas_id, keterangan_bukti, tanggal_bukti, nominal_bukti,
			nomor_referensi, nama_asli, storage_path, mime_type, ukuran_bytes, uploaded_by
		) VALUES ($1,$2,$3,$4,$5,$6,'',$7,$8,$9)
		RETURNING id, created_at
	`, b.SuratTugasID, b.KeteranganBukti, b.TanggalBukti, b.NominalBukti,
		b.NomorReferensi, b.NamaAsli, b.MimeType, b.UkuranBytes, b.UploadedBy,
	).Scan(&b.ID, &b.CreatedAt)
	if err != nil {
		return err
	}
	relPath, err := saveFile(b.ID)
	if err != nil {
		return err
	}
	b.StoragePath = relPath
	if _, err := tx.Exec(ctx, `UPDATE bukti_perjalanan SET storage_path = $1 WHERE id = $2`, relPath, b.ID); err != nil {
		return err
	}
	seen := map[int64]bool{}
	for _, sppdID := range sppdIDs {
		if seen[sppdID] {
			continue
		}
		seen[sppdID] = true
		if _, err := tx.Exec(ctx, `
			INSERT INTO bukti_perjalanan_sppd (bukti_id, sppd_id, rincian_biaya_item_id)
			VALUES ($1,$2,$3)
			ON CONFLICT (bukti_id, sppd_id) DO UPDATE SET
				rincian_biaya_item_id = COALESCE(EXCLUDED.rincian_biaya_item_id, bukti_perjalanan_sppd.rincian_biaya_item_id)
		`, b.ID, sppdID, rincianItemID); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return r.loadLinks(ctx, b)
}

func (r *buktiPerjalananRepository) FindByID(ctx context.Context, id int64) (*entity.BuktiPerjalanan, error) {
	b, err := r.scan(r.db.QueryRow(ctx, buktiSelect+` WHERE id = $1 AND deleted_at IS NULL`, id))
	if err != nil {
		return nil, err
	}
	if err := r.loadLinks(ctx, b); err != nil {
		return nil, err
	}
	return b, nil
}

func (r *buktiPerjalananRepository) FindBySPPDID(ctx context.Context, sppdID int64) ([]*entity.BuktiPerjalanan, error) {
	rows, err := r.db.Query(ctx, `
		SELECT b.id, b.surat_tugas_id, b.keterangan_bukti, b.tanggal_bukti, b.nominal_bukti,
		       COALESCE(b.nomor_referensi, ''), b.nama_asli, b.storage_path, b.mime_type,
		       b.ukuran_bytes, b.uploaded_by, b.created_at, b.deleted_at
		FROM bukti_perjalanan b
		JOIN bukti_perjalanan_sppd p ON p.bukti_id = b.id
		WHERE p.sppd_id = $1 AND b.deleted_at IS NULL
		ORDER BY b.created_at DESC, b.id DESC
	`, sppdID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]*entity.BuktiPerjalanan, 0)
	for rows.Next() {
		b, err := r.scan(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, b := range list {
		if err := r.loadLinks(ctx, b); err != nil {
			return nil, err
		}
	}
	return list, nil
}

func (r *buktiPerjalananRepository) Tautkan(ctx context.Context, buktiID int64, sppdIDs []int64, rincianItemID *int64) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for _, sppdID := range sppdIDs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO bukti_perjalanan_sppd (bukti_id, sppd_id, rincian_biaya_item_id)
			VALUES ($1,$2,$3)
			ON CONFLICT (bukti_id, sppd_id) DO UPDATE SET
				rincian_biaya_item_id = COALESCE(EXCLUDED.rincian_biaya_item_id, bukti_perjalanan_sppd.rincian_biaya_item_id)
		`, buktiID, sppdID, rincianItemID); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *buktiPerjalananRepository) SoftDelete(ctx context.Context, id int64) error {
	tag, err := r.db.Exec(ctx, `UPDATE bukti_perjalanan SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

// ==========================================
// Kwitansi
// ==========================================

type KwitansiFilter struct {
	Tahun  *int
	Status string
	Search string
	Limit  int
	Offset int
}

type KwitansiRepository interface {
	Create(ctx context.Context, k *entity.Kwitansi, rincianIDs []int64) error
	Update(ctx context.Context, k *entity.Kwitansi) error
	SetRincian(ctx context.Context, kwitansiID int64, rincianIDs []int64) error
	FindByID(ctx context.Context, id int64) (*entity.Kwitansi, error)
	FindAll(ctx context.Context, filter KwitansiFilter) ([]*entity.Kwitansi, int, error)
	UpdateStatus(ctx context.Context, id int64, status string, updatedBy int) error
	Lunaskan(ctx context.Context, id int64, noBKU string, tanggalBKU, tanggalLunas time.Time, updatedBy int) error
	Cancel(ctx context.Context, id int64, alasan string, updatedBy int) error
}

type kwitansiRepository struct{ db *pgxpool.Pool }

func NewKwitansiRepository(db *pgxpool.Pool) KwitansiRepository {
	return &kwitansiRepository{db: db}
}

const kwitansiSelect = `
	SELECT id, tahun_anggaran, COALESCE(kode_rekening, ''), COALESCE(kode_sub_kegiatan, ''),
	       COALESCE(nama_sub_kegiatan, ''), COALESCE(no_bku, ''), tanggal_bku,
	       COALESCE(sudah_terima_dari, ''), COALESCE(keperluan, ''),
	       jumlah_uang, ppn, sisa, pph, jumlah_dibayarkan,
	       COALESCE(kota_kwitansi, ''), tanggal_kwitansi, tanggal_lunas,
	       bendahara_pegawai_id, COALESCE(bendahara_nama, ''), COALESCE(bendahara_nip, ''),
	       penerima_pegawai_id, COALESCE(penerima_nama, ''), COALESCE(penerima_label_identitas, 'NIP'),
	       COALESCE(penerima_nomor_identitas, ''), penerima_pangkat_golongan,
	       COALESCE(pa_label, ''), COALESCE(pa_nama, ''), pa_pangkat_golongan, COALESCE(pa_nip, ''),
	       pptk_pegawai_id, COALESCE(pptk_nama, ''), COALESCE(pptk_nip, ''),
	       tampilkan_kotak_paraf_ppk, status, COALESCE(alasan_batal, ''),
	       created_by, updated_by, created_at, updated_at, deleted_at
	FROM kwitansi
`

func scanKwitansi(row pgx.Row) (*entity.Kwitansi, error) {
	var k entity.Kwitansi
	err := row.Scan(
		&k.ID, &k.TahunAnggaran, &k.KodeRekening, &k.KodeSubKegiatan,
		&k.NamaSubKegiatan, &k.NoBKU, &k.TanggalBKU,
		&k.SudahTerimaDari, &k.Keperluan,
		&k.JumlahUang, &k.PPN, &k.Sisa, &k.PPh, &k.JumlahDibayarkan,
		&k.KotaKwitansi, &k.TanggalKwitansi, &k.TanggalLunas,
		&k.BendaharaPegawaiID, &k.BendaharaNama, &k.BendaharaNIP,
		&k.PenerimaPegawaiID, &k.PenerimaNama, &k.PenerimaLabelIdentitas,
		&k.PenerimaNomorIdentitas, &k.PenerimaPangkatGolongan,
		&k.PALabel, &k.PANama, &k.PAPangkatGolongan, &k.PANIP,
		&k.PPTKPegawaiID, &k.PPTKNama, &k.PPTKNIP,
		&k.TampilkanKotakParafPPK, &k.Status, &k.AlasanBatal,
		&k.CreatedBy, &k.UpdatedBy, &k.CreatedAt, &k.UpdatedAt, &k.DeletedAt,
	)
	if err != nil {
		return nil, err
	}
	k.RincianBiayaIDs = []int64{}
	return &k, nil
}

func (r *kwitansiRepository) loadRincianIDs(ctx context.Context, k *entity.Kwitansi) error {
	rows, err := r.db.Query(ctx, `SELECT id FROM sppd_rincian_biaya WHERE kwitansi_id = $1 ORDER BY id ASC`, k.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	k.RincianBiayaIDs = []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return err
		}
		k.RincianBiayaIDs = append(k.RincianBiayaIDs, id)
	}
	return rows.Err()
}

func insertKwitansiTx(ctx context.Context, tx pgx.Tx, k *entity.Kwitansi) error {
	return tx.QueryRow(ctx, `
		INSERT INTO kwitansi (
			tahun_anggaran, kode_rekening, kode_sub_kegiatan, nama_sub_kegiatan,
			no_bku, tanggal_bku, sudah_terima_dari, keperluan,
			jumlah_uang, ppn, sisa, pph, jumlah_dibayarkan,
			kota_kwitansi, tanggal_kwitansi, tanggal_lunas,
			bendahara_pegawai_id, bendahara_nama, bendahara_nip,
			penerima_pegawai_id, penerima_nama, penerima_label_identitas,
			penerima_nomor_identitas, penerima_pangkat_golongan,
			pa_label, pa_nama, pa_pangkat_golongan, pa_nip,
			pptk_pegawai_id, pptk_nama, pptk_nip, tampilkan_kotak_paraf_ppk,
			status, alasan_batal, created_by, updated_by
		) VALUES (
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,
			$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,$29,$30,$31,$32,
			$33,$34,$35,$35
		)
		RETURNING id, created_at, updated_at
	`, k.TahunAnggaran, k.KodeRekening, k.KodeSubKegiatan, k.NamaSubKegiatan,
		k.NoBKU, k.TanggalBKU, k.SudahTerimaDari, k.Keperluan,
		k.JumlahUang, k.PPN, k.Sisa, k.PPh, k.JumlahDibayarkan,
		k.KotaKwitansi, k.TanggalKwitansi, k.TanggalLunas,
		k.BendaharaPegawaiID, k.BendaharaNama, k.BendaharaNIP,
		k.PenerimaPegawaiID, k.PenerimaNama, k.PenerimaLabelIdentitas,
		k.PenerimaNomorIdentitas, k.PenerimaPangkatGolongan,
		k.PALabel, k.PANama, k.PAPangkatGolongan, k.PANIP,
		k.PPTKPegawaiID, k.PPTKNama, k.PPTKNIP, k.TampilkanKotakParafPPK,
		k.Status, k.AlasanBatal, k.CreatedBy,
	).Scan(&k.ID, &k.CreatedAt, &k.UpdatedAt)
}

func linkRincianToKwitansiTx(ctx context.Context, tx pgx.Tx, kwitansiID int64, rincianIDs []int64) error {
	if len(rincianIDs) == 0 {
		return nil
	}
	tag, err := tx.Exec(ctx, `
		UPDATE sppd_rincian_biaya SET kwitansi_id = $1
		WHERE id = ANY($2) AND (kwitansi_id IS NULL OR kwitansi_id = $1)
	`, kwitansiID, rincianIDs)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != int64(len(uniqueInt64(rincianIDs))) {
		return ErrKwitansiRincianTerpakai
	}
	return nil
}

func uniqueInt64(ids []int64) []int64 {
	seen := map[int64]bool{}
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func (r *kwitansiRepository) Create(ctx context.Context, k *entity.Kwitansi, rincianIDs []int64) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := insertKwitansiTx(ctx, tx, k); err != nil {
		return err
	}
	if err := linkRincianToKwitansiTx(ctx, tx, k.ID, rincianIDs); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return r.loadRincianIDs(ctx, k)
}

func (r *kwitansiRepository) Update(ctx context.Context, k *entity.Kwitansi) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE kwitansi SET
			tahun_anggaran = $1, kode_rekening = $2, kode_sub_kegiatan = $3,
			nama_sub_kegiatan = $4, no_bku = $5, tanggal_bku = $6,
			sudah_terima_dari = $7, keperluan = $8,
			jumlah_uang = $9, ppn = $10, sisa = $11, pph = $12, jumlah_dibayarkan = $13,
			kota_kwitansi = $14, tanggal_kwitansi = $15, tanggal_lunas = $16,
			bendahara_pegawai_id = $17, bendahara_nama = $18, bendahara_nip = $19,
			penerima_pegawai_id = $20, penerima_nama = $21, penerima_label_identitas = $22,
			penerima_nomor_identitas = $23, penerima_pangkat_golongan = $24,
			pa_label = $25, pa_nama = $26, pa_pangkat_golongan = $27, pa_nip = $28,
			pptk_pegawai_id = $29, pptk_nama = $30, pptk_nip = $31,
			tampilkan_kotak_paraf_ppk = $32, updated_by = $33, updated_at = NOW()
		WHERE id = $34 AND deleted_at IS NULL
	`, k.TahunAnggaran, k.KodeRekening, k.KodeSubKegiatan, k.NamaSubKegiatan,
		k.NoBKU, k.TanggalBKU, k.SudahTerimaDari, k.Keperluan,
		k.JumlahUang, k.PPN, k.Sisa, k.PPh, k.JumlahDibayarkan,
		k.KotaKwitansi, k.TanggalKwitansi, k.TanggalLunas,
		k.BendaharaPegawaiID, k.BendaharaNama, k.BendaharaNIP,
		k.PenerimaPegawaiID, k.PenerimaNama, k.PenerimaLabelIdentitas,
		k.PenerimaNomorIdentitas, k.PenerimaPangkatGolongan,
		k.PALabel, k.PANama, k.PAPangkatGolongan, k.PANIP,
		k.PPTKPegawaiID, k.PPTKNama, k.PPTKNIP, k.TampilkanKotakParafPPK,
		k.UpdatedBy, k.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *kwitansiRepository) SetRincian(ctx context.Context, kwitansiID int64, rincianIDs []int64) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `UPDATE sppd_rincian_biaya SET kwitansi_id = NULL WHERE kwitansi_id = $1`, kwitansiID); err != nil {
		return err
	}
	if err := linkRincianToKwitansiTx(ctx, tx, kwitansiID, rincianIDs); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *kwitansiRepository) FindByID(ctx context.Context, id int64) (*entity.Kwitansi, error) {
	k, err := scanKwitansi(r.db.QueryRow(ctx, kwitansiSelect+` WHERE id = $1 AND deleted_at IS NULL`, id))
	if err != nil {
		return nil, err
	}
	if err := r.loadRincianIDs(ctx, k); err != nil {
		return nil, err
	}
	return k, nil
}

func (r *kwitansiRepository) FindAll(ctx context.Context, filter KwitansiFilter) ([]*entity.Kwitansi, int, error) {
	where := []string{"deleted_at IS NULL"}
	args := make([]any, 0, 8)
	add := func(cond string, val any) {
		args = append(args, val)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if filter.Tahun != nil {
		add("tahun_anggaran = $%d", *filter.Tahun)
	}
	if st := strings.TrimSpace(filter.Status); st != "" {
		add("status = $%d", st)
	}
	if q := strings.TrimSpace(filter.Search); q != "" {
		args = append(args, "%"+escapeLike(q)+"%")
		idx := len(args)
		where = append(where, fmt.Sprintf(`(
			no_bku ILIKE $%d ESCAPE '\' OR keperluan ILIKE $%d ESCAPE '\'
			OR sudah_terima_dari ILIKE $%d ESCAPE '\' OR kode_rekening ILIKE $%d ESCAPE '\'
			OR kode_sub_kegiatan ILIKE $%d ESCAPE '\' OR nama_sub_kegiatan ILIKE $%d ESCAPE '\'
			OR penerima_nama ILIKE $%d ESCAPE '\' OR pa_nama ILIKE $%d ESCAPE '\'
			OR bendahara_nama ILIKE $%d ESCAPE '\' OR pptk_nama ILIKE $%d ESCAPE '\'
		)`, idx, idx, idx, idx, idx, idx, idx, idx, idx, idx))
	}
	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM kwitansi WHERE `+whereSQL, args...).Scan(&total); err != nil {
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
	rows, err := r.db.Query(ctx, kwitansiSelect+` WHERE `+whereSQL+
		fmt.Sprintf(` ORDER BY id DESC LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]*entity.Kwitansi, 0)
	for rows.Next() {
		k, err := scanKwitansi(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, k)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	for _, k := range list {
		if err := r.loadRincianIDs(ctx, k); err != nil {
			return nil, 0, err
		}
	}
	return list, total, nil
}

func (r *kwitansiRepository) UpdateStatus(ctx context.Context, id int64, status string, updatedBy int) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE kwitansi SET status = $1, updated_by = NULLIF($2,0), updated_at = NOW()
		WHERE id = $3 AND deleted_at IS NULL
	`, status, updatedBy, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *kwitansiRepository) Lunaskan(ctx context.Context, id int64, noBKU string, tanggalBKU, tanggalLunas time.Time, updatedBy int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `
		UPDATE kwitansi SET
			status = 'lunas', no_bku = $1, tanggal_bku = $2, tanggal_lunas = $3,
			updated_by = NULLIF($4,0), updated_at = NOW()
		WHERE id = $5 AND deleted_at IS NULL
	`, noBKU, tanggalBKU, tanggalLunas, updatedBy, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	if _, err := tx.Exec(ctx, `
		UPDATE sppd_rincian_biaya SET status = 'lunas', updated_by = NULLIF($2,0), updated_at = NOW()
		WHERE kwitansi_id = $1
	`, id, updatedBy); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *kwitansiRepository) Cancel(ctx context.Context, id int64, alasan string, updatedBy int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `
		UPDATE kwitansi SET status = 'batal', alasan_batal = $1,
			updated_by = NULLIF($2,0), updated_at = NOW()
		WHERE id = $3 AND deleted_at IS NULL
	`, alasan, updatedBy, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	if _, err := tx.Exec(ctx, `
		UPDATE sppd_rincian_biaya SET
			kwitansi_id = NULL,
			status = CASE WHEN status = 'lunas' THEN 'disetujui' ELSE status END,
			updated_by = COALESCE(NULLIF($2,0), updated_by),
			updated_at = NOW()
		WHERE kwitansi_id = $1
	`, id, updatedBy); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ==========================================
// Laporan PD
// ==========================================

type LaporanPDRepository interface {
	FindBySuratTugasID(ctx context.Context, sptID int64) (*entity.LaporanPD, error)
	Save(ctx context.Context, l *entity.LaporanPD) error
	AddFoto(ctx context.Context, f *entity.LaporanPDFoto) error
	DeleteFoto(ctx context.Context, laporanID, fotoID int64) (*entity.LaporanPDFoto, error)
}

type laporanPDRepository struct{ db *pgxpool.Pool }

func NewLaporanPDRepository(db *pgxpool.Pool) LaporanPDRepository {
	return &laporanPDRepository{db: db}
}

const laporanSelect = `
	SELECT id, surat_tugas_id, dasar_items, tanggal_tempat, keperluan,
	       hasil_laporan, tindak_lanjut, penandatangan_peserta,
	       created_by, updated_by, created_at, updated_at
	FROM laporan_pd
`

func scanLaporan(row pgx.Row) (*entity.LaporanPD, error) {
	var (
		l          entity.LaporanPD
		dasarRaw   []byte
		pesertaRaw []byte
	)
	err := row.Scan(&l.ID, &l.SuratTugasID, &dasarRaw, &l.TanggalTempat, &l.Keperluan,
		&l.HasilLaporan, &l.TindakLanjut, &pesertaRaw,
		&l.CreatedBy, &l.UpdatedBy, &l.CreatedAt, &l.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if len(dasarRaw) > 0 {
		_ = json.Unmarshal(dasarRaw, &l.DasarItems)
	}
	if l.DasarItems == nil {
		l.DasarItems = []string{}
	}
	if len(pesertaRaw) > 0 {
		_ = json.Unmarshal(pesertaRaw, &l.PenandatanganPeserta)
	}
	if l.PenandatanganPeserta == nil {
		l.PenandatanganPeserta = []entity.LaporanPenandatangan{}
	}
	l.Foto = []entity.LaporanPDFoto{}
	return &l, nil
}

func (r *laporanPDRepository) loadFoto(ctx context.Context, l *entity.LaporanPD) error {
	rows, err := r.db.Query(ctx, `
		SELECT id, laporan_pd_id, urutan, COALESCE(keterangan_foto, ''), storage_path,
		       mime_type, ukuran_bytes, created_at
		FROM laporan_pd_foto WHERE laporan_pd_id = $1 AND deleted_at IS NULL ORDER BY urutan ASC, id ASC
	`, l.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	l.Foto = []entity.LaporanPDFoto{}
	for rows.Next() {
		var f entity.LaporanPDFoto
		if err := rows.Scan(&f.ID, &f.LaporanPDID, &f.Urutan, &f.KeteranganFoto,
			&f.StoragePath, &f.MimeType, &f.UkuranBytes, &f.CreatedAt); err != nil {
			return err
		}
		l.Foto = append(l.Foto, f)
	}
	return rows.Err()
}

func (r *laporanPDRepository) FindBySuratTugasID(ctx context.Context, sptID int64) (*entity.LaporanPD, error) {
	l, err := scanLaporan(r.db.QueryRow(ctx, laporanSelect+` WHERE surat_tugas_id = $1`, sptID))
	if err != nil {
		return nil, err
	}
	if err := r.loadFoto(ctx, l); err != nil {
		return nil, err
	}
	return l, nil
}

func (r *laporanPDRepository) Save(ctx context.Context, l *entity.LaporanPD) error {
	dasarRaw, err := json.Marshal(l.DasarItems)
	if err != nil {
		return err
	}
	pesertaRaw, err := json.Marshal(l.PenandatanganPeserta)
	if err != nil {
		return err
	}
	var existingID int64
	err = r.db.QueryRow(ctx, `SELECT id FROM laporan_pd WHERE surat_tugas_id = $1`, l.SuratTugasID).Scan(&existingID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if errors.Is(err, pgx.ErrNoRows) {
		err = r.db.QueryRow(ctx, `
			INSERT INTO laporan_pd (
				surat_tugas_id, dasar_items, tanggal_tempat, keperluan,
				hasil_laporan, tindak_lanjut, penandatangan_peserta, created_by, updated_by
			) VALUES ($1,$2::jsonb,$3,$4,$5,$6,$7::jsonb,$8,$8)
			RETURNING id, created_at, updated_at
		`, l.SuratTugasID, string(dasarRaw), l.TanggalTempat, l.Keperluan,
			l.HasilLaporan, l.TindakLanjut, string(pesertaRaw), l.CreatedBy,
		).Scan(&l.ID, &l.CreatedAt, &l.UpdatedAt)
		if err != nil {
			return err
		}
	} else {
		l.ID = existingID
		_, err = r.db.Exec(ctx, `
			UPDATE laporan_pd SET
				dasar_items = $1::jsonb, tanggal_tempat = $2, keperluan = $3,
				hasil_laporan = $4, tindak_lanjut = $5, penandatangan_peserta = $6::jsonb,
				updated_by = $7, updated_at = NOW()
			WHERE id = $8
		`, string(dasarRaw), l.TanggalTempat, l.Keperluan, l.HasilLaporan, l.TindakLanjut,
			string(pesertaRaw), l.UpdatedBy, l.ID)
		if err != nil {
			return err
		}
		if err := r.db.QueryRow(ctx, `SELECT created_at, updated_at FROM laporan_pd WHERE id = $1`, l.ID).Scan(&l.CreatedAt, &l.UpdatedAt); err != nil {
			return err
		}
	}
	return nil
}

func (r *laporanPDRepository) AddFoto(ctx context.Context, f *entity.LaporanPDFoto) error {
	if f.Urutan <= 0 {
		var maxUrut int
		_ = r.db.QueryRow(ctx, `SELECT COALESCE(MAX(urutan), 0) FROM laporan_pd_foto WHERE laporan_pd_id = $1 AND deleted_at IS NULL`, f.LaporanPDID).Scan(&maxUrut)
		f.Urutan = maxUrut + 1
	}
	err := r.db.QueryRow(ctx, `
		INSERT INTO laporan_pd_foto (
			laporan_pd_id, urutan, keterangan_foto, storage_path, mime_type, ukuran_bytes
		) VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, created_at
	`, f.LaporanPDID, f.Urutan, f.KeteranganFoto, f.StoragePath, f.MimeType, f.UkuranBytes).Scan(&f.ID, &f.CreatedAt)
	return err
}

func (r *laporanPDRepository) DeleteFoto(ctx context.Context, laporanID, fotoID int64) (*entity.LaporanPDFoto, error) {
	var f entity.LaporanPDFoto
	err := r.db.QueryRow(ctx, `
		UPDATE laporan_pd_foto SET deleted_at = NOW()
		WHERE id = $1 AND laporan_pd_id = $2 AND deleted_at IS NULL
		RETURNING id, laporan_pd_id, urutan, COALESCE(keterangan_foto, ''), storage_path, mime_type, ukuran_bytes, created_at
	`, fotoID, laporanID).Scan(&f.ID, &f.LaporanPDID, &f.Urutan, &f.KeteranganFoto,
		&f.StoragePath, &f.MimeType, &f.UkuranBytes, &f.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

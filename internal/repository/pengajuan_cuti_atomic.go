package repository

import (
	"context"
	"errors"

	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
)

var ErrKuotaTidakCukup = errors.New("kuota cuti tidak cukup")

// QuotaChange merepresentasikan perubahan pemakaian kuota di dalam transaksi
// yang sama dengan perubahan pengajuan cuti.
type QuotaChange struct {
	PegawaiID   int
	JenisCutiID int
	Tahun       int
	Delta       int // positif = menambah terpakai, negatif = mengembalikan kuota
}

type pengajuanCutiAtomicRepository interface {
	CreateAtomic(ctx context.Context, pengajuan *entity.PengajuanCuti, liburList []*entity.PengajuanCutiLibur, quota *QuotaChange) error
	UpdateAtomic(ctx context.Context, pengajuan *entity.PengajuanCuti, liburList []*entity.PengajuanCutiLibur, quotaChanges []QuotaChange) error
	SoftDeleteAtomic(ctx context.Context, id, deletedBy int, quota *QuotaChange) error
}

func applyQuotaChange(ctx context.Context, tx pgx.Tx, c QuotaChange) error {
	if c.Delta == 0 {
		return nil
	}
	if c.Delta > 0 {
		tag, err := tx.Exec(ctx, `
			UPDATE kuota_cuti SET
				terpakai = terpakai + $1,
				updated_at = NOW()
			WHERE pegawai_id = $2
			  AND jenis_cuti_id = $3
			  AND tahun = $4
			  AND (kuota_awal + carry_over_n1 + carry_over_n2 - terpakai) >= $1
		`, c.Delta, c.PegawaiID, c.JenisCutiID, c.Tahun)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrKuotaTidakCukup
		}
		return nil
	}
	_, err := tx.Exec(ctx, `
		UPDATE kuota_cuti SET
			terpakai = GREATEST(terpakai - $1, 0),
			updated_at = NOW()
		WHERE pegawai_id = $2
		  AND jenis_cuti_id = $3
		  AND tahun = $4
	`, -c.Delta, c.PegawaiID, c.JenisCutiID, c.Tahun)
	return err
}

func (r *pengajuanCutiRepository) CreateAtomic(ctx context.Context, p *entity.PengajuanCuti, liburList []*entity.PengajuanCutiLibur, quota *QuotaChange) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	plan, err := prepareNomorSuratCutiBaruTx(ctx, tx, p)
	if err != nil {
		return err
	}

	var createdBy any
	if p.CreatedBy != nil {
		createdBy = *p.CreatedBy
	}
	tahunSurat := p.TahunSurat
	err = tx.QueryRow(ctx, `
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
	`, p.PegawaiID, p.JenisCutiID, p.Alasan, p.TanggalMulai, p.TanggalSelesai,
		p.JumlahHariKerja, marshalDataTambahan(p.DataTambahan), p.FormSchemaVersion, p.DurasiNilai, p.SatuanDurasi,
		p.AlamatSelamaCuti, p.TeleponSelamaCuti,
		p.KodeKlasifikasiSurat, p.NomorSuratKeluar, p.NamaInstansi, tahunSurat,
		p.TanggalSurat, p.SisaN2, p.SisaN1, p.SisaN,
		p.CarryN2, p.CarryN1, p.SisaNRumus, p.Status, createdBy,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return err
	}
	for _, l := range liburList {
		if _, err := tx.Exec(ctx, `INSERT INTO pengajuan_cuti_libur (pengajuan_cuti_id, tanggal, keterangan) VALUES ($1,$2,NULLIF($3,''))`, p.ID, l.Tanggal, l.Keterangan); err != nil {
			return err
		}
	}
	if quota != nil {
		if err := applyQuotaChange(ctx, tx, *quota); err != nil {
			return err
		}
	}
	if err := insertNomorSuratCutiTx(ctx, tx, p, plan); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *pengajuanCutiRepository) UpdateAtomic(ctx context.Context, p *entity.PengajuanCuti, liburList []*entity.PengajuanCutiLibur, quotaChanges []QuotaChange) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tahunSurat := normalizeTahunSurat(p)
	p.TahunSurat = tahunSurat
	if err := syncNomorSuratCutiUpdateTx(ctx, tx, p); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `
		UPDATE pengajuan_cuti SET
			jenis_cuti_id=$1, alasan=$2, tanggal_mulai=$3, tanggal_selesai=$4,
			jumlah_hari_kerja=$5, data_tambahan=$6::jsonb, form_schema_version=$7,
			durasi_nilai=$8, satuan_durasi=$9, alamat_selama_cuti=$10, telepon_selama_cuti=$11,
			kode_klasifikasi_surat=$12, nomor_surat_keluar=$13, nama_instansi=$14, tahun_surat=$15,
			tanggal_surat=$16, sisa_n2=$17, sisa_n1=$18,
			sisa_n=$19, carry_n2=$20, carry_n1=$21, sisa_n_rumus=$22,
			status=$23, nomor_surat_id=$24,
			updated_at=NOW()
		WHERE id=$25 AND deleted_at IS NULL
	`, p.JenisCutiID, p.Alasan, p.TanggalMulai, p.TanggalSelesai,
		p.JumlahHariKerja, marshalDataTambahan(p.DataTambahan), p.FormSchemaVersion,
		p.DurasiNilai, p.SatuanDurasi, p.AlamatSelamaCuti, p.TeleponSelamaCuti,
		p.KodeKlasifikasiSurat, p.NomorSuratKeluar, p.NamaInstansi, tahunSurat,
		p.TanggalSurat, p.SisaN2, p.SisaN1, p.SisaN,
		p.CarryN2, p.CarryN1, p.SisaNRumus, p.Status, p.NomorSuratID, p.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	if _, err := tx.Exec(ctx, `DELETE FROM pengajuan_cuti_libur WHERE pengajuan_cuti_id = $1`, p.ID); err != nil {
		return err
	}
	for _, l := range liburList {
		if _, err := tx.Exec(ctx, `INSERT INTO pengajuan_cuti_libur (pengajuan_cuti_id, tanggal, keterangan) VALUES ($1,$2,NULLIF($3,''))`, p.ID, l.Tanggal, l.Keterangan); err != nil {
			return err
		}
	}
	for _, c := range quotaChanges {
		if err := applyQuotaChange(ctx, tx, c); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *pengajuanCutiRepository) SoftDeleteAtomic(ctx context.Context, id, deletedBy int, quota *QuotaChange) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var nsID *int64
	err = tx.QueryRow(ctx, `
		UPDATE pengajuan_cuti SET deleted_at=NOW(), deleted_by=$1, updated_at=NOW()
		WHERE id=$2 AND deleted_at IS NULL
		RETURNING nomor_surat_id
	`, deletedBy, id).Scan(&nsID)
	if err != nil {
		return err
	}
	if quota != nil {
		if err := applyQuotaChange(ctx, tx, *quota); err != nil {
			return err
		}
	}
	if err := cancelNomorSuratCutiTx(ctx, tx, id, nsID, deletedBy); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

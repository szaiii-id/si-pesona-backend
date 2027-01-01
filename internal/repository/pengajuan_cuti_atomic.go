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
	// Draft cuti tidak memotong kuota dan tidak mengalokasikan nomor.
	return r.Create(ctx, p, liburList)
}

func (r *pengajuanCutiRepository) UpdateAtomic(ctx context.Context, p *entity.PengajuanCuti, liburList []*entity.PengajuanCutiLibur, quotaChanges []QuotaChange) error {
	return r.Update(ctx, p, liburList)
}

func (r *pengajuanCutiRepository) SoftDeleteAtomic(ctx context.Context, id, deletedBy int, quota *QuotaChange) error {
	return r.SoftDelete(ctx, id, deletedBy)
}

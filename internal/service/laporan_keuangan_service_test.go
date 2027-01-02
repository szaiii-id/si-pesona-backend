package service

import (
	"context"
	"testing"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/entity"

	"github.com/stretchr/testify/require"
)

type fakeLaporanKeuanganRepo struct {
	rows           []*entity.RekapRincianBiayaRow
	bukuRows       []*entity.BukuPengeluaranSPDRow
	tahun          int
	includeBatal   bool
	includePending bool
	called         bool
	bukuCalled     bool
}

func (f *fakeLaporanKeuanganRepo) FindRekapRincianBiaya(_ context.Context, tahun int, includeBatal, includePending bool) ([]*entity.RekapRincianBiayaRow, error) {
	f.called = true
	f.tahun, f.includeBatal, f.includePending = tahun, includeBatal, includePending
	return f.rows, nil
}

func (f *fakeLaporanKeuanganRepo) FindBukuPengeluaranSPD(_ context.Context, tahun int, includeBatal bool) ([]*entity.BukuPengeluaranSPDRow, error) {
	f.bukuCalled = true
	f.tahun, f.includeBatal = tahun, includeBatal
	return f.bukuRows, nil
}

func TestLaporanKeuanganService_ExportRekapRBACDanDefaultTahun(t *testing.T) {
	repo := &fakeLaporanKeuanganRepo{}
	svc := NewLaporanKeuanganService(repo)
	ctx := context.Background()

	_, _, err := svc.ExportRekapRincianBiaya(ctx, 2026, true, false, SppdActor{UserID: 2, Role: "pegawai"})
	require.ErrorIs(t, err, apperror.ErrForbidden)
	require.False(t, repo.called)

	f, filename, err := svc.ExportRekapRincianBiaya(ctx, 2026, true, false, SppdActor{UserID: 3, Role: "pimpinan"})
	require.NoError(t, err)
	require.NotNil(t, f)
	require.Equal(t, "Rekap_Rincian_Biaya_2026.xlsx", filename)
	require.True(t, repo.called)
	require.Equal(t, 2026, repo.tahun)
	require.True(t, repo.includeBatal)
	require.False(t, repo.includePending)
	_ = f.Close()
}

func TestLaporanKeuanganService_ExportBukuPengeluaranSPD(t *testing.T) {
	repo := &fakeLaporanKeuanganRepo{}
	svc := NewLaporanKeuanganService(repo)
	ctx := context.Background()

	_, _, err := svc.ExportBukuPengeluaranSPD(ctx, 2027, false, SppdActor{UserID: 2, Role: "pegawai"})
	require.ErrorIs(t, err, apperror.ErrForbidden)
	require.False(t, repo.bukuCalled)

	f, filename, err := svc.ExportBukuPengeluaranSPD(ctx, 2027, false, SppdActor{UserID: 3, Role: "admin"})
	require.NoError(t, err)
	require.NotNil(t, f)
	require.Equal(t, "Buku_Pengeluaran_SPD_2027.xlsx", filename)
	require.True(t, repo.bukuCalled)
	require.Equal(t, 2027, repo.tahun)
	require.False(t, repo.includeBatal)
	_ = f.Close()
}

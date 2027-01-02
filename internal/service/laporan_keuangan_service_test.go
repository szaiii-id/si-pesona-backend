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
	tahun          int
	includeBatal   bool
	includePending bool
	called         bool
}

func (f *fakeLaporanKeuanganRepo) FindRekapRincianBiaya(_ context.Context, tahun int, includeBatal, includePending bool) ([]*entity.RekapRincianBiayaRow, error) {
	f.called = true
	f.tahun, f.includeBatal, f.includePending = tahun, includeBatal, includePending
	return f.rows, nil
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

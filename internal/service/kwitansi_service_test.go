package service

import (
	"context"
	"testing"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"

	"github.com/stretchr/testify/require"
)

type fakeKwitansiBatalRepo struct {
	item         *entity.Kwitansi
	cancelCalled bool
}

func (f *fakeKwitansiBatalRepo) Create(context.Context, *entity.Kwitansi, []int64) error { return nil }
func (f *fakeKwitansiBatalRepo) Update(context.Context, *entity.Kwitansi) error          { return nil }
func (f *fakeKwitansiBatalRepo) SetRincian(context.Context, int64, []int64) error        { return nil }
func (f *fakeKwitansiBatalRepo) FindByID(context.Context, int64) (*entity.Kwitansi, error) {
	cp := *f.item
	return &cp, nil
}
func (f *fakeKwitansiBatalRepo) FindAll(context.Context, repository.KwitansiFilter) ([]*entity.Kwitansi, int, error) {
	return nil, 0, nil
}
func (f *fakeKwitansiBatalRepo) UpdateStatus(context.Context, int64, string, int) error { return nil }
func (f *fakeKwitansiBatalRepo) Lunaskan(context.Context, int64, string, time.Time, time.Time, int) error {
	return nil
}
func (f *fakeKwitansiBatalRepo) Cancel(context.Context, int64, string, int) error {
	f.cancelCalled = true
	f.item.Status = "batal"
	return nil
}

func TestKwitansiService_BatalMenolakStatusLunas(t *testing.T) {
	repo := &fakeKwitansiBatalRepo{item: &entity.Kwitansi{ID: 1, Status: "lunas"}}
	svc := NewKwitansiService(repo, nil, nil, nil)
	res, err := svc.Batal(context.Background(), 1, &dto.BatalKwitansiRequest{AlasanBatal: "Salah"}, SppdActor{UserID: 1, Role: "admin"})
	require.Nil(t, res)
	require.Error(t, err)
	require.Contains(t, err.Error(), "lunas")
	require.ErrorIs(t, err, apperror.ErrDuplicateData)
	require.False(t, repo.cancelCalled)
}

func TestKwitansiService_BatalNonLunasDiteruskan(t *testing.T) {
	repo := &fakeKwitansiBatalRepo{item: &entity.Kwitansi{ID: 2, Status: "disetujui_pa"}}
	svc := NewKwitansiService(repo, nil, nil, nil)
	res, err := svc.Batal(context.Background(), 2, &dto.BatalKwitansiRequest{AlasanBatal: "Salah"}, SppdActor{UserID: 1, Role: "admin"})
	require.NoError(t, err)
	require.NotNil(t, res)
	require.Equal(t, "batal", res.Status)
	require.True(t, repo.cancelCalled)
}

package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/service"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ==========================================================================
// MOCK — JenisCutiRepository (12 method, termasuk 2 atomic baru)
// ==========================================================================
type MockJenisCutiRepoForService struct{ mock.Mock }

func (m *MockJenisCutiRepoForService) Create(
	ctx context.Context,
	jenisCuti *entity.JenisCuti,
) error {
	args := m.Called(ctx, jenisCuti)
	if args.Error(0) == nil {
		jenisCuti.ID = 1
		jenisCuti.CreatedAt = time.Now()
		jenisCuti.UpdatedAt = time.Now()
	}
	return args.Error(0)
}

func (m *MockJenisCutiRepoForService) FindByID(
	ctx context.Context,
	id int,
) (*entity.JenisCuti, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.JenisCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForService) FindByKode(
	ctx context.Context,
	kode string,
) (*entity.JenisCuti, error) {
	args := m.Called(ctx, kode)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.JenisCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForService) FindAll(
	ctx context.Context,
) ([]*entity.JenisCuti, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.JenisCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForService) Update(
	ctx context.Context,
	jenisCuti *entity.JenisCuti,
) error {
	args := m.Called(ctx, jenisCuti)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForService) Delete(
	ctx context.Context,
	id int,
) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForService) FindKuotaByJenisCutiID(
	ctx context.Context,
	jenisCutiID int,
) ([]*entity.JenisCutiKuota, error) {
	args := m.Called(ctx, jenisCutiID)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.JenisCutiKuota), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForService) CreateKuota(
	ctx context.Context,
	kuota *entity.JenisCutiKuota,
) error {
	args := m.Called(ctx, kuota)
	if args.Error(0) == nil {
		kuota.ID = 100
		kuota.CreatedAt = time.Now()
		kuota.UpdatedAt = time.Now()
	}
	return args.Error(0)
}

func (m *MockJenisCutiRepoForService) UpdateKuota(
	ctx context.Context,
	kuota *entity.JenisCutiKuota,
) error {
	args := m.Called(ctx, kuota)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForService) DeleteKuotaByJenisCutiID(
	ctx context.Context,
	jenisCutiID int,
) error {
	args := m.Called(ctx, jenisCutiID)
	return args.Error(0)
}

// ✅ Method atomic baru #1
func (m *MockJenisCutiRepoForService) CreateWithKuota(
	ctx context.Context,
	jenisCuti *entity.JenisCuti,
	kuotaList []*entity.JenisCutiKuota,
) error {
	args := m.Called(ctx, jenisCuti, kuotaList)
	if args.Error(0) == nil {
		jenisCuti.ID = 1
		jenisCuti.CreatedAt = time.Now()
		jenisCuti.UpdatedAt = time.Now()

		for i, k := range kuotaList {
			k.ID = 100 + i
			k.JenisCutiID = jenisCuti.ID
			k.CreatedAt = time.Now()
			k.UpdatedAt = time.Now()
		}
	}
	return args.Error(0)
}

// ✅ Method atomic baru #2
func (m *MockJenisCutiRepoForService) UpdateWithKuota(
	ctx context.Context,
	jenisCuti *entity.JenisCuti,
	kuotaList []*entity.JenisCutiKuota,
) error {
	args := m.Called(ctx, jenisCuti, kuotaList)
	if args.Error(0) == nil {
		for i, k := range kuotaList {
			k.ID = 200 + i
			k.JenisCutiID = jenisCuti.ID
		}
	}
	return args.Error(0)
}

// ==========================================================================
// TEST — Create
// ==========================================================================
func TestJenisCutiService_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Create jenis cuti + 3 kuota (atomic)", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		activeTrue := true
		req := &dto.CreateJenisCutiRequest{
			Kode:       "  tahunan  ",
			Nama:       "  Cuti Tahunan  ",
			Keterangan: "  Cuti tahunan pegawai  ",
			IsActive:   &activeTrue,
			Kuota: []dto.JenisCutiKuotaRequest{
				{KategoriPegawai: "PNS", KuotaDefault: 12},
				{KategoriPegawai: "PPPK", KuotaDefault: 12},
				{KategoriPegawai: "PJLP", KuotaDefault: 10},
			},
		}

		// FindByKode → belum ada
		mockRepo.On("FindByKode", ctx, "TAHUNAN").Return(nil, pgx.ErrNoRows).Once()

		// ✅ Atomic insert (1 panggilan)
		mockRepo.On("CreateWithKuota", ctx,
			mock.MatchedBy(func(jc *entity.JenisCuti) bool {
				return jc.Kode == "TAHUNAN" &&
					jc.Nama == "Cuti Tahunan" &&
					jc.Keterangan == "Cuti tahunan pegawai" &&
					jc.IsActive == true
			}),
			mock.MatchedBy(func(kList []*entity.JenisCutiKuota) bool {
				return len(kList) == 3 &&
					kList[0].KategoriPegawai == "PNS" && kList[0].KuotaDefault == 12 &&
					kList[1].KategoriPegawai == "PPPK" && kList[1].KuotaDefault == 12 &&
					kList[2].KategoriPegawai == "PJLP" && kList[2].KuotaDefault == 10
			}),
		).Return(nil).Once()

		// GetByID (ambil ulang)
		mockRepo.On("FindByID", ctx, 1).Return(&entity.JenisCuti{
			ID: 1, Kode: "TAHUNAN", Nama: "Cuti Tahunan", IsActive: true,
		}, nil).Once()

		mockRepo.On("FindKuotaByJenisCutiID", ctx, 1).Return([]*entity.JenisCutiKuota{
			{ID: 100, JenisCutiID: 1, KategoriPegawai: "PNS", KuotaDefault: 12},
			{ID: 101, JenisCutiID: 1, KategoriPegawai: "PPPK", KuotaDefault: 12},
			{ID: 102, JenisCutiID: 1, KategoriPegawai: "PJLP", KuotaDefault: 10},
		}, nil).Once()

		res, err := svc.Create(ctx, req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, "TAHUNAN", res.Kode)
		assert.Equal(t, "Cuti Tahunan", res.Nama)
		assert.Len(t, res.Kuota, 3)
	})

	t.Run("Happy Path - IsActive nil → default true", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		req := &dto.CreateJenisCutiRequest{
			Kode: "TAHUNAN",
			Nama: "Cuti Tahunan",
			Kuota: []dto.JenisCutiKuotaRequest{
				{KategoriPegawai: "PNS", KuotaDefault: 12},
			},
		}

		mockRepo.On("FindByKode", ctx, "TAHUNAN").Return(nil, pgx.ErrNoRows).Once()
		mockRepo.On("CreateWithKuota", ctx, mock.Anything, mock.Anything).
			Return(nil).Once()
		mockRepo.On("FindByID", ctx, 1).Return(&entity.JenisCuti{ID: 1}, nil).Once()
		mockRepo.On("FindKuotaByJenisCutiID", ctx, 1).Return([]*entity.JenisCutiKuota{}, nil).Once()

		_, err := svc.Create(ctx, req)
		require.NoError(t, err)
	})

	t.Run("Happy Path - IsActive false", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		activeFalse := false
		req := &dto.CreateJenisCutiRequest{
			Kode:     "TAHUNAN",
			Nama:     "Cuti Tahunan",
			IsActive: &activeFalse,
			Kuota: []dto.JenisCutiKuotaRequest{
				{KategoriPegawai: "PNS", KuotaDefault: 12},
			},
		}

		mockRepo.On("FindByKode", ctx, "TAHUNAN").Return(nil, pgx.ErrNoRows).Once()
		mockRepo.On("CreateWithKuota", ctx, mock.Anything, mock.Anything).
			Return(nil).Once()
		mockRepo.On("FindByID", ctx, 1).Return(&entity.JenisCuti{ID: 1}, nil).Once()
		mockRepo.On("FindKuotaByJenisCutiID", ctx, 1).Return([]*entity.JenisCutiKuota{}, nil).Once()

		_, err := svc.Create(ctx, req)
		require.NoError(t, err)
	})

	t.Run("Negative Path - Kode duplikat (sudah ada)", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		req := &dto.CreateJenisCutiRequest{
			Kode: "TAHUNAN",
			Nama: "Cuti Tahunan",
			Kuota: []dto.JenisCutiKuotaRequest{
				{KategoriPegawai: "PNS", KuotaDefault: 12},
			},
		}

		mockRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{
			ID: 99, Kode: "TAHUNAN",
		}, nil).Once()

		res, err := svc.Create(ctx, req)

		assert.ErrorIs(t, err, apperror.ErrDuplicateData)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "CreateWithKuota", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - CreateWithKuota error (23505)", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		req := &dto.CreateJenisCutiRequest{
			Kode: "TAHUNAN",
			Nama: "Cuti Tahunan",
			Kuota: []dto.JenisCutiKuotaRequest{
				{KategoriPegawai: "PNS", KuotaDefault: 12},
			},
		}

		mockRepo.On("FindByKode", ctx, "TAHUNAN").Return(nil, pgx.ErrNoRows).Once()
		mockRepo.On("CreateWithKuota", ctx, mock.Anything, mock.Anything).
			Return(&pgconn.PgError{Code: "23505"}).Once()

		res, err := svc.Create(ctx, req)

		assert.ErrorIs(t, err, apperror.ErrDuplicateData)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - CreateWithKuota error (23503)", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		req := &dto.CreateJenisCutiRequest{
			Kode: "TAHUNAN",
			Nama: "Cuti Tahunan",
			Kuota: []dto.JenisCutiKuotaRequest{
				{KategoriPegawai: "PNS", KuotaDefault: 12},
			},
		}

		mockRepo.On("FindByKode", ctx, "TAHUNAN").Return(nil, pgx.ErrNoRows).Once()
		mockRepo.On("CreateWithKuota", ctx, mock.Anything, mock.Anything).
			Return(&pgconn.PgError{Code: "23503"}).Once()

		res, err := svc.Create(ctx, req)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Error DB generic saat FindByKode", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		req := &dto.CreateJenisCutiRequest{
			Kode: "TAHUNAN",
			Nama: "Cuti Tahunan",
			Kuota: []dto.JenisCutiKuotaRequest{
				{KategoriPegawai: "PNS", KuotaDefault: 12},
			},
		}

		dbErr := errors.New("connection refused")
		mockRepo.On("FindByKode", ctx, "TAHUNAN").Return(nil, dbErr).Once()

		res, err := svc.Create(ctx, req)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
	})

	t.Run("Behavioral - Kode di-uppercase dan di-trim", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		req := &dto.CreateJenisCutiRequest{
			Kode: "  tahunan  ",
			Nama: "Cuti Tahunan",
			Kuota: []dto.JenisCutiKuotaRequest{
				{KategoriPegawai: "PNS", KuotaDefault: 12},
			},
		}

		mockRepo.On("FindByKode", ctx, "TAHUNAN").Return(nil, pgx.ErrNoRows).Once()
		mockRepo.On("CreateWithKuota", ctx,
			mock.MatchedBy(func(jc *entity.JenisCuti) bool {
				return jc.Kode == "TAHUNAN"
			}),
			mock.Anything,
		).Return(nil).Once()
		mockRepo.On("FindByID", ctx, 1).Return(&entity.JenisCuti{ID: 1}, nil).Once()
		mockRepo.On("FindKuotaByJenisCutiID", ctx, 1).Return([]*entity.JenisCutiKuota{}, nil).Once()

		_, err := svc.Create(ctx, req)
		require.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Behavioral - KategoriPegawai di-uppercase", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		req := &dto.CreateJenisCutiRequest{
			Kode: "TAHUNAN",
			Nama: "Cuti Tahunan",
			Kuota: []dto.JenisCutiKuotaRequest{
				{KategoriPegawai: "  pns  ", KuotaDefault: 12},
			},
		}

		mockRepo.On("FindByKode", ctx, "TAHUNAN").Return(nil, pgx.ErrNoRows).Once()
		mockRepo.On("CreateWithKuota", ctx, mock.Anything,
			mock.MatchedBy(func(kList []*entity.JenisCutiKuota) bool {
				return len(kList) == 1 && kList[0].KategoriPegawai == "PNS"
			}),
		).Return(nil).Once()
		mockRepo.On("FindByID", ctx, 1).Return(&entity.JenisCuti{ID: 1}, nil).Once()
		mockRepo.On("FindKuotaByJenisCutiID", ctx, 1).Return([]*entity.JenisCutiKuota{}, nil).Once()

		_, err := svc.Create(ctx, req)
		require.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})
}

// ==========================================================================
// TEST — GetAll
// ==========================================================================
func TestJenisCutiService_GetAll(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Ada 2 jenis cuti", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		mockRepo.On("FindAll", ctx).Return([]*entity.JenisCuti{
			{ID: 1, Kode: "TAHUNAN", Nama: "Cuti Tahunan", IsActive: true},
			{ID: 2, Kode: "SAKIT", Nama: "Cuti Sakit", IsActive: true},
		}, nil).Once()

		mockRepo.On("FindKuotaByJenisCutiID", ctx, 1).Return([]*entity.JenisCutiKuota{
			{KategoriPegawai: "PNS", KuotaDefault: 12},
		}, nil).Once()

		mockRepo.On("FindKuotaByJenisCutiID", ctx, 2).Return([]*entity.JenisCutiKuota{
			{KategoriPegawai: "PNS", KuotaDefault: 0},
		}, nil).Once()

		res, err := svc.GetAll(ctx)

		require.NoError(t, err)
		require.Len(t, res, 2)
		assert.Equal(t, "TAHUNAN", res[0].Kode)
		assert.Equal(t, "SAKIT", res[1].Kode)
		assert.Len(t, res[0].Kuota, 1)
	})

	t.Run("Edge Case - Database kosong", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		mockRepo.On("FindAll", ctx).Return([]*entity.JenisCuti{}, nil).Once()

		res, err := svc.GetAll(ctx)

		require.NoError(t, err)
		assert.Empty(t, res)
	})

	t.Run("Negative Path - Error FindAll", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		dbErr := errors.New("connection lost")
		mockRepo.On("FindAll", ctx).Return(nil, dbErr).Once()

		res, err := svc.GetAll(ctx)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Error FindKuotaByJenisCutiID", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		mockRepo.On("FindAll", ctx).Return([]*entity.JenisCuti{
			{ID: 1, Kode: "TAHUNAN"},
		}, nil).Once()

		dbErr := errors.New("db timeout")
		mockRepo.On("FindKuotaByJenisCutiID", ctx, 1).Return(nil, dbErr).Once()

		res, err := svc.GetAll(ctx)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
	})
}

// ==========================================================================
// TEST — GetByID
// ==========================================================================
func TestJenisCutiService_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Ditemukan", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.JenisCuti{
			ID: 1, Kode: "TAHUNAN", Nama: "Cuti Tahunan",
			Keterangan: "Cuti tahunan pegawai", IsActive: true,
		}, nil).Once()

		mockRepo.On("FindKuotaByJenisCutiID", ctx, 1).Return([]*entity.JenisCutiKuota{
			{ID: 100, KategoriPegawai: "PNS", KuotaDefault: 12},
		}, nil).Once()

		res, err := svc.GetByID(ctx, 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, "TAHUNAN", res.Kode)
		assert.Equal(t, "Cuti Tahunan", res.Nama)
		assert.Len(t, res.Kuota, 1)
		assert.Equal(t, "PNS", res.Kuota[0].KategoriPegawai)
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		mockRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows).Once()

		res, err := svc.GetByID(ctx, 999)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Error DB generic", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		dbErr := errors.New("timeout")
		mockRepo.On("FindByID", ctx, 1).Return(nil, dbErr).Once()

		res, err := svc.GetByID(ctx, 1)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Error FindKuotaByJenisCutiID", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.JenisCuti{ID: 1}, nil).Once()

		dbErr := errors.New("db down")
		mockRepo.On("FindKuotaByJenisCutiID", ctx, 1).Return(nil, dbErr).Once()

		res, err := svc.GetByID(ctx, 1)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
	})

	t.Run("Boundary - ID nol", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		mockRepo.On("FindByID", ctx, 0).Return(nil, pgx.ErrNoRows).Once()

		res, err := svc.GetByID(ctx, 0)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
	})
}

// ==========================================================================
// TEST — Update
// ==========================================================================
func TestJenisCutiService_Update(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Update + replace kuota (atomic)", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		activeTrue := true
		req := &dto.UpdateJenisCutiRequest{
			Kode:       "TAHUNAN",
			Nama:       "Cuti Tahunan Updated",
			Keterangan: "Updated",
			IsActive:   &activeTrue,
			Kuota: []dto.JenisCutiKuotaRequest{
				{KategoriPegawai: "PNS", KuotaDefault: 15},
			},
		}

		// 1. FindByID existing
		mockRepo.On("FindByID", ctx, 1).Return(&entity.JenisCuti{
			ID: 1, Kode: "TAHUNAN", Nama: "Cuti Tahunan", IsActive: true,
		}, nil).Once()

		// 2. ✅ Atomic update — JANGAN cek JenisCutiID di kuotaList
		//    (JenisCutiID di-set oleh repo, bukan service)
		mockRepo.On("UpdateWithKuota", ctx,
			mock.MatchedBy(func(jc *entity.JenisCuti) bool {
				return jc.ID == 1 && jc.Nama == "Cuti Tahunan Updated"
			}),
			mock.MatchedBy(func(kList []*entity.JenisCutiKuota) bool {
				return len(kList) == 1 &&
					kList[0].KategoriPegawai == "PNS" &&
					kList[0].KuotaDefault == 15
			}),
		).Return(nil).Once()

		// 3. Ambil ulang
		mockRepo.On("FindByID", ctx, 1).Return(&entity.JenisCuti{
			ID: 1, Kode: "TAHUNAN", Nama: "Cuti Tahunan Updated", IsActive: true,
		}, nil).Once()

		mockRepo.On("FindKuotaByJenisCutiID", ctx, 1).Return([]*entity.JenisCutiKuota{
			{ID: 200, KategoriPegawai: "PNS", KuotaDefault: 15},
		}, nil).Once()

		res, err := svc.Update(ctx, 1, req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, "Cuti Tahunan Updated", res.Nama)
	})

	t.Run("Happy Path - Kode tidak berubah (tidak cek unik)", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		req := &dto.UpdateJenisCutiRequest{
			Kode: "TAHUNAN",
			Nama: "Cuti Tahunan Updated",
			Kuota: []dto.JenisCutiKuotaRequest{
				{KategoriPegawai: "PNS", KuotaDefault: 12},
			},
		}

		mockRepo.On("FindByID", ctx, 1).Return(&entity.JenisCuti{
			ID: 1, Kode: "TAHUNAN",
		}, nil).Once()
		mockRepo.On("UpdateWithKuota", ctx, mock.Anything, mock.Anything).
			Return(nil).Once()
		mockRepo.On("FindByID", ctx, 1).Return(&entity.JenisCuti{ID: 1}, nil).Once()
		mockRepo.On("FindKuotaByJenisCutiID", ctx, 1).Return([]*entity.JenisCutiKuota{}, nil).Once()

		_, err := svc.Update(ctx, 1, req)
		require.NoError(t, err)

		// FindByKode tidak dipanggil karena kode tidak berubah
		mockRepo.AssertNotCalled(t, "FindByKode", mock.Anything, mock.Anything)
	})

	t.Run("Happy Path - Kode berubah dan unik", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		req := &dto.UpdateJenisCutiRequest{
			Kode: "TAHUNAN_NEW",
			Nama: "Cuti Tahunan",
			Kuota: []dto.JenisCutiKuotaRequest{
				{KategoriPegawai: "PNS", KuotaDefault: 12},
			},
		}

		mockRepo.On("FindByID", ctx, 1).Return(&entity.JenisCuti{
			ID: 1, Kode: "TAHUNAN",
		}, nil).Once()
		mockRepo.On("FindByKode", ctx, "TAHUNAN_NEW").Return(nil, pgx.ErrNoRows).Once()
		mockRepo.On("UpdateWithKuota", ctx, mock.Anything, mock.Anything).
			Return(nil).Once()
		mockRepo.On("FindByID", ctx, 1).Return(&entity.JenisCuti{ID: 1}, nil).Once()
		mockRepo.On("FindKuotaByJenisCutiID", ctx, 1).Return([]*entity.JenisCutiKuota{}, nil).Once()

		_, err := svc.Update(ctx, 1, req)
		require.NoError(t, err)
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		mockRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows).Once()

		res, err := svc.Update(ctx, 999, &dto.UpdateJenisCutiRequest{
			Kode: "TAHUNAN",
			Nama: "Cuti Tahunan",
		})

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "UpdateWithKuota",
			mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Kode baru duplikat", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		req := &dto.UpdateJenisCutiRequest{
			Kode: "SAKIT",
			Nama: "Cuti Tahunan",
			Kuota: []dto.JenisCutiKuotaRequest{
				{KategoriPegawai: "PNS", KuotaDefault: 12},
			},
		}

		mockRepo.On("FindByID", ctx, 1).Return(&entity.JenisCuti{
			ID: 1, Kode: "TAHUNAN",
		}, nil).Once()

		mockRepo.On("FindByKode", ctx, "SAKIT").Return(&entity.JenisCuti{
			ID: 2, Kode: "SAKIT",
		}, nil).Once()

		res, err := svc.Update(ctx, 1, req)

		assert.ErrorIs(t, err, apperror.ErrDuplicateData)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "UpdateWithKuota",
			mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Error saat UpdateWithKuota", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		req := &dto.UpdateJenisCutiRequest{
			Kode: "TAHUNAN",
			Nama: "Cuti Tahunan",
			Kuota: []dto.JenisCutiKuotaRequest{
				{KategoriPegawai: "PNS", KuotaDefault: 12},
			},
		}

		mockRepo.On("FindByID", ctx, 1).Return(&entity.JenisCuti{
			ID: 1, Kode: "TAHUNAN",
		}, nil).Once()

		dbErr := errors.New("update failed")
		mockRepo.On("UpdateWithKuota", ctx, mock.Anything, mock.Anything).
			Return(dbErr).Once()

		res, err := svc.Update(ctx, 1, req)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - FK violation (23503)", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		req := &dto.UpdateJenisCutiRequest{
			Kode: "TAHUNAN",
			Nama: "Cuti Tahunan",
			Kuota: []dto.JenisCutiKuotaRequest{
				{KategoriPegawai: "PNS", KuotaDefault: 12},
			},
		}

		mockRepo.On("FindByID", ctx, 1).Return(&entity.JenisCuti{
			ID: 1, Kode: "TAHUNAN",
		}, nil).Once()
		mockRepo.On("UpdateWithKuota", ctx, mock.Anything, mock.Anything).
			Return(&pgconn.PgError{Code: "23503"}).Once()

		res, err := svc.Update(ctx, 1, req)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, res)
	})

	t.Run("Behavioral - UpdateWithKuota dipanggil sekali", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		req := &dto.UpdateJenisCutiRequest{
			Kode: "TAHUNAN",
			Nama: "Cuti Tahunan",
			Kuota: []dto.JenisCutiKuotaRequest{
				{KategoriPegawai: "PNS", KuotaDefault: 12},
			},
		}

		mockRepo.On("FindByID", ctx, 1).Return(&entity.JenisCuti{ID: 1, Kode: "TAHUNAN"}, nil)
		mockRepo.On("UpdateWithKuota", ctx, mock.Anything, mock.Anything).Return(nil)
		mockRepo.On("FindKuotaByJenisCutiID", ctx, 1).Return([]*entity.JenisCutiKuota{}, nil)

		_, err := svc.Update(ctx, 1, req)
		require.NoError(t, err)

		// Atomic: hanya 1 panggilan ke repo (bukan DeleteKuota + CreateKuota terpisah)
		mockRepo.AssertNumberOfCalls(t, "UpdateWithKuota", 1)
		mockRepo.AssertNotCalled(t, "DeleteKuotaByJenisCutiID", mock.Anything, mock.Anything)
		mockRepo.AssertNotCalled(t, "CreateKuota", mock.Anything, mock.Anything)
	})
}

// ==========================================================================
// TEST — Delete
// ==========================================================================
func TestJenisCutiService_Delete(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Delete berhasil", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.JenisCuti{
			ID: 1, Kode: "TAHUNAN",
		}, nil).Once()

		mockRepo.On("Delete", ctx, 1).Return(nil).Once()

		err := svc.Delete(ctx, 1)

		require.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		mockRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows).Once()

		err := svc.Delete(ctx, 999)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		mockRepo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Delete error FK (23503)", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.JenisCuti{ID: 1}, nil).Once()
		mockRepo.On("Delete", ctx, 1).Return(&pgconn.PgError{Code: "23503"}).Once()

		err := svc.Delete(ctx, 1)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
	})

	t.Run("Negative Path - Delete error generic", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.JenisCuti{ID: 1}, nil).Once()

		dbErr := errors.New("connection lost")
		mockRepo.On("Delete", ctx, 1).Return(dbErr).Once()

		err := svc.Delete(ctx, 1)

		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Boundary - ID nol", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		mockRepo.On("FindByID", ctx, 0).Return(nil, pgx.ErrNoRows).Once()

		err := svc.Delete(ctx, 0)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})

	t.Run("Boundary - ID negatif", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		mockRepo.On("FindByID", ctx, -1).Return(nil, pgx.ErrNoRows).Once()

		err := svc.Delete(ctx, -1)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})

	t.Run("Behavioral - FindByID dipanggil sebelum Delete", func(t *testing.T) {
		mockRepo := new(MockJenisCutiRepoForService)
		svc := service.NewJenisCutiService(mockRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.JenisCuti{ID: 1}, nil).Once()
		mockRepo.On("Delete", ctx, 1).Return(nil).Once()

		err := svc.Delete(ctx, 1)
		require.NoError(t, err)

		mockRepo.AssertExpectations(t)
	})
}

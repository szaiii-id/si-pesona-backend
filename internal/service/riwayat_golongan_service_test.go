package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/service"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ==========================================================================
// BAGIAN 1: MOCK REPOSITORY RIWAYAT GOLONGAN
// ==========================================================================
type MockRiwayatGolonganRepository struct {
	mock.Mock
}

func (m *MockRiwayatGolonganRepository) Create(ctx context.Context, rg *entity.RiwayatGolongan) error {
	args := m.Called(ctx, rg)
	if args.Error(0) == nil {
		rg.ID = 1
		rg.CreatedAt = time.Now()
		rg.UpdatedAt = time.Now()
	}
	return args.Error(0)
}

func (m *MockRiwayatGolonganRepository) FindByID(ctx context.Context, id int) (*entity.RiwayatGolongan, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.RiwayatGolongan), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockRiwayatGolonganRepository) FindByPegawaiID(ctx context.Context, pegawaiID int) ([]*entity.RiwayatGolongan, error) {
	args := m.Called(ctx, pegawaiID)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.RiwayatGolongan), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockRiwayatGolonganRepository) Update(ctx context.Context, rg *entity.RiwayatGolongan) error {
	args := m.Called(ctx, rg)
	return args.Error(0)
}

func (m *MockRiwayatGolonganRepository) Delete(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockRiwayatGolonganRepository) DeactivateAllByPegawaiID(ctx context.Context, pegawaiID int) error {
	args := m.Called(ctx, pegawaiID)
	return args.Error(0)
}

func (m *MockRiwayatGolonganRepository) WithTransaction(
	ctx context.Context,
	fn func(r repository.RiwayatGolonganRepository) error,
) error {
	args := m.Called(ctx, fn)
	if err := args.Error(0); err != nil {
		return err
	}
	return fn(m)
}

// ==========================================================================
// BAGIAN 2: MOCK PEGAWAI REPOSITORY (khusus RiwayatGolonganService)
// ==========================================================================
type MockPegawaiRepoForRiwayat struct {
	mock.Mock
}

func (m *MockPegawaiRepoForRiwayat) FindByID(ctx context.Context, id int) (*entity.Pegawai, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.Pegawai), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForRiwayat) FindByNIP(ctx context.Context, nip string) (*entity.Pegawai, error) {
	args := m.Called(ctx, nip)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.Pegawai), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForRiwayat) FindAll(ctx context.Context, search string, limit, offset int) ([]*entity.Pegawai, int, error) {
	args := m.Called(ctx, search, limit, offset)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.Pegawai), args.Int(1), args.Error(2)
	}
	return nil, args.Int(1), args.Error(2)
}

func (m *MockPegawaiRepoForRiwayat) CreateWithRiwayat(
	ctx context.Context,
	pegawai *entity.Pegawai,
	golonganID, jabatanID, satuanKerjaID int,
	tmtGolongan, nomorSKGolongan string,
	tmtJabatan, nomorSKJabatan string,
) error {
	args := m.Called(
		ctx, pegawai,
		golonganID, jabatanID, satuanKerjaID,
		tmtGolongan, nomorSKGolongan,
		tmtJabatan, nomorSKJabatan,
	)
	return args.Error(0)
}

func (m *MockPegawaiRepoForRiwayat) CreateWithRiwayatAndUser(
	ctx context.Context,
	pegawai *entity.Pegawai,
	user *entity.User,
	golonganID, jabatanID, satuanKerjaID int,
	tmtGolongan, nomorSKGolongan string,
	tmtJabatan, nomorSKJabatan string,
) error {
	args := m.Called(
		ctx, pegawai, user,
		golonganID, jabatanID, satuanKerjaID,
		tmtGolongan, nomorSKGolongan,
		tmtJabatan, nomorSKJabatan,
	)
	return args.Error(0)
}

func (m *MockPegawaiRepoForRiwayat) Update(ctx context.Context, pegawai *entity.Pegawai) error {
	args := m.Called(ctx, pegawai)
	return args.Error(0)
}

func (m *MockPegawaiRepoForRiwayat) SoftDelete(ctx context.Context, id, deletedBy int) error {
	args := m.Called(ctx, id, deletedBy)
	return args.Error(0)
}

// ✅ UpdateNIP — method BARU (wajib agar implement interface PegawaiRepository)
func (m *MockPegawaiRepoForRiwayat) UpdateNIP(ctx context.Context, id int, newNIP string) error {
	args := m.Called(ctx, id, newNIP)
	return args.Error(0)
}

func (m *MockPegawaiRepoForRiwayat) FindAllForExport(ctx context.Context, search string) ([]*entity.PegawaiExportView, error) {
	args := m.Called(ctx, search)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.PegawaiExportView), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForRiwayat) FindAllNIPs(ctx context.Context) (map[string]bool, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).(map[string]bool), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForRiwayat) BulkInsertWithRiwayat(ctx context.Context, items []*repository.BulkInsertPegawaiItem) error {
	args := m.Called(ctx, items)
	return args.Error(0)
}

// ==========================================
// Method cetak surat — WAJIB implement interface PegawaiRepository
// ==========================================

func (m *MockPegawaiRepoForRiwayat) FindPejabatByEselon(
	ctx context.Context,
	satkerID int64,
	eselonTingkat int,
	excludeID int,
) (*entity.Pegawai, error) {
	args := m.Called(ctx, satkerID, eselonTingkat, excludeID)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.Pegawai), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForRiwayat) FindSatkerHierarchy(
	ctx context.Context,
	satkerID int64,
) (selfID, parentID, rootID int64, err error) {
	args := m.Called(ctx, satkerID)

	if v := args.Get(0); v != nil {
		selfID = toInt64(v)
	}
	if v := args.Get(1); v != nil {
		parentID = toInt64(v)
	}
	if v := args.Get(2); v != nil {
		rootID = toInt64(v)
	}

	return selfID, parentID, rootID, args.Error(3)
}

func (m *MockPegawaiRepoForRiwayat) FindPegawaiLengkap(
	ctx context.Context,
	pegawaiID int,
) (*entity.PegawaiLengkap, error) {
	args := m.Called(ctx, pegawaiID)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.PegawaiLengkap), args.Error(1)
	}
	return nil, args.Error(1)
}

// ==========================================================================
// BAGIAN 3: UNIT TEST - CREATE
// ==========================================================================
func TestRiwayatGolonganService_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - IsActive=true (matikan yang lama lalu insert)", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		req := &dto.CreateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "2020-01-15",
			NomorSK:     "  SK/001/2020  ",
			IsActive:    true,
		}

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("DeactivateAllByPegawaiID", ctx, 10).Return(nil)

		mockRepo.On("Create", ctx, mock.MatchedBy(func(rg *entity.RiwayatGolongan) bool {
			if rg.PegawaiID != 10 || rg.GolonganID != 5 ||
				rg.NomorSK != "SK/001/2020" || rg.IsActive != true {
				return false
			}
			rg.GolonganKategori = "PNS"
			rg.GolonganKodeRuang = "III/a"
			rg.GolonganPangkat = "Penata Muda"
			return true
		})).Return(nil)

		res, err := svc.Create(ctx, 10, req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, 10, res.PegawaiID)
		assert.Equal(t, "PNS", res.GolonganKategori)
		assert.Equal(t, "III/a", res.GolonganKodeRuang)

		mockPegawaiRepo.AssertExpectations(t)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - IsActive=false (tidak matikan yang lama)", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		req := &dto.CreateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "2020-01-15",
			NomorSK:     "SK/001",
			IsActive:    false,
		}

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Create", ctx, mock.Anything).Return(nil)

		res, err := svc.Create(ctx, 10, req)

		require.NoError(t, err)
		require.NotNil(t, res)
		mockRepo.AssertNotCalled(t, "DeactivateAllByPegawaiID", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Pegawai tidak ditemukan", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		req := &dto.CreateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "2020-01-15",
			IsActive:    true,
		}

		mockPegawaiRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows)

		res, err := svc.Create(ctx, 999, req)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		mockRepo.AssertNotCalled(t, "DeactivateAllByPegawaiID", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Format TMT salah", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		req := &dto.CreateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "15-01-2020",
			IsActive:    true,
		}

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)

		res, err := svc.Create(ctx, 10, req)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - DeactivateAll gagal", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		req := &dto.CreateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "2020-01-15",
			IsActive:    true,
		}

		dbErr := errors.New("db down")
		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("DeactivateAllByPegawaiID", ctx, 10).Return(dbErr)

		res, err := svc.Create(ctx, 10, req)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Duplicate (23505) saat insert", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		req := &dto.CreateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "2020-01-15",
			IsActive:    false,
		}

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Create", ctx, mock.Anything).Return(&pgconn.PgError{Code: "23505"})

		res, err := svc.Create(ctx, 10, req)

		assert.ErrorIs(t, err, apperror.ErrDuplicateData)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Foreign key violation (23503)", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		req := &dto.CreateRiwayatGolonganRequest{
			GolonganID:  99999,
			TMTGolongan: "2020-01-15",
			IsActive:    false,
		}

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Create", ctx, mock.Anything).Return(&pgconn.PgError{Code: "23503"})

		res, err := svc.Create(ctx, 10, req)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Error generic diteruskan", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		req := &dto.CreateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "2020-01-15",
		}

		dbErr := errors.New("connection refused")
		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Create", ctx, mock.Anything).Return(dbErr)

		res, err := svc.Create(ctx, 10, req)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
	})

	t.Run("Boundary - NomorSK hanya spasi (trim jadi empty)", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		req := &dto.CreateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "2020-01-15",
			NomorSK:     "     ",
			IsActive:    false,
		}

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Create", ctx, mock.MatchedBy(func(rg *entity.RiwayatGolongan) bool {
			return rg.NomorSK == ""
		})).Return(nil)

		_, err := svc.Create(ctx, 10, req)
		require.NoError(t, err)
	})

	t.Run("Behavioral - Create dipanggil tepat 1 kali", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		req := &dto.CreateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "2020-01-15",
		}

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Create", ctx, mock.Anything).Return(nil).Once()

		_, err := svc.Create(ctx, 10, req)
		require.NoError(t, err)
		mockRepo.AssertNumberOfCalls(t, "Create", 1)
	})

	t.Run("Behavioral - TMT di-parse dengan benar", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		expectedTMT := time.Date(2020, 1, 15, 0, 0, 0, 0, time.UTC)
		req := &dto.CreateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "2020-01-15",
		}

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Create", ctx, mock.MatchedBy(func(rg *entity.RiwayatGolongan) bool {
			return rg.TMTGolongan.Equal(expectedTMT)
		})).Return(nil)

		_, err := svc.Create(ctx, 10, req)
		require.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})
}

// ==========================================================================
// BAGIAN 4: UNIT TEST - GET BY PEGAWAI ID
// ==========================================================================
func TestRiwayatGolonganService_GetByPegawaiID(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Ada data", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("FindByPegawaiID", ctx, 10).Return([]*entity.RiwayatGolongan{
			{ID: 1, PegawaiID: 10, GolonganKodeRuang: "III/a", IsActive: false},
			{ID: 2, PegawaiID: 10, GolonganKodeRuang: "III/b", IsActive: true},
		}, nil)

		res, err := svc.GetByPegawaiID(ctx, 10)

		require.NoError(t, err)
		require.Len(t, res, 2)
		assert.Equal(t, "III/a", res[0].GolonganKodeRuang)
		assert.Equal(t, true, res[1].IsActive)
	})

	t.Run("Edge Case - Database kosong, return empty slice", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("FindByPegawaiID", ctx, 10).Return(nil, nil)

		res, err := svc.GetByPegawaiID(ctx, 10)

		require.NoError(t, err)
		assert.NotNil(t, res)
		assert.Empty(t, res)
	})

	t.Run("Negative Path - Pegawai tidak ditemukan", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockPegawaiRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows)

		res, err := svc.GetByPegawaiID(ctx, 999)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "FindByPegawaiID", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Error DB", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		dbErr := errors.New("query failed")
		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("FindByPegawaiID", ctx, 10).Return(nil, dbErr)

		res, err := svc.GetByPegawaiID(ctx, 10)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
	})

	t.Run("Boundary - PegawaiID nol", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockPegawaiRepo.On("FindByID", ctx, 0).Return(nil, pgx.ErrNoRows)

		res, err := svc.GetByPegawaiID(ctx, 0)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
	})
}

// ==========================================================================
// BAGIAN 5: UNIT TEST - GET BY ID
// ==========================================================================
func TestRiwayatGolonganService_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Data ditemukan", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatGolongan{
			ID: 1, PegawaiID: 10, GolonganKategori: "PNS",
			GolonganKodeRuang: "III/a", GolonganPangkat: "Penata Muda",
			IsActive: true,
		}, nil)

		res, err := svc.GetByID(ctx, 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, "PNS", res.GolonganKategori)
		assert.Equal(t, "III/a", res.GolonganKodeRuang)
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows)

		res, err := svc.GetByID(ctx, 999)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Error DB generic", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		dbErr := errors.New("timeout")
		mockRepo.On("FindByID", ctx, 1).Return(nil, dbErr)

		res, err := svc.GetByID(ctx, 1)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
	})

	t.Run("Boundary - ID nol", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 0).Return(nil, pgx.ErrNoRows).Once()

		res, err := svc.GetByID(ctx, 0)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Boundary - ID negatif", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, -1).Return(nil, pgx.ErrNoRows).Once()

		res, err := svc.GetByID(ctx, -1)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
		mockRepo.AssertExpectations(t)
	})
}

// ==========================================================================
// BAGIAN 6: UNIT TEST - UPDATE
// ==========================================================================
func TestRiwayatGolonganService_Update(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Update sukses (IsActive tetap false)", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatGolongan{
			ID: 1, PegawaiID: 10, GolonganID: 5, IsActive: false,
		}, nil).Once()

		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Update", ctx, mock.MatchedBy(func(rg *entity.RiwayatGolongan) bool {
			return rg.GolonganID == 6 &&
				rg.NomorSK == "SK/002" &&
				rg.IsActive == false
		})).Return(nil)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatGolongan{
			ID: 1, PegawaiID: 10, GolonganID: 6, NomorSK: "SK/002",
			GolonganKodeRuang: "III/b", IsActive: false,
		}, nil).Once()

		res, err := svc.Update(ctx, 1, &dto.UpdateRiwayatGolonganRequest{
			GolonganID:  6,
			TMTGolongan: "2021-06-01",
			NomorSK:     "  SK/002  ",
			IsActive:    false,
		})

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 6, res.GolonganID)
		assert.Equal(t, "SK/002", res.NomorSK)
		mockRepo.AssertNotCalled(t, "DeactivateAllByPegawaiID", mock.Anything, mock.Anything)
	})

	t.Run("Happy Path - Transisi IsActive false → true (matikan yang lain)", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatGolongan{
			ID: 1, PegawaiID: 10, IsActive: false,
		}, nil).Once()
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("DeactivateAllByPegawaiID", ctx, 10).Return(nil)
		mockRepo.On("Update", ctx, mock.MatchedBy(func(rg *entity.RiwayatGolongan) bool {
			return rg.IsActive == true
		})).Return(nil)
		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatGolongan{
			ID: 1, PegawaiID: 10, IsActive: true,
		}, nil).Once()

		res, err := svc.Update(ctx, 1, &dto.UpdateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "2020-01-15",
			IsActive:    true,
		})

		require.NoError(t, err)
		require.NotNil(t, res)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - IsActive sudah true, tidak panggil DeactivateAll", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatGolongan{
			ID: 1, PegawaiID: 10, IsActive: true,
		}, nil).Once()
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Update", ctx, mock.Anything).Return(nil)
		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatGolongan{
			ID: 1, PegawaiID: 10, IsActive: true,
		}, nil).Once()

		_, err := svc.Update(ctx, 1, &dto.UpdateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "2020-01-15",
			IsActive:    true,
		})
		require.NoError(t, err)

		mockRepo.AssertNotCalled(t, "DeactivateAllByPegawaiID", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Not Found, Update tidak dipanggil", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows)

		res, err := svc.Update(ctx, 999, &dto.UpdateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "2020-01-15",
		})

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Format TMT salah", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatGolongan{
			ID: 1, PegawaiID: 10, IsActive: false,
		}, nil).Once()

		res, err := svc.Update(ctx, 1, &dto.UpdateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "01-15-2020",
		})

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - DeactivateAll gagal", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatGolongan{
			ID: 1, PegawaiID: 10, IsActive: false,
		}, nil).Once()

		dbErr := errors.New("db down")
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("DeactivateAllByPegawaiID", ctx, 10).Return(dbErr)

		res, err := svc.Update(ctx, 1, &dto.UpdateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "2020-01-15",
			IsActive:    true,
		})

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Duplicate saat update (23505)", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatGolongan{
			ID: 1, PegawaiID: 10, IsActive: false,
		}, nil).Once()
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Update", ctx, mock.Anything).Return(&pgconn.PgError{Code: "23505"})

		res, err := svc.Update(ctx, 1, &dto.UpdateRiwayatGolonganRequest{
			GolonganID:  6,
			TMTGolongan: "2020-01-15",
		})

		assert.ErrorIs(t, err, apperror.ErrDuplicateData)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Error DB generic saat update", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatGolongan{
			ID: 1, PegawaiID: 10, IsActive: false,
		}, nil).Once()

		dbErr := errors.New("disk full")
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Update", ctx, mock.Anything).Return(dbErr)

		res, err := svc.Update(ctx, 1, &dto.UpdateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "2020-01-15",
		})

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
	})

	t.Run("Behavioral - NomorSK di-trim sebelum update", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatGolongan{
			ID: 1, PegawaiID: 10, IsActive: false,
		}, nil).Once()
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Update", ctx, mock.MatchedBy(func(rg *entity.RiwayatGolongan) bool {
			return rg.NomorSK == "SK/003"
		})).Return(nil)
		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatGolongan{
			ID: 1, NomorSK: "SK/003",
		}, nil).Once()

		_, err := svc.Update(ctx, 1, &dto.UpdateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "2020-01-15",
			NomorSK:     "   SK/003   ",
		})
		require.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Behavioral - FindByID dipanggil 2x", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatGolongan{
			ID: 1, PegawaiID: 10, IsActive: false,
		}, nil)
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Update", ctx, mock.Anything).Return(nil)

		_, err := svc.Update(ctx, 1, &dto.UpdateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "2020-01-15",
		})
		require.NoError(t, err)
		mockRepo.AssertNumberOfCalls(t, "FindByID", 2)
	})

	t.Run("State Transition - Ganti golongan dari III/a ke III/b", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatGolongan{
			ID: 1, PegawaiID: 10, GolonganID: 5, IsActive: false,
		}, nil).Once()
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Update", ctx, mock.MatchedBy(func(rg *entity.RiwayatGolongan) bool {
			return rg.GolonganID == 6
		})).Return(nil)
		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatGolongan{
			ID: 1, GolonganID: 6, GolonganKodeRuang: "III/b",
		}, nil).Once()

		res, err := svc.Update(ctx, 1, &dto.UpdateRiwayatGolonganRequest{
			GolonganID:  6,
			TMTGolongan: "2021-06-01",
		})

		require.NoError(t, err)
		assert.Equal(t, 6, res.GolonganID)
		assert.Equal(t, "III/b", res.GolonganKodeRuang)
	})
}

// ==========================================================================
// BAGIAN 7: UNIT TEST - DELETE
// ==========================================================================
func TestRiwayatGolonganService_Delete(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Delete riwayat non-aktif", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockRepo.On("Delete", ctx, 1).Return(nil)

		err := svc.Delete(ctx, 1)

		require.NoError(t, err)
		mockRepo.AssertNotCalled(t, "FindByID", mock.Anything, mock.Anything)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Cegah hapus riwayat aktif", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockRepo.On("Delete", ctx, 1).Return(pgx.ErrNoRows)
		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatGolongan{
			ID: 1, PegawaiID: 10, IsActive: true,
		}, nil)

		err := svc.Delete(ctx, 1)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockRepo.On("Delete", ctx, 999).Return(pgx.ErrNoRows)
		mockRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows)

		err := svc.Delete(ctx, 999)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error DB generic saat Delete", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		dbErr := errors.New("connection lost")
		mockRepo.On("Delete", ctx, 1).Return(dbErr)

		err := svc.Delete(ctx, 1)

		assert.ErrorIs(t, err, dbErr)
		mockRepo.AssertNotCalled(t, "FindByID", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Foreign key constraint (23503)", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockRepo.On("Delete", ctx, 1).Return(&pgconn.PgError{Code: "23503"})

		err := svc.Delete(ctx, 1)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		mockRepo.AssertNotCalled(t, "FindByID", mock.Anything, mock.Anything)
	})

	t.Run("Boundary - ID nol", func(t *testing.T) {
		mockRepo := new(MockRiwayatGolonganRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatGolonganService(mockRepo, mockPegawaiRepo)

		mockRepo.On("Delete", ctx, 0).Return(pgx.ErrNoRows)
		mockRepo.On("FindByID", ctx, 0).Return(nil, pgx.ErrNoRows)

		err := svc.Delete(ctx, 0)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		mockRepo.AssertExpectations(t)
	})
}

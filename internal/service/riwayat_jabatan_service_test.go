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
// BAGIAN 1: MOCK REPOSITORY RIWAYAT JABATAN
// ==========================================================================
type MockRiwayatJabatanRepository struct {
	mock.Mock
}

func (m *MockRiwayatJabatanRepository) Create(ctx context.Context, rj *entity.RiwayatJabatan) error {
	args := m.Called(ctx, rj)
	if args.Error(0) == nil {
		rj.ID = 1
		rj.CreatedAt = time.Now()
		rj.UpdatedAt = time.Now()
	}
	return args.Error(0)
}

func (m *MockRiwayatJabatanRepository) FindByID(ctx context.Context, id int) (*entity.RiwayatJabatan, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.RiwayatJabatan), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockRiwayatJabatanRepository) FindByPegawaiID(ctx context.Context, pegawaiID int) ([]*entity.RiwayatJabatan, error) {
	args := m.Called(ctx, pegawaiID)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.RiwayatJabatan), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockRiwayatJabatanRepository) Update(ctx context.Context, rj *entity.RiwayatJabatan) error {
	args := m.Called(ctx, rj)
	return args.Error(0)
}

func (m *MockRiwayatJabatanRepository) Delete(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockRiwayatJabatanRepository) DeactivateAllByPegawaiID(ctx context.Context, pegawaiID int) error {
	args := m.Called(ctx, pegawaiID)
	return args.Error(0)
}

// WithTransaction: terima (ctx, fn); panggil fn(m) jika tidak error.
// PENTING: m.Called(ctx, fn) — 2 argumen, sesuai yang dikirim service.
func (m *MockRiwayatJabatanRepository) WithTransaction(
	ctx context.Context,
	fn func(r repository.RiwayatJabatanRepository) error,
) error {
	args := m.Called(ctx, fn)
	if err := args.Error(0); err != nil {
		return err
	}
	return fn(m)
}

// ==========================================================================
// BAGIAN 2: MOCK PEGAWAI REPOSITORY
// ==========================================================================
// MockPegawaiRepoForRiwayat didefinisikan di file riwayat_golongan_service_test.go
// (package yang sama). Jangan definisikan ulang di sini supaya tidak bentrok.

// ==========================================================================
// BAGIAN 3: UNIT TEST - CREATE
// ==========================================================================
func TestRiwayatJabatanService_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - IsActive=true (matikan yang lama lalu insert)", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		req := &dto.CreateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
			NomorSK:       "  SK/001/2020  ",
			IsActive:      true,
		}

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("DeactivateAllByPegawaiID", ctx, 10).Return(nil)

		mockRepo.On("Create", ctx, mock.MatchedBy(func(rj *entity.RiwayatJabatan) bool {
			if rj.PegawaiID != 10 || rj.JabatanID != 5 ||
				rj.SatuanKerjaID != 3 || rj.NomorSK != "SK/001/2020" ||
				rj.IsActive != true {
				return false
			}
			rj.JabatanNama = "Kepala Bagian"
			rj.SatuanKerjaNama = "Bagian Umum"
			return true
		})).Return(nil)

		res, err := svc.Create(ctx, 10, req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, 10, res.PegawaiID)
		assert.Equal(t, "Kepala Bagian", res.JabatanNama)
		assert.Equal(t, "Bagian Umum", res.SatuanKerjaNama)

		mockPegawaiRepo.AssertExpectations(t)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - IsActive=false (tidak matikan yang lama)", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		req := &dto.CreateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
			NomorSK:       "SK/001",
			IsActive:      false,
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
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		req := &dto.CreateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
			IsActive:      true,
		}

		mockPegawaiRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows)

		res, err := svc.Create(ctx, 999, req)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		mockRepo.AssertNotCalled(t, "DeactivateAllByPegawaiID", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Format TMT salah", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		req := &dto.CreateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "15-01-2020",
			IsActive:      true,
		}

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)

		res, err := svc.Create(ctx, 10, req)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - DeactivateAll gagal", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		req := &dto.CreateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
			IsActive:      true,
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
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		req := &dto.CreateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
			IsActive:      false,
		}

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Create", ctx, mock.Anything).Return(&pgconn.PgError{Code: "23505"})

		res, err := svc.Create(ctx, 10, req)

		assert.ErrorIs(t, err, apperror.ErrDuplicateData)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Foreign key violation (23503) JabatanID tidak ada", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		req := &dto.CreateRiwayatJabatanRequest{
			JabatanID:     99999,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
			IsActive:      false,
		}

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Create", ctx, mock.Anything).Return(&pgconn.PgError{Code: "23503"})

		res, err := svc.Create(ctx, 10, req)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Error generic diteruskan", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		req := &dto.CreateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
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
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		req := &dto.CreateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
			NomorSK:       "     ",
			IsActive:      false,
		}

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Create", ctx, mock.MatchedBy(func(rj *entity.RiwayatJabatan) bool {
			return rj.NomorSK == ""
		})).Return(nil)

		_, err := svc.Create(ctx, 10, req)
		require.NoError(t, err)
	})

	t.Run("Behavioral - Create dipanggil tepat 1 kali", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		req := &dto.CreateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
		}

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Create", ctx, mock.Anything).Return(nil).Once()

		_, err := svc.Create(ctx, 10, req)
		require.NoError(t, err)
		mockRepo.AssertNumberOfCalls(t, "Create", 1)
	})

	t.Run("Behavioral - TMT di-parse dengan benar", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		expectedTMT := time.Date(2020, 1, 15, 0, 0, 0, 0, time.UTC)
		req := &dto.CreateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
		}

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Create", ctx, mock.MatchedBy(func(rj *entity.RiwayatJabatan) bool {
			return rj.TMTJabatan.Equal(expectedTMT)
		})).Return(nil)

		_, err := svc.Create(ctx, 10, req)
		require.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Behavioral - SatuanKerjaID dikirim dengan benar", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		req := &dto.CreateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 42,
			TMTJabatan:    "2020-01-15",
		}

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Create", ctx, mock.MatchedBy(func(rj *entity.RiwayatJabatan) bool {
			return rj.SatuanKerjaID == 42
		})).Return(nil)

		_, err := svc.Create(ctx, 10, req)
		require.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})
}

// ==========================================================================
// BAGIAN 4: UNIT TEST - GET BY PEGAWAI ID
// ==========================================================================
func TestRiwayatJabatanService_GetByPegawaiID(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Ada data", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("FindByPegawaiID", ctx, 10).Return([]*entity.RiwayatJabatan{
			{ID: 1, PegawaiID: 10, JabatanNama: "Staf", IsActive: false},
			{ID: 2, PegawaiID: 10, JabatanNama: "Kepala Bagian", IsActive: true},
		}, nil)

		res, err := svc.GetByPegawaiID(ctx, 10)

		require.NoError(t, err)
		require.Len(t, res, 2)
		assert.Equal(t, "Staf", res[0].JabatanNama)
		assert.Equal(t, true, res[1].IsActive)
	})

	t.Run("Edge Case - Database kosong, return empty slice", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("FindByPegawaiID", ctx, 10).Return(nil, nil)

		res, err := svc.GetByPegawaiID(ctx, 10)

		require.NoError(t, err)
		assert.NotNil(t, res)
		assert.Empty(t, res)
	})

	t.Run("Negative Path - Pegawai tidak ditemukan", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockPegawaiRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows)

		res, err := svc.GetByPegawaiID(ctx, 999)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "FindByPegawaiID", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Error DB", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		dbErr := errors.New("query failed")
		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockRepo.On("FindByPegawaiID", ctx, 10).Return(nil, dbErr)

		res, err := svc.GetByPegawaiID(ctx, 10)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
	})

	t.Run("Boundary - PegawaiID nol", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockPegawaiRepo.On("FindByID", ctx, 0).Return(nil, pgx.ErrNoRows)

		res, err := svc.GetByPegawaiID(ctx, 0)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
	})
}

// ==========================================================================
// BAGIAN 5: UNIT TEST - GET BY ID
// ==========================================================================
func TestRiwayatJabatanService_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Data ditemukan", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatJabatan{
			ID: 1, PegawaiID: 10,
			JabatanID:       5,
			JabatanNama:     "Kepala Bagian",
			SatuanKerjaID:   3,
			SatuanKerjaNama: "Bagian Umum",
			IsActive:        true,
		}, nil)

		res, err := svc.GetByID(ctx, 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, "Kepala Bagian", res.JabatanNama)
		assert.Equal(t, "Bagian Umum", res.SatuanKerjaNama)
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows)

		res, err := svc.GetByID(ctx, 999)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Error DB generic", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		dbErr := errors.New("timeout")
		mockRepo.On("FindByID", ctx, 1).Return(nil, dbErr)

		res, err := svc.GetByID(ctx, 1)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
	})

	t.Run("Boundary - ID nol", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 0).Return(nil, pgx.ErrNoRows).Once()

		res, err := svc.GetByID(ctx, 0)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Boundary - ID negatif", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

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
func TestRiwayatJabatanService_Update(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Update sukses (IsActive tetap false)", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatJabatan{
			ID: 1, PegawaiID: 10, JabatanID: 5, SatuanKerjaID: 3, IsActive: false,
		}, nil).Once()

		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Update", ctx, mock.MatchedBy(func(rj *entity.RiwayatJabatan) bool {
			return rj.JabatanID == 6 &&
				rj.SatuanKerjaID == 4 &&
				rj.NomorSK == "SK/002" &&
				rj.IsActive == false
		})).Return(nil)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatJabatan{
			ID: 1, PegawaiID: 10, JabatanID: 6, SatuanKerjaID: 4,
			JabatanNama: "Kepala Bidang", SatuanKerjaNama: "Bidang TI",
			NomorSK: "SK/002", IsActive: false,
		}, nil).Once()

		res, err := svc.Update(ctx, 1, &dto.UpdateRiwayatJabatanRequest{
			JabatanID:     6,
			SatuanKerjaID: 4,
			TMTJabatan:    "2021-06-01",
			NomorSK:       "  SK/002  ",
			IsActive:      false,
		})

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 6, res.JabatanID)
		assert.Equal(t, 4, res.SatuanKerjaID)
		assert.Equal(t, "SK/002", res.NomorSK)

		mockRepo.AssertNotCalled(t, "DeactivateAllByPegawaiID", mock.Anything, mock.Anything)
	})

	t.Run("Happy Path - Transisi IsActive false → true (matikan yang lain)", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatJabatan{
			ID: 1, PegawaiID: 10, IsActive: false,
		}, nil).Once()

		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("DeactivateAllByPegawaiID", ctx, 10).Return(nil)
		mockRepo.On("Update", ctx, mock.MatchedBy(func(rj *entity.RiwayatJabatan) bool {
			return rj.IsActive == true
		})).Return(nil)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatJabatan{
			ID: 1, PegawaiID: 10, IsActive: true,
		}, nil).Once()

		res, err := svc.Update(ctx, 1, &dto.UpdateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
			IsActive:      true,
		})

		require.NoError(t, err)
		require.NotNil(t, res)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - IsActive sudah true, tidak panggil DeactivateAll", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatJabatan{
			ID: 1, PegawaiID: 10, IsActive: true,
		}, nil).Once()
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Update", ctx, mock.Anything).Return(nil)
		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatJabatan{
			ID: 1, PegawaiID: 10, IsActive: true,
		}, nil).Once()

		_, err := svc.Update(ctx, 1, &dto.UpdateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
			IsActive:      true,
		})
		require.NoError(t, err)

		mockRepo.AssertNotCalled(t, "DeactivateAllByPegawaiID", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Not Found, Update tidak dipanggil", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows)

		res, err := svc.Update(ctx, 999, &dto.UpdateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
		})

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Format TMT salah", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatJabatan{
			ID: 1, PegawaiID: 10, IsActive: false,
		}, nil).Once()

		res, err := svc.Update(ctx, 1, &dto.UpdateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "01-15-2020",
		})

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - DeactivateAll gagal", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatJabatan{
			ID: 1, PegawaiID: 10, IsActive: false,
		}, nil).Once()

		dbErr := errors.New("db down")
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("DeactivateAllByPegawaiID", ctx, 10).Return(dbErr)

		res, err := svc.Update(ctx, 1, &dto.UpdateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
			IsActive:      true,
		})

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Duplicate saat update (23505)", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatJabatan{
			ID: 1, PegawaiID: 10, IsActive: false,
		}, nil).Once()
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Update", ctx, mock.Anything).Return(&pgconn.PgError{Code: "23505"})

		res, err := svc.Update(ctx, 1, &dto.UpdateRiwayatJabatanRequest{
			JabatanID:     6,
			SatuanKerjaID: 4,
			TMTJabatan:    "2020-01-15",
		})

		assert.ErrorIs(t, err, apperror.ErrDuplicateData)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Error DB generic saat update", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatJabatan{
			ID: 1, PegawaiID: 10, IsActive: false,
		}, nil).Once()

		dbErr := errors.New("disk full")
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Update", ctx, mock.Anything).Return(dbErr)

		res, err := svc.Update(ctx, 1, &dto.UpdateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
		})

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
	})

	t.Run("Behavioral - NomorSK di-trim sebelum update", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatJabatan{
			ID: 1, PegawaiID: 10, IsActive: false,
		}, nil).Once()

		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Update", ctx, mock.MatchedBy(func(rj *entity.RiwayatJabatan) bool {
			return rj.NomorSK == "SK/003"
		})).Return(nil)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatJabatan{
			ID: 1, NomorSK: "SK/003",
		}, nil).Once()

		_, err := svc.Update(ctx, 1, &dto.UpdateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
			NomorSK:       "   SK/003   ",
		})
		require.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Behavioral - FindByID dipanggil 2x (verifikasi + ambil ulang)", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatJabatan{
			ID: 1, PegawaiID: 10, IsActive: false,
		}, nil)
		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Update", ctx, mock.Anything).Return(nil)

		_, err := svc.Update(ctx, 1, &dto.UpdateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
		})
		require.NoError(t, err)
		mockRepo.AssertNumberOfCalls(t, "FindByID", 2)
	})

	t.Run("State Transition - Ganti jabatan & satuan kerja", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatJabatan{
			ID: 1, PegawaiID: 10, JabatanID: 5, SatuanKerjaID: 3, IsActive: false,
		}, nil).Once()

		mockRepo.On("WithTransaction", ctx, mock.Anything).Return(nil)
		mockRepo.On("Update", ctx, mock.MatchedBy(func(rj *entity.RiwayatJabatan) bool {
			return rj.JabatanID == 6 && rj.SatuanKerjaID == 4
		})).Return(nil)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatJabatan{
			ID: 1, JabatanID: 6, SatuanKerjaID: 4,
			JabatanNama: "Kepala Bagian", SatuanKerjaNama: "Bidang TI",
		}, nil).Once()

		res, err := svc.Update(ctx, 1, &dto.UpdateRiwayatJabatanRequest{
			JabatanID:     6,
			SatuanKerjaID: 4,
			TMTJabatan:    "2021-06-01",
		})

		require.NoError(t, err)
		assert.Equal(t, 6, res.JabatanID)
		assert.Equal(t, 4, res.SatuanKerjaID)
		assert.Equal(t, "Kepala Bagian", res.JabatanNama)
		assert.Equal(t, "Bidang TI", res.SatuanKerjaNama)
	})
}

// ==========================================================================
// BAGIAN 7: UNIT TEST - DELETE
// ==========================================================================
func TestRiwayatJabatanService_Delete(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Delete riwayat non-aktif", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockRepo.On("Delete", ctx, 1).Return(nil)

		err := svc.Delete(ctx, 1)

		require.NoError(t, err)
		mockRepo.AssertNotCalled(t, "FindByID", mock.Anything, mock.Anything)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Cegah hapus riwayat aktif", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockRepo.On("Delete", ctx, 1).Return(pgx.ErrNoRows)
		mockRepo.On("FindByID", ctx, 1).Return(&entity.RiwayatJabatan{
			ID: 1, PegawaiID: 10, IsActive: true,
		}, nil)

		err := svc.Delete(ctx, 1)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockRepo.On("Delete", ctx, 999).Return(pgx.ErrNoRows)
		mockRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows)

		err := svc.Delete(ctx, 999)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error DB generic saat Delete", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		dbErr := errors.New("connection lost")
		mockRepo.On("Delete", ctx, 1).Return(dbErr)

		err := svc.Delete(ctx, 1)

		assert.ErrorIs(t, err, dbErr)
		mockRepo.AssertNotCalled(t, "FindByID", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Foreign key constraint (23503)", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockRepo.On("Delete", ctx, 1).Return(&pgconn.PgError{Code: "23503"})

		err := svc.Delete(ctx, 1)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		mockRepo.AssertNotCalled(t, "FindByID", mock.Anything, mock.Anything)
	})

	t.Run("Boundary - ID nol", func(t *testing.T) {
		mockRepo := new(MockRiwayatJabatanRepository)
		mockPegawaiRepo := new(MockPegawaiRepoForRiwayat)
		svc := service.NewRiwayatJabatanService(mockRepo, mockPegawaiRepo)

		mockRepo.On("Delete", ctx, 0).Return(pgx.ErrNoRows)
		mockRepo.On("FindByID", ctx, 0).Return(nil, pgx.ErrNoRows)

		err := svc.Delete(ctx, 0)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		mockRepo.AssertExpectations(t)
	})
}

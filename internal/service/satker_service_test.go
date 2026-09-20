package service

import (
	"context"
	"testing"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// ==========================================
// 1. SETUP MOCK REPOSITORY
// ==========================================
type MockSatkerRepository struct {
	mock.Mock
}

func (m *MockSatkerRepository) Create(ctx context.Context, satker *entity.SatuanKerja) error {
	args := m.Called(ctx, satker)
	// Simulasi mengisi ID jika berhasil (karena di repo asli ada RETURNING id)
	if args.Error(0) == nil {
		satker.ID = 1
	}
	return args.Error(0)
}

func (m *MockSatkerRepository) FindByID(ctx context.Context, id int64) (*entity.SatuanKerja, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.SatuanKerja), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockSatkerRepository) FindAll(ctx context.Context) ([]*entity.SatuanKerja, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.SatuanKerja), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockSatkerRepository) Update(ctx context.Context, satker *entity.SatuanKerja) error {
	args := m.Called(ctx, satker)
	return args.Error(0)
}

func (m *MockSatkerRepository) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ==========================================
// 2. UNIT TESTS
// ==========================================

func TestSatkerService_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Berhasil Create (dengan trim spasi)", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		req := &dto.CreateSatkerRequest{
			NamaSatuanKerja: "  Dinas Kesehatan  ", // Spasi di awal & akhir harus di-trim oleh Service
		}

		// Behavioral Testing: Kita ekspektasikan fungsi Create dipanggil dengan nama yang sudah bersih
		expectedEntity := &entity.SatuanKerja{NamaSatuanKerja: "Dinas Kesehatan"}
		mockRepo.On("Create", ctx, expectedEntity).Return(nil)

		res, err := svc.Create(ctx, req)

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, int64(1), res.ID)
		assert.Equal(t, "Dinas Kesehatan", res.NamaSatuanKerja)
		mockRepo.AssertExpectations(t) // Verifikasi bahwa repo.Create benar-benar dipanggil
	})

	t.Run("Negative Path - Error Duplicate Data", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		req := &dto.CreateSatkerRequest{NamaSatuanKerja: "Dinas Sosial"}
		expectedEntity := &entity.SatuanKerja{NamaSatuanKerja: "Dinas Sosial"}

		// Simulasi PostgreSQL melemparkan error Unique Violation (23505)
		pgErr := &pgconn.PgError{Code: "23505"}
		mockRepo.On("Create", ctx, expectedEntity).Return(pgErr)

		res, err := svc.Create(ctx, req)

		assert.Error(t, err)
		// Service harus memetakan error pgx menjadi custom apperror
		assert.Equal(t, apperror.ErrDuplicateData, err)
		assert.Nil(t, res)
		mockRepo.AssertExpectations(t)
	})
}

func TestSatkerService_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Data Ditemukan", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		mockEntity := &entity.SatuanKerja{ID: 1, NamaSatuanKerja: "Dinas Pendidikan"}
		mockRepo.On("FindByID", ctx, int64(1)).Return(mockEntity, nil)

		res, err := svc.GetByID(ctx, 1)

		assert.NoError(t, err)
		assert.Equal(t, mockEntity.NamaSatuanKerja, res.NamaSatuanKerja)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		// Simulasi repo melempar ErrNoRows
		mockRepo.On("FindByID", ctx, int64(99)).Return(nil, pgx.ErrNoRows)

		res, err := svc.GetByID(ctx, 99)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrNotFound, err)
		assert.Nil(t, res)
		mockRepo.AssertExpectations(t)
	})
}

func TestSatkerService_GetAll(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Mengembalikan array DTO", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		mockList := []*entity.SatuanKerja{
			{ID: 1, NamaSatuanKerja: "Dinas A"},
			{ID: 2, NamaSatuanKerja: "Dinas B"},
		}
		mockRepo.On("FindAll", ctx).Return(mockList, nil)

		res, err := svc.GetAll(ctx)

		assert.NoError(t, err)
		assert.Len(t, res, 2)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Jika database kosong, harus return empty array (bukan nil)", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		// Simulasi database kosong (kembalikan nil)
		mockRepo.On("FindAll", ctx).Return(nil, nil)

		res, err := svc.GetAll(ctx)

		assert.NoError(t, err)
		assert.NotNil(t, res) // Validasi di Service: responses = make([]*dto.SatkerResponse, 0)
		assert.Len(t, res, 0)
		mockRepo.AssertExpectations(t)
	})
}

func TestSatkerService_Update(t *testing.T) {
	ctx := context.Background()

	t.Run("Negative Path - Error Not Found saat Update", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		req := &dto.UpdateSatkerRequest{NamaSatuanKerja: "Dinas Baru"}

		// Validasi pertama: FindByID ternyata gagal karena data tidak ada
		mockRepo.On("FindByID", ctx, int64(1)).Return(nil, pgx.ErrNoRows)

		// Behavioral: Kita PASTIKAN repo.Update() TIDAK pernah dipanggil
		// karena logika harusnya langsung return error dari FindByID.

		res, err := svc.Update(ctx, 1, req)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrNotFound, err)
		assert.Nil(t, res)
		mockRepo.AssertExpectations(t)
	})
}

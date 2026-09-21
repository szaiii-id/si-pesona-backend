package service

import (
	"context"
	"testing"

	"si-pesona-backend/internal/apperror" // Sesuaikan module path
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
type MockJenisRepository struct {
	mock.Mock
}

func (m *MockJenisRepository) Create(ctx context.Context, jenis *entity.Jenis) error {
	args := m.Called(ctx, jenis)
	// Simulasi mengisi ID jika berhasil (karena di repo asli ada RETURNING id)
	if args.Error(0) == nil {
		jenis.ID = 1
	}
	return args.Error(0)
}

func (m *MockJenisRepository) FindByID(ctx context.Context, id int) (*entity.Jenis, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.Jenis), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisRepository) FindAll(ctx context.Context) ([]*entity.Jenis, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.Jenis), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisRepository) Update(ctx context.Context, jenis *entity.Jenis) error {
	args := m.Called(ctx, jenis)
	return args.Error(0)
}

func (m *MockJenisRepository) Delete(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ==========================================
// 2. UNIT TESTS
// ==========================================

func TestJenisService_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Berhasil Create (dengan trim spasi)", func(t *testing.T) {
		mockRepo := new(MockJenisRepository)
		svc := NewJenisService(mockRepo)

		req := &dto.JenisRequest{
			NamaJenis: "  PPPK  ", // Spasi di awal & akhir harus di-trim oleh Service
		}

		// Behavioral Testing: Ekspektasikan fungsi Create dipanggil dengan nama yang sudah bersih
		expectedEntity := &entity.Jenis{NamaJenis: "PPPK"}
		mockRepo.On("Create", ctx, expectedEntity).Return(nil)

		res, err := svc.Create(ctx, req)

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, "PPPK", res.NamaJenis)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error Duplicate Data", func(t *testing.T) {
		mockRepo := new(MockJenisRepository)
		svc := NewJenisService(mockRepo)

		req := &dto.JenisRequest{NamaJenis: "Struktural"}
		expectedEntity := &entity.Jenis{NamaJenis: "Struktural"}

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

func TestJenisService_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Data Ditemukan", func(t *testing.T) {
		mockRepo := new(MockJenisRepository)
		svc := NewJenisService(mockRepo)

		mockEntity := &entity.Jenis{ID: 1, NamaJenis: "JFT"}
		mockRepo.On("FindByID", ctx, 1).Return(mockEntity, nil)

		res, err := svc.GetByID(ctx, 1)

		assert.NoError(t, err)
		assert.Equal(t, mockEntity.NamaJenis, res.NamaJenis)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan", func(t *testing.T) {
		mockRepo := new(MockJenisRepository)
		svc := NewJenisService(mockRepo)

		// Simulasi repo melempar ErrNoRows
		mockRepo.On("FindByID", ctx, 99).Return(nil, pgx.ErrNoRows)

		res, err := svc.GetByID(ctx, 99)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrNotFound, err)
		assert.Nil(t, res)
		mockRepo.AssertExpectations(t)
	})
}

func TestJenisService_GetAll(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Mengembalikan array DTO", func(t *testing.T) {
		mockRepo := new(MockJenisRepository)
		svc := NewJenisService(mockRepo)

		mockList := []*entity.Jenis{
			{ID: 1, NamaJenis: "Struktural"},
			{ID: 2, NamaJenis: "JFU"},
		}
		mockRepo.On("FindAll", ctx).Return(mockList, nil)

		res, err := svc.GetAll(ctx)

		assert.NoError(t, err)
		assert.Len(t, res, 2)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Jika database kosong, harus return empty array (bukan nil)", func(t *testing.T) {
		mockRepo := new(MockJenisRepository)
		svc := NewJenisService(mockRepo)

		// Simulasi database kosong (kembalikan nil)
		mockRepo.On("FindAll", ctx).Return(nil, nil)

		res, err := svc.GetAll(ctx)

		assert.NoError(t, err)
		assert.NotNil(t, res) // Validasi di Service: responses = make([]*dto.JenisResponse, 0)
		assert.Len(t, res, 0)
		mockRepo.AssertExpectations(t)
	})
}

func TestJenisService_Update(t *testing.T) {
	ctx := context.Background()

	t.Run("Negative Path - Error Not Found saat Update", func(t *testing.T) {
		mockRepo := new(MockJenisRepository)
		svc := NewJenisService(mockRepo)

		req := &dto.JenisRequest{NamaJenis: "Honor Daerah"}

		// Validasi pertama: FindByID ternyata gagal karena data tidak ada
		mockRepo.On("FindByID", ctx, 1).Return(nil, pgx.ErrNoRows)

		// Behavioral: Kita PASTIKAN repo.Update() TIDAK pernah dipanggil
		// karena logika harusnya langsung return error dari FindByID.

		res, err := svc.Update(ctx, 1, req)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrNotFound, err)
		assert.Nil(t, res)
		mockRepo.AssertExpectations(t)
	})
}

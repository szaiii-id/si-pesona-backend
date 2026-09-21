package service

import (
	"context"
	"errors"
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
// 2. UNIT TESTS - CREATE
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

	t.Run("Negative Path - Error Generic (bukan unique constraint)", func(t *testing.T) {
		mockRepo := new(MockJenisRepository)
		svc := NewJenisService(mockRepo)

		req := &dto.JenisRequest{NamaJenis: "Jenis Baru"}
		expectedEntity := &entity.Jenis{NamaJenis: "Jenis Baru"}

		// Simulasi error generic (bukan pgErr 23505)
		genericErr := errors.New("koneksi database terputus")
		mockRepo.On("Create", ctx, expectedEntity).Return(genericErr)

		res, err := svc.Create(ctx, req)

		assert.Error(t, err)
		// Service harus return error aslinya (bukan ErrDuplicateData)
		assert.Equal(t, genericErr, err)
		assert.Nil(t, res)
		mockRepo.AssertExpectations(t)
	})
}

// ==========================================
// 3. UNIT TESTS - GET BY ID
// ==========================================

func TestJenisService_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Data Ditemukan", func(t *testing.T) {
		mockRepo := new(MockJenisRepository)
		svc := NewJenisService(mockRepo)

		mockEntity := &entity.Jenis{ID: 1, NamaJenis: "JFT"}
		mockRepo.On("FindByID", ctx, 1).Return(mockEntity, nil)

		res, err := svc.GetByID(ctx, 1)

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, mockEntity.ID, res.ID)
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

// ==========================================
// 4. UNIT TESTS - GET ALL
// ==========================================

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
		assert.Equal(t, "Struktural", res[0].NamaJenis)
		assert.Equal(t, "JFU", res[1].NamaJenis)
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

	t.Run("Negative Path - Error dari Repository", func(t *testing.T) {
		mockRepo := new(MockJenisRepository)
		svc := NewJenisService(mockRepo)

		genericErr := errors.New("koneksi database terputus")
		mockRepo.On("FindAll", ctx).Return(nil, genericErr)

		res, err := svc.GetAll(ctx)

		assert.Error(t, err)
		assert.Equal(t, genericErr, err)
		assert.Nil(t, res)
		mockRepo.AssertExpectations(t)
	})
}

// ==========================================
// 5. UNIT TESTS - UPDATE
// ==========================================

func TestJenisService_Update(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Update Berhasil (dengan trim spasi)", func(t *testing.T) {
		mockRepo := new(MockJenisRepository)
		svc := NewJenisService(mockRepo)

		existing := &entity.Jenis{ID: 1, NamaJenis: "Jenis Lama"}
		req := &dto.JenisRequest{NamaJenis: "  Jenis Baru  "}

		// Step 1: FindByID mengembalikan entity yang ada
		mockRepo.On("FindByID", ctx, 1).Return(existing, nil)

		// Step 2: Update dipanggil dengan nama yang sudah di-trim
		expectedUpdated := &entity.Jenis{ID: 1, NamaJenis: "Jenis Baru"}
		mockRepo.On("Update", ctx, expectedUpdated).Return(nil)

		res, err := svc.Update(ctx, 1, req)

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, "Jenis Baru", res.NamaJenis)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error Not Found saat Update", func(t *testing.T) {
		mockRepo := new(MockJenisRepository)
		svc := NewJenisService(mockRepo)

		req := &dto.JenisRequest{NamaJenis: "Honor Daerah"}

		// Validasi pertama: FindByID ternyata gagal karena data tidak ada
		mockRepo.On("FindByID", ctx, 1).Return(nil, pgx.ErrNoRows)

		res, err := svc.Update(ctx, 1, req)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrNotFound, err)
		assert.Nil(t, res)
		// Behavioral: Pastikan repo.Update() TIDAK pernah dipanggil
		mockRepo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error Duplicate saat Update", func(t *testing.T) {
		mockRepo := new(MockJenisRepository)
		svc := NewJenisService(mockRepo)

		existing := &entity.Jenis{ID: 1, NamaJenis: "Jenis Lama"}
		req := &dto.JenisRequest{NamaJenis: "Jenis Duplikat"}

		mockRepo.On("FindByID", ctx, 1).Return(existing, nil)

		// Simulasi unique constraint violation saat update
		pgErr := &pgconn.PgError{Code: "23505"}
		expectedUpdated := &entity.Jenis{ID: 1, NamaJenis: "Jenis Duplikat"}
		mockRepo.On("Update", ctx, expectedUpdated).Return(pgErr)

		res, err := svc.Update(ctx, 1, req)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrDuplicateData, err)
		assert.Nil(t, res)
		mockRepo.AssertExpectations(t)
	})
}

// ==========================================
// 6. UNIT TESTS - DELETE
// ==========================================

func TestJenisService_Delete(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Delete Berhasil", func(t *testing.T) {
		mockRepo := new(MockJenisRepository)
		svc := NewJenisService(mockRepo)

		mockRepo.On("Delete", ctx, 1).Return(nil)

		err := svc.Delete(ctx, 1)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error Not Found saat Delete", func(t *testing.T) {
		mockRepo := new(MockJenisRepository)
		svc := NewJenisService(mockRepo)

		mockRepo.On("Delete", ctx, 99).Return(pgx.ErrNoRows)

		err := svc.Delete(ctx, 99)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrNotFound, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error Generic saat Delete", func(t *testing.T) {
		mockRepo := new(MockJenisRepository)
		svc := NewJenisService(mockRepo)

		genericErr := errors.New("koneksi database terputus")
		mockRepo.On("Delete", ctx, 1).Return(genericErr)

		err := svc.Delete(ctx, 1)

		assert.Error(t, err)
		assert.Equal(t, genericErr, err)
		mockRepo.AssertExpectations(t)
	})
}

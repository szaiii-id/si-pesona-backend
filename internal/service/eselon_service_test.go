package service

import (
	"context"
	"errors"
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
type MockEselonRepository struct {
	mock.Mock
}

func (m *MockEselonRepository) Create(ctx context.Context, eselon *entity.Eselon) error {
	args := m.Called(ctx, eselon)
	// Simulasi mengisi ID jika berhasil (karena di repo asli ada RETURNING id)
	if args.Error(0) == nil {
		eselon.ID = 1
	}
	return args.Error(0)
}

func (m *MockEselonRepository) FindByID(ctx context.Context, id int) (*entity.Eselon, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.Eselon), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockEselonRepository) FindAll(ctx context.Context) ([]*entity.Eselon, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.Eselon), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockEselonRepository) Update(ctx context.Context, eselon *entity.Eselon) error {
	args := m.Called(ctx, eselon)
	return args.Error(0)
}

func (m *MockEselonRepository) Delete(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ==========================================
// 2. UNIT TESTS - CREATE
// ==========================================

func TestEselonService_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Berhasil Create (dengan trim spasi)", func(t *testing.T) {
		mockRepo := new(MockEselonRepository)
		svc := NewEselonService(mockRepo)

		req := &dto.EselonRequest{
			NamaEselon: "  Eselon I.a  ",
			Tingkat:    3,
		}

		// Behavioral Testing: Ekspektasikan fungsi Create dipanggil dengan nama yang sudah bersih
		expectedEntity := &entity.Eselon{NamaEselon: "Eselon I.a", Tingkat: 3}
		mockRepo.On("Create", ctx, expectedEntity).Return(nil)

		res, err := svc.Create(ctx, req)

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, "Eselon I.a", res.NamaEselon)
		assert.Equal(t, 3, res.Tingkat)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error Duplicate Data", func(t *testing.T) {
		mockRepo := new(MockEselonRepository)
		svc := NewEselonService(mockRepo)

		req := &dto.EselonRequest{NamaEselon: "Eselon II.a", Tingkat: 2}
		expectedEntity := &entity.Eselon{NamaEselon: "Eselon II.a", Tingkat: 2}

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
		mockRepo := new(MockEselonRepository)
		svc := NewEselonService(mockRepo)

		req := &dto.EselonRequest{NamaEselon: "Eselon Baru", Tingkat: 1}
		expectedEntity := &entity.Eselon{NamaEselon: "Eselon Baru", Tingkat: 1}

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

func TestEselonService_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Data Ditemukan", func(t *testing.T) {
		mockRepo := new(MockEselonRepository)
		svc := NewEselonService(mockRepo)

		mockEntity := &entity.Eselon{ID: 1, NamaEselon: "Eselon III.a", Tingkat: 3}
		mockRepo.On("FindByID", ctx, 1).Return(mockEntity, nil)

		res, err := svc.GetByID(ctx, 1)

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, mockEntity.ID, res.ID)
		assert.Equal(t, mockEntity.NamaEselon, res.NamaEselon)
		assert.Equal(t, mockEntity.Tingkat, res.Tingkat)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan", func(t *testing.T) {
		mockRepo := new(MockEselonRepository)
		svc := NewEselonService(mockRepo)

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

func TestEselonService_GetAll(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Mengembalikan array DTO", func(t *testing.T) {
		mockRepo := new(MockEselonRepository)
		svc := NewEselonService(mockRepo)

		mockList := []*entity.Eselon{
			{ID: 1, NamaEselon: "Eselon I", Tingkat: 1},
			{ID: 2, NamaEselon: "Eselon II", Tingkat: 2},
		}
		mockRepo.On("FindAll", ctx).Return(mockList, nil)

		res, err := svc.GetAll(ctx)

		assert.NoError(t, err)
		assert.Len(t, res, 2)
		assert.Equal(t, "Eselon I", res[0].NamaEselon)
		assert.Equal(t, 1, res[0].Tingkat)
		assert.Equal(t, "Eselon II", res[1].NamaEselon)
		assert.Equal(t, 2, res[1].Tingkat)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Jika database kosong, harus return empty array (bukan nil)", func(t *testing.T) {
		mockRepo := new(MockEselonRepository)
		svc := NewEselonService(mockRepo)

		// Simulasi database kosong (kembalikan nil)
		mockRepo.On("FindAll", ctx).Return(nil, nil)

		res, err := svc.GetAll(ctx)

		assert.NoError(t, err)
		assert.NotNil(t, res) // Validasi di Service: responses = make([]*dto.EselonResponse, 0)
		assert.Len(t, res, 0)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error dari Repository", func(t *testing.T) {
		mockRepo := new(MockEselonRepository)
		svc := NewEselonService(mockRepo)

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

func TestEselonService_Update(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Update Berhasil (dengan trim spasi)", func(t *testing.T) {
		mockRepo := new(MockEselonRepository)
		svc := NewEselonService(mockRepo)

		existing := &entity.Eselon{ID: 1, NamaEselon: "Eselon Lama", Tingkat: 2}
		req := &dto.EselonRequest{NamaEselon: "  Eselon Baru  ", Tingkat: 5}

		// Step 1: FindByID mengembalikan entity yang ada
		mockRepo.On("FindByID", ctx, 1).Return(existing, nil)

		// Step 2: Update dipanggil dengan nama yang sudah di-trim + tingkat baru
		expectedUpdated := &entity.Eselon{ID: 1, NamaEselon: "Eselon Baru", Tingkat: 5}
		mockRepo.On("Update", ctx, expectedUpdated).Return(nil)

		res, err := svc.Update(ctx, 1, req)

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, "Eselon Baru", res.NamaEselon)
		assert.Equal(t, 5, res.Tingkat)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error Not Found saat Update", func(t *testing.T) {
		mockRepo := new(MockEselonRepository)
		svc := NewEselonService(mockRepo)

		req := &dto.EselonRequest{NamaEselon: "Eselon I.b", Tingkat: 1}

		// Validasi pertama: FindByID ternyata gagal karena data tidak ada
		mockRepo.On("FindByID", ctx, 1).Return(nil, pgx.ErrNoRows)

		// Behavioral: Kita PASTIKAN repo.Update() TIDAK pernah dipanggil
		// karena logika harusnya langsung return error dari FindByID.

		res, err := svc.Update(ctx, 1, req)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrNotFound, err)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error Duplicate saat Update", func(t *testing.T) {
		mockRepo := new(MockEselonRepository)
		svc := NewEselonService(mockRepo)

		existing := &entity.Eselon{ID: 1, NamaEselon: "Eselon Lama", Tingkat: 2}
		req := &dto.EselonRequest{NamaEselon: "Eselon Duplikat", Tingkat: 3}

		mockRepo.On("FindByID", ctx, 1).Return(existing, nil)

		// Simulasi unique constraint violation saat update
		pgErr := &pgconn.PgError{Code: "23505"}
		expectedUpdated := &entity.Eselon{ID: 1, NamaEselon: "Eselon Duplikat", Tingkat: 3}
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

func TestEselonService_Delete(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Delete Berhasil", func(t *testing.T) {
		mockRepo := new(MockEselonRepository)
		svc := NewEselonService(mockRepo)

		mockRepo.On("Delete", ctx, 1).Return(nil)

		err := svc.Delete(ctx, 1)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error Not Found saat Delete", func(t *testing.T) {
		mockRepo := new(MockEselonRepository)
		svc := NewEselonService(mockRepo)

		mockRepo.On("Delete", ctx, 99).Return(pgx.ErrNoRows)

		err := svc.Delete(ctx, 99)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrNotFound, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error Generic saat Delete", func(t *testing.T) {
		mockRepo := new(MockEselonRepository)
		svc := NewEselonService(mockRepo)

		genericErr := errors.New("koneksi database terputus")
		mockRepo.On("Delete", ctx, 1).Return(genericErr)

		err := svc.Delete(ctx, 1)

		assert.Error(t, err)
		assert.Equal(t, genericErr, err)
		mockRepo.AssertExpectations(t)
	})
}

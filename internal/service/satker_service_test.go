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
type MockSatkerRepository struct {
	mock.Mock
}

func (m *MockSatkerRepository) Create(ctx context.Context, satker *entity.SatuanKerja) error {
	args := m.Called(ctx, satker)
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
// 2. UNIT TESTS - CREATE
// ==========================================

func TestSatkerService_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Berhasil Create (dengan trim spasi)", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		req := &dto.CreateSatkerRequest{
			NamaSatuanKerja: "  Dinas Kesehatan  ",
		}

		expectedEntity := &entity.SatuanKerja{NamaSatuanKerja: "Dinas Kesehatan"}
		mockRepo.On("Create", ctx, expectedEntity).Return(nil)

		res, err := svc.Create(ctx, req)

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, int64(1), res.ID)
		assert.Equal(t, "Dinas Kesehatan", res.NamaSatuanKerja)
		assert.Equal(t, "", res.Alias)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Create dengan alias (trim spasi)", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		req := &dto.CreateSatkerRequest{
			NamaSatuanKerja: "  Sub Bagian Umum dan Kepegawaian  ",
			Alias:           "  Unpeg  ",
		}

		expectedEntity := &entity.SatuanKerja{
			NamaSatuanKerja: "Sub Bagian Umum dan Kepegawaian",
			Alias:           "Unpeg",
		}
		mockRepo.On("Create", ctx, expectedEntity).Return(nil)

		res, err := svc.Create(ctx, req)

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, "Unpeg", res.Alias)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Create dengan alias kosong", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		req := &dto.CreateSatkerRequest{
			NamaSatuanKerja: "Dinas Kesehatan",
			Alias:           "   ",
		}

		expectedEntity := &entity.SatuanKerja{
			NamaSatuanKerja: "Dinas Kesehatan",
			Alias:           "",
		}
		mockRepo.On("Create", ctx, expectedEntity).Return(nil)

		res, err := svc.Create(ctx, req)

		assert.NoError(t, err)
		assert.Equal(t, "", res.Alias)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error Duplicate Nama", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		req := &dto.CreateSatkerRequest{NamaSatuanKerja: "Dinas Sosial"}
		expectedEntity := &entity.SatuanKerja{NamaSatuanKerja: "Dinas Sosial"}

		pgErr := &pgconn.PgError{Code: "23505"}
		mockRepo.On("Create", ctx, expectedEntity).Return(pgErr)

		res, err := svc.Create(ctx, req)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrDuplicateData, err)
		assert.Nil(t, res)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error Duplicate Alias", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		req := &dto.CreateSatkerRequest{
			NamaSatuanKerja: "Dinas Baru",
			Alias:           "DA",
		}
		expectedEntity := &entity.SatuanKerja{
			NamaSatuanKerja: "Dinas Baru",
			Alias:           "DA",
		}

		pgErr := &pgconn.PgError{Code: "23505"}
		mockRepo.On("Create", ctx, expectedEntity).Return(pgErr)

		res, err := svc.Create(ctx, req)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrDuplicateData, err)
		assert.Nil(t, res)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error Generic (bukan unique constraint)", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		req := &dto.CreateSatkerRequest{NamaSatuanKerja: "Dinas Baru"}
		expectedEntity := &entity.SatuanKerja{NamaSatuanKerja: "Dinas Baru"}

		genericErr := errors.New("koneksi database terputus")
		mockRepo.On("Create", ctx, expectedEntity).Return(genericErr)

		res, err := svc.Create(ctx, req)

		assert.Error(t, err)
		assert.Equal(t, genericErr, err)
		assert.Nil(t, res)
		mockRepo.AssertExpectations(t)
	})
}

// ==========================================
// 3. UNIT TESTS - GET BY ID
// ==========================================

func TestSatkerService_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Data Ditemukan", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		mockEntity := &entity.SatuanKerja{ID: 1, NamaSatuanKerja: "Dinas Pendidikan"}
		mockRepo.On("FindByID", ctx, int64(1)).Return(mockEntity, nil)

		res, err := svc.GetByID(ctx, 1)

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, mockEntity.ID, res.ID)
		assert.Equal(t, mockEntity.NamaSatuanKerja, res.NamaSatuanKerja)
		assert.Equal(t, "", res.Alias)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Data dengan alias ditemukan", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		mockEntity := &entity.SatuanKerja{
			ID:              1,
			NamaSatuanKerja: "Dinas Pariwisata",
			Alias:           "Disparda",
		}
		mockRepo.On("FindByID", ctx, int64(1)).Return(mockEntity, nil)

		res, err := svc.GetByID(ctx, 1)

		assert.NoError(t, err)
		assert.Equal(t, "Disparda", res.Alias)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		mockRepo.On("FindByID", ctx, int64(99)).Return(nil, pgx.ErrNoRows)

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
		assert.Equal(t, "Dinas A", res[0].NamaSatuanKerja)
		assert.Equal(t, "Dinas B", res[1].NamaSatuanKerja)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - List dengan alias", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		mockList := []*entity.SatuanKerja{
			{ID: 1, NamaSatuanKerja: "Dinas Pariwisata", Alias: "Disparda"},
			{ID: 2, NamaSatuanKerja: "Sekretariat", Alias: "Sekret"},
		}
		mockRepo.On("FindAll", ctx).Return(mockList, nil)

		res, err := svc.GetAll(ctx)

		assert.NoError(t, err)
		assert.Len(t, res, 2)
		assert.Equal(t, "Disparda", res[0].Alias)
		assert.Equal(t, "Sekret", res[1].Alias)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Jika database kosong, harus return empty array (bukan nil)", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		mockRepo.On("FindAll", ctx).Return(nil, nil)

		res, err := svc.GetAll(ctx)

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Len(t, res, 0)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error dari Repository", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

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

func TestSatkerService_Update(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Update Berhasil (dengan trim spasi)", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		existing := &entity.SatuanKerja{ID: 1, NamaSatuanKerja: "Dinas Lama"}
		req := &dto.UpdateSatkerRequest{NamaSatuanKerja: "  Dinas Baru  "}

		mockRepo.On("FindByID", ctx, int64(1)).Return(existing, nil)

		expectedUpdated := &entity.SatuanKerja{ID: 1, NamaSatuanKerja: "Dinas Baru"}
		mockRepo.On("Update", ctx, expectedUpdated).Return(nil)

		res, err := svc.Update(ctx, 1, req)

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, int64(1), res.ID)
		assert.Equal(t, "Dinas Baru", res.NamaSatuanKerja)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Update alias berhasil", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		existing := &entity.SatuanKerja{
			ID:              1,
			NamaSatuanKerja: "Dinas Lama",
			Alias:           "DL",
		}
		req := &dto.UpdateSatkerRequest{
			NamaSatuanKerja: "Dinas Baru",
			Alias:           "  DB  ",
		}

		mockRepo.On("FindByID", ctx, int64(1)).Return(existing, nil)

		expectedUpdated := &entity.SatuanKerja{
			ID:              1,
			NamaSatuanKerja: "Dinas Baru",
			Alias:           "DB",
		}
		mockRepo.On("Update", ctx, expectedUpdated).Return(nil)

		res, err := svc.Update(ctx, 1, req)

		assert.NoError(t, err)
		assert.Equal(t, "DB", res.Alias)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Update alias ke kosong (NULL)", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		existing := &entity.SatuanKerja{
			ID:              1,
			NamaSatuanKerja: "Dinas Lama",
			Alias:           "DL",
		}
		req := &dto.UpdateSatkerRequest{
			NamaSatuanKerja: "Dinas Lama",
			Alias:           "",
		}

		mockRepo.On("FindByID", ctx, int64(1)).Return(existing, nil)

		expectedUpdated := &entity.SatuanKerja{
			ID:              1,
			NamaSatuanKerja: "Dinas Lama",
			Alias:           "",
		}
		mockRepo.On("Update", ctx, expectedUpdated).Return(nil)

		res, err := svc.Update(ctx, 1, req)

		assert.NoError(t, err)
		assert.Equal(t, "", res.Alias)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error Not Found saat Update", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		req := &dto.UpdateSatkerRequest{NamaSatuanKerja: "Dinas Baru"}

		mockRepo.On("FindByID", ctx, int64(1)).Return(nil, pgx.ErrNoRows)

		res, err := svc.Update(ctx, 1, req)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrNotFound, err)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error Duplicate saat Update", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		existing := &entity.SatuanKerja{ID: 1, NamaSatuanKerja: "Dinas Lama"}
		req := &dto.UpdateSatkerRequest{NamaSatuanKerja: "Dinas Duplikat"}

		mockRepo.On("FindByID", ctx, int64(1)).Return(existing, nil)

		pgErr := &pgconn.PgError{Code: "23505"}
		expectedUpdated := &entity.SatuanKerja{ID: 1, NamaSatuanKerja: "Dinas Duplikat"}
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

func TestSatkerService_Delete(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Delete Berhasil", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		mockRepo.On("Delete", ctx, int64(1)).Return(nil)

		err := svc.Delete(ctx, 1)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error Not Found saat Delete", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		mockRepo.On("Delete", ctx, int64(99)).Return(pgx.ErrNoRows)

		err := svc.Delete(ctx, 99)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrNotFound, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error Generic saat Delete", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		genericErr := errors.New("koneksi database terputus")
		mockRepo.On("Delete", ctx, int64(1)).Return(genericErr)

		err := svc.Delete(ctx, 1)

		assert.Error(t, err)
		assert.Equal(t, genericErr, err)
		mockRepo.AssertExpectations(t)
	})
}

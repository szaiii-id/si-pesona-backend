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
// HELPER: pointer
// ==========================================
func satkerStrPtr(s string) *string { return &s }
func satkerInt64Ptr(i int64) *int64 { return &i }

// ==========================================
// 1. MOCK REPOSITORY
// ==========================================
type MockSatkerRepository struct {
	mock.Mock
}

func (m *MockSatkerRepository) Create(ctx context.Context, satker *entity.SatuanKerja) error {
	args := m.Called(ctx, satker)
	if args.Error(0) == nil && satker.ID == 0 {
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

func (m *MockSatkerRepository) FindAllWithParent(ctx context.Context) ([]*entity.SatuanKerja, error) {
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

func (m *MockSatkerRepository) CountChildren(ctx context.Context, id int64) (int, error) {
	args := m.Called(ctx, id)
	return args.Int(0), args.Error(1)
}

func (m *MockSatkerRepository) CountPegawai(ctx context.Context, id int64) (int, error) {
	args := m.Called(ctx, id)
	return args.Int(0), args.Error(1)
}

func (m *MockSatkerRepository) FindDescendantIDs(ctx context.Context, id int64) ([]int64, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).([]int64), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockSatkerRepository) IsDescendant(ctx context.Context, ancestorID, descendantID int64) (bool, error) {
	args := m.Called(ctx, ancestorID, descendantID)
	return args.Bool(0), args.Error(1)
}

// ==========================================
// 2. UNIT TESTS — CREATE
// ==========================================

func TestSatkerService_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Create root (tanpa parent)", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		req := &dto.CreateSatuanKerjaRequest{
			NamaSatuanKerja: "  Dinas Kesehatan  ",
			ParentID:        nil,
		}

		// Create — expect entity dengan nama trimmed, alias nil, parent nil
		mockRepo.On("Create", ctx, mock.MatchedBy(func(s *entity.SatuanKerja) bool {
			return s.NamaSatuanKerja == "Dinas Kesehatan" &&
				s.Alias == nil &&
				s.ParentID == nil
		})).Return(nil)

		// FindByID setelah create — return data lengkap
		mockRepo.On("FindByID", ctx, int64(1)).Return(&entity.SatuanKerja{
			ID:              1,
			NamaSatuanKerja: "Dinas Kesehatan",
			Alias:           nil,
			ParentID:        nil,
		}, nil)

		res, err := svc.Create(ctx, req)

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, int64(1), res.ID)
		assert.Equal(t, "Dinas Kesehatan", res.NamaSatuanKerja)
		assert.Nil(t, res.Alias)
		assert.Nil(t, res.ParentID)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Create dengan alias (trim spasi)", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		req := &dto.CreateSatuanKerjaRequest{
			NamaSatuanKerja: "Sub Bagian Umum dan Kepegawaian",
			Alias:           "  Unpeg  ",
		}

		mockRepo.On("Create", ctx, mock.MatchedBy(func(s *entity.SatuanKerja) bool {
			return s.NamaSatuanKerja == "Sub Bagian Umum dan Kepegawaian" &&
				s.Alias != nil && *s.Alias == "Unpeg"
		})).Return(nil)

		mockRepo.On("FindByID", ctx, int64(1)).Return(&entity.SatuanKerja{
			ID:              1,
			NamaSatuanKerja: "Sub Bagian Umum dan Kepegawaian",
			Alias:           satkerStrPtr("Unpeg"),
		}, nil)

		res, err := svc.Create(ctx, req)

		assert.NoError(t, err)
		assert.NotNil(t, res.Alias)
		assert.Equal(t, "Unpeg", *res.Alias)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Alias kosong disimpan sebagai nil", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		req := &dto.CreateSatuanKerjaRequest{
			NamaSatuanKerja: "Dinas Kesehatan",
			Alias:           "   ",
		}

		mockRepo.On("Create", ctx, mock.MatchedBy(func(s *entity.SatuanKerja) bool {
			return s.Alias == nil
		})).Return(nil)

		mockRepo.On("FindByID", ctx, int64(1)).Return(&entity.SatuanKerja{
			ID:              1,
			NamaSatuanKerja: "Dinas Kesehatan",
		}, nil)

		res, err := svc.Create(ctx, req)

		assert.NoError(t, err)
		assert.Nil(t, res.Alias)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Create dengan parent (child)", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		parentID := int64(10)
		req := &dto.CreateSatuanKerjaRequest{
			NamaSatuanKerja: "Sekretariat",
			Alias:           "Sekret",
			ParentID:        &parentID,
		}

		// Parent harus ada
		mockRepo.On("FindByID", ctx, parentID).Return(&entity.SatuanKerja{
			ID:              parentID,
			NamaSatuanKerja: "Dinas Pariwisata",
		}, nil).Once()

		mockRepo.On("Create", ctx, mock.MatchedBy(func(s *entity.SatuanKerja) bool {
			return s.ParentID != nil && *s.ParentID == parentID
		})).Return(nil)

		// Ambil ulang setelah create
		mockRepo.On("FindByID", ctx, int64(1)).Return(&entity.SatuanKerja{
			ID:              1,
			NamaSatuanKerja: "Sekretariat",
			Alias:           satkerStrPtr("Sekret"),
			ParentID:        &parentID,
			ParentNama:      satkerStrPtr("Dinas Pariwisata"),
		}, nil).Once()

		res, err := svc.Create(ctx, req)

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.NotNil(t, res.ParentID)
		assert.Equal(t, parentID, *res.ParentID)
		assert.NotNil(t, res.ParentNama)
		assert.Equal(t, "Dinas Pariwisata", *res.ParentNama)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Nama kosong", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		req := &dto.CreateSatuanKerjaRequest{NamaSatuanKerja: "   "}

		res, err := svc.Create(ctx, req)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrInvalidInput, err)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Parent tidak ditemukan", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		badParentID := int64(9999)
		req := &dto.CreateSatuanKerjaRequest{
			NamaSatuanKerja: "Sekretariat",
			ParentID:        &badParentID,
		}

		mockRepo.On("FindByID", ctx, badParentID).Return(nil, pgx.ErrNoRows)

		res, err := svc.Create(ctx, req)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrInvalidInput, err)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Error Duplicate Nama", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		req := &dto.CreateSatuanKerjaRequest{NamaSatuanKerja: "Dinas Sosial"}

		pgErr := &pgconn.PgError{Code: "23505"}
		mockRepo.On("Create", ctx, mock.Anything).Return(pgErr)

		res, err := svc.Create(ctx, req)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrDuplicateData, err)
		assert.Nil(t, res)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error Duplicate Alias", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		req := &dto.CreateSatuanKerjaRequest{
			NamaSatuanKerja: "Dinas Baru",
			Alias:           "DA",
		}

		pgErr := &pgconn.PgError{Code: "23505"}
		mockRepo.On("Create", ctx, mock.Anything).Return(pgErr)

		res, err := svc.Create(ctx, req)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrDuplicateData, err)
		assert.Nil(t, res)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error Generic (bukan unique constraint)", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		req := &dto.CreateSatuanKerjaRequest{NamaSatuanKerja: "Dinas Baru"}

		genericErr := errors.New("koneksi database terputus")
		mockRepo.On("Create", ctx, mock.Anything).Return(genericErr)

		res, err := svc.Create(ctx, req)

		assert.Error(t, err)
		assert.Equal(t, genericErr, err)
		assert.Nil(t, res)
		mockRepo.AssertExpectations(t)
	})
}

// ==========================================
// 3. UNIT TESTS — GET BY ID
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
		assert.Nil(t, res.Alias)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Data dengan alias & parent info", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		parentID := int64(1)
		mockEntity := &entity.SatuanKerja{
			ID:              2,
			NamaSatuanKerja: "Sekretariat",
			Alias:           satkerStrPtr("Sekret"),
			ParentID:        &parentID,
			ParentNama:      satkerStrPtr("Dinas Pariwisata"),
			ParentAlias:     satkerStrPtr("Dispar"),
			ChildCount:      3,
			PegawaiCount:    5,
		}
		mockRepo.On("FindByID", ctx, int64(2)).Return(mockEntity, nil)

		res, err := svc.GetByID(ctx, 2)

		assert.NoError(t, err)
		assert.NotNil(t, res.Alias)
		assert.Equal(t, "Sekret", *res.Alias)
		assert.NotNil(t, res.ParentNama)
		assert.Equal(t, "Dinas Pariwisata", *res.ParentNama)
		assert.NotNil(t, res.ParentAlias)
		assert.Equal(t, "Dispar", *res.ParentAlias)
		assert.Equal(t, 3, res.ChildCount)
		assert.Equal(t, 5, res.PegawaiCount)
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
// 4. UNIT TESTS — GET ALL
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
		mockRepo.On("FindAllWithParent", ctx).Return(mockList, nil)

		res, err := svc.GetAll(ctx)

		assert.NoError(t, err)
		assert.Len(t, res, 2)
		assert.Equal(t, "Dinas A", res[0].NamaSatuanKerja)
		assert.Equal(t, "Dinas B", res[1].NamaSatuanKerja)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - List dengan alias & parent", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		parentID := int64(1)
		mockList := []*entity.SatuanKerja{
			{ID: 1, NamaSatuanKerja: "Dinas Pariwisata", Alias: satkerStrPtr("Dispar")},
			{
				ID: 2, NamaSatuanKerja: "Sekretariat", Alias: satkerStrPtr("Sekret"),
				ParentID: &parentID, ParentNama: satkerStrPtr("Dinas Pariwisata"),
			},
		}
		mockRepo.On("FindAllWithParent", ctx).Return(mockList, nil)

		res, err := svc.GetAll(ctx)

		assert.NoError(t, err)
		assert.Len(t, res, 2)
		assert.NotNil(t, res[0].Alias)
		assert.Equal(t, "Dispar", *res[0].Alias)
		assert.NotNil(t, res[1].ParentNama)
		assert.Equal(t, "Dinas Pariwisata", *res[1].ParentNama)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Database kosong → empty array", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		mockRepo.On("FindAllWithParent", ctx).Return(nil, nil)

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
		mockRepo.On("FindAllWithParent", ctx).Return(nil, genericErr)

		res, err := svc.GetAll(ctx)

		assert.Error(t, err)
		assert.Equal(t, genericErr, err)
		assert.Nil(t, res)
		mockRepo.AssertExpectations(t)
	})
}

// ==========================================
// 5. UNIT TESTS — GET TREE
// ==========================================

func TestSatkerService_GetTree(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Build tree dari flat list", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		rootID := int64(1)
		childID := int64(2)
		parentIDOfChild := int64(1)

		mockList := []*entity.SatuanKerja{
			{ID: rootID, NamaSatuanKerja: "Dinas Pariwisata", Alias: satkerStrPtr("Dispar")},
			{
				ID: childID, NamaSatuanKerja: "Sekretariat", Alias: satkerStrPtr("Sekret"),
				ParentID: &parentIDOfChild,
			},
		}
		mockRepo.On("FindAllWithParent", ctx).Return(mockList, nil)

		res, err := svc.GetTree(ctx)

		assert.NoError(t, err)
		assert.Len(t, res, 1) // cuma 1 root
		assert.Equal(t, rootID, res[0].ID)
		assert.Equal(t, "Dinas Pariwisata", res[0].NamaSatuanKerja)
		assert.Len(t, res[0].Children, 1)
		assert.Equal(t, childID, res[0].Children[0].ID)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Multi-level (grandchild)", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		rootID := int64(1)
		midID := int64(2)
		leafID := int64(3)
		rootRef := int64(1)
		midRef := int64(2)

		mockList := []*entity.SatuanKerja{
			{ID: rootID, NamaSatuanKerja: "Root"},
			{ID: midID, NamaSatuanKerja: "Mid", ParentID: &rootRef},
			{ID: leafID, NamaSatuanKerja: "Leaf", ParentID: &midRef},
		}
		mockRepo.On("FindAllWithParent", ctx).Return(mockList, nil)

		res, err := svc.GetTree(ctx)

		assert.NoError(t, err)
		assert.Len(t, res, 1)
		assert.Len(t, res[0].Children, 1)
		assert.Len(t, res[0].Children[0].Children, 1)
		assert.Equal(t, leafID, res[0].Children[0].Children[0].ID)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Multiple roots", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		mockList := []*entity.SatuanKerja{
			{ID: 1, NamaSatuanKerja: "Root A"},
			{ID: 2, NamaSatuanKerja: "Root B"},
		}
		mockRepo.On("FindAllWithParent", ctx).Return(mockList, nil)

		res, err := svc.GetTree(ctx)

		assert.NoError(t, err)
		assert.Len(t, res, 2)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Database kosong → empty array", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		mockRepo.On("FindAllWithParent", ctx).Return(nil, nil)

		res, err := svc.GetTree(ctx)

		assert.NoError(t, err)
		assert.Empty(t, res)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Edge - Child dengan parent hilang → jadi root", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		orphanParentID := int64(999)
		mockList := []*entity.SatuanKerja{
			{ID: 1, NamaSatuanKerja: "Orphan", ParentID: &orphanParentID},
		}
		mockRepo.On("FindAllWithParent", ctx).Return(mockList, nil)

		res, err := svc.GetTree(ctx)

		assert.NoError(t, err)
		assert.Len(t, res, 1)
		assert.Equal(t, int64(1), res[0].ID)
		mockRepo.AssertExpectations(t)
	})
}

// ==========================================
// 6. UNIT TESTS — UPDATE
// ==========================================

func TestSatkerService_Update(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Update nama & alias (trim spasi)", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		existing := &entity.SatuanKerja{ID: 1, NamaSatuanKerja: "Dinas Lama"}
		req := &dto.UpdateSatuanKerjaRequest{
			NamaSatuanKerja: "  Dinas Baru  ",
			Alias:           "  DB  ",
		}

		mockRepo.On("FindByID", ctx, int64(1)).Return(existing, nil).Once()
		mockRepo.On("Update", ctx, mock.MatchedBy(func(s *entity.SatuanKerja) bool {
			return s.NamaSatuanKerja == "Dinas Baru" &&
				s.Alias != nil && *s.Alias == "DB"
		})).Return(nil).Once()
		mockRepo.On("FindByID", ctx, int64(1)).Return(&entity.SatuanKerja{
			ID: 1, NamaSatuanKerja: "Dinas Baru", Alias: satkerStrPtr("DB"),
		}, nil).Once()

		res, err := svc.Update(ctx, 1, req)

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, "Dinas Baru", res.NamaSatuanKerja)
		assert.NotNil(t, res.Alias)
		assert.Equal(t, "DB", *res.Alias)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Update alias ke nil", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		existing := &entity.SatuanKerja{
			ID: 1, NamaSatuanKerja: "Dinas Lama", Alias: satkerStrPtr("DL"),
		}
		req := &dto.UpdateSatuanKerjaRequest{
			NamaSatuanKerja: "Dinas Lama",
			Alias:           "",
		}

		mockRepo.On("FindByID", ctx, int64(1)).Return(existing, nil).Once()
		mockRepo.On("Update", ctx, mock.MatchedBy(func(s *entity.SatuanKerja) bool {
			return s.Alias == nil
		})).Return(nil).Once()
		mockRepo.On("FindByID", ctx, int64(1)).Return(&entity.SatuanKerja{
			ID: 1, NamaSatuanKerja: "Dinas Lama", Alias: nil,
		}, nil).Once()

		res, err := svc.Update(ctx, 1, req)

		assert.NoError(t, err)
		assert.Nil(t, res.Alias)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Update parent berhasil", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		newParentID := int64(2)
		existing := &entity.SatuanKerja{ID: 1, NamaSatuanKerja: "Sekretariat"}
		req := &dto.UpdateSatuanKerjaRequest{
			NamaSatuanKerja: "Sekretariat",
			ParentID:        &newParentID,
		}

		mockRepo.On("FindByID", ctx, int64(1)).Return(existing, nil).Once()
		mockRepo.On("FindByID", ctx, newParentID).Return(&entity.SatuanKerja{ID: newParentID}, nil).Once()
		mockRepo.On("IsDescendant", ctx, int64(1), newParentID).Return(false, nil).Once()
		mockRepo.On("Update", ctx, mock.Anything).Return(nil).Once()
		mockRepo.On("FindByID", ctx, int64(1)).Return(&entity.SatuanKerja{
			ID: 1, ParentID: &newParentID,
		}, nil).Once()

		res, err := svc.Update(ctx, 1, req)

		assert.NoError(t, err)
		assert.NotNil(t, res.ParentID)
		assert.Equal(t, newParentID, *res.ParentID)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error Not Found saat Update", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		req := &dto.UpdateSatuanKerjaRequest{NamaSatuanKerja: "Dinas Baru"}

		mockRepo.On("FindByID", ctx, int64(1)).Return(nil, pgx.ErrNoRows)

		res, err := svc.Update(ctx, 1, req)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrNotFound, err)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Nama kosong", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		existing := &entity.SatuanKerja{ID: 1, NamaSatuanKerja: "Dinas Lama"}
		req := &dto.UpdateSatuanKerjaRequest{NamaSatuanKerja: "   "}

		mockRepo.On("FindByID", ctx, int64(1)).Return(existing, nil).Once()

		res, err := svc.Update(ctx, 1, req)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrInvalidInput, err)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Set parent = diri sendiri", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		selfID := int64(1)
		existing := &entity.SatuanKerja{ID: 1, NamaSatuanKerja: "Dinas"}
		req := &dto.UpdateSatuanKerjaRequest{
			NamaSatuanKerja: "Dinas",
			ParentID:        &selfID,
		}

		mockRepo.On("FindByID", ctx, int64(1)).Return(existing, nil).Once()

		res, err := svc.Update(ctx, 1, req)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrInvalidInput, err)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Parent tidak ditemukan", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		badParentID := int64(9999)
		existing := &entity.SatuanKerja{ID: 1, NamaSatuanKerja: "Dinas"}
		req := &dto.UpdateSatuanKerjaRequest{
			NamaSatuanKerja: "Dinas",
			ParentID:        &badParentID,
		}

		mockRepo.On("FindByID", ctx, int64(1)).Return(existing, nil).Once()
		mockRepo.On("FindByID", ctx, badParentID).Return(nil, pgx.ErrNoRows).Once()

		res, err := svc.Update(ctx, 1, req)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrInvalidInput, err)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Circular reference (parent = descendant)", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		childID := int64(2)
		existing := &entity.SatuanKerja{ID: 1, NamaSatuanKerja: "Dinas"}
		req := &dto.UpdateSatuanKerjaRequest{
			NamaSatuanKerja: "Dinas",
			ParentID:        &childID,
		}

		mockRepo.On("FindByID", ctx, int64(1)).Return(existing, nil).Once()
		mockRepo.On("FindByID", ctx, childID).Return(&entity.SatuanKerja{ID: childID}, nil).Once()
		mockRepo.On("IsDescendant", ctx, int64(1), childID).Return(true, nil).Once()

		res, err := svc.Update(ctx, 1, req)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrInvalidInput, err)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Error Duplicate saat Update", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		existing := &entity.SatuanKerja{ID: 1, NamaSatuanKerja: "Dinas Lama"}
		req := &dto.UpdateSatuanKerjaRequest{NamaSatuanKerja: "Dinas Duplikat"}

		mockRepo.On("FindByID", ctx, int64(1)).Return(existing, nil).Once()

		pgErr := &pgconn.PgError{Code: "23505"}
		mockRepo.On("Update", ctx, mock.Anything).Return(pgErr).Once()

		res, err := svc.Update(ctx, 1, req)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrDuplicateData, err)
		assert.Nil(t, res)
		mockRepo.AssertExpectations(t)
	})
}

// ==========================================
// 7. UNIT TESTS — DELETE
// ==========================================

func TestSatkerService_Delete(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Delete Berhasil (tanpa child & pegawai)", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		mockRepo.On("FindByID", ctx, int64(1)).Return(&entity.SatuanKerja{ID: 1}, nil).Once()
		mockRepo.On("CountChildren", ctx, int64(1)).Return(0, nil).Once()
		mockRepo.On("CountPegawai", ctx, int64(1)).Return(0, nil).Once()
		mockRepo.On("Delete", ctx, int64(1)).Return(nil).Once()

		err := svc.Delete(ctx, 1)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Satker tidak ditemukan", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		mockRepo.On("FindByID", ctx, int64(99)).Return(nil, pgx.ErrNoRows)

		err := svc.Delete(ctx, 99)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrNotFound, err)
		mockRepo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Masih punya child", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		mockRepo.On("FindByID", ctx, int64(1)).Return(&entity.SatuanKerja{ID: 1}, nil).Once()
		mockRepo.On("CountChildren", ctx, int64(1)).Return(3, nil).Once()

		err := svc.Delete(ctx, 1)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrInvalidInput, err)
		mockRepo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Masih punya pegawai", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		mockRepo.On("FindByID", ctx, int64(1)).Return(&entity.SatuanKerja{ID: 1}, nil).Once()
		mockRepo.On("CountChildren", ctx, int64(1)).Return(0, nil).Once()
		mockRepo.On("CountPegawai", ctx, int64(1)).Return(5, nil).Once()

		err := svc.Delete(ctx, 1)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrInvalidInput, err)
		mockRepo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Error Not Found saat Delete (race)", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		mockRepo.On("FindByID", ctx, int64(1)).Return(&entity.SatuanKerja{ID: 1}, nil).Once()
		mockRepo.On("CountChildren", ctx, int64(1)).Return(0, nil).Once()
		mockRepo.On("CountPegawai", ctx, int64(1)).Return(0, nil).Once()
		mockRepo.On("Delete", ctx, int64(1)).Return(pgx.ErrNoRows).Once()

		err := svc.Delete(ctx, 1)

		assert.Error(t, err)
		assert.Equal(t, apperror.ErrNotFound, err)
	})

	t.Run("Negative Path - Error Generic saat Delete", func(t *testing.T) {
		mockRepo := new(MockSatkerRepository)
		svc := NewSatkerService(mockRepo)

		genericErr := errors.New("koneksi database terputus")
		mockRepo.On("FindByID", ctx, int64(1)).Return(&entity.SatuanKerja{ID: 1}, nil).Once()
		mockRepo.On("CountChildren", ctx, int64(1)).Return(0, nil).Once()
		mockRepo.On("CountPegawai", ctx, int64(1)).Return(0, nil).Once()
		mockRepo.On("Delete", ctx, int64(1)).Return(genericErr).Once()

		err := svc.Delete(ctx, 1)

		assert.Error(t, err)
		assert.Equal(t, genericErr, err)
	})
}

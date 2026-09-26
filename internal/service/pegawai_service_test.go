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
// BAGIAN 1: MOCK REPOSITORY PEGAWAI
// ==========================================================================
type MockPegawaiRepository struct {
	mock.Mock
}

// CreateWithRiwayat — method lama (backward compat, tetap ada di interface)
func (m *MockPegawaiRepository) CreateWithRiwayat(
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
	if args.Error(0) == nil {
		pegawai.ID = 1
		pegawai.CreatedAt = time.Now()
		pegawai.UpdatedAt = time.Now()
	}
	return args.Error(0)
}

// ✅ CreateWithRiwayatAndUser — method BARU (dipakai service sekarang)
// Parameter `user` nullable: kalau nil, hanya insert pegawai + riwayat.
func (m *MockPegawaiRepository) CreateWithRiwayatAndUser(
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
	if args.Error(0) == nil {
		// Set ID di pegawai (simulasi RETURNING)
		pegawai.ID = 1
		pegawai.CreatedAt = time.Now()
		pegawai.UpdatedAt = time.Now()

		// Set ID di user jika tidak nil (simulasi RETURNING)
		if user != nil {
			user.ID = 100
			user.PegawaiID = pegawai.ID
			user.CreatedAt = time.Now()
			user.UpdatedAt = time.Now()
		}
	}
	return args.Error(0)
}

func (m *MockPegawaiRepository) FindByID(ctx context.Context, id int) (*entity.Pegawai, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.Pegawai), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepository) FindAll(
	ctx context.Context,
	search string,
	limit, offset int,
) ([]*entity.Pegawai, int, error) {
	args := m.Called(ctx, search, limit, offset)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.Pegawai), args.Int(1), args.Error(2)
	}
	return nil, args.Int(1), args.Error(2)
}

func (m *MockPegawaiRepository) Update(ctx context.Context, pegawai *entity.Pegawai) error {
	args := m.Called(ctx, pegawai)
	return args.Error(0)
}

func (m *MockPegawaiRepository) SoftDelete(ctx context.Context, id, deletedBy int) error {
	args := m.Called(ctx, id, deletedBy)
	return args.Error(0)
}

func (m *MockPegawaiRepository) FindByNIP(ctx context.Context, nip string) (*entity.Pegawai, error) {
	args := m.Called(ctx, nip)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.Pegawai), args.Error(1)
	}
	return nil, args.Error(1)
}

// ==========================================================================
// BAGIAN 2: MOCK REPOSITORY USER
// ==========================================================================
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *entity.User) error {
	args := m.Called(ctx, user)
	if args.Error(0) == nil {
		user.ID = 100
		user.CreatedAt = time.Now()
		user.UpdatedAt = time.Now()
	}
	return args.Error(0)
}

func (m *MockUserRepository) FindByID(ctx context.Context, id int) (*entity.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.User), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserRepository) FindByPegawaiID(ctx context.Context, pegawaiID int) (*entity.User, error) {
	args := m.Called(ctx, pegawaiID)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.User), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserRepository) FindByNIP(ctx context.Context, nip string) (*entity.User, error) {
	args := m.Called(ctx, nip)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.User), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserRepository) FindAll(ctx context.Context, search string, limit, offset int) ([]*entity.User, int, error) {
	args := m.Called(ctx, search, limit, offset)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.User), args.Int(1), args.Error(2)
	}
	return nil, args.Int(1), args.Error(2)
}

func (m *MockUserRepository) Update(ctx context.Context, user *entity.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) UpdateLastLogin(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserRepository) SoftDelete(ctx context.Context, id, deletedBy int) error {
	args := m.Called(ctx, id, deletedBy)
	return args.Error(0)
}

// ==========================================================================
// HELPER
// ==========================================================================
func ptrInt(i int) *int { return &i }

func ptrTime(t time.Time) *time.Time { return &t }

// ==========================================================================
// BAGIAN 3: UNIT TEST - CREATE
// ==========================================================================
func TestPegawaiService_Create(t *testing.T) {
	ctx := context.Background()
	const createdBy = 7

	t.Run("Happy Path - Tanpa password (tidak bikin user)", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		mockUserRepo := new(MockUserRepository)
		svc := service.NewPegawaiService(mockRepo, mockUserRepo)

		req := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			StatusPegawaiID: 1,
			Nama:            "  Budi Santoso  ",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			NomorSKGolongan: "  SK-GOL/2020  ",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
			NomorSKJabatan:  "  SK-JAB/2020  ",
		}

		// ✅ Expect CreateWithRiwayatAndUser dengan user = nil
		mockRepo.On("CreateWithRiwayatAndUser",
			ctx,
			mock.MatchedBy(func(p *entity.Pegawai) bool {
				return p.NIP == "199001012020011001" &&
					p.StatusPegawaiID == 1 &&
					p.Nama == "Budi Santoso"
			}),
			(*entity.User)(nil), // ← user nil
			1, 1, 1,
			"2020-01-15", "SK-GOL/2020",
			"2020-01-15", "SK-JAB/2020",
		).Return(nil)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{
			ID:              1,
			NIP:             "199001012020011001",
			StatusPegawaiID: 1,
			Nama:            "Budi Santoso",
		}, nil)

		res, err := svc.Create(ctx, req, createdBy)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, "Budi Santoso", res.Nama)

		// User repo TIDAK dipanggil — user di-insert oleh repo pegawai
		mockUserRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Dengan Password (user di-pass ke repo pegawai)", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		mockUserRepo := new(MockUserRepository)
		svc := service.NewPegawaiService(mockRepo, mockUserRepo)

		req := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			Password:        "rahasia123",
			Role:            "pegawai",
			StatusPegawaiID: 1,
			Nama:            "Budi Santoso",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
		}

		// ✅ Expect CreateWithRiwayatAndUser dengan user != nil
		mockRepo.On("CreateWithRiwayatAndUser",
			ctx,
			mock.AnythingOfType("*entity.Pegawai"),
			mock.MatchedBy(func(u *entity.User) bool {
				return u != nil &&
					u.Role == "pegawai" &&
					u.MustChangePassword &&
					u.IsActive &&
					u.Password != "" && // sudah di-hash
					u.PegawaiID == 0 // akan di-set oleh repo
			}),
			1, 1, 1,
			"2020-01-15", "",
			"2020-01-15", "",
		).Return(nil)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{
			ID:   1,
			NIP:  "199001012020011001",
			Nama: "Budi Santoso",
		}, nil)

		res, err := svc.Create(ctx, req, createdBy)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, "Budi Santoso", res.Nama)

		// User repo TIDAK dipanggil langsung — user di-insert oleh repo pegawai
		mockUserRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Role kosong pakai DefaultRole", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		mockUserRepo := new(MockUserRepository)
		svc := service.NewPegawaiService(mockRepo, mockUserRepo)

		req := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			Password:        "rahasia123",
			Role:            "", // kosong → DefaultRole
			StatusPegawaiID: 1,
			Nama:            "Budi",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
		}

		mockRepo.On("CreateWithRiwayatAndUser",
			ctx,
			mock.Anything,
			mock.MatchedBy(func(u *entity.User) bool {
				return u != nil && u.Role == service.DefaultRole
			}),
			1, 1, 1,
			"2020-01-15", "",
			"2020-01-15", "",
		).Return(nil)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{ID: 1}, nil)

		_, err := svc.Create(ctx, req, createdBy)

		require.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - TMT Golongan dan Jabatan berbeda", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		mockUserRepo := new(MockUserRepository)
		svc := service.NewPegawaiService(mockRepo, mockUserRepo)

		req := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			StatusPegawaiID: 1,
			Nama:            "Budi",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			NomorSKGolongan: "SK-GOL/2020",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2023-06-01",
			NomorSKJabatan:  "SK-JAB/2023",
		}

		mockRepo.On("CreateWithRiwayatAndUser",
			ctx,
			mock.Anything,
			(*entity.User)(nil),
			1, 1, 1,
			"2020-01-15", "SK-GOL/2020",
			"2023-06-01", "SK-JAB/2023",
		).Return(nil)
		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{ID: 1}, nil)

		_, err := svc.Create(ctx, req, createdBy)
		require.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - NIP kosong (wajib diisi)", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		mockUserRepo := new(MockUserRepository)
		svc := service.NewPegawaiService(mockRepo, mockUserRepo)

		req := &dto.CreatePegawaiRequest{
			NIP:             "", // ← kosong, wajib
			StatusPegawaiID: 1,
			Nama:            "Budi",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
		}

		res, err := svc.Create(ctx, req, createdBy)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "CreateWithRiwayatAndUser",
			mock.Anything, mock.Anything, mock.Anything, mock.Anything,
			mock.Anything, mock.Anything, mock.Anything, mock.Anything,
			mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - NIP format salah (mengandung huruf)", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		mockUserRepo := new(MockUserRepository)
		svc := service.NewPegawaiService(mockRepo, mockUserRepo)

		req := &dto.CreatePegawaiRequest{
			NIP:             "E2E12345", // ← huruf, tidak valid
			StatusPegawaiID: 1,
			Nama:            "Budi",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
		}

		res, err := svc.Create(ctx, req, createdBy)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Format TMT Golongan salah", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		mockUserRepo := new(MockUserRepository)
		svc := service.NewPegawaiService(mockRepo, mockUserRepo)

		req := &dto.CreatePegawaiRequest{
			NIP:         "199001012020011001",
			Nama:        "Budi",
			TMTGolongan: "15-01-2020", // salah
			TMTJabatan:  "2020-01-15",
		}

		res, err := svc.Create(ctx, req, createdBy)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Format TMT Jabatan salah", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		mockUserRepo := new(MockUserRepository)
		svc := service.NewPegawaiService(mockRepo, mockUserRepo)

		req := &dto.CreatePegawaiRequest{
			NIP:         "199001012020011001",
			Nama:        "Budi",
			TMTGolongan: "2020-01-15",
			TMTJabatan:  "01-15-2020", // salah
		}

		res, err := svc.Create(ctx, req, createdBy)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Duplicate NIP (23505)", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		mockUserRepo := new(MockUserRepository)
		svc := service.NewPegawaiService(mockRepo, mockUserRepo)

		req := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			Password:        "rahasia123",
			StatusPegawaiID: 1,
			Nama:            "Budi",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
		}

		// ✅ Duplicate error datang dari CreateWithRiwayatAndUser (atomic transaction)
		mockRepo.On("CreateWithRiwayatAndUser",
			ctx, mock.Anything, mock.Anything,
			1, 1, 1,
			"2020-01-15", "",
			"2020-01-15", "",
		).Return(&pgconn.PgError{Code: "23505"})

		res, err := svc.Create(ctx, req, createdBy)

		assert.ErrorIs(t, err, apperror.ErrDuplicateData)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Foreign key violation (23503)", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		mockUserRepo := new(MockUserRepository)
		svc := service.NewPegawaiService(mockRepo, mockUserRepo)

		req := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			StatusPegawaiID: 1,
			Nama:            "Budi",
			GolonganID:      99999,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
		}

		mockRepo.On("CreateWithRiwayatAndUser",
			ctx, mock.Anything, mock.Anything,
			99999, 1, 1,
			"2020-01-15", "",
			"2020-01-15", "",
		).Return(&pgconn.PgError{Code: "23503"})

		res, err := svc.Create(ctx, req, createdBy)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Check violation (23514) → ErrInvalidInput", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		mockUserRepo := new(MockUserRepository)
		svc := service.NewPegawaiService(mockRepo, mockUserRepo)

		req := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			StatusPegawaiID: 1,
			Nama:            "Budi",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
		}

		mockRepo.On("CreateWithRiwayatAndUser",
			ctx, mock.Anything, mock.Anything,
			1, 1, 1,
			"2020-01-15", "",
			"2020-01-15", "",
		).Return(&pgconn.PgError{Code: "23514"})

		res, err := svc.Create(ctx, req, createdBy)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Error generic diteruskan apa adanya", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		mockUserRepo := new(MockUserRepository)
		svc := service.NewPegawaiService(mockRepo, mockUserRepo)

		dbErr := errors.New("connection refused")
		req := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			StatusPegawaiID: 1,
			Nama:            "Budi",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
		}

		mockRepo.On("CreateWithRiwayatAndUser",
			ctx, mock.Anything, mock.Anything,
			1, 1, 1,
			"2020-01-15", "",
			"2020-01-15", "",
		).Return(dbErr)

		res, err := svc.Create(ctx, req, createdBy)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
	})

	t.Run("Boundary - Nama hanya spasi (trim jadi empty)", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		mockUserRepo := new(MockUserRepository)
		svc := service.NewPegawaiService(mockRepo, mockUserRepo)

		req := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			Nama:            "     ",
			StatusPegawaiID: 1,
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
		}

		mockRepo.On("CreateWithRiwayatAndUser",
			ctx,
			mock.MatchedBy(func(p *entity.Pegawai) bool {
				return p.Nama == ""
			}),
			(*entity.User)(nil),
			1, 1, 1,
			"2020-01-15", "",
			"2020-01-15", "",
		).Return(nil)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{ID: 1, Nama: ""}, nil)

		res, err := svc.Create(ctx, req, createdBy)

		require.NoError(t, err)
		assert.Equal(t, "", res.Nama)
	})

	t.Run("Behavioral - Entity dikirim ke repo sudah ter-trim", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		mockUserRepo := new(MockUserRepository)
		svc := service.NewPegawaiService(mockRepo, mockUserRepo)

		req := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			StatusPegawaiID: 1,
			GelarDepan:      "  Dr.  ",
			Nama:            "  Budi  ",
			GelarBelakang:   "  M.Kom.  ",
			NamaPanggilan:   "  Bud  ",
			PendidikanAkhir: "  S2  ",
			AvatarURL:       "  http://x.com/a.png  ",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			NomorSKGolongan: "  SK-GOL  ",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
			NomorSKJabatan:  "  SK-JAB  ",
		}

		mockRepo.On("CreateWithRiwayatAndUser",
			ctx,
			mock.MatchedBy(func(p *entity.Pegawai) bool {
				return p.GelarDepan == "Dr." &&
					p.Nama == "Budi" &&
					p.GelarBelakang == "M.Kom." &&
					p.NamaPanggilan == "Bud" &&
					p.PendidikanAkhir == "S2" &&
					p.AvatarURL == "http://x.com/a.png"
			}),
			(*entity.User)(nil),
			1, 1, 1,
			"2020-01-15", "SK-GOL",
			"2020-01-15", "SK-JAB",
		).Return(nil)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{ID: 1}, nil)

		_, err := svc.Create(ctx, req, createdBy)
		require.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Behavioral - CreateWithRiwayatAndUser dipanggil tepat 1 kali", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		mockUserRepo := new(MockUserRepository)
		svc := service.NewPegawaiService(mockRepo, mockUserRepo)

		req := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			StatusPegawaiID: 1,
			Nama:            "Budi",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
		}

		mockRepo.On("CreateWithRiwayatAndUser",
			ctx, mock.Anything, mock.Anything,
			1, 1, 1,
			"2020-01-15", "",
			"2020-01-15", "",
		).Return(nil).Once()
		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{ID: 1}, nil)

		_, err := svc.Create(ctx, req, createdBy)
		require.NoError(t, err)

		mockRepo.AssertNumberOfCalls(t, "CreateWithRiwayatAndUser", 1)
	})

	t.Run("Behavioral - TglBerhenti kosong dikirim dengan benar", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		mockUserRepo := new(MockUserRepository)
		svc := service.NewPegawaiService(mockRepo, mockUserRepo)

		req := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			StatusPegawaiID: 1,
			Nama:            "Budi",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
			TglBerhenti:     "",
		}

		mockRepo.On("CreateWithRiwayatAndUser",
			ctx,
			mock.MatchedBy(func(p *entity.Pegawai) bool {
				return p.TglBerhenti == nil
			}),
			(*entity.User)(nil),
			1, 1, 1,
			"2020-01-15", "",
			"2020-01-15", "",
		).Return(nil)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{ID: 1}, nil)

		_, err := svc.Create(ctx, req, createdBy)
		require.NoError(t, err)
	})

	t.Run("Behavioral - TglBerhenti diisi dengan string date-only", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		mockUserRepo := new(MockUserRepository)
		svc := service.NewPegawaiService(mockRepo, mockUserRepo)

		req := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			StatusPegawaiID: 1,
			Nama:            "Budi",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
			TglBerhenti:     "2025-12-31",
		}

		mockRepo.On("CreateWithRiwayatAndUser",
			ctx,
			mock.MatchedBy(func(p *entity.Pegawai) bool {
				expected := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
				return p.TglBerhenti != nil && p.TglBerhenti.Equal(expected)
			}),
			(*entity.User)(nil),
			1, 1, 1,
			"2020-01-15", "",
			"2020-01-15", "",
		).Return(nil)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{
			ID:          1,
			TglBerhenti: ptrTime(time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)),
		}, nil)

		res, err := svc.Create(ctx, req, createdBy)
		require.NoError(t, err)
		require.NotNil(t, res.TglBerhenti)
		assert.Equal(t, "2025-12-31", *res.TglBerhenti)
	})

	t.Run("Negative Path - TglBerhenti format salah", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		mockUserRepo := new(MockUserRepository)
		svc := service.NewPegawaiService(mockRepo, mockUserRepo)

		req := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			StatusPegawaiID: 1,
			Nama:            "Budi",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
			TglBerhenti:     "31-12-2025",
		}

		res, err := svc.Create(ctx, req, createdBy)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "CreateWithRiwayatAndUser",
			mock.Anything, mock.Anything, mock.Anything, mock.Anything,
			mock.Anything, mock.Anything, mock.Anything, mock.Anything,
			mock.Anything, mock.Anything, mock.Anything)
	})
}

// ==========================================================================
// BAGIAN 4: UNIT TEST - GET BY ID
// ==========================================================================
func TestPegawaiService_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Data ditemukan", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{
			ID: 1, Nama: "Budi", NIP: "123",
		}, nil)

		res, err := svc.GetByID(ctx, 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, "Budi", res.Nama)
		assert.Equal(t, "123", res.NIP)
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindByID", ctx, 99).Return(nil, pgx.ErrNoRows)

		res, err := svc.GetByID(ctx, 99)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Error DB generic diteruskan", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		dbErr := errors.New("timeout")
		mockRepo.On("FindByID", ctx, 1).Return(nil, dbErr)

		res, err := svc.GetByID(ctx, 1)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
	})

	t.Run("Boundary - ID nol", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindByID", ctx, 0).Return(nil, pgx.ErrNoRows)

		res, err := svc.GetByID(ctx, 0)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
	})

	t.Run("Boundary - ID negatif", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindByID", ctx, -1).Return(nil, pgx.ErrNoRows)

		res, err := svc.GetByID(ctx, -1)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
	})
}

// ==========================================================================
// BAGIAN 5: UNIT TEST - GET BY NIP
// ==========================================================================
func TestPegawaiService_GetByNIP(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Data ditemukan", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindByNIP", ctx, "123").Return(&entity.Pegawai{
			ID: 1, NIP: "123", Nama: "Budi",
		}, nil)

		res, err := svc.GetByNIP(ctx, "123")

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, "123", res.NIP)
	})

	t.Run("Happy Path - NIP dengan spasi di-trim", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindByNIP", ctx, "123").Return(&entity.Pegawai{ID: 1, NIP: "123"}, nil)

		res, err := svc.GetByNIP(ctx, "  123  ")

		require.NoError(t, err)
		assert.Equal(t, "123", res.NIP)
	})

	t.Run("Negative Path - NIP kosong", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		res, err := svc.GetByNIP(ctx, "   ")

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "FindByNIP", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - NIP tidak ditemukan", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindByNIP", ctx, "999").Return(nil, pgx.ErrNoRows)

		res, err := svc.GetByNIP(ctx, "999")

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
	})
}

// ==========================================================================
// BAGIAN 6: UNIT TEST - GET ALL
// ==========================================================================
func TestPegawaiService_GetAll(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Halaman 1", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockList := []*entity.Pegawai{
			{ID: 1, Nama: "Budi"},
			{ID: 2, Nama: "Ani"},
		}
		mockRepo.On("FindAll", ctx, "", 10, 0).Return(mockList, 2, nil)

		res, err := svc.GetAll(ctx, "", 1, 10)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Len(t, res.Data, 2)
		assert.Equal(t, 1, res.Pagination.Page)
		assert.Equal(t, 10, res.Pagination.Limit)
		assert.Equal(t, 2, res.Pagination.Total)
		assert.Equal(t, 1, res.Pagination.TotalPages)
	})

	t.Run("Happy Path - Halaman 2 dengan total 25 data", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindAll", ctx, "", 10, 10).Return([]*entity.Pegawai{
			{ID: 11, Nama: "X"},
		}, 25, nil)

		res, err := svc.GetAll(ctx, "", 2, 10)

		require.NoError(t, err)
		assert.Equal(t, 2, res.Pagination.Page)
		assert.Equal(t, 25, res.Pagination.Total)
		assert.Equal(t, 3, res.Pagination.TotalPages)
	})

	t.Run("Edge Case - Total 0 (TotalPages harus 0)", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindAll", ctx, "", 10, 0).Return(nil, 0, nil)

		res, err := svc.GetAll(ctx, "", 1, 10)

		require.NoError(t, err)
		assert.NotNil(t, res)
		assert.NotNil(t, res.Data, "Data harus empty slice, bukan nil")
		assert.Empty(t, res.Data)
		assert.Equal(t, 0, res.Pagination.TotalPages)
	})

	t.Run("Edge Case - Page negatif dinormalisasi ke 1", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindAll", ctx, "", 10, 0).Return(nil, 0, nil)

		res, err := svc.GetAll(ctx, "", -5, 10)

		require.NoError(t, err)
		assert.Equal(t, 1, res.Pagination.Page)
	})

	t.Run("Edge Case - Page 0 dinormalisasi ke 1", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindAll", ctx, "", 10, 0).Return(nil, 0, nil)

		res, err := svc.GetAll(ctx, "", 0, 10)

		require.NoError(t, err)
		assert.Equal(t, 1, res.Pagination.Page)
	})

	t.Run("Edge Case - Limit > 100 dinormalisasi ke 100", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindAll", ctx, "", 100, 0).Return(nil, 0, nil)

		res, err := svc.GetAll(ctx, "", 1, 9999)

		require.NoError(t, err)
		assert.Equal(t, 100, res.Pagination.Limit)
	})

	t.Run("Edge Case - Limit 0 dinormalisasi ke DefaultLimit", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindAll", ctx, "", service.DefaultLimit, 0).Return(nil, 0, nil)

		res, err := svc.GetAll(ctx, "", 1, 0)

		require.NoError(t, err)
		assert.Equal(t, service.DefaultLimit, res.Pagination.Limit)
	})

	t.Run("Happy Path - Search di-trim", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindAll", ctx, "budi", 10, 0).Return(nil, 0, nil)

		_, err := svc.GetAll(ctx, "  budi  ", 1, 10)
		require.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Error DB", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		dbErr := errors.New("connection lost")
		mockRepo.On("FindAll", ctx, "", 10, 0).Return(nil, 0, dbErr)

		res, err := svc.GetAll(ctx, "", 1, 10)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
	})

	t.Run("Edge Case - 1000 row", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		list := make([]*entity.Pegawai, 1000)
		for i := 0; i < 1000; i++ {
			list[i] = &entity.Pegawai{ID: i + 1, Nama: "Pegawai"}
		}
		mockRepo.On("FindAll", ctx, "", 100, 0).Return(list, 1000, nil)

		res, err := svc.GetAll(ctx, "", 1, 100)

		require.NoError(t, err)
		assert.Len(t, res.Data, 1000)
		assert.Equal(t, 10, res.Pagination.TotalPages)
	})

	t.Run("Behavioral - Mapper Entity ke Response benar", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindAll", ctx, "", 10, 0).Return([]*entity.Pegawai{
			{
				ID: 1, NIP: "123",
				StatusPegawaiID: 1, StatusPegawai: "PNS",
				GelarDepan: "Dr.", Nama: "Budi", GelarBelakang: "M.Kom.",
				NamaPanggilan: "Bud", PendidikanAkhir: "S2",
				AvatarURL: "http://x.com/a.png",
			},
		}, 1, nil)

		res, err := svc.GetAll(ctx, "", 1, 10)

		require.NoError(t, err)
		require.Len(t, res.Data, 1)
		assert.Equal(t, 1, res.Data[0].ID)
		assert.Equal(t, "123", res.Data[0].NIP)
		assert.Equal(t, "PNS", res.Data[0].StatusPegawai)
		assert.Equal(t, "Dr.", res.Data[0].GelarDepan)
		assert.Equal(t, "Budi", res.Data[0].Nama)
		assert.Equal(t, "M.Kom.", res.Data[0].GelarBelakang)
		assert.Equal(t, "Bud", res.Data[0].NamaPanggilan)
		assert.Equal(t, "S2", res.Data[0].PendidikanAkhir)
		assert.Equal(t, "http://x.com/a.png", res.Data[0].AvatarURL)
	})
}

// ==========================================================================
// BAGIAN 7: UNIT TEST - UPDATE
// ==========================================================================
func TestPegawaiService_Update(t *testing.T) {
	ctx := context.Background()
	const updatedBy = 7

	t.Run("Happy Path - Update sukses", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{ID: 1}, nil).Once()
		mockRepo.On("Update", ctx, mock.AnythingOfType("*entity.Pegawai")).Return(nil)
		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{
			ID: 1, Nama: "Budi Updated",
		}, nil).Once()

		res, err := svc.Update(ctx, 1, &dto.UpdatePegawaiRequest{
			StatusPegawaiID: 1,
			Nama:            "  Budi Updated  ",
		}, updatedBy)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, "Budi Updated", res.Nama)
	})

	t.Run("Happy Path - Trim spasi", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{ID: 1}, nil).Once()
		mockRepo.On("Update", ctx, mock.MatchedBy(func(p *entity.Pegawai) bool {
			return p.GelarDepan == "Dr." &&
				p.Nama == "Budi" &&
				p.GelarBelakang == "M.Kom." &&
				p.NamaPanggilan == "Bud" &&
				p.PendidikanAkhir == "S2" &&
				p.AvatarURL == "http://x.com/a.png"
		})).Return(nil)
		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{
			ID: 1, Nama: "Budi", GelarDepan: "Dr.",
		}, nil).Once()

		res, err := svc.Update(ctx, 1, &dto.UpdatePegawaiRequest{
			StatusPegawaiID: 1,
			GelarDepan:      "  Dr.  ",
			Nama:            "  Budi  ",
			GelarBelakang:   "  M.Kom.  ",
			NamaPanggilan:   "  Bud  ",
			PendidikanAkhir: "  S2  ",
			AvatarURL:       "  http://x.com/a.png  ",
		}, updatedBy)

		require.NoError(t, err)
		assert.Equal(t, "Budi", res.Nama)
	})

	t.Run("Negative Path - Not Found, Update tidak dipanggil", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows)

		res, err := svc.Update(ctx, 999, &dto.UpdatePegawaiRequest{Nama: "X"}, updatedBy)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Duplicate saat update (23505)", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{ID: 1}, nil)
		mockRepo.On("Update", ctx, mock.Anything).Return(&pgconn.PgError{Code: "23505"})

		res, err := svc.Update(ctx, 1, &dto.UpdatePegawaiRequest{Nama: "Budi"}, updatedBy)

		assert.ErrorIs(t, err, apperror.ErrDuplicateData)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Error DB generic", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		dbErr := errors.New("disk full")
		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{ID: 1}, nil)
		mockRepo.On("Update", ctx, mock.Anything).Return(dbErr)

		res, err := svc.Update(ctx, 1, &dto.UpdatePegawaiRequest{Nama: "Budi"}, updatedBy)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
	})

	t.Run("Behavioral - FindByID dipanggil 2x (verifikasi + ambil ulang)", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{ID: 1}, nil)
		mockRepo.On("Update", ctx, mock.Anything).Return(nil)

		_, err := svc.Update(ctx, 1, &dto.UpdatePegawaiRequest{
			StatusPegawaiID: 1, Nama: "Budi",
		}, updatedBy)
		require.NoError(t, err)

		mockRepo.AssertNumberOfCalls(t, "FindByID", 2)
	})

	t.Run("Behavioral - Update dipanggil tepat 1 kali", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{ID: 1}, nil)
		mockRepo.On("Update", ctx, mock.Anything).Return(nil).Once()

		_, err := svc.Update(ctx, 1, &dto.UpdatePegawaiRequest{
			StatusPegawaiID: 1, Nama: "Budi",
		}, updatedBy)
		require.NoError(t, err)

		mockRepo.AssertNumberOfCalls(t, "Update", 1)
	})

	t.Run("State Transition - Isi TglBerhenti (pensiun)", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		pensiunDate := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
		pensiunStr := "2025-12-31"

		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{ID: 1}, nil).Once()
		mockRepo.On("Update", ctx, mock.MatchedBy(func(p *entity.Pegawai) bool {
			return p.TglBerhenti != nil && p.TglBerhenti.Equal(pensiunDate)
		})).Return(nil)
		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{
			ID: 1, TglBerhenti: ptrTime(pensiunDate),
		}, nil).Once()

		res, err := svc.Update(ctx, 1, &dto.UpdatePegawaiRequest{
			StatusPegawaiID: 1,
			Nama:            "Budi",
			TglBerhenti:     pensiunStr,
		}, updatedBy)

		require.NoError(t, err)
		require.NotNil(t, res.TglBerhenti)
		assert.Equal(t, "2025-12-31", *res.TglBerhenti)
	})

	t.Run("State Transition - Kosongkan TglBerhenti", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{
			ID: 1, TglBerhenti: ptrTime(time.Now()),
		}, nil).Once()
		mockRepo.On("Update", ctx, mock.MatchedBy(func(p *entity.Pegawai) bool {
			return p.TglBerhenti == nil
		})).Return(nil)
		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{
			ID: 1, TglBerhenti: nil,
		}, nil).Once()

		res, err := svc.Update(ctx, 1, &dto.UpdatePegawaiRequest{
			StatusPegawaiID: 1,
			Nama:            "Budi",
			TglBerhenti:     "",
		}, updatedBy)

		require.NoError(t, err)
		assert.Nil(t, res.TglBerhenti)
	})

	t.Run("Negative Path - TglBerhenti format salah", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.Pegawai{ID: 1}, nil)

		res, err := svc.Update(ctx, 1, &dto.UpdatePegawaiRequest{
			StatusPegawaiID: 1,
			Nama:            "Budi",
			TglBerhenti:     "31/12/2025",
		}, updatedBy)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	})
}

// ==========================================================================
// BAGIAN 8: UNIT TEST - DELETE (SoftDelete)
// ==========================================================================
func TestPegawaiService_Delete(t *testing.T) {
	ctx := context.Background()
	const deletedBy = 7

	t.Run("Happy Path - Delete sukses", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("SoftDelete", ctx, 1, deletedBy).Return(nil)

		err := svc.Delete(ctx, 1, deletedBy)

		require.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("SoftDelete", ctx, 999, deletedBy).Return(pgx.ErrNoRows)

		err := svc.Delete(ctx, 999, deletedBy)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})

	t.Run("Negative Path - Foreign key constraint (23503)", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("SoftDelete", ctx, 1, deletedBy).Return(&pgconn.PgError{Code: "23503"})

		err := svc.Delete(ctx, 1, deletedBy)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
	})

	t.Run("Negative Path - Error generic", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		dbErr := errors.New("connection lost")
		mockRepo.On("SoftDelete", ctx, 1, deletedBy).Return(dbErr)

		err := svc.Delete(ctx, 1, deletedBy)

		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Idempotency - Delete dua kali hasilnya sama", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("SoftDelete", ctx, 1, deletedBy).Return(pgx.ErrNoRows)

		err1 := svc.Delete(ctx, 1, deletedBy)
		err2 := svc.Delete(ctx, 1, deletedBy)

		assert.ErrorIs(t, err1, apperror.ErrNotFound)
		assert.ErrorIs(t, err2, apperror.ErrNotFound)
	})

	t.Run("Boundary - ID nol", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("SoftDelete", ctx, 0, deletedBy).Return(pgx.ErrNoRows)

		err := svc.Delete(ctx, 0, deletedBy)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})

	t.Run("Boundary - ID negatif", func(t *testing.T) {
		mockRepo := new(MockPegawaiRepository)
		svc := service.NewPegawaiService(mockRepo, nil)

		mockRepo.On("SoftDelete", ctx, -1, deletedBy).Return(pgx.ErrNoRows)

		err := svc.Delete(ctx, -1, deletedBy)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})
}

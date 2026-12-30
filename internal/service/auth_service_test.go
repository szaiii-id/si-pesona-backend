package service_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/service"
	"si-pesona-backend/internal/utils/hash"
	"si-pesona-backend/internal/utils/token"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ==========================================================================
// MOCK REPOSITORY — User (untuk AuthService)
// ==========================================================================

type UserRepositoryMock struct {
	CreateCallCount          int
	FindByIDCallCount        int
	FindByPegawaiIDCallCount int
	FindByNIPCallCount       int
	FindAllCallCount         int
	UpdateCallCount          int
	UpdatePasswordCallCount  int
	UpdateLastLoginCallCount int
	SoftDeleteCallCount      int

	CreateErr          error
	FindByIDRes        *entity.User
	FindByIDErr        error
	FindByPegawaiIDRes *entity.User
	FindByPegawaiIDErr error
	FindByNIPRes       *entity.User
	FindByNIPErr       error
	FindAllRes         []*entity.User
	FindAllTotal       int
	FindAllErr         error
	UpdateErr          error
	UpdateLastLoginErr error
	SoftDeleteErr      error

	LastCreateArg          *entity.User
	LastFindByNIPArg       string
	LastSearchArg          string
	LastLimitArg           int
	LastOffsetArg          int
	LastUpdateLastLoginArg int
	LastSoftDeleteID       int
	LastSoftDeleteBy       int
}

func (m *UserRepositoryMock) Create(ctx context.Context, user *entity.User) error {
	m.CreateCallCount++
	m.LastCreateArg = user
	if m.CreateErr == nil {
		user.ID = 1
	}
	return m.CreateErr
}

func (m *UserRepositoryMock) FindByID(ctx context.Context, id int) (*entity.User, error) {
	m.FindByIDCallCount++
	return m.FindByIDRes, m.FindByIDErr
}

func (m *UserRepositoryMock) FindByPegawaiID(ctx context.Context, pegawaiID int) (*entity.User, error) {
	m.FindByPegawaiIDCallCount++
	return m.FindByPegawaiIDRes, m.FindByPegawaiIDErr
}

func (m *UserRepositoryMock) FindByNIP(ctx context.Context, nip string) (*entity.User, error) {
	m.FindByNIPCallCount++
	m.LastFindByNIPArg = nip
	return m.FindByNIPRes, m.FindByNIPErr
}

func (m *UserRepositoryMock) FindAll(ctx context.Context, search string, limit, offset int) ([]*entity.User, int, error) {
	m.FindAllCallCount++
	m.LastSearchArg = search
	m.LastLimitArg = limit
	m.LastOffsetArg = offset
	return m.FindAllRes, m.FindAllTotal, m.FindAllErr
}

func (m *UserRepositoryMock) Update(ctx context.Context, user *entity.User) error {
	m.UpdateCallCount++
	return m.UpdateErr
}

func (m *UserRepositoryMock) UpdatePassword(ctx context.Context, id int, hashedPassword string, mustChange bool) error {
	m.UpdatePasswordCallCount++
	return m.UpdateErr
}

func (m *UserRepositoryMock) UpdateLastLogin(ctx context.Context, id int) error {
	m.UpdateLastLoginCallCount++
	m.LastUpdateLastLoginArg = id
	return m.UpdateLastLoginErr
}

func (m *UserRepositoryMock) SoftDelete(ctx context.Context, id, deletedBy int) error {
	m.SoftDeleteCallCount++
	m.LastSoftDeleteID = id
	m.LastSoftDeleteBy = deletedBy
	return m.SoftDeleteErr
}

// ==========================================
// METHOD BARU — USER MANAGEMENT (agar implement UserRepository)
// ==========================================

func (m *UserRepositoryMock) FindAllWithFilter(
	ctx context.Context,
	search, role string,
	isActive *bool,
	limit, offset int,
) ([]*entity.User, int, error) {
	m.FindAllCallCount++
	m.LastSearchArg = search
	m.LastLimitArg = limit
	m.LastOffsetArg = offset
	return m.FindAllRes, m.FindAllTotal, m.FindAllErr
}

func (m *UserRepositoryMock) UpdateRole(ctx context.Context, id int, role string, updatedBy int) error {
	return nil
}

func (m *UserRepositoryMock) UpdateStatus(ctx context.Context, id int, isActive bool, updatedBy int) error {
	return nil
}

func (m *UserRepositoryMock) ResetPassword(
	ctx context.Context,
	id int,
	hashedPassword string,
	mustChange bool,
	updatedBy int,
) error {
	return nil
}

func (m *UserRepositoryMock) FindPegawaiWithoutUser(
	ctx context.Context,
	search string,
	limit int,
) ([]*entity.Pegawai, error) {
	return nil, nil
}

func (m *UserRepositoryMock) CountByRole(ctx context.Context, role string) (int, error) {
	return 0, nil
}

type RefreshTokenRepositoryMock struct {
	Created       []*entity.RefreshToken
	FindRes       *entity.RefreshToken
	FindErr       error
	RotateErr     error
	RotatedNext   *entity.RefreshToken
	RevokedFamily string
}

func (m *RefreshTokenRepositoryMock) Create(ctx context.Context, token *entity.RefreshToken) error {
	token.ID = int64(len(m.Created) + 1)
	m.Created = append(m.Created, token)
	return nil
}
func (m *RefreshTokenRepositoryMock) FindByHash(ctx context.Context, hash string) (*entity.RefreshToken, error) {
	if m.FindErr != nil {
		return nil, m.FindErr
	}
	if m.FindRes != nil {
		return m.FindRes, nil
	}
	return nil, pgx.ErrNoRows
}
func (m *RefreshTokenRepositoryMock) Rotate(ctx context.Context, oldID int64, next *entity.RefreshToken) error {
	m.RotatedNext = next
	return m.RotateErr
}
func (m *RefreshTokenRepositoryMock) RevokeByHash(ctx context.Context, hash string) error { return nil }
func (m *RefreshTokenRepositoryMock) RevokeFamily(ctx context.Context, familyID string) error {
	m.RevokedFamily = familyID
	return nil
}
func (m *RefreshTokenRepositoryMock) RevokeAllByUser(ctx context.Context, userID int) error {
	return nil
}

func newTestAuthService(repo *UserRepositoryMock) service.AuthService {
	return service.NewAuthService(repo, &RefreshTokenRepositoryMock{})
}

// ==========================================================================
// LOGIN
// ==========================================================================

func TestAuthService_Login(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret-minimal-32-karakter-panjang")
	os.Setenv("JWT_EXPIRY_HOURS", "24")
	defer func() {
		os.Unsetenv("JWT_SECRET")
		os.Unsetenv("JWT_EXPIRY_HOURS")
	}()

	ctx := context.Background()

	t.Run("Negative Path - NIP tidak ada → ErrUnauthorized (generik)", func(t *testing.T) {
		repo := &UserRepositoryMock{FindByNIPErr: pgx.ErrNoRows}
		svc := newTestAuthService(repo)

		res, err := svc.Login(ctx, &dto.LoginRequest{
			NIP:      "999999999999999999",
			Password: "apa-saja",
		})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrUnauthorized)
	})

	t.Run("Negative Path - NIP kosong di-trim → tidak ketemu → ErrUnauthorized", func(t *testing.T) {
		repo := &UserRepositoryMock{FindByNIPErr: pgx.ErrNoRows}
		svc := newTestAuthService(repo)

		res, err := svc.Login(ctx, &dto.LoginRequest{
			NIP:      "   ",
			Password: "x",
		})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrUnauthorized)
	})

	t.Run("Negative Path - User tidak aktif → ErrForbidden", func(t *testing.T) {
		repo := &UserRepositoryMock{
			FindByNIPRes: &entity.User{
				ID: 1, PegawaiID: 1, NIP: "199001012015011001",
				Password: "$2a$10$invalid", Role: "pegawai", IsActive: false,
			},
		}
		svc := newTestAuthService(repo)

		res, err := svc.Login(ctx, &dto.LoginRequest{
			NIP: "199001012015011001", Password: "rahasia123",
		})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrForbidden)
	})

	t.Run("Negative Path - Password salah → ErrUnauthorized", func(t *testing.T) {
		hashed, _ := hash.HashPassword("rahasia123")

		repo := &UserRepositoryMock{
			FindByNIPRes: &entity.User{
				ID: 1, PegawaiID: 1, NIP: "199001012015011001",
				Password: hashed, Role: "admin", IsActive: true,
			},
		}
		svc := newTestAuthService(repo)

		res, err := svc.Login(ctx, &dto.LoginRequest{
			NIP: "199001012015011001", Password: "password-salah",
		})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrUnauthorized)
	})

	t.Run("Happy Path - Login sukses dapat token", func(t *testing.T) {
		hashed, _ := hash.HashPassword("rahasia123")

		repo := &UserRepositoryMock{
			FindByNIPRes: &entity.User{
				ID: 1, PegawaiID: 1, NIP: "199001012015011001",
				Password: hashed, Role: "admin", IsActive: true,
			},
		}
		svc := newTestAuthService(repo)

		res, err := svc.Login(ctx, &dto.LoginRequest{
			NIP: "199001012015011001", Password: "rahasia123",
		})

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.NotEmpty(t, res.AccessToken)
		assert.NotEmpty(t, res.RefreshToken)
		assert.Equal(t, "199001012015011001", res.User.NIP)
		assert.Equal(t, "admin", res.User.Role)
		assert.Equal(t, 1, repo.UpdateLastLoginCallCount)
		assert.Equal(t, 1, repo.LastUpdateLastLoginArg)
	})

	t.Run("Happy Path - NIP di-trim sebelum lookup", func(t *testing.T) {
		hashed, _ := hash.HashPassword("rahasia123")

		repo := &UserRepositoryMock{
			FindByNIPRes: &entity.User{
				ID: 1, PegawaiID: 1, NIP: "199001012015011001",
				Password: hashed, Role: "admin", IsActive: true,
			},
		}
		svc := newTestAuthService(repo)

		_, err := svc.Login(ctx, &dto.LoginRequest{
			NIP: "  199001012015011001  ", Password: "rahasia123",
		})

		require.NoError(t, err)
		assert.Equal(t, "199001012015011001", repo.LastFindByNIPArg)
	})
}

// ==========================================================================
// CHANGE PASSWORD
// ==========================================================================

func TestAuthService_ChangePassword(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Ganti password berhasil", func(t *testing.T) {
		hashed, _ := hash.HashPassword("rahasia123")

		repo := &UserRepositoryMock{
			FindByIDRes: &entity.User{
				ID: 1, PegawaiID: 1, NIP: "199001012015011001",
				Password: hashed, Role: "admin", IsActive: true,
				MustChangePassword: true,
			},
		}
		svc := newTestAuthService(repo)

		req := &dto.ChangePasswordRequest{
			OldPassword: "rahasia123",
			NewPassword: "rahasia456",
		}

		err := svc.ChangePassword(ctx, 1, req)

		require.NoError(t, err)
		assert.Equal(t, 1, repo.UpdatePasswordCallCount)
	})

	t.Run("Negative Path - User tidak ditemukan", func(t *testing.T) {
		repo := &UserRepositoryMock{FindByIDErr: pgx.ErrNoRows}
		svc := newTestAuthService(repo)

		req := &dto.ChangePasswordRequest{
			OldPassword: "rahasia123",
			NewPassword: "rahasia456",
		}

		err := svc.ChangePassword(ctx, 9999, req)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})

	t.Run("Negative Path - Password lama salah", func(t *testing.T) {
		hashed, _ := hash.HashPassword("rahasia123")

		repo := &UserRepositoryMock{
			FindByIDRes: &entity.User{
				ID: 1, PegawaiID: 1, Password: hashed, IsActive: true,
			},
		}
		svc := newTestAuthService(repo)

		req := &dto.ChangePasswordRequest{
			OldPassword: "password-salah",
			NewPassword: "rahasia456",
		}

		err := svc.ChangePassword(ctx, 1, req)

		assert.ErrorIs(t, err, apperror.ErrUnauthorized)
	})

	t.Run("Negative Path - Error DB saat update", func(t *testing.T) {
		hashed, _ := hash.HashPassword("rahasia123")
		dbErr := errors.New("connection refused")

		repo := &UserRepositoryMock{
			FindByIDRes: &entity.User{
				ID: 1, PegawaiID: 1, Password: hashed, IsActive: true,
			},
			UpdateErr: dbErr,
		}
		svc := newTestAuthService(repo)

		req := &dto.ChangePasswordRequest{
			OldPassword: "rahasia123",
			NewPassword: "rahasia456",
		}

		err := svc.ChangePassword(ctx, 1, req)

		assert.ErrorIs(t, err, dbErr)
	})
}

// ==========================================================================
// GET BY ID
// ==========================================================================

func TestAuthService_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Ditemukan", func(t *testing.T) {
		repo := &UserRepositoryMock{
			FindByIDRes: &entity.User{
				ID: 1, PegawaiID: 1, NIP: "111", Nama: "A", Role: "admin", IsActive: true,
			},
		}
		svc := newTestAuthService(repo)

		res, err := svc.GetByID(ctx, 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, "111", res.NIP)
	})

	t.Run("Negative Path - Tidak ditemukan", func(t *testing.T) {
		repo := &UserRepositoryMock{FindByIDErr: pgx.ErrNoRows}
		svc := newTestAuthService(repo)

		res, err := svc.GetByID(ctx, 9999)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})
}

// ==========================================================================
// GET ALL (Pagination + Search)
// ==========================================================================

func TestAuthService_GetAll(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Default page=1, limit=10", func(t *testing.T) {
		repo := &UserRepositoryMock{
			FindAllRes: []*entity.User{
				{ID: 1, PegawaiID: 1, NIP: "111", Nama: "User 1", Role: "admin", IsActive: true},
				{ID: 2, PegawaiID: 2, NIP: "222", Nama: "User 2", Role: "pegawai", IsActive: true},
			},
			FindAllTotal: 2,
		}
		svc := newTestAuthService(repo)

		res, err := svc.GetAll(ctx, "", 0, 0)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Len(t, res.Data, 2)
		assert.Equal(t, 1, res.Pagination.Page)
		assert.Equal(t, 10, res.Pagination.Limit)
		assert.Equal(t, 2, res.Pagination.Total)
		assert.Equal(t, 1, res.Pagination.TotalPages)
	})

	t.Run("Happy Path - Pagination page=2, limit=5", func(t *testing.T) {
		repo := &UserRepositoryMock{
			FindAllRes:   []*entity.User{},
			FindAllTotal: 12,
		}
		svc := newTestAuthService(repo)

		res, err := svc.GetAll(ctx, "", 2, 5)

		require.NoError(t, err)
		assert.Equal(t, 2, res.Pagination.Page)
		assert.Equal(t, 5, res.Pagination.Limit)
		assert.Equal(t, 12, res.Pagination.Total)
		assert.Equal(t, 3, res.Pagination.TotalPages)
		assert.Equal(t, 5, repo.LastOffsetArg)
		assert.Equal(t, 5, repo.LastLimitArg)
	})

	t.Run("Boundary - limit > 100 di-cap ke 100", func(t *testing.T) {
		repo := &UserRepositoryMock{FindAllTotal: 0}
		svc := newTestAuthService(repo)

		res, err := svc.GetAll(ctx, "", 1, 500)

		require.NoError(t, err)
		assert.Equal(t, 100, res.Pagination.Limit)
		assert.Equal(t, 100, repo.LastLimitArg)
	})

	t.Run("Boundary - page negatif → default 1", func(t *testing.T) {
		repo := &UserRepositoryMock{FindAllTotal: 0}
		svc := newTestAuthService(repo)

		res, err := svc.GetAll(ctx, "", -5, 10)

		require.NoError(t, err)
		assert.Equal(t, 1, res.Pagination.Page)
		assert.Equal(t, 0, repo.LastOffsetArg)
	})

	t.Run("Happy Path - Search di-trim", func(t *testing.T) {
		repo := &UserRepositoryMock{FindAllTotal: 0}
		svc := newTestAuthService(repo)

		_, _ = svc.GetAll(ctx, "  admin  ", 1, 10)

		assert.Equal(t, "admin", repo.LastSearchArg)
	})

	t.Run("Edge Case - Total 0 → total_pages 0", func(t *testing.T) {
		repo := &UserRepositoryMock{FindAllRes: []*entity.User{}, FindAllTotal: 0}
		svc := newTestAuthService(repo)

		res, err := svc.GetAll(ctx, "", 1, 10)

		require.NoError(t, err)
		assert.Empty(t, res.Data)
		assert.Equal(t, 0, res.Pagination.TotalPages)
	})

	t.Run("Negative Path - Error DB", func(t *testing.T) {
		dbErr := errors.New("query failed")
		repo := &UserRepositoryMock{FindAllErr: dbErr}
		svc := newTestAuthService(repo)

		res, err := svc.GetAll(ctx, "", 1, 10)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, dbErr)
	})
}

// ==========================================================================
// REFRESH & AUTHENTICATE
// ==========================================================================

func TestAuthService_Refresh(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret-minimal-32-karakter-panjang")
	defer os.Unsetenv("JWT_SECRET")
	ctx := context.Background()

	t.Run("Happy Path - rotasi refresh token", func(t *testing.T) {
		userRepo := &UserRepositoryMock{
			FindByIDRes: &entity.User{
				ID: 1, PegawaiID: 1, NIP: "111", Role: "admin", IsActive: true, TokenVersion: 2,
			},
		}
		refreshRepo := &RefreshTokenRepositoryMock{
			FindRes: &entity.RefreshToken{
				ID: 10, UserID: 1, FamilyID: "family-1",
				TokenHash: token.HashRefreshToken("refresh-lama"),
				ExpiresAt: time.Now().Add(time.Hour),
			},
		}
		svc := service.NewAuthService(userRepo, refreshRepo)

		res, err := svc.Refresh(ctx, "refresh-lama")
		require.NoError(t, err)
		require.NotNil(t, res)
		assert.NotEmpty(t, res.AccessToken)
		assert.NotEmpty(t, res.RefreshToken)
		assert.NotEqual(t, "refresh-lama", res.RefreshToken)
		require.NotNil(t, refreshRepo.RotatedNext)
		assert.Equal(t, "family-1", refreshRepo.RotatedNext.FamilyID)
	})

	t.Run("Negative Path - token sudah dicabut memicu pencabutan family", func(t *testing.T) {
		now := time.Now()
		userRepo := &UserRepositoryMock{}
		refreshRepo := &RefreshTokenRepositoryMock{
			FindRes: &entity.RefreshToken{
				ID: 10, UserID: 1, FamilyID: "family-1",
				TokenHash: token.HashRefreshToken("refresh-lama"),
				ExpiresAt: now.Add(time.Hour), RevokedAt: &now,
			},
		}
		svc := service.NewAuthService(userRepo, refreshRepo)

		_, err := svc.Refresh(ctx, "refresh-lama")
		assert.ErrorIs(t, err, apperror.ErrUnauthorized)
		assert.Equal(t, "family-1", refreshRepo.RevokedFamily)
	})

	t.Run("Negative Path - token kedaluwarsa", func(t *testing.T) {
		refreshRepo := &RefreshTokenRepositoryMock{
			FindRes: &entity.RefreshToken{
				ID: 10, UserID: 1, FamilyID: "family-1",
				ExpiresAt: time.Now().Add(-time.Hour),
			},
		}
		svc := service.NewAuthService(&UserRepositoryMock{}, refreshRepo)
		_, err := svc.Refresh(ctx, "refresh-lama")
		assert.ErrorIs(t, err, apperror.ErrUnauthorized)
	})
}

func TestAuthService_Authenticate(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret-minimal-32-karakter-panjang")
	defer os.Unsetenv("JWT_SECRET")
	ctx := context.Background()

	access, err := token.GenerateToken(1, "111", "admin", 3)
	require.NoError(t, err)

	t.Run("Happy Path - token valid dan versi cocok", func(t *testing.T) {
		userRepo := &UserRepositoryMock{
			FindByIDRes: &entity.User{
				ID: 1, PegawaiID: 7, NIP: "111", Nama: "Admin", Role: "admin",
				IsActive: true, TokenVersion: 3,
			},
		}
		svc := service.NewAuthService(userRepo, &RefreshTokenRepositoryMock{})
		principal, err := svc.Authenticate(ctx, access)
		require.NoError(t, err)
		assert.Equal(t, 1, principal.ID)
		assert.Equal(t, 7, principal.PegawaiID)
		assert.Equal(t, "admin", principal.Role)
	})

	t.Run("Negative Path - token_version berubah", func(t *testing.T) {
		userRepo := &UserRepositoryMock{
			FindByIDRes: &entity.User{
				ID: 1, PegawaiID: 7, Role: "admin", IsActive: true, TokenVersion: 4,
			},
		}
		svc := service.NewAuthService(userRepo, &RefreshTokenRepositoryMock{})
		_, err := svc.Authenticate(ctx, access)
		assert.ErrorIs(t, err, apperror.ErrUnauthorized)
	})

	t.Run("Negative Path - user nonaktif", func(t *testing.T) {
		userRepo := &UserRepositoryMock{
			FindByIDRes: &entity.User{
				ID: 1, PegawaiID: 7, Role: "admin", IsActive: false, TokenVersion: 3,
			},
		}
		svc := service.NewAuthService(userRepo, &RefreshTokenRepositoryMock{})
		_, err := svc.Authenticate(ctx, access)
		assert.ErrorIs(t, err, apperror.ErrForbidden)
	})
}

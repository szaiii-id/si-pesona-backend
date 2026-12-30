package service_test

import (
	"context"
	"errors"
	"testing"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/service"
	"si-pesona-backend/internal/utils/hash"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ==========================================================================
// MOCK REPOSITORY — User (implement LENGKAP repository.UserRepository)
// ==========================================================================

type UserRepositoryMockFull struct {
	// === Call counters ===
	CreateCallCount          int
	FindByIDCallCount        int
	FindByPegawaiIDCallCount int
	FindByNIPCallCount       int
	FindAllCallCount         int
	UpdateCallCount          int
	UpdateLastLoginCallCount int
	SoftDeleteCallCount      int

	// === New method counters ===
	FindAllWithFilterCallCount      int
	UpdateRoleCallCount             int
	UpdateStatusCallCount           int
	ResetPasswordCallCount          int
	FindPegawaiWithoutUserCallCount int
	CountByRoleCallCount            int

	// === Return values ===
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

	// === New method return values ===
	FindAllWithFilterRes      []*entity.User
	FindAllWithFilterTotal    int
	FindAllWithFilterErr      error
	UpdateRoleErr             error
	UpdateStatusErr           error
	ResetPasswordErr          error
	FindPegawaiWithoutUserRes []*entity.Pegawai
	FindPegawaiWithoutUserErr error
	CountByRoleRes            int
	CountByRoleErr            error

	// === Last args ===
	LastCreateArg               *entity.User
	LastFindByPegawaiIDArg      int
	LastSearchArg               string
	LastRoleArg                 string
	LastIsActiveArg             *bool
	LastLimitArg                int
	LastOffsetArg               int
	LastUpdateRoleID            int
	LastUpdateRoleRole          string
	LastUpdateStatusID          int
	LastUpdateStatusIsActive    bool
	LastResetPasswordID         int
	LastResetPasswordHash       string
	LastResetPasswordMustChange bool
	LastCountByRoleArg          string
	LastSoftDeleteID            int
	LastSoftDeleteBy            int
}

// === Existing methods ===
func (m *UserRepositoryMockFull) Create(ctx context.Context, user *entity.User) error {
	m.CreateCallCount++
	m.LastCreateArg = user
	if m.CreateErr == nil {
		user.ID = 1
	}
	return m.CreateErr
}

func (m *UserRepositoryMockFull) FindByID(ctx context.Context, id int) (*entity.User, error) {
	m.FindByIDCallCount++
	return m.FindByIDRes, m.FindByIDErr
}

func (m *UserRepositoryMockFull) FindByPegawaiID(ctx context.Context, pegawaiID int) (*entity.User, error) {
	m.FindByPegawaiIDCallCount++
	m.LastFindByPegawaiIDArg = pegawaiID
	return m.FindByPegawaiIDRes, m.FindByPegawaiIDErr
}

func (m *UserRepositoryMockFull) FindByNIP(ctx context.Context, nip string) (*entity.User, error) {
	m.FindByNIPCallCount++
	return m.FindByNIPRes, m.FindByNIPErr
}

func (m *UserRepositoryMockFull) FindAll(ctx context.Context, search string, limit, offset int) ([]*entity.User, int, error) {
	m.FindAllCallCount++
	return m.FindAllRes, m.FindAllTotal, m.FindAllErr
}

func (m *UserRepositoryMockFull) Update(ctx context.Context, user *entity.User) error {
	m.UpdateCallCount++
	return m.UpdateErr
}

func (m *UserRepositoryMockFull) UpdatePassword(ctx context.Context, id int, hashedPassword string, mustChange bool) error {
	return m.UpdateErr
}

func (m *UserRepositoryMockFull) UpdateLastLogin(ctx context.Context, id int) error {
	m.UpdateLastLoginCallCount++
	return m.UpdateLastLoginErr
}

func (m *UserRepositoryMockFull) SoftDelete(ctx context.Context, id, deletedBy int) error {
	m.SoftDeleteCallCount++
	m.LastSoftDeleteID = id
	m.LastSoftDeleteBy = deletedBy
	return m.SoftDeleteErr
}

// === New methods ===
func (m *UserRepositoryMockFull) FindAllWithFilter(ctx context.Context, search, role string, isActive *bool, limit, offset int) ([]*entity.User, int, error) {
	m.FindAllWithFilterCallCount++
	m.LastSearchArg = search
	m.LastRoleArg = role
	m.LastIsActiveArg = isActive
	m.LastLimitArg = limit
	m.LastOffsetArg = offset
	return m.FindAllWithFilterRes, m.FindAllWithFilterTotal, m.FindAllWithFilterErr
}

func (m *UserRepositoryMockFull) UpdateRole(ctx context.Context, id int, role string, updatedBy int) error {
	m.UpdateRoleCallCount++
	m.LastUpdateRoleID = id
	m.LastUpdateRoleRole = role
	return m.UpdateRoleErr
}

func (m *UserRepositoryMockFull) UpdateStatus(ctx context.Context, id int, isActive bool, updatedBy int) error {
	m.UpdateStatusCallCount++
	m.LastUpdateStatusID = id
	m.LastUpdateStatusIsActive = isActive
	return m.UpdateStatusErr
}

func (m *UserRepositoryMockFull) ResetPassword(ctx context.Context, id int, hashedPassword string, mustChange bool, updatedBy int) error {
	m.ResetPasswordCallCount++
	m.LastResetPasswordID = id
	m.LastResetPasswordHash = hashedPassword
	m.LastResetPasswordMustChange = mustChange
	return m.ResetPasswordErr
}

func (m *UserRepositoryMockFull) FindPegawaiWithoutUser(ctx context.Context, search string, limit int) ([]*entity.Pegawai, error) {
	m.FindPegawaiWithoutUserCallCount++
	return m.FindPegawaiWithoutUserRes, m.FindPegawaiWithoutUserErr
}

func (m *UserRepositoryMockFull) CountByRole(ctx context.Context, role string) (int, error) {
	m.CountByRoleCallCount++
	m.LastCountByRoleArg = role
	return m.CountByRoleRes, m.CountByRoleErr
}

// ==========================================================================
// MOCK REPOSITORY — AuditUser
// ==========================================================================

type AuditUserRepositoryMock struct {
	CreateCallCount       int
	FindByUserIDCallCount int
	FindAllCallCount      int

	CreateErr       error
	FindByUserIDRes []*entity.AuditUser
	FindByUserIDErr error
	FindAllRes      []*entity.AuditUser
	FindAllTotal    int
	FindAllErr      error

	LastCreateArg       *entity.AuditUser
	LastFindByUserIDArg int
}

func (m *AuditUserRepositoryMock) Create(ctx context.Context, audit *entity.AuditUser) error {
	m.CreateCallCount++
	m.LastCreateArg = audit
	if m.CreateErr == nil {
		audit.ID = 1
	}
	return m.CreateErr
}

func (m *AuditUserRepositoryMock) FindByUserID(ctx context.Context, userID int) ([]*entity.AuditUser, error) {
	m.FindByUserIDCallCount++
	m.LastFindByUserIDArg = userID
	return m.FindByUserIDRes, m.FindByUserIDErr
}

func (m *AuditUserRepositoryMock) FindAll(ctx context.Context, limit, offset int) ([]*entity.AuditUser, int, error) {
	m.FindAllCallCount++
	return m.FindAllRes, m.FindAllTotal, m.FindAllErr
}

// ==========================================================================
// HELPER
// ==========================================================================

func newUserService(
	userRepo *UserRepositoryMockFull,
	auditRepo *AuditUserRepositoryMock,
) service.UserService {
	return service.NewUserService(userRepo, auditRepo)
}

// ==========================================================================
// GET ALL WITH FILTER
// ==========================================================================

func TestUserService_GetAllWithFilter(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Tanpa filter", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{
			FindAllWithFilterRes: []*entity.User{
				{ID: 1, PegawaiID: 1, NIP: "111", Nama: "A", Role: "admin", IsActive: true},
				{ID: 2, PegawaiID: 2, NIP: "222", Nama: "B", Role: "pegawai", IsActive: true},
			},
			FindAllWithFilterTotal: 2,
		}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		res, err := svc.GetAllWithFilter(ctx, "", "", nil, 1, 10)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Len(t, res.Data, 2)
		assert.Equal(t, 2, res.Pagination.Total)
	})

	t.Run("Happy Path - Filter role", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{
			FindAllWithFilterRes: []*entity.User{
				{ID: 1, PegawaiID: 1, NIP: "111", Nama: "A", Role: "admin", IsActive: true},
			},
			FindAllWithFilterTotal: 1,
		}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		res, err := svc.GetAllWithFilter(ctx, "", "admin", nil, 1, 10)

		require.NoError(t, err)
		assert.Equal(t, "admin", userRepo.LastRoleArg)
		assert.Len(t, res.Data, 1)
	})

	t.Run("Happy Path - Filter is_active", func(t *testing.T) {
		active := true
		userRepo := &UserRepositoryMockFull{
			FindAllWithFilterRes:   []*entity.User{},
			FindAllWithFilterTotal: 0,
		}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		_, err := svc.GetAllWithFilter(ctx, "", "", &active, 1, 10)

		require.NoError(t, err)
		require.NotNil(t, userRepo.LastIsActiveArg)
		assert.True(t, *userRepo.LastIsActiveArg)
	})

	t.Run("Negative Path - Role tidak valid", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		res, err := svc.GetAllWithFilter(ctx, "", "invalid-role", nil, 1, 10)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Equal(t, 0, userRepo.FindAllWithFilterCallCount, "repo tidak boleh dipanggil")
	})

	t.Run("Negative Path - Error DB", func(t *testing.T) {
		dbErr := errors.New("query failed")
		userRepo := &UserRepositoryMockFull{FindAllWithFilterErr: dbErr}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		res, err := svc.GetAllWithFilter(ctx, "", "", nil, 1, 10)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Boundary - Pagination di-normalize", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{FindAllWithFilterTotal: 0}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		_, _ = svc.GetAllWithFilter(ctx, "", "", nil, 0, 0)

		// page=0, limit=0 → di-normalize ke page=1, limit=10 → offset=0
		assert.Equal(t, 10, userRepo.LastLimitArg)
		assert.Equal(t, 0, userRepo.LastOffsetArg)
	})
}

// ==========================================================================
// GET BY ID
// ==========================================================================

func TestUserService_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Ditemukan", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{
			FindByIDRes: &entity.User{
				ID: 1, PegawaiID: 1, NIP: "111", Nama: "A", Role: "admin", IsActive: true,
			},
		}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		res, err := svc.GetByID(ctx, 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, "111", res.NIP)
	})

	t.Run("Negative Path - Tidak ditemukan", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{FindByIDErr: pgx.ErrNoRows}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		res, err := svc.GetByID(ctx, 9999)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})
}

// ==========================================================================
// CREATE
// ==========================================================================

func TestUserService_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Berhasil bikin user", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{
			FindByPegawaiIDErr: pgx.ErrNoRows,
			FindByIDRes: &entity.User{
				ID: 1, PegawaiID: 5, NIP: "555", Nama: "Budi", Role: "pegawai", IsActive: true,
			},
		}
		auditRepo := &AuditUserRepositoryMock{}
		svc := newUserService(userRepo, auditRepo)

		req := &dto.CreateUserRequest{
			PegawaiID: 5,
			Role:      "pegawai",
			Password:  "rahasia123",
		}

		res, err := svc.Create(ctx, req, 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 1, userRepo.CreateCallCount)
		assert.Equal(t, 1, userRepo.FindByIDCallCount)
		assert.Equal(t, 1, auditRepo.CreateCallCount, "audit log harus ditulis")
		assert.Equal(t, "create", auditRepo.LastCreateArg.Action)
		assert.True(t, userRepo.LastCreateArg.MustChangePassword, "must_change_password harus true")
	})

	t.Run("Negative Path - Role tidak valid", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		req := &dto.CreateUserRequest{
			PegawaiID: 5,
			Role:      "invalid",
			Password:  "rahasia123",
		}

		res, err := svc.Create(ctx, req, 1)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Equal(t, 0, userRepo.CreateCallCount)
	})

	t.Run("Negative Path - Pegawai sudah punya user → ErrDuplicateData", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{
			FindByPegawaiIDRes: &entity.User{ID: 99, PegawaiID: 5},
		}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		req := &dto.CreateUserRequest{
			PegawaiID: 5,
			Role:      "pegawai",
			Password:  "rahasia123",
		}

		res, err := svc.Create(ctx, req, 1)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrDuplicateData)
		assert.Equal(t, 0, userRepo.CreateCallCount, "repo Create tidak boleh dipanggil")
	})

	t.Run("Negative Path - Error DB saat Create", func(t *testing.T) {
		dbErr := errors.New("insert failed")
		userRepo := &UserRepositoryMockFull{
			FindByPegawaiIDErr: pgx.ErrNoRows,
			CreateErr:          dbErr,
		}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		req := &dto.CreateUserRequest{
			PegawaiID: 5,
			Role:      "pegawai",
			Password:  "rahasia123",
		}

		res, err := svc.Create(ctx, req, 1)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, dbErr)
	})
}

// ==========================================================================
// UPDATE
// ==========================================================================

func TestUserService_Update(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Update role berhasil", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{
			FindByIDRes: &entity.User{
				ID: 5, PegawaiID: 5, NIP: "555", Role: "pegawai", IsActive: true,
			},
			CountByRoleRes: 5,
		}
		auditRepo := &AuditUserRepositoryMock{}
		svc := newUserService(userRepo, auditRepo)

		req := &dto.UpdateUserRequest{Role: "operator"}
		res, err := svc.Update(ctx, 5, req, 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 1, userRepo.UpdateRoleCallCount)
		assert.Equal(t, "operator", userRepo.LastUpdateRoleRole)
		assert.Equal(t, 1, auditRepo.CreateCallCount)
		assert.Equal(t, "update_role", auditRepo.LastCreateArg.Action)
	})

	t.Run("Happy Path - Update status berhasil (deactivate)", func(t *testing.T) {
		isActiveFalse := false
		userRepo := &UserRepositoryMockFull{
			FindByIDRes: &entity.User{
				ID: 5, PegawaiID: 5, Role: "pegawai", IsActive: true,
			},
		}
		auditRepo := &AuditUserRepositoryMock{}
		svc := newUserService(userRepo, auditRepo)

		req := &dto.UpdateUserRequest{Role: "pegawai", IsActive: &isActiveFalse}
		res, err := svc.Update(ctx, 5, req, 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 1, userRepo.UpdateStatusCallCount)
		assert.False(t, userRepo.LastUpdateStatusIsActive)
		assert.Equal(t, "deactivate", auditRepo.LastCreateArg.Action)
	})

	t.Run("Happy Path - Update status berhasil (activate)", func(t *testing.T) {
		isActiveTrue := true
		userRepo := &UserRepositoryMockFull{
			FindByIDRes: &entity.User{
				ID: 5, Role: "pegawai", IsActive: false,
			},
		}
		auditRepo := &AuditUserRepositoryMock{}
		svc := newUserService(userRepo, auditRepo)

		req := &dto.UpdateUserRequest{Role: "pegawai", IsActive: &isActiveTrue}
		res, err := svc.Update(ctx, 5, req, 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 1, userRepo.UpdateStatusCallCount)
		assert.True(t, userRepo.LastUpdateStatusIsActive)
		assert.Equal(t, "activate", auditRepo.LastCreateArg.Action)
	})

	t.Run("Negative Path - Admin terakhir tidak bisa di-demote", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{
			FindByIDRes: &entity.User{
				ID: 1, PegawaiID: 1, Role: "admin", IsActive: true,
			},
			CountByRoleRes: 1,
		}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		req := &dto.UpdateUserRequest{Role: "pegawai"}
		res, err := svc.Update(ctx, 1, req, 1)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Equal(t, 0, userRepo.UpdateRoleCallCount)
	})

	t.Run("Negative Path - Admin terakhir tidak bisa dinonaktifkan", func(t *testing.T) {
		isActiveFalse := false
		userRepo := &UserRepositoryMockFull{
			FindByIDRes: &entity.User{
				ID: 1, Role: "admin", IsActive: true,
			},
			CountByRoleRes: 1,
		}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		req := &dto.UpdateUserRequest{Role: "admin", IsActive: &isActiveFalse}
		res, err := svc.Update(ctx, 1, req, 1)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
	})

	t.Run("Negative Path - Role tidak valid", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{
			FindByIDRes: &entity.User{ID: 5, Role: "pegawai", IsActive: true},
		}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		req := &dto.UpdateUserRequest{Role: "invalid"}
		res, err := svc.Update(ctx, 5, req, 1)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
	})

	t.Run("Negative Path - User tidak ditemukan", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{FindByIDErr: pgx.ErrNoRows}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		req := &dto.UpdateUserRequest{Role: "pegawai"}
		res, err := svc.Update(ctx, 9999, req, 1)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})

	t.Run("Behavioral - Tidak ada perubahan, tidak update", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{
			FindByIDRes: &entity.User{ID: 5, Role: "pegawai", IsActive: true},
		}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		req := &dto.UpdateUserRequest{Role: "pegawai"}
		_, err := svc.Update(ctx, 5, req, 1)

		require.NoError(t, err)
		assert.Equal(t, 0, userRepo.UpdateRoleCallCount, "role sama, tidak update")
		assert.Equal(t, 0, userRepo.UpdateStatusCallCount, "status tidak berubah")
	})
}

// ==========================================================================
// RESET PASSWORD
// ==========================================================================

func TestUserService_ResetPassword(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Reset password berhasil", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{
			FindByIDRes: &entity.User{ID: 5, Role: "pegawai", IsActive: true},
		}
		auditRepo := &AuditUserRepositoryMock{}
		svc := newUserService(userRepo, auditRepo)

		req := &dto.ResetPasswordRequest{
			NewPassword:        "newpass123",
			MustChangePassword: true,
		}

		err := svc.ResetPassword(ctx, 5, req, 1)

		require.NoError(t, err)
		assert.Equal(t, 1, userRepo.ResetPasswordCallCount)
		assert.Equal(t, 5, userRepo.LastResetPasswordID)
		assert.True(t, userRepo.LastResetPasswordMustChange)
		assert.Equal(t, 1, auditRepo.CreateCallCount)
		assert.Equal(t, "reset_password", auditRepo.LastCreateArg.Action)
	})

	t.Run("Happy Path - Password di-hash", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{
			FindByIDRes: &entity.User{ID: 5, Role: "pegawai", IsActive: true},
		}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		req := &dto.ResetPasswordRequest{
			NewPassword:        "newpass123",
			MustChangePassword: true,
		}

		err := svc.ResetPassword(ctx, 5, req, 1)
		require.NoError(t, err)

		assert.NotEqual(t, "newpass123", userRepo.LastResetPasswordHash, "password harus di-hash")
		assert.True(t, hash.CheckPassword("newpass123", userRepo.LastResetPasswordHash))
	})

	t.Run("Negative Path - Reset password diri sendiri → ErrForbidden", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{
			FindByIDRes: &entity.User{ID: 1, Role: "admin", IsActive: true},
		}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		req := &dto.ResetPasswordRequest{NewPassword: "newpass123", MustChangePassword: true}
		err := svc.ResetPassword(ctx, 1, req, 1)

		assert.ErrorIs(t, err, apperror.ErrForbidden)
		assert.Equal(t, 0, userRepo.ResetPasswordCallCount)
	})

	t.Run("Negative Path - User tidak ditemukan", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{FindByIDErr: pgx.ErrNoRows}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		req := &dto.ResetPasswordRequest{NewPassword: "newpass123", MustChangePassword: true}
		err := svc.ResetPassword(ctx, 9999, req, 1)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})
}

// ==========================================================================
// DELETE
// ==========================================================================

func TestUserService_Delete(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Delete user berhasil", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{
			FindByIDRes: &entity.User{ID: 5, Role: "pegawai", IsActive: true},
		}
		auditRepo := &AuditUserRepositoryMock{}
		svc := newUserService(userRepo, auditRepo)

		err := svc.Delete(ctx, 5, 1)

		require.NoError(t, err)
		assert.Equal(t, 1, userRepo.SoftDeleteCallCount)
		assert.Equal(t, 5, userRepo.LastSoftDeleteID)
		assert.Equal(t, 1, userRepo.LastSoftDeleteBy)
		assert.Equal(t, 1, auditRepo.CreateCallCount)
		assert.Equal(t, "delete", auditRepo.LastCreateArg.Action)
	})

	t.Run("Negative Path - Hapus diri sendiri → ErrForbidden", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{
			FindByIDRes: &entity.User{ID: 1, Role: "admin", IsActive: true},
		}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		err := svc.Delete(ctx, 1, 1)

		assert.ErrorIs(t, err, apperror.ErrForbidden)
		assert.Equal(t, 0, userRepo.SoftDeleteCallCount)
	})

	t.Run("Negative Path - Admin terakhir tidak bisa dihapus", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{
			FindByIDRes:    &entity.User{ID: 1, Role: "admin", IsActive: true},
			CountByRoleRes: 1,
		}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		err := svc.Delete(ctx, 1, 2)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Equal(t, 0, userRepo.SoftDeleteCallCount)
	})

	t.Run("Negative Path - User tidak ditemukan", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{FindByIDErr: pgx.ErrNoRows}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		err := svc.Delete(ctx, 9999, 1)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})
}

// ==========================================================================
// GET AVAILABLE PEGAWAI
// ==========================================================================

func TestUserService_GetAvailablePegawai(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Return list pegawai", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{
			FindPegawaiWithoutUserRes: []*entity.Pegawai{
				{ID: 5, NIP: "555", Nama: "Budi"},
				{ID: 6, NIP: "666", Nama: "Ani"},
			},
		}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		res, err := svc.GetAvailablePegawai(ctx, "", 50)

		require.NoError(t, err)
		require.Len(t, res, 2)
		assert.Equal(t, 5, res[0].ID)
		assert.Equal(t, "Budi", res[0].Nama)
	})

	t.Run("Happy Path - Empty result", func(t *testing.T) {
		userRepo := &UserRepositoryMockFull{
			FindPegawaiWithoutUserRes: []*entity.Pegawai{},
		}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		res, err := svc.GetAvailablePegawai(ctx, "", 50)

		require.NoError(t, err)
		assert.Empty(t, res)
		assert.NotNil(t, res, "harus empty slice, bukan nil")
	})

	t.Run("Negative Path - Error DB", func(t *testing.T) {
		dbErr := errors.New("query failed")
		userRepo := &UserRepositoryMockFull{FindPegawaiWithoutUserErr: dbErr}
		svc := newUserService(userRepo, &AuditUserRepositoryMock{})

		res, err := svc.GetAvailablePegawai(ctx, "", 50)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, dbErr)
	})
}

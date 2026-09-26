package service

import (
	"context"
	"errors"
	"strings"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/utils/hash"
	"si-pesona-backend/internal/utils/token"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ==========================================
// 1. KONTRAK INTERFACE
// ==========================================
type AuthService interface {
	Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error)
	ChangePassword(ctx context.Context, userID int, req *dto.ChangePasswordRequest) error
	GetByID(ctx context.Context, id int) (*dto.UserResponse, error)
	GetAll(ctx context.Context, search string, page, limit int) (*dto.UserListResponse, error)
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type authService struct {
	repo repository.UserRepository
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewAuthService(repo repository.UserRepository) AuthService {
	return &authService{
		repo: repo,
	}
}

// ==========================================
// 4. KONSTANTA
// ==========================================
const (
	DefaultRole  = "pegawai"
	DefaultPage  = 1
	DefaultLimit = 10
	MaxLimit     = 100
)

// ==========================================
// 5. HELPER: MAPPING ERROR POSTGRES
// ==========================================
func mapAuthError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return apperror.ErrNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": // unique_violation
			return apperror.ErrDuplicateData
		case "23503": // foreign_key_violation
			return apperror.ErrInvalidInput
		case "23514": // check_violation ← TAMBAH
			return apperror.ErrInvalidInput
		}
	}

	return err
}

// ==========================================
// 6. HELPER: NORMALISASI PAGINATION
// ==========================================
func normalizePagination(page, limit int) (int, int) {
	if page < 1 {
		page = DefaultPage
	}
	if limit < 1 {
		limit = DefaultLimit
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}
	return page, limit
}

// ==========================================
// 7. HELPER MAPPER (Entity -> Response)
// ==========================================
func toUserResponse(u *entity.User) dto.UserResponse {
	return dto.UserResponse{
		ID:                 u.ID,
		PegawaiID:          u.PegawaiID,
		NIP:                u.NIP,
		Nama:               u.Nama,
		Role:               u.Role,
		IsActive:           u.IsActive,
		MustChangePassword: u.MustChangePassword,
	}
}

// ==========================================
// 8. KUMPULAN FUNGSI (METHOD)
// ==========================================

// Login memverifikasi kredensial dan mengembalikan JWT.
//
// Alur:
//  1. Trim NIP
//  2. Cari user (join ke pegawai) — repository sudah filter pegawai.deleted_at
//  3. Cek user aktif
//  4. Verifikasi password
//  5. Update last_login_at
//  6. Generate JWT
//  7. Return token + user
func (s *authService) Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error) {
	nip := strings.TrimSpace(req.NIP)

	// Repository sudah filter `pegawai.deleted_at IS NULL`.
	// Kalau pegawai soft-deleted → ErrNoRows → ErrUnauthorized.
	user, err := s.repo.FindByNIP(ctx, nip)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Pesan generik — jangan bocorkan apakah NIP ada atau tidak
			return nil, apperror.ErrUnauthorized
		}
		return nil, mapAuthError(err)
	}

	if !user.IsActive {
		return nil, apperror.ErrForbidden
	}

	if !hash.CheckPassword(req.Password, user.Password) {
		return nil, apperror.ErrUnauthorized
	}

	// Non-blocking — kalau error, login tetap sukses
	_ = s.repo.UpdateLastLogin(ctx, user.ID)

	tokenString, err := token.GenerateToken(user.ID, user.NIP, user.Role)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		Token: tokenString,
		User:  toUserResponse(user),
	}, nil
}

// ChangePassword mengubah password user yang sedang login.
func (s *authService) ChangePassword(
	ctx context.Context,
	userID int,
	req *dto.ChangePasswordRequest,
) error {
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return mapAuthError(err)
	}

	if !hash.CheckPassword(req.OldPassword, user.Password) {
		return apperror.ErrUnauthorized
	}

	hashedPassword, err := hash.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	user.Password = hashedPassword
	user.MustChangePassword = false

	if err := s.repo.Update(ctx, user); err != nil {
		return mapAuthError(err)
	}

	return nil
}

// GetByID mengambil data user berdasarkan ID.
func (s *authService) GetByID(ctx context.Context, id int) (*dto.UserResponse, error) {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapAuthError(err)
	}

	res := toUserResponse(user)
	return &res, nil
}

// GetAll mengambil daftar user dengan search + pagination.
func (s *authService) GetAll(
	ctx context.Context,
	search string,
	page, limit int,
) (*dto.UserListResponse, error) {
	page, limit = normalizePagination(page, limit)
	offset := (page - 1) * limit
	search = strings.TrimSpace(search)

	list, total, err := s.repo.FindAll(ctx, search, limit, offset)
	if err != nil {
		return nil, mapAuthError(err)
	}

	items := make([]dto.UserResponse, 0, len(list))
	for _, u := range list {
		items = append(items, toUserResponse(u))
	}

	totalPages := 0
	if total > 0 {
		totalPages = (total + limit - 1) / limit
	}

	return &dto.UserListResponse{
		Data: items,
		Pagination: dto.Pagination{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

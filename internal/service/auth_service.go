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
	Register(ctx context.Context, req *dto.RegisterRequest) (*dto.UserResponse, error)
	Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error)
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
		ID:       u.ID,
		NIP:      u.NIP,
		Role:     u.Role,
		IsActive: u.IsActive,
	}
}

// ==========================================
// 8. KUMPULAN FUNGSI (METHOD)
// ==========================================

// Register mendaftarkan user baru.
//
// Alur:
//  1. Trim NIP
//  2. Set default role kalau kosong
//  3. Hash password dengan bcrypt
//  4. Simpan ke database
//  5. Return response tanpa password
func (s *authService) Register(ctx context.Context, req *dto.RegisterRequest) (*dto.UserResponse, error) {
	// 1. Normalisasi input
	nip := strings.TrimSpace(req.NIP)
	role := strings.TrimSpace(req.Role)
	if role == "" {
		role = DefaultRole
	}

	// 2. Hash password
	hashedPassword, err := hash.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// 3. Siapkan entity
	user := &entity.User{
		NIP:      nip,
		Password: hashedPassword,
		Role:     role,
		IsActive: true,
	}

	// 4. Simpan ke DB
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, mapAuthError(err)
	}

	// 5. Return response (tanpa password)
	res := toUserResponse(user)
	return &res, nil
}

// Login memverifikasi kredensial dan mengembalikan JWT.
//
// Alur:
//  1. Trim NIP
//  2. Cari user berdasarkan NIP
//  3. Cek apakah user aktif
//  4. Verifikasi password dengan bcrypt
//  5. Generate JWT
//  6. Return token + data user
func (s *authService) Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error) {
	// 1. Normalisasi
	nip := strings.TrimSpace(req.NIP)

	// 2. Cari user
	user, err := s.repo.FindByNIP(ctx, nip)
	if err != nil {
		// Map error: ErrNoRows → ErrNotFound.
		// TAPI: untuk keamanan, jangan bocorkan apakah NIP ada atau tidak.
		// Return ErrUnauthorized (pesan generik) supaya penyerang tidak bisa
		// membedakan "NIP tidak ada" vs "password salah".
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrUnauthorized
		}
		return nil, mapAuthError(err)
	}

	// 3. Cek user aktif
	if !user.IsActive {
		return nil, apperror.ErrForbidden
	}

	// 4. Verifikasi password
	if !hash.CheckPassword(req.Password, user.Password) {
		// Sama seperti di atas: pesan generik untuk keamanan
		return nil, apperror.ErrUnauthorized
	}

	// 5. Generate JWT
	tokenString, err := token.GenerateToken(user.ID, user.NIP, user.Role)
	if err != nil {
		return nil, err
	}

	// 6. Return
	return &dto.LoginResponse{
		Token: tokenString,
		User:  toUserResponse(user),
	}, nil
}

// GetAll mengambil daftar user dengan search + pagination.
//
// Parameter:
//   - search: keyword untuk NIP atau role (case-insensitive, substring match).
//     Kosongkan ("") untuk mengambil semua.
//   - page  : nomor halaman (1-indexed). Default 1 kalau < 1.
//   - limit : jumlah per halaman. Default 10 kalau < 1, maksimal 100.
func (s *authService) GetAll(ctx context.Context, search string, page, limit int) (*dto.UserListResponse, error) {
	// 1. Normalisasi pagination
	page, limit = normalizePagination(page, limit)

	// 2. Hitung offset
	offset := (page - 1) * limit

	// 3. Query
	search = strings.TrimSpace(search)
	list, total, err := s.repo.FindAll(ctx, search, limit, offset)
	if err != nil {
		return nil, mapAuthError(err)
	}

	// 4. Mapping entity → response
	items := make([]dto.UserResponse, 0, len(list))
	for _, u := range list {
		items = append(items, toUserResponse(u))
	}

	// 5. Hitung total halaman (ceiling division)
	totalPages := 0
	if total > 0 {
		totalPages = (total + limit - 1) / limit
	}

	// 6. Return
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

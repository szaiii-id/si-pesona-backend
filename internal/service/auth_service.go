package service

import (
	"context"
	"errors"
	"os"
	"strings"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/utils/hash"
	"si-pesona-backend/internal/utils/token"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type AuthService interface {
	Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error)
	Refresh(ctx context.Context, refreshToken string) (*dto.TokenResponse, error)
	Logout(ctx context.Context, refreshToken string) error
	Authenticate(ctx context.Context, accessToken string) (*dto.AuthPrincipal, error)
	ChangePassword(ctx context.Context, userID int, req *dto.ChangePasswordRequest) error
	GetByID(ctx context.Context, id int) (*dto.UserResponse, error)
	GetAll(ctx context.Context, search string, page, limit int) (*dto.UserListResponse, error)
}

type authService struct {
	repo        repository.UserRepository
	refreshRepo repository.RefreshTokenRepository
}

func NewAuthService(repo repository.UserRepository, refreshRepo repository.RefreshTokenRepository) AuthService {
	return &authService{repo: repo, refreshRepo: refreshRepo}
}

const (
	DefaultRole  = "pegawai"
	DefaultPage  = 1
	DefaultLimit = 10
	MaxLimit     = 100
)

func refreshTokenTTL() time.Duration {
	if v := os.Getenv("REFRESH_TOKEN_TTL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			return d
		}
	}
	return 14 * 24 * time.Hour
}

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
		case "23505":
			return apperror.ErrDuplicateData
		case "23503":
			return apperror.ErrInvalidInput
		case "23514":
			return apperror.ErrInvalidInput
		}
	}
	return err
}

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

func (s *authService) issueRefreshToken(ctx context.Context, userID int, familyID string) (string, error) {
	if s.refreshRepo == nil {
		return "", apperror.ErrInternalServer
	}
	plain, hashed, err := token.GenerateRefreshToken()
	if err != nil {
		return "", err
	}
	if familyID == "" {
		familyID, err = token.NewUUID()
		if err != nil {
			return "", err
		}
	}
	row := &entity.RefreshToken{
		UserID:    userID,
		FamilyID:  familyID,
		TokenHash: hashed,
		ExpiresAt: time.Now().Add(refreshTokenTTL()),
	}
	if err := s.refreshRepo.Create(ctx, row); err != nil {
		return "", mapAuthError(err)
	}
	return plain, nil
}

func (s *authService) Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error) {
	nip := strings.TrimSpace(req.NIP)

	user, err := s.repo.FindByNIP(ctx, nip)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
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

	_ = s.repo.UpdateLastLogin(ctx, user.ID)

	access, err := token.GenerateToken(user.ID, user.NIP, user.Role, user.TokenVersion)
	if err != nil {
		return nil, err
	}
	refresh, err := s.issueRefreshToken(ctx, user.ID, "")
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		TokenResponse: dto.TokenResponse{
			AccessToken:  access,
			RefreshToken: refresh,
			TokenType:    "Bearer",
			ExpiresIn:    int(token.AccessTTL().Seconds()),
		},
		User: toUserResponse(user),
	}, nil
}

func (s *authService) Refresh(ctx context.Context, refreshToken string) (*dto.TokenResponse, error) {
	if strings.TrimSpace(refreshToken) == "" || s.refreshRepo == nil {
		return nil, apperror.ErrUnauthorized
	}
	hashValue := token.HashRefreshToken(refreshToken)
	existing, err := s.refreshRepo.FindByHash(ctx, hashValue)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrUnauthorized
		}
		return nil, mapAuthError(err)
	}
	if existing.RevokedAt != nil {
		// Token lama dipakai ulang: cabut seluruh family.
		_ = s.refreshRepo.RevokeFamily(ctx, existing.FamilyID)
		return nil, apperror.ErrUnauthorized
	}
	if !existing.ExpiresAt.After(time.Now()) {
		return nil, apperror.ErrUnauthorized
	}

	user, err := s.repo.FindByID(ctx, existing.UserID)
	if err != nil {
		return nil, apperror.ErrUnauthorized
	}
	if !user.IsActive {
		return nil, apperror.ErrForbidden
	}

	access, err := token.GenerateToken(user.ID, user.NIP, user.Role, user.TokenVersion)
	if err != nil {
		return nil, err
	}
	plain, hashed, err := token.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}
	next := &entity.RefreshToken{
		UserID:    user.ID,
		FamilyID:  existing.FamilyID,
		TokenHash: hashed,
		ExpiresAt: time.Now().Add(refreshTokenTTL()),
	}
	if err := s.refreshRepo.Rotate(ctx, existing.ID, next); err != nil {
		if errors.Is(err, repository.ErrRefreshTokenReuse) {
			return nil, apperror.ErrUnauthorized
		}
		return nil, mapAuthError(err)
	}

	return &dto.TokenResponse{
		AccessToken:  access,
		RefreshToken: plain,
		TokenType:    "Bearer",
		ExpiresIn:    int(token.AccessTTL().Seconds()),
	}, nil
}

func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	if strings.TrimSpace(refreshToken) == "" || s.refreshRepo == nil {
		return nil
	}
	if err := s.refreshRepo.RevokeByHash(ctx, token.HashRefreshToken(refreshToken)); err != nil {
		return mapAuthError(err)
	}
	return nil
}

func (s *authService) Authenticate(ctx context.Context, accessToken string) (*dto.AuthPrincipal, error) {
	claims, err := token.ValidateToken(accessToken)
	if err != nil {
		return nil, apperror.ErrUnauthorized
	}
	user, err := s.repo.FindByID(ctx, claims.UserID)
	if err != nil {
		return nil, apperror.ErrUnauthorized
	}
	if !user.IsActive {
		return nil, apperror.ErrForbidden
	}
	if user.TokenVersion != claims.TokenVersion {
		return nil, apperror.ErrUnauthorized
	}
	return &dto.AuthPrincipal{
		ID:                 user.ID,
		PegawaiID:          user.PegawaiID,
		NIP:                user.NIP,
		Nama:               user.Nama,
		Role:               user.Role,
		IsActive:           user.IsActive,
		MustChangePassword: user.MustChangePassword,
		TokenVersion:       user.TokenVersion,
	}, nil
}

func (s *authService) ChangePassword(ctx context.Context, userID int, req *dto.ChangePasswordRequest) error {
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
	if err := s.repo.UpdatePassword(ctx, userID, hashedPassword, false); err != nil {
		return mapAuthError(err)
	}
	if s.refreshRepo != nil {
		_ = s.refreshRepo.RevokeAllByUser(ctx, userID)
	}
	return nil
}

func (s *authService) GetByID(ctx context.Context, id int) (*dto.UserResponse, error) {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapAuthError(err)
	}
	res := toUserResponse(user)
	return &res, nil
}

func (s *authService) GetAll(ctx context.Context, search string, page, limit int) (*dto.UserListResponse, error) {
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
			Page: page, Limit: limit, Total: total, TotalPages: totalPages,
		},
	}, nil
}

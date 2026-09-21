package service

import (
	"context"
	"errors"
	"strings"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ==========================================
// 1. KONTRAK INTERFACE
// ==========================================
type JenisService interface {
	Create(ctx context.Context, req *dto.JenisRequest) (*dto.JenisResponse, error)
	GetByID(ctx context.Context, id int) (*dto.JenisResponse, error)
	GetAll(ctx context.Context) ([]*dto.JenisResponse, error)
	Update(ctx context.Context, id int, req *dto.JenisRequest) (*dto.JenisResponse, error)
	Delete(ctx context.Context, id int) error
}

// ==========================================
// 2. IMPLEMENTASI STRUCT & CONSTRUCTOR
// ==========================================
type jenisService struct {
	repo repository.JenisRepository
}

func NewJenisService(repo repository.JenisRepository) JenisService {
	return &jenisService{
		repo: repo,
	}
}

// ==========================================
// 3. LOGIKA BISNIS (CRUD)
// ==========================================

func (s *jenisService) Create(ctx context.Context, req *dto.JenisRequest) (*dto.JenisResponse, error) {
	// Bisnis Logika: Bersihkan spasi kosong di awal/akhir input
	cleanName := strings.TrimSpace(req.NamaJenis)

	jenis := &entity.Jenis{
		NamaJenis: cleanName,
	}

	err := s.repo.Create(ctx, jenis)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, apperror.ErrDuplicateData
		}
		return nil, err
	}

	return s.toResponse(jenis), nil
}

func (s *jenisService) GetByID(ctx context.Context, id int) (*dto.JenisResponse, error) {
	jenis, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}

	return s.toResponse(jenis), nil
}

func (s *jenisService) GetAll(ctx context.Context) ([]*dto.JenisResponse, error) {
	listJenis, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	var responses []*dto.JenisResponse
	for _, jenis := range listJenis {
		responses = append(responses, s.toResponse(jenis))
	}

	if responses == nil {
		responses = make([]*dto.JenisResponse, 0)
	}

	return responses, nil
}

func (s *jenisService) Update(ctx context.Context, id int, req *dto.JenisRequest) (*dto.JenisResponse, error) {
	jenis, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}

	// Update field yang diperbolehkan
	jenis.NamaJenis = strings.TrimSpace(req.NamaJenis)

	err = s.repo.Update(ctx, jenis)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, apperror.ErrDuplicateData
		}
		return nil, err
	}

	return s.toResponse(jenis), nil
}

func (s *jenisService) Delete(ctx context.Context, id int) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperror.ErrNotFound
		}
		return err
	}
	return nil
}

// ==========================================
// 4. HELPER FUNCTION (PRIVATE)
// ==========================================
// Memisahkan fungsi mapping agar kode lebih bersih dan dapat digunakan ulang (DRY)
func (s *jenisService) toResponse(jenis *entity.Jenis) *dto.JenisResponse {
	return &dto.JenisResponse{
		ID:        jenis.ID,
		NamaJenis: jenis.NamaJenis,
	}
}

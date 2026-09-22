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
type GolonganService interface {
	Create(ctx context.Context, req *dto.CreateGolonganRequest) (*dto.GolonganResponse, error)
	GetAll(ctx context.Context) ([]*dto.GolonganResponse, error)
	GetByID(ctx context.Context, id int) (*dto.GolonganResponse, error)
	Update(ctx context.Context, id int, req *dto.UpdateGolonganRequest) (*dto.GolonganResponse, error)
	Delete(ctx context.Context, id int) error
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type golonganService struct {
	repo repository.GolonganRepository
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewGolonganService(repo repository.GolonganRepository) GolonganService {
	return &golonganService{
		repo: repo,
	}
}

// ==========================================
// 4. HELPER: MAPPING ERROR POSTGRES
// ==========================================
func mapGolonganError(err error) error {
	if err == nil {
		return nil
	}

	// Cek pgx.ErrNoRows
	if errors.Is(err, pgx.ErrNoRows) {
		return apperror.ErrNotFound
	}

	// Cek pgconn.PgError untuk kode spesifik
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
// 5. KUMPULAN FUNGSI (METHOD)
// ==========================================

func (s *golonganService) Create(ctx context.Context, req *dto.CreateGolonganRequest) (*dto.GolonganResponse, error) {
	golongan := &entity.Golongan{
		Kategori:    strings.TrimSpace(req.Kategori),
		KodeRuang:   strings.TrimSpace(req.KodeRuang),
		NamaPangkat: strings.TrimSpace(req.NamaPangkat),
		Keterangan:  strings.TrimSpace(req.Keterangan),
	}

	if err := s.repo.Create(ctx, golongan); err != nil {
		return nil, mapGolonganError(err)
	}

	return toGolonganResponse(golongan), nil
}

func (s *golonganService) GetAll(ctx context.Context) ([]*dto.GolonganResponse, error) {
	list, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, mapGolonganError(err)
	}

	result := make([]*dto.GolonganResponse, 0, len(list))
	for _, g := range list {
		result = append(result, toGolonganResponse(g))
	}

	return result, nil
}

func (s *golonganService) GetByID(ctx context.Context, id int) (*dto.GolonganResponse, error) {
	golongan, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapGolonganError(err)
	}

	return toGolonganResponse(golongan), nil
}

func (s *golonganService) Update(ctx context.Context, id int, req *dto.UpdateGolonganRequest) (*dto.GolonganResponse, error) {
	// Verifikasi data ada sebelum update
	if _, err := s.repo.FindByID(ctx, id); err != nil {
		return nil, mapGolonganError(err)
	}

	golongan := &entity.Golongan{
		ID:          id,
		Kategori:    strings.TrimSpace(req.Kategori),
		KodeRuang:   strings.TrimSpace(req.KodeRuang),
		NamaPangkat: strings.TrimSpace(req.NamaPangkat),
		Keterangan:  strings.TrimSpace(req.Keterangan),
	}

	if err := s.repo.Update(ctx, golongan); err != nil {
		return nil, mapGolonganError(err)
	}

	return toGolonganResponse(golongan), nil
}

func (s *golonganService) Delete(ctx context.Context, id int) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return mapGolonganError(err)
	}

	return nil
}

// ==========================================
// 6. HELPER MAPPER (Entity -> Response)
// ==========================================
func toGolonganResponse(g *entity.Golongan) *dto.GolonganResponse {
	return &dto.GolonganResponse{
		ID:          g.ID,
		Kategori:    g.Kategori,
		KodeRuang:   g.KodeRuang,
		NamaPangkat: g.NamaPangkat,
		Keterangan:  g.Keterangan,
	}
}

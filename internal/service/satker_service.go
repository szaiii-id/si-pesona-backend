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
type SatkerService interface {
	Create(ctx context.Context, req *dto.CreateSatkerRequest) (*dto.SatkerResponse, error)
	GetByID(ctx context.Context, id int64) (*dto.SatkerResponse, error)
	GetAll(ctx context.Context) ([]*dto.SatkerResponse, error)
	Update(ctx context.Context, id int64, req *dto.UpdateSatkerRequest) (*dto.SatkerResponse, error)
	Delete(ctx context.Context, id int64) error
}

// ==========================================
// 2. IMPLEMENTASI STRUCT & CONSTRUCTOR
// ==========================================
type satkerService struct {
	repo repository.SatkerRepository
}

func NewSatkerService(repo repository.SatkerRepository) SatkerService {
	return &satkerService{
		repo: repo,
	}
}

// ==========================================
// 3. LOGIKA BISNIS (CRUD)
// ==========================================

func (s *satkerService) Create(ctx context.Context, req *dto.CreateSatkerRequest) (*dto.SatkerResponse, error) {
	// Bisnis Logika: Bersihkan spasi kosong di awal/akhir input
	cleanName := strings.TrimSpace(req.NamaSatuanKerja)
	cleanAlias := strings.TrimSpace(req.Alias)

	satker := &entity.SatuanKerja{
		NamaSatuanKerja: cleanName,
		Alias:           cleanAlias,
	}

	err := s.repo.Create(ctx, satker)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, apperror.ErrDuplicateData
		}
		return nil, err
	}

	return s.toResponse(satker), nil
}

func (s *satkerService) GetByID(ctx context.Context, id int64) (*dto.SatkerResponse, error) {
	satker, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}

	return s.toResponse(satker), nil
}

func (s *satkerService) GetAll(ctx context.Context) ([]*dto.SatkerResponse, error) {
	satkers, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	var responses []*dto.SatkerResponse
	for _, satker := range satkers {
		responses = append(responses, s.toResponse(satker))
	}

	if responses == nil {
		responses = make([]*dto.SatkerResponse, 0)
	}

	return responses, nil
}

func (s *satkerService) Update(ctx context.Context, id int64, req *dto.UpdateSatkerRequest) (*dto.SatkerResponse, error) {
	satker, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}

	// Update field yang diperbolehkan
	satker.NamaSatuanKerja = strings.TrimSpace(req.NamaSatuanKerja)
	satker.Alias = strings.TrimSpace(req.Alias)

	err = s.repo.Update(ctx, satker)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, apperror.ErrDuplicateData
		}
		return nil, err
	}

	return s.toResponse(satker), nil
}

func (s *satkerService) Delete(ctx context.Context, id int64) error {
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
func (s *satkerService) toResponse(satker *entity.SatuanKerja) *dto.SatkerResponse {
	return &dto.SatkerResponse{
		ID:              satker.ID,
		NamaSatuanKerja: satker.NamaSatuanKerja,
		Alias:           satker.Alias,
	}
}

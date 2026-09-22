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
type StatusPegawaiService interface {
	Create(ctx context.Context, req *dto.CreateStatusPegawaiRequest) (*dto.StatusPegawaiResponse, error)
	GetAll(ctx context.Context) ([]*dto.StatusPegawaiResponse, error)
	GetByID(ctx context.Context, id int) (*dto.StatusPegawaiResponse, error)
	Update(ctx context.Context, id int, req *dto.UpdateStatusPegawaiRequest) (*dto.StatusPegawaiResponse, error)
	Delete(ctx context.Context, id int) error
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type statusPegawaiService struct {
	repo repository.StatusPegawaiRepository
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewStatusPegawaiService(repo repository.StatusPegawaiRepository) StatusPegawaiService {
	return &statusPegawaiService{
		repo: repo,
	}
}

// ==========================================
// 4. HELPER: MAPPING ERROR POSTGRES
// ==========================================
func mapStatusPegawaiError(err error) error {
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
		}
	}

	return err
}

// ==========================================
// 5. KUMPULAN FUNGSI (METHOD)
// ==========================================

func (s *statusPegawaiService) Create(ctx context.Context, req *dto.CreateStatusPegawaiRequest) (*dto.StatusPegawaiResponse, error) {
	status := &entity.StatusPegawai{
		NamaStatus: strings.TrimSpace(req.NamaStatus),
	}

	if err := s.repo.Create(ctx, status); err != nil {
		return nil, mapStatusPegawaiError(err)
	}

	return toStatusPegawaiResponse(status), nil
}

func (s *statusPegawaiService) GetAll(ctx context.Context) ([]*dto.StatusPegawaiResponse, error) {
	list, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, mapStatusPegawaiError(err)
	}

	result := make([]*dto.StatusPegawaiResponse, 0, len(list))
	for _, st := range list {
		result = append(result, toStatusPegawaiResponse(st))
	}

	return result, nil
}

func (s *statusPegawaiService) GetByID(ctx context.Context, id int) (*dto.StatusPegawaiResponse, error) {
	status, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapStatusPegawaiError(err)
	}

	return toStatusPegawaiResponse(status), nil
}

func (s *statusPegawaiService) Update(ctx context.Context, id int, req *dto.UpdateStatusPegawaiRequest) (*dto.StatusPegawaiResponse, error) {
	// Verifikasi data ada
	if _, err := s.repo.FindByID(ctx, id); err != nil {
		return nil, mapStatusPegawaiError(err)
	}

	status := &entity.StatusPegawai{
		ID:         id,
		NamaStatus: strings.TrimSpace(req.NamaStatus),
	}

	if err := s.repo.Update(ctx, status); err != nil {
		return nil, mapStatusPegawaiError(err)
	}

	return toStatusPegawaiResponse(status), nil
}

func (s *statusPegawaiService) Delete(ctx context.Context, id int) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return mapStatusPegawaiError(err)
	}

	return nil
}

// ==========================================
// 6. HELPER MAPPER (Entity -> Response)
// ==========================================
func toStatusPegawaiResponse(s *entity.StatusPegawai) *dto.StatusPegawaiResponse {
	return &dto.StatusPegawaiResponse{
		ID:         s.ID,
		NamaStatus: s.NamaStatus,
	}
}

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
type EselonService interface {
	Create(ctx context.Context, req *dto.EselonRequest) (*dto.EselonResponse, error)
	GetByID(ctx context.Context, id int) (*dto.EselonResponse, error)
	GetAll(ctx context.Context) ([]*dto.EselonResponse, error)
	Update(ctx context.Context, id int, req *dto.EselonRequest) (*dto.EselonResponse, error)
	Delete(ctx context.Context, id int) error
}

// ==========================================
// 2. IMPLEMENTASI STRUCT & CONSTRUCTOR
// ==========================================
type eselonService struct {
	repo repository.EselonRepository
}

func NewEselonService(repo repository.EselonRepository) EselonService {
	return &eselonService{
		repo: repo,
	}
}

// ==========================================
// 3. LOGIKA BISNIS (CRUD)
// ==========================================

func (s *eselonService) Create(ctx context.Context, req *dto.EselonRequest) (*dto.EselonResponse, error) {
	// Bisnis Logika: Bersihkan spasi kosong di awal/akhir input
	cleanName := strings.TrimSpace(req.NamaEselon)

	eselon := &entity.Eselon{
		NamaEselon: cleanName,
		Tingkat:    req.Tingkat,
	}

	err := s.repo.Create(ctx, eselon)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, apperror.ErrDuplicateData
		}
		return nil, err
	}

	return s.toResponse(eselon), nil
}

func (s *eselonService) GetByID(ctx context.Context, id int) (*dto.EselonResponse, error) {
	eselon, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}

	return s.toResponse(eselon), nil
}

func (s *eselonService) GetAll(ctx context.Context) ([]*dto.EselonResponse, error) {
	listEselon, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	var responses []*dto.EselonResponse
	for _, eselon := range listEselon {
		responses = append(responses, s.toResponse(eselon))
	}

	if responses == nil {
		responses = make([]*dto.EselonResponse, 0)
	}

	return responses, nil
}

func (s *eselonService) Update(ctx context.Context, id int, req *dto.EselonRequest) (*dto.EselonResponse, error) {
	eselon, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}

	// Update field yang diperbolehkan
	eselon.NamaEselon = strings.TrimSpace(req.NamaEselon)
	eselon.Tingkat = req.Tingkat

	err = s.repo.Update(ctx, eselon)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, apperror.ErrDuplicateData
		}
		return nil, err
	}

	return s.toResponse(eselon), nil
}

func (s *eselonService) Delete(ctx context.Context, id int) error {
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
func (s *eselonService) toResponse(eselon *entity.Eselon) *dto.EselonResponse {
	return &dto.EselonResponse{
		ID:         eselon.ID,
		NamaEselon: eselon.NamaEselon,
		Tingkat:    eselon.Tingkat,
	}
}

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
type JabatanService interface {
	Create(ctx context.Context, req *dto.CreateJabatanRequest) (*dto.JabatanResponse, error)
	GetByID(ctx context.Context, id int) (*dto.JabatanResponse, error)
	GetAll(ctx context.Context) ([]*dto.JabatanResponse, error)
	Update(ctx context.Context, id int, req *dto.UpdateJabatanRequest) (*dto.JabatanResponse, error)
	Delete(ctx context.Context, id int) error
}

// ==========================================
// 2. IMPLEMENTASI STRUCT & CONSTRUCTOR
// ==========================================
type jabatanService struct {
	repo repository.JabatanRepository
}

func NewJabatanService(repo repository.JabatanRepository) JabatanService {
	return &jabatanService{
		repo: repo,
	}
}

// ==========================================
// 3. LOGIKA BISNIS (CRUD)
// ==========================================

func (s *jabatanService) Create(ctx context.Context, req *dto.CreateJabatanRequest) (*dto.JabatanResponse, error) {
	// Bisnis Logika: Bersihkan spasi kosong di awal/akhir input
	cleanName := strings.TrimSpace(req.NamaJabatan)

	jabatan := &entity.Jabatan{
		NamaJabatan: cleanName,
		JenisID:     req.JenisID,
		EselonID:    req.EselonID,
	}

	err := s.repo.Create(ctx, jabatan)
	if err != nil {
		var pgErr *pgconn.PgError
		// Menangkap error 23505 (Unique Violation) dari PostgreSQL
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, apperror.ErrDuplicateData
		}
		return nil, err
	}

	return s.toResponse(jabatan), nil
}

func (s *jabatanService) GetByID(ctx context.Context, id int) (*dto.JabatanResponse, error) {
	jabatan, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}

	return s.toResponse(jabatan), nil
}

func (s *jabatanService) GetAll(ctx context.Context) ([]*dto.JabatanResponse, error) {
	listJabatan, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	var responses []*dto.JabatanResponse
	for _, jabatan := range listJabatan {
		responses = append(responses, s.toResponse(jabatan))
	}

	if responses == nil {
		responses = make([]*dto.JabatanResponse, 0)
	}

	return responses, nil
}

func (s *jabatanService) Update(ctx context.Context, id int, req *dto.UpdateJabatanRequest) (*dto.JabatanResponse, error) {
	jabatan, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}

	// Update field yang diperbolehkan
	jabatan.NamaJabatan = strings.TrimSpace(req.NamaJabatan)
	jabatan.JenisID = req.JenisID
	jabatan.EselonID = req.EselonID

	err = s.repo.Update(ctx, jabatan)
	if err != nil {
		var pgErr *pgconn.PgError
		// Mencegah duplikasi data saat proses update
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, apperror.ErrDuplicateData
		}
		return nil, err
	}

	return s.toResponse(jabatan), nil
}

func (s *jabatanService) Delete(ctx context.Context, id int) error {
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
func (s *jabatanService) toResponse(jabatan *entity.Jabatan) *dto.JabatanResponse {
	return &dto.JabatanResponse{
		ID:          jabatan.ID,
		NamaJabatan: jabatan.NamaJabatan,
		JenisID:     jabatan.JenisID,
		EselonID:    jabatan.EselonID,
	}
}

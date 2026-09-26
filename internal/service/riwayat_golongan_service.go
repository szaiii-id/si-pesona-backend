package service

import (
	"context"
	"errors"
	"strings"
	"time"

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
type RiwayatGolonganService interface {
	Create(ctx context.Context, pegawaiID int, req *dto.CreateRiwayatGolonganRequest) (*dto.RiwayatGolonganResponse, error)
	GetByPegawaiID(ctx context.Context, pegawaiID int) ([]*dto.RiwayatGolonganResponse, error)
	GetByID(ctx context.Context, id int) (*dto.RiwayatGolonganResponse, error)
	Update(ctx context.Context, id int, req *dto.UpdateRiwayatGolonganRequest) (*dto.RiwayatGolonganResponse, error)
	Delete(ctx context.Context, id int) error
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type riwayatGolonganService struct {
	repo        repository.RiwayatGolonganRepository
	pegawaiRepo repository.PegawaiRepository
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewRiwayatGolonganService(
	repo repository.RiwayatGolonganRepository,
	pegawaiRepo repository.PegawaiRepository,
) RiwayatGolonganService {
	return &riwayatGolonganService{
		repo:        repo,
		pegawaiRepo: pegawaiRepo,
	}
}

// ==========================================
// 4. HELPER: MAPPER
// ==========================================
func toRiwayatGolonganResponse(rg *entity.RiwayatGolongan) *dto.RiwayatGolonganResponse {
	return &dto.RiwayatGolonganResponse{
		ID:                rg.ID,
		PegawaiID:         rg.PegawaiID,
		GolonganID:        rg.GolonganID,
		GolonganKategori:  rg.GolonganKategori,
		GolonganKodeRuang: rg.GolonganKodeRuang,
		GolonganPangkat:   rg.GolonganPangkat,
		TMTGolongan:       rg.TMTGolongan,
		NomorSK:           rg.NomorSK,
		IsActive:          rg.IsActive,
		CreatedAt:         rg.CreatedAt,
		UpdatedAt:         rg.UpdatedAt,
	}
}

// ==========================================
// 5. HELPER: MAPPING ERROR
// ==========================================
func mapRiwayatGolonganError(err error) error {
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
// 6. CREATE — WITH TRANSACTION
// ==========================================
// Alur:
//  1. Verifikasi pegawai ada
//  2. Parse TMT
//  3. Transaction:
//     3a. Kalau is_active → matikan semua riwayat lain
//     3b. Insert riwayat baru
//  4. Commit
func (s *riwayatGolonganService) Create(
	ctx context.Context,
	pegawaiID int,
	req *dto.CreateRiwayatGolonganRequest,
) (*dto.RiwayatGolonganResponse, error) {
	// 1. Verifikasi pegawai
	if _, err := s.pegawaiRepo.FindByID(ctx, pegawaiID); err != nil {
		return nil, mapRiwayatGolonganError(err)
	}

	// 2. Parse TMT
	tmt, err := time.Parse("2006-01-02", req.TMTGolongan)
	if err != nil {
		return nil, apperror.ErrInvalidInput
	}

	// 3. Jalankan dalam transaction
	var created *entity.RiwayatGolongan
	err = s.repo.WithTransaction(ctx, func(txRepo repository.RiwayatGolonganRepository) error {
		// 3a. Single active: matikan yang lama
		if req.IsActive {
			if err := txRepo.DeactivateAllByPegawaiID(ctx, pegawaiID); err != nil {
				return err
			}
		}

		// 3b. Insert (repo.Create return entity lengkap via CTE + RETURNING + JOIN)
		riwayat := &entity.RiwayatGolongan{
			PegawaiID:   pegawaiID,
			GolonganID:  req.GolonganID,
			TMTGolongan: tmt,
			NomorSK:     strings.TrimSpace(req.NomorSK),
			IsActive:    req.IsActive,
		}

		if err := txRepo.Create(ctx, riwayat); err != nil {
			return err
		}

		created = riwayat
		return nil
	})

	if err != nil {
		return nil, mapRiwayatGolonganError(err)
	}

	return toRiwayatGolonganResponse(created), nil
}

// ==========================================
// 7. GET BY PEGAWAI ID
// ==========================================
func (s *riwayatGolonganService) GetByPegawaiID(ctx context.Context, pegawaiID int) ([]*dto.RiwayatGolonganResponse, error) {
	// Verifikasi pegawai ada
	if _, err := s.pegawaiRepo.FindByID(ctx, pegawaiID); err != nil {
		return nil, mapRiwayatGolonganError(err)
	}

	list, err := s.repo.FindByPegawaiID(ctx, pegawaiID)
	if err != nil {
		return nil, mapRiwayatGolonganError(err)
	}

	result := make([]*dto.RiwayatGolonganResponse, 0, len(list))
	for _, rg := range list {
		result = append(result, toRiwayatGolonganResponse(rg))
	}

	return result, nil
}

// ==========================================
// 8. GET BY ID
// ==========================================
func (s *riwayatGolonganService) GetByID(ctx context.Context, id int) (*dto.RiwayatGolonganResponse, error) {
	rg, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapRiwayatGolonganError(err)
	}

	return toRiwayatGolonganResponse(rg), nil
}

// ==========================================
// 9. UPDATE — WITH TRANSACTION
// ==========================================
func (s *riwayatGolonganService) Update(
	ctx context.Context,
	id int,
	req *dto.UpdateRiwayatGolonganRequest,
) (*dto.RiwayatGolonganResponse, error) {
	// 1. Cek existing dulu (untuk validasi & single-active logic)
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapRiwayatGolonganError(err)
	}

	// 2. Parse TMT
	tmt, err := time.Parse("2006-01-02", req.TMTGolongan)
	if err != nil {
		return nil, apperror.ErrInvalidInput
	}

	// 3. Jalankan dalam transaction
	var updated *entity.RiwayatGolongan
	err = s.repo.WithTransaction(ctx, func(txRepo repository.RiwayatGolonganRepository) error {
		// 3a. Single active: kalau diubah jadi aktif, matikan yang lain
		if req.IsActive && !existing.IsActive {
			if err := txRepo.DeactivateAllByPegawaiID(ctx, existing.PegawaiID); err != nil {
				return err
			}
		}

		// 3b. Siapkan payload update
		existing.GolonganID = req.GolonganID
		existing.TMTGolongan = tmt
		existing.NomorSK = strings.TrimSpace(req.NomorSK)
		existing.IsActive = req.IsActive

		// 3c. Update
		if err := txRepo.Update(ctx, existing); err != nil {
			return err
		}

		// 3d. Ambil ulang (dapat data join terbaru)
		result, err := txRepo.FindByID(ctx, id)
		if err != nil {
			return err
		}

		updated = result
		return nil
	})

	if err != nil {
		return nil, mapRiwayatGolonganError(err)
	}

	return toRiwayatGolonganResponse(updated), nil
}

// ==========================================
// 10. DELETE — ATOMIC
// ==========================================
// Alur:
//  1. DELETE langsung dengan WHERE is_active = false (atomic)
//  2. Kalau ErrNoRows:
//     - Cek FindByID untuk pesan error yang lebih spesifik
//     - Kalau riwayat aktif → ErrInvalidInput
//     - Kalau tidak ada → ErrNotFound
func (s *riwayatGolonganService) Delete(ctx context.Context, id int) error {
	// Langsung DELETE — repo sudah handle WHERE is_active = false
	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Cek untuk pesan error yang lebih spesifik
			existing, findErr := s.repo.FindByID(ctx, id)
			if findErr != nil {
				return apperror.ErrNotFound
			}
			if existing.IsActive {
				return apperror.ErrInvalidInput // "riwayat aktif tidak boleh dihapus"
			}
			return apperror.ErrNotFound
		}
		return mapRiwayatGolonganError(err)
	}

	return nil
}

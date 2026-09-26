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
type RiwayatJabatanService interface {
	Create(ctx context.Context, pegawaiID int, req *dto.CreateRiwayatJabatanRequest) (*dto.RiwayatJabatanResponse, error)
	GetByPegawaiID(ctx context.Context, pegawaiID int) ([]*dto.RiwayatJabatanResponse, error)
	GetByID(ctx context.Context, id int) (*dto.RiwayatJabatanResponse, error)
	Update(ctx context.Context, id int, req *dto.UpdateRiwayatJabatanRequest) (*dto.RiwayatJabatanResponse, error)
	Delete(ctx context.Context, id int) error
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type riwayatJabatanService struct {
	repo        repository.RiwayatJabatanRepository
	pegawaiRepo repository.PegawaiRepository
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewRiwayatJabatanService(
	repo repository.RiwayatJabatanRepository,
	pegawaiRepo repository.PegawaiRepository,
) RiwayatJabatanService {
	return &riwayatJabatanService{
		repo:        repo,
		pegawaiRepo: pegawaiRepo,
	}
}

// ==========================================
// 4. HELPER: MAPPER
// ==========================================
func toRiwayatJabatanResponse(rj *entity.RiwayatJabatan) *dto.RiwayatJabatanResponse {
	return &dto.RiwayatJabatanResponse{
		ID:              rj.ID,
		PegawaiID:       rj.PegawaiID,
		JabatanID:       rj.JabatanID,
		JabatanNama:     rj.JabatanNama,
		SatuanKerjaID:   rj.SatuanKerjaID,
		SatuanKerjaNama: rj.SatuanKerjaNama,
		TMTJabatan:      rj.TMTJabatan,
		NomorSK:         rj.NomorSK,
		IsActive:        rj.IsActive,
		CreatedAt:       rj.CreatedAt,
		UpdatedAt:       rj.UpdatedAt,
	}
}

// ==========================================
// 5. HELPER: MAPPING ERROR
// ==========================================
func mapRiwayatJabatanError(err error) error {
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
		case "23514": // check_violation ← TAMBAH (fix #5)
			return apperror.ErrInvalidInput
		}
	}

	return err
}

// ==========================================
// 6. CREATE — WITH TRANSACTION (Best Practice)
// ==========================================
// Alur:
//  1. Verifikasi pegawai ada
//  2. Parse TMT
//  3. Buka transaction:
//     3a. Kalau is_active=true → matikan semua riwayat lain
//     3b. Insert riwayat baru (return entity lengkap via CTE)
//  4. Commit transaction
func (s *riwayatJabatanService) Create(
	ctx context.Context,
	pegawaiID int,
	req *dto.CreateRiwayatJabatanRequest,
) (*dto.RiwayatJabatanResponse, error) {
	// 1. Verifikasi pegawai
	if _, err := s.pegawaiRepo.FindByID(ctx, pegawaiID); err != nil {
		return nil, mapRiwayatJabatanError(err)
	}

	// 2. Parse TMT
	tmt, err := time.Parse("2006-01-02", req.TMTJabatan)
	if err != nil {
		return nil, apperror.ErrInvalidInput
	}

	// 3. Jalankan dalam transaction
	var created *entity.RiwayatJabatan
	err = s.repo.WithTransaction(ctx, func(txRepo repository.RiwayatJabatanRepository) error {
		// 3a. Single active: matikan yang lama
		if req.IsActive {
			if err := txRepo.DeactivateAllByPegawaiID(ctx, pegawaiID); err != nil {
				return err
			}
		}

		// 3b. Insert (repo.Create sudah return entity lengkap via CTE + RETURNING + JOIN)
		riwayat := &entity.RiwayatJabatan{
			PegawaiID:     pegawaiID,
			JabatanID:     req.JabatanID,
			SatuanKerjaID: req.SatuanKerjaID,
			TMTJabatan:    tmt,
			NomorSK:       strings.TrimSpace(req.NomorSK),
			IsActive:      req.IsActive,
		}

		if err := txRepo.Create(ctx, riwayat); err != nil {
			return err
		}

		created = riwayat
		return nil
	})

	if err != nil {
		return nil, mapRiwayatJabatanError(err)
	}

	return toRiwayatJabatanResponse(created), nil
}

// ==========================================
// 7. GET BY PEGAWAI ID
// ==========================================
func (s *riwayatJabatanService) GetByPegawaiID(ctx context.Context, pegawaiID int) ([]*dto.RiwayatJabatanResponse, error) {
	if _, err := s.pegawaiRepo.FindByID(ctx, pegawaiID); err != nil {
		return nil, mapRiwayatJabatanError(err)
	}

	list, err := s.repo.FindByPegawaiID(ctx, pegawaiID)
	if err != nil {
		return nil, mapRiwayatJabatanError(err)
	}

	result := make([]*dto.RiwayatJabatanResponse, 0, len(list))
	for _, rj := range list {
		result = append(result, toRiwayatJabatanResponse(rj))
	}

	return result, nil
}

// ==========================================
// 8. GET BY ID
// ==========================================
func (s *riwayatJabatanService) GetByID(ctx context.Context, id int) (*dto.RiwayatJabatanResponse, error) {
	rj, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapRiwayatJabatanError(err)
	}

	return toRiwayatJabatanResponse(rj), nil
}

// ==========================================
// 9. UPDATE — WITH TRANSACTION (Best Practice)
// ==========================================
func (s *riwayatJabatanService) Update(
	ctx context.Context,
	id int,
	req *dto.UpdateRiwayatJabatanRequest,
) (*dto.RiwayatJabatanResponse, error) {
	// 1. Cek existing dulu (untuk validasi & single-active logic)
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapRiwayatJabatanError(err)
	}

	// 2. Parse TMT
	tmt, err := time.Parse("2006-01-02", req.TMTJabatan)
	if err != nil {
		return nil, apperror.ErrInvalidInput
	}

	// 3. Jalankan dalam transaction
	var updated *entity.RiwayatJabatan
	err = s.repo.WithTransaction(ctx, func(txRepo repository.RiwayatJabatanRepository) error {
		// 3a. Single active: kalau diubah jadi aktif, matikan yang lain
		if req.IsActive && !existing.IsActive {
			if err := txRepo.DeactivateAllByPegawaiID(ctx, existing.PegawaiID); err != nil {
				return err
			}
		}

		// 3b. Siapkan payload update
		existing.JabatanID = req.JabatanID
		existing.SatuanKerjaID = req.SatuanKerjaID
		existing.TMTJabatan = tmt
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
		return nil, mapRiwayatJabatanError(err)
	}

	return toRiwayatJabatanResponse(updated), nil
}

// ==========================================
// 10. DELETE — ATOMIC (Best Practice)
// ==========================================
func (s *riwayatJabatanService) Delete(ctx context.Context, id int) error {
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
		return mapRiwayatJabatanError(err)
	}

	return nil
}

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
	Create(ctx context.Context, req *dto.CreateSatuanKerjaRequest) (*dto.SatuanKerjaResponse, error)
	GetByID(ctx context.Context, id int64) (*dto.SatuanKerjaResponse, error)
	GetAll(ctx context.Context) ([]*dto.SatuanKerjaResponse, error)
	GetTree(ctx context.Context) ([]*dto.SatuanKerjaTreeResponse, error)
	Update(ctx context.Context, id int64, req *dto.UpdateSatuanKerjaRequest) (*dto.SatuanKerjaResponse, error)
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
// 3. HELPER: ALIAS POINTER
// ==========================================
// toAliasPtr — convert string kosong → nil, string berisi → pointer
func toAliasPtr(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

// ==========================================
// 4. CREATE
// ==========================================
func (s *satkerService) Create(
	ctx context.Context,
	req *dto.CreateSatuanKerjaRequest,
) (*dto.SatuanKerjaResponse, error) {
	// Validasi & trim
	cleanName := strings.TrimSpace(req.NamaSatuanKerja)
	if cleanName == "" {
		return nil, apperror.ErrInvalidInput
	}

	// Cek parent ada (kalau diisi)
	if req.ParentID != nil {
		_, err := s.repo.FindByID(ctx, *req.ParentID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, apperror.ErrInvalidInput // "Parent tidak ditemukan"
			}
			return nil, err
		}
	}

	satker := &entity.SatuanKerja{
		NamaSatuanKerja: cleanName,
		Alias:           toAliasPtr(req.Alias),
		ParentID:        req.ParentID,
	}

	if err := s.repo.Create(ctx, satker); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, apperror.ErrDuplicateData
		}
		return nil, err
	}

	// Ambil ulang untuk response lengkap (dapat parent_nama, dll)
	created, err := s.repo.FindByID(ctx, satker.ID)
	if err != nil {
		return nil, err
	}

	return s.toResponse(created), nil
}

// ==========================================
// 5. GET BY ID
// ==========================================
func (s *satkerService) GetByID(ctx context.Context, id int64) (*dto.SatuanKerjaResponse, error) {
	satker, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}

	return s.toResponse(satker), nil
}

// ==========================================
// 6. GET ALL (flat)
// ==========================================
func (s *satkerService) GetAll(ctx context.Context) ([]*dto.SatuanKerjaResponse, error) {
	satkers, err := s.repo.FindAllWithParent(ctx)
	if err != nil {
		return nil, err
	}

	responses := make([]*dto.SatuanKerjaResponse, 0, len(satkers))
	for _, satker := range satkers {
		responses = append(responses, s.toResponse(satker))
	}

	return responses, nil
}

// ==========================================
// 7. GET TREE (hierarki)
// ==========================================
// Build tree dari flat list — O(n) dengan map.
func (s *satkerService) GetTree(ctx context.Context) ([]*dto.SatuanKerjaTreeResponse, error) {
	satkers, err := s.repo.FindAllWithParent(ctx)
	if err != nil {
		return nil, err
	}

	// 1. Bikin map ID → node (tree response)
	nodeMap := make(map[int64]*dto.SatuanKerjaTreeResponse, len(satkers))
	for _, sk := range satkers {
		nodeMap[sk.ID] = &dto.SatuanKerjaTreeResponse{
			ID:              sk.ID,
			NamaSatuanKerja: sk.NamaSatuanKerja,
			Alias:           sk.Alias,
			ParentID:        sk.ParentID,
			ChildCount:      sk.ChildCount,
			PegawaiCount:    sk.PegawaiCount,
			Children:        []*dto.SatuanKerjaTreeResponse{},
		}
	}

	// 2. Susun hierarki — pasang child ke parent
	var roots []*dto.SatuanKerjaTreeResponse
	for _, sk := range satkers {
		node := nodeMap[sk.ID]

		if sk.ParentID == nil {
			// Root
			roots = append(roots, node)
		} else {
			// Child — pasang ke parent (kalau parent ada di map)
			if parent, ok := nodeMap[*sk.ParentID]; ok {
				parent.Children = append(parent.Children, node)
			} else {
				// Parent tidak ada di list (soft-deleted?) — jadikan root
				roots = append(roots, node)
			}
		}
	}

	return roots, nil
}

// ==========================================
// 8. UPDATE
// ==========================================
func (s *satkerService) Update(
	ctx context.Context,
	id int64,
	req *dto.UpdateSatuanKerjaRequest,
) (*dto.SatuanKerjaResponse, error) {
	// 1. Cek satker ada
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}

	// 2. Validasi nama
	cleanName := strings.TrimSpace(req.NamaSatuanKerja)
	if cleanName == "" {
		return nil, apperror.ErrInvalidInput
	}

	// 3. Validasi parent (kalau diisi)
	if req.ParentID != nil {
		// 3a. Tidak boleh set parent = diri sendiri
		if *req.ParentID == id {
			return nil, apperror.ErrInvalidInput // "Tidak bisa set parent = diri sendiri"
		}

		// 3b. Cek parent ada
		if _, err := s.repo.FindByID(ctx, *req.ParentID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, apperror.ErrInvalidInput // "Parent tidak ditemukan"
			}
			return nil, err
		}

		// 3c. Cek circular — parent baru tidak boleh descendant dari diri sendiri
		isDescendant, err := s.repo.IsDescendant(ctx, id, *req.ParentID)
		if err != nil {
			return nil, err
		}
		if isDescendant {
			return nil, apperror.ErrInvalidInput // "Tidak bisa set parent ke descendant"
		}
	}

	// 4. Update field
	existing.NamaSatuanKerja = cleanName
	existing.Alias = toAliasPtr(req.Alias)
	existing.ParentID = req.ParentID

	if err := s.repo.Update(ctx, existing); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, apperror.ErrDuplicateData
		}
		return nil, err
	}

	// 5. Ambil ulang untuk response
	updated, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return s.toResponse(updated), nil
}

// ==========================================
// 9. DELETE (dengan proteksi)
// ==========================================
func (s *satkerService) Delete(ctx context.Context, id int64) error {
	// 1. Cek satker ada
	if _, err := s.repo.FindByID(ctx, id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperror.ErrNotFound
		}
		return err
	}

	// 2. Proteksi: tidak boleh hapus kalau punya child
	childCount, err := s.repo.CountChildren(ctx, id)
	if err != nil {
		return err
	}
	if childCount > 0 {
		return apperror.ErrInvalidInput // "Masih punya X sub-satuan kerja"
	}

	// 3. Proteksi: tidak boleh hapus kalau punya pegawai
	pegawaiCount, err := s.repo.CountPegawai(ctx, id)
	if err != nil {
		return err
	}
	if pegawaiCount > 0 {
		return apperror.ErrInvalidInput // "Masih ada X pegawai"
	}

	// 4. Soft delete
	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperror.ErrNotFound
		}
		return err
	}

	return nil
}

// ==========================================
// 10. HELPER: MAPPER (Entity → Response)
// ==========================================
func (s *satkerService) toResponse(satker *entity.SatuanKerja) *dto.SatuanKerjaResponse {
	return &dto.SatuanKerjaResponse{
		ID:              satker.ID,
		NamaSatuanKerja: satker.NamaSatuanKerja,
		Alias:           satker.Alias,
		ParentID:        satker.ParentID,
		ParentNama:      satker.ParentNama,
		ParentAlias:     satker.ParentAlias,
		ChildCount:      satker.ChildCount,
		PegawaiCount:    satker.PegawaiCount,
	}
}

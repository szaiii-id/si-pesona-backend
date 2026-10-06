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
type JenisCutiService interface {
	Create(ctx context.Context, req *dto.CreateJenisCutiRequest) (*dto.JenisCutiResponse, error)
	GetAll(ctx context.Context) ([]*dto.JenisCutiResponse, error)
	GetByID(ctx context.Context, id int) (*dto.JenisCutiResponse, error)
	Update(ctx context.Context, id int, req *dto.UpdateJenisCutiRequest) (*dto.JenisCutiResponse, error)
	Delete(ctx context.Context, id int) error
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type jenisCutiService struct {
	repo repository.JenisCutiRepository
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewJenisCutiService(repo repository.JenisCutiRepository) JenisCutiService {
	return &jenisCutiService{
		repo: repo,
	}
}

// ==========================================
// 4. HELPER: MAPPING ERROR POSTGRES
// ==========================================
func mapJenisCutiError(err error) error {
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
		case "23514": // check_violation
			return apperror.ErrInvalidInput
		}
	}

	return err
}

// ==========================================
// 5. HELPER: MAPPER ENTITY -> RESPONSE
// ==========================================
func toJenisCutiResponse(jc *entity.JenisCuti) *dto.JenisCutiResponse {
	return &dto.JenisCutiResponse{
		ID:         jc.ID,
		Kode:       jc.Kode,
		Nama:       jc.Nama,
		Keterangan: jc.Keterangan,
		IsActive:   jc.IsActive,
		Kuota:      []dto.JenisCutiKuotaResponse{},
		CreatedAt:  jc.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:  jc.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

func toJenisCutiKuotaResponse(k *entity.JenisCutiKuota) dto.JenisCutiKuotaResponse {
	return dto.JenisCutiKuotaResponse{
		ID:                       k.ID,
		KategoriPegawai:          k.KategoriPegawai,
		KuotaDefault:             k.KuotaDefault,
		ButuhMasaKerjaMin:        k.ButuhMasaKerjaMin,
		MenghanguskanCutiTahunan: k.MenghanguskanCutiTahunan,
	}
}

// ==========================================
// 6. CREATE (Jenis Cuti + Kuota) — ATOMIC
// ==========================================
func (s *jenisCutiService) Create(
	ctx context.Context,
	req *dto.CreateJenisCutiRequest,
) (*dto.JenisCutiResponse, error) {
	// 1. Validasi kode unik
	kode := strings.ToUpper(strings.TrimSpace(req.Kode))
	existing, err := s.repo.FindByKode(ctx, kode)
	if err == nil && existing != nil {
		return nil, apperror.ErrDuplicateData
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, mapJenisCutiError(err)
	}

	// 2. Tentukan is_active
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	// 3. Susun entity
	jenisCuti := &entity.JenisCuti{
		Kode:       kode,
		Nama:       strings.TrimSpace(req.Nama),
		Keterangan: strings.TrimSpace(req.Keterangan),
		IsActive:   isActive,
	}

	kuotaList := make([]*entity.JenisCutiKuota, 0, len(req.Kuota))
	for _, k := range req.Kuota {
		kuotaList = append(kuotaList, &entity.JenisCutiKuota{
			KategoriPegawai:          strings.ToUpper(strings.TrimSpace(k.KategoriPegawai)),
			KuotaDefault:             k.KuotaDefault,
			ButuhMasaKerjaMin:        k.ButuhMasaKerjaMin,
			MenghanguskanCutiTahunan: k.MenghanguskanCutiTahunan,
		})
	}

	// 4. Atomic insert
	if err := s.repo.CreateWithKuota(ctx, jenisCuti, kuotaList); err != nil {
		return nil, mapJenisCutiError(err)
	}

	// 5. Ambil ulang data lengkap
	return s.GetByID(ctx, jenisCuti.ID)
}

// ==========================================
// 7. GET ALL
// ==========================================
func (s *jenisCutiService) GetAll(ctx context.Context) ([]*dto.JenisCutiResponse, error) {
	list, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, mapJenisCutiError(err)
	}

	result := make([]*dto.JenisCutiResponse, 0, len(list))
	for _, jc := range list {
		kuotaList, err := s.repo.FindKuotaByJenisCutiID(ctx, jc.ID)
		if err != nil {
			return nil, mapJenisCutiError(err)
		}

		resp := toJenisCutiResponse(jc)
		for _, k := range kuotaList {
			resp.Kuota = append(resp.Kuota, toJenisCutiKuotaResponse(k))
		}

		result = append(result, resp)
	}

	return result, nil
}

// ==========================================
// 8. GET BY ID
// ==========================================
func (s *jenisCutiService) GetByID(ctx context.Context, id int) (*dto.JenisCutiResponse, error) {
	jenisCuti, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapJenisCutiError(err)
	}

	kuotaList, err := s.repo.FindKuotaByJenisCutiID(ctx, id)
	if err != nil {
		return nil, mapJenisCutiError(err)
	}

	resp := toJenisCutiResponse(jenisCuti)
	for _, k := range kuotaList {
		resp.Kuota = append(resp.Kuota, toJenisCutiKuotaResponse(k))
	}

	return resp, nil
}

// ==========================================
// 9. UPDATE (Jenis Cuti + Kuota) — ATOMIC
// ==========================================
func (s *jenisCutiService) Update(
	ctx context.Context,
	id int,
	req *dto.UpdateJenisCutiRequest,
) (*dto.JenisCutiResponse, error) {
	// 1. Verifikasi jenis cuti ada
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapJenisCutiError(err)
	}

	// 2. Validasi kode unik (kalau berubah)
	kode := strings.ToUpper(strings.TrimSpace(req.Kode))
	if kode != existing.Kode {
		found, err := s.repo.FindByKode(ctx, kode)
		if err == nil && found != nil && found.ID != id {
			return nil, apperror.ErrDuplicateData
		}
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, mapJenisCutiError(err)
		}
	}

	// 3. Tentukan is_active
	isActive := existing.IsActive
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	// 4. Susun entity
	jenisCuti := &entity.JenisCuti{
		ID:         id,
		Kode:       kode,
		Nama:       strings.TrimSpace(req.Nama),
		Keterangan: strings.TrimSpace(req.Keterangan),
		IsActive:   isActive,
	}

	kuotaList := make([]*entity.JenisCutiKuota, 0, len(req.Kuota))
	for _, k := range req.Kuota {
		kuotaList = append(kuotaList, &entity.JenisCutiKuota{
			KategoriPegawai:          strings.ToUpper(strings.TrimSpace(k.KategoriPegawai)),
			KuotaDefault:             k.KuotaDefault,
			ButuhMasaKerjaMin:        k.ButuhMasaKerjaMin,
			MenghanguskanCutiTahunan: k.MenghanguskanCutiTahunan,
		})
	}

	// 5. Atomic update
	if err := s.repo.UpdateWithKuota(ctx, jenisCuti, kuotaList); err != nil {
		return nil, mapJenisCutiError(err)
	}

	// 6. Ambil ulang
	return s.GetByID(ctx, id)
}

// ==========================================
// 10. DELETE
// ==========================================
func (s *jenisCutiService) Delete(ctx context.Context, id int) error {
	// Cek jenis cuti ada
	if _, err := s.repo.FindByID(ctx, id); err != nil {
		return mapJenisCutiError(err)
	}

	// Hapus jenis cuti (kuota otomatis terhapus via ON DELETE CASCADE)
	if err := s.repo.Delete(ctx, id); err != nil {
		return mapJenisCutiError(err)
	}

	return nil
}

package service

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/utils/hash"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ==========================================
// 1. KONTRAK INTERFACE
// ==========================================
type PegawaiService interface {
	Create(ctx context.Context, req *dto.CreatePegawaiRequest, createdBy int) (*dto.PegawaiResponse, error)
	GetAll(ctx context.Context, search string, page, limit int) (*dto.PegawaiListResponse, error)
	GetByID(ctx context.Context, id int) (*dto.PegawaiResponse, error)
	GetByNIP(ctx context.Context, nip string) (*dto.PegawaiResponse, error)
	Update(ctx context.Context, id int, req *dto.UpdatePegawaiRequest, updatedBy int) (*dto.PegawaiResponse, error)
	Delete(ctx context.Context, id, deletedBy int) error

	// UpdateNIP — perbaiki NIP pegawai (admin only) + audit log
	UpdateNIP(ctx context.Context, id int, req *dto.UpdateNIPRequest, updatedBy int) (*dto.PegawaiResponse, error)
	GetAuditNIP(ctx context.Context, pegawaiID int) ([]*dto.AuditNIPResponse, error)
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type pegawaiService struct {
	repo      repository.PegawaiRepository
	userRepo  repository.UserRepository
	auditRepo repository.AuditNIPRepository
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewPegawaiService(
	repo repository.PegawaiRepository,
	userRepo repository.UserRepository,
	auditRepo repository.AuditNIPRepository,
) PegawaiService {
	return &pegawaiService{
		repo:      repo,
		userRepo:  userRepo,
		auditRepo: auditRepo,
	}
}

// ==========================================
// 4. HELPER: REGEX NIP
// ==========================================
var nipRegex = regexp.MustCompile(`^[0-9]{5,30}$`)

// ==========================================
// 5. HELPER: PARSE TGL BERHENTI
// ==========================================
func parseTglBerhenti(s string) (*time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil, apperror.ErrInvalidInput
	}
	return &t, nil
}

// ==========================================
// 6. HELPER: MAPPER ENTITY -> RESPONSE
// ==========================================
func toPegawaiResponse(p *entity.Pegawai) *dto.PegawaiResponse {
	var tglBerhenti *string
	if p.TglBerhenti != nil {
		s := p.TglBerhenti.Format("2006-01-02")
		tglBerhenti = &s
	}

	return &dto.PegawaiResponse{
		ID:               p.ID,
		NIP:              p.NIP,
		Nama:             p.Nama,
		GelarDepan:       p.GelarDepan,
		GelarBelakang:    p.GelarBelakang,
		NamaPanggilan:    p.NamaPanggilan,
		SatuanKerjaAlias: p.SatuanKerjaAlias,
		SatuanKerjaNama:  p.SatuanKerjaNama,
		StatusPegawaiID:  p.StatusPegawaiID,
		StatusPegawai:    p.StatusPegawai,
		PendidikanAkhir:  p.PendidikanAkhir,
		AvatarURL:        p.AvatarURL,
		TglBerhenti:      tglBerhenti,
		CreatedAt:        p.CreatedAt,
		UpdatedAt:        p.UpdatedAt,
	}
}

// ==========================================
// 7. HELPER: MAPPING ERROR POSTGRES
// ==========================================
// Dipakai juga oleh pegawai_export_service.go & pegawai_import_service.go
// (package service yang sama).
func mapPegawaiError(err error) error {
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
// 8. CREATE (Pegawai + Riwayat Awal + User opsional) — ATOMIC
// ==========================================
func (s *pegawaiService) Create(
	ctx context.Context,
	req *dto.CreatePegawaiRequest,
	createdBy int,
) (*dto.PegawaiResponse, error) {
	// --- 1. Validasi NIP (defense-in-depth) ---
	nip := strings.TrimSpace(req.NIP)
	if !nipRegex.MatchString(nip) {
		return nil, apperror.ErrInvalidInput
	}

	// --- 2. Parse TMT Golongan ---
	tmtGolongan, err := time.Parse("2006-01-02", req.TMTGolongan)
	if err != nil {
		return nil, apperror.ErrInvalidInput
	}

	// --- 3. Parse TMT Jabatan ---
	tmtJabatan, err := time.Parse("2006-01-02", req.TMTJabatan)
	if err != nil {
		return nil, apperror.ErrInvalidInput
	}

	// --- 4. Parse Tgl Berhenti (opsional) ---
	tglBerhenti, err := parseTglBerhenti(req.TglBerhenti)
	if err != nil {
		return nil, err
	}

	// --- 5. Susun entity Pegawai ---
	pegawai := &entity.Pegawai{
		NIP:             nip,
		Nama:            strings.TrimSpace(req.Nama),
		GelarDepan:      strings.TrimSpace(req.GelarDepan),
		GelarBelakang:   strings.TrimSpace(req.GelarBelakang),
		NamaPanggilan:   strings.TrimSpace(req.NamaPanggilan),
		StatusPegawaiID: req.StatusPegawaiID,
		PendidikanAkhir: strings.TrimSpace(req.PendidikanAkhir),
		AvatarURL:       strings.TrimSpace(req.AvatarURL),
		TglBerhenti:     tglBerhenti,
		CreatedBy:       &createdBy,
		UpdatedBy:       &createdBy,
	}

	// --- 6. Kalau password diisi → SUSUN entity.User (belum insert) ---
	var user *entity.User
	if strings.TrimSpace(req.Password) != "" {
		role := strings.TrimSpace(req.Role)
		if role == "" {
			role = DefaultRole
		}

		hashedPassword, err := hash.HashPassword(req.Password)
		if err != nil {
			return nil, err
		}

		user = &entity.User{
			Password:           hashedPassword,
			Role:               role,
			IsActive:           true,
			MustChangePassword: true,
			CreatedBy:          &createdBy,
			UpdatedBy:          &createdBy,
		}
	}

	// --- 7. Insert pegawai + riwayat + user dalam 1 transaction (ATOMIC) ---
	err = s.repo.CreateWithRiwayatAndUser(
		ctx,
		pegawai,
		user,
		req.GolonganID,
		req.JabatanID,
		req.SatuanKerjaID,
		tmtGolongan.Format("2006-01-02"),
		strings.TrimSpace(req.NomorSKGolongan),
		tmtJabatan.Format("2006-01-02"),
		strings.TrimSpace(req.NomorSKJabatan),
	)
	if err != nil {
		return nil, mapPegawaiError(err)
	}

	// --- 8. Ambil ulang data lengkap ---
	created, err := s.repo.FindByID(ctx, pegawai.ID)
	if err != nil {
		return nil, mapPegawaiError(err)
	}

	return toPegawaiResponse(created), nil
}

// ==========================================
// 9. GET ALL
// ==========================================
func (s *pegawaiService) GetAll(
	ctx context.Context,
	search string,
	page, limit int,
) (*dto.PegawaiListResponse, error) {
	page, limit = normalizePagination(page, limit)
	offset := (page - 1) * limit
	search = strings.TrimSpace(search)

	list, total, err := s.repo.FindAll(ctx, search, limit, offset)
	if err != nil {
		return nil, mapPegawaiError(err)
	}

	items := make([]dto.PegawaiResponse, 0, len(list))
	for _, p := range list {
		items = append(items, *toPegawaiResponse(p))
	}

	totalPages := 0
	if total > 0 {
		totalPages = (total + limit - 1) / limit
	}

	return &dto.PegawaiListResponse{
		Data: items,
		Pagination: dto.Pagination{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

// ==========================================
// 10. GET BY ID
// ==========================================
func (s *pegawaiService) GetByID(ctx context.Context, id int) (*dto.PegawaiResponse, error) {
	pegawai, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapPegawaiError(err)
	}

	return toPegawaiResponse(pegawai), nil
}

// ==========================================
// 11. GET BY NIP
// ==========================================
func (s *pegawaiService) GetByNIP(ctx context.Context, nip string) (*dto.PegawaiResponse, error) {
	nip = strings.TrimSpace(nip)
	if nip == "" {
		return nil, apperror.ErrInvalidInput
	}

	pegawai, err := s.repo.FindByNIP(ctx, nip)
	if err != nil {
		return nil, mapPegawaiError(err)
	}

	return toPegawaiResponse(pegawai), nil
}

// ==========================================
// 12. UPDATE
// ==========================================
func (s *pegawaiService) Update(
	ctx context.Context,
	id int,
	req *dto.UpdatePegawaiRequest,
	updatedBy int,
) (*dto.PegawaiResponse, error) {
	if _, err := s.repo.FindByID(ctx, id); err != nil {
		return nil, mapPegawaiError(err)
	}

	tglBerhenti, err := parseTglBerhenti(req.TglBerhenti)
	if err != nil {
		return nil, err
	}

	pegawai := &entity.Pegawai{
		ID:              id,
		Nama:            strings.TrimSpace(req.Nama),
		StatusPegawaiID: req.StatusPegawaiID,
		GelarDepan:      strings.TrimSpace(req.GelarDepan),
		GelarBelakang:   strings.TrimSpace(req.GelarBelakang),
		NamaPanggilan:   strings.TrimSpace(req.NamaPanggilan),
		PendidikanAkhir: strings.TrimSpace(req.PendidikanAkhir),
		AvatarURL:       strings.TrimSpace(req.AvatarURL),
		TglBerhenti:     tglBerhenti,
		UpdatedBy:       &updatedBy,
	}

	if err := s.repo.Update(ctx, pegawai); err != nil {
		return nil, mapPegawaiError(err)
	}

	updated, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapPegawaiError(err)
	}

	return toPegawaiResponse(updated), nil
}

// ==========================================
// 13. DELETE (Soft Delete)
// ==========================================
func (s *pegawaiService) Delete(ctx context.Context, id, deletedBy int) error {
	if err := s.repo.SoftDelete(ctx, id, deletedBy); err != nil {
		return mapPegawaiError(err)
	}
	return nil
}

// ==========================================
// 14. UPDATE NIP (Admin only) + AUDIT LOG
// ==========================================
// Alur:
//  1. Verifikasi pegawai ada
//  2. Verifikasi user (updatedBy) = admin
//  3. Validasi NIP baru (regex)
//  4. Cek NIP sama dengan lama → tolak (no-op)
//  5. Cek NIP unik — kalau sudah dipakai pegawai lain → tolak
//  6. Transaction:
//     6a. Update pegawai.nip
//     6b. Insert audit_nip (nip_lama, nip_baru, alasan, diubah_oleh)
//  7. Ambil ulang data → return
func (s *pegawaiService) UpdateNIP(
	ctx context.Context,
	id int,
	req *dto.UpdateNIPRequest,
	updatedBy int,
) (*dto.PegawaiResponse, error) {
	// --- 1. Verifikasi pegawai ada ---
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapPegawaiError(err)
	}

	// --- 2. Verifikasi user (updatedBy) = admin ---
	admin, err := s.userRepo.FindByID(ctx, updatedBy)
	if err != nil {
		return nil, mapPegawaiError(err)
	}
	if admin.Role != "admin" {
		return nil, apperror.ErrForbidden
	}

	// --- 3. Validasi NIP baru ---
	newNIP := strings.TrimSpace(req.NIP)
	if !nipRegex.MatchString(newNIP) {
		return nil, apperror.ErrInvalidInput
	}

	// --- 4. Cek NIP sama dengan lama → tolak (no-op) ---
	if newNIP == existing.NIP {
		return nil, apperror.ErrInvalidInput
	}

	// --- 5. Cek NIP unik ---
	found, err := s.repo.FindByNIP(ctx, newNIP)
	if err == nil && found != nil && found.ID != id {
		// NIP sudah dipakai pegawai lain
		return nil, apperror.ErrDuplicateData
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		// Error lain (bukan "not found") → teruskan
		return nil, mapPegawaiError(err)
	}

	// --- 6. Simpan NIP lama (untuk audit log) ---
	nipLama := existing.NIP

	// --- 7. Update NIP (single statement) ---
	if err := s.repo.UpdateNIP(ctx, id, newNIP); err != nil {
		return nil, mapPegawaiError(err)
	}

	// --- 8. Insert audit log ---
	audit := &entity.AuditNIP{
		PegawaiID:  id,
		NIPLama:    nipLama,
		NIPBaru:    newNIP,
		Alasan:     strings.TrimSpace(req.Alasan),
		DiubahOleh: updatedBy,
	}
	if err := s.auditRepo.Create(ctx, audit); err != nil {
		// ⚠️ Audit log gagal — tapi NIP sudah berubah.
		// Idealnya pakai transaction. Untuk sekarang, log & lanjut.
		// TODO: bungkus dalam WithTransaction.
		return nil, mapPegawaiError(err)
	}

	// --- 9. Ambil ulang data ---
	updated, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapPegawaiError(err)
	}

	return toPegawaiResponse(updated), nil
}

// ==========================================
// 15. GET AUDIT NIP
// ==========================================
func (s *pegawaiService) GetAuditNIP(ctx context.Context, pegawaiID int) ([]*dto.AuditNIPResponse, error) {
	// 1. Verifikasi pegawai ada
	if _, err := s.repo.FindByID(ctx, pegawaiID); err != nil {
		return nil, mapPegawaiError(err)
	}

	// 2. Ambil audit log
	list, err := s.auditRepo.FindByPegawaiID(ctx, pegawaiID)
	if err != nil {
		return nil, mapPegawaiError(err)
	}

	// 3. Map ke response
	result := make([]*dto.AuditNIPResponse, 0, len(list))
	for _, an := range list {
		result = append(result, &dto.AuditNIPResponse{
			ID:           an.ID,
			PegawaiID:    an.PegawaiID,
			NIPLama:      an.NIPLama,
			NIPBaru:      an.NIPBaru,
			Alasan:       an.Alasan,
			DiubahOleh:   an.DiubahOleh,
			NamaPengubah: an.NamaPengubah,
			CreatedAt:    an.CreatedAt,
		})
	}

	return result, nil
}

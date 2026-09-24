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
	"si-pesona-backend/internal/utils/hash"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ==========================================
// 1. KONTRAK INTERFACE
// ==========================================
type PegawaiService interface {
	Create(ctx context.Context, req *dto.CreatePegawaiRequest) (*dto.PegawaiResponse, error)
	GetAll(ctx context.Context, search string, page, limit int) (*dto.PegawaiListResponse, error)
	GetByID(ctx context.Context, id int) (*dto.PegawaiResponse, error)
	GetByNIP(ctx context.Context, nip string) (*dto.PegawaiResponse, error)
	Update(ctx context.Context, id int, req *dto.UpdatePegawaiRequest) (*dto.PegawaiResponse, error)
	Delete(ctx context.Context, id int) error
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type pegawaiService struct {
	repo     repository.PegawaiRepository
	userRepo repository.UserRepository
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewPegawaiService(
	repo repository.PegawaiRepository,
	userRepo repository.UserRepository,
) PegawaiService {
	return &pegawaiService{
		repo:     repo,
		userRepo: userRepo,
	}
}

// ==========================================
// 4. HELPER: PARSE TGL BERHENTI
// ==========================================
// parseTglBerhenti konversi string "2026-01-03" → *time.Time.
// Return nil kalau string kosong (pegawai belum berhenti).
// Return error kalau format salah.
//
// ⚠️ FIX: DTO sekarang pakai string, entity pakai *time.Time.
// Helper ini jembatan konversinya.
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
// 5. HELPER: MAPPER ENTITY -> RESPONSE
// ==========================================
func toPegawaiResponse(p *entity.Pegawai) *dto.PegawaiResponse {
	// ⚠️ FIX: format *time.Time → *string (date-only)
	// Konsisten dengan pola riwayat (tmt_golongan, tmt_jabatan)
	var tglBerhenti *string
	if p.TglBerhenti != nil {
		s := p.TglBerhenti.Format("2006-01-02")
		tglBerhenti = &s
	}

	return &dto.PegawaiResponse{
		ID:              p.ID,
		UserID:          p.UserID,
		NIP:             p.NIP,
		StatusPegawaiID: p.StatusPegawaiID,
		StatusPegawai:   p.StatusPegawai,
		GelarDepan:      p.GelarDepan,
		Nama:            p.Nama,
		GelarBelakang:   p.GelarBelakang,
		NamaPanggilan:   p.NamaPanggilan,
		PendidikanAkhir: p.PendidikanAkhir,
		AvatarURL:       p.AvatarURL,
		TglBerhenti:     tglBerhenti, // ← *string
		CreatedAt:       p.CreatedAt,
		UpdatedAt:       p.UpdatedAt,
	}
}

// ==========================================
// 6. HELPER: MAPPING ERROR POSTGRES
// ==========================================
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
		}
	}

	return err
}

// ==========================================
// 7. CREATE (Pegawai + Riwayat Awal)
// ==========================================
func (s *pegawaiService) Create(ctx context.Context, req *dto.CreatePegawaiRequest) (*dto.PegawaiResponse, error) {
	// --- 1. Parse TMT Golongan ---
	tmtGolongan, err := time.Parse("2006-01-02", req.TMTGolongan)
	if err != nil {
		return nil, apperror.ErrInvalidInput
	}

	// --- 2. Parse TMT Jabatan ---
	tmtJabatan, err := time.Parse("2006-01-02", req.TMTJabatan)
	if err != nil {
		return nil, apperror.ErrInvalidInput
	}

	// --- 3. Parse Tgl Berhenti (opsional) ---
	// ⚠️ FIX: parse string → *time.Time
	tglBerhenti, err := parseTglBerhenti(req.TglBerhenti)
	if err != nil {
		return nil, err
	}

	// --- 4. Kalau NIP diisi → bikin user dulu ---
	var userID *int
	if strings.TrimSpace(req.NIP) != "" {
		// Password wajib kalau bikin akun
		if strings.TrimSpace(req.Password) == "" {
			return nil, apperror.ErrInvalidInput
		}

		role := strings.TrimSpace(req.Role)
		if role == "" {
			role = DefaultRole // konstanta dari auth_service.go
		}

		newUser, err := s.createUserForPegawai(ctx, req.NIP, req.Password, role)
		if err != nil {
			return nil, err
		}
		userID = &newUser.ID
	}

	// --- 5. Susun entity Pegawai ---
	pegawai := &entity.Pegawai{
		UserID:          userID,
		StatusPegawaiID: req.StatusPegawaiID,
		GelarDepan:      strings.TrimSpace(req.GelarDepan),
		Nama:            strings.TrimSpace(req.Nama),
		GelarBelakang:   strings.TrimSpace(req.GelarBelakang),
		NamaPanggilan:   strings.TrimSpace(req.NamaPanggilan),
		PendidikanAkhir: strings.TrimSpace(req.PendidikanAkhir),
		AvatarURL:       strings.TrimSpace(req.AvatarURL),
		TglBerhenti:     tglBerhenti, // ← *time.Time
	}

	// --- 6. Insert 3 tabel sekaligus (transaction) ---
	err = s.repo.CreateWithRiwayat(
		ctx,
		pegawai,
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

	// --- 7. Ambil ulang data lengkap (untuk response) ---
	created, err := s.repo.FindByID(ctx, pegawai.ID)
	if err != nil {
		return nil, mapPegawaiError(err)
	}

	return toPegawaiResponse(created), nil
}

// ==========================================
// 8. GET ALL (Search + Pagination)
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
// 9. GET BY ID
// ==========================================
func (s *pegawaiService) GetByID(ctx context.Context, id int) (*dto.PegawaiResponse, error) {
	pegawai, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapPegawaiError(err)
	}

	return toPegawaiResponse(pegawai), nil
}

// ==========================================
// 10. GET BY NIP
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
// 11. UPDATE (Hanya biodata, bukan riwayat)
// ==========================================
func (s *pegawaiService) Update(
	ctx context.Context,
	id int,
	req *dto.UpdatePegawaiRequest,
) (*dto.PegawaiResponse, error) {
	// Verifikasi data ada
	if _, err := s.repo.FindByID(ctx, id); err != nil {
		return nil, mapPegawaiError(err)
	}

	// ⚠️ FIX: parse Tgl Berhenti
	tglBerhenti, err := parseTglBerhenti(req.TglBerhenti)
	if err != nil {
		return nil, err
	}

	pegawai := &entity.Pegawai{
		ID:              id,
		StatusPegawaiID: req.StatusPegawaiID,
		GelarDepan:      strings.TrimSpace(req.GelarDepan),
		Nama:            strings.TrimSpace(req.Nama),
		GelarBelakang:   strings.TrimSpace(req.GelarBelakang),
		NamaPanggilan:   strings.TrimSpace(req.NamaPanggilan),
		PendidikanAkhir: strings.TrimSpace(req.PendidikanAkhir),
		AvatarURL:       strings.TrimSpace(req.AvatarURL),
		TglBerhenti:     tglBerhenti, // ← *time.Time
	}

	if err := s.repo.Update(ctx, pegawai); err != nil {
		return nil, mapPegawaiError(err)
	}

	// Ambil ulang data lengkap
	updated, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapPegawaiError(err)
	}

	return toPegawaiResponse(updated), nil
}

// ==========================================
// 12. DELETE
// ==========================================
func (s *pegawaiService) Delete(ctx context.Context, id int) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return mapPegawaiError(err)
	}
	return nil
}

// ==========================================
// 13. HELPER: BUAT USER UNTUK PEGAWAI
// ==========================================
func (s *pegawaiService) createUserForPegawai(
	ctx context.Context,
	nip, password, role string,
) (*entity.User, error) {
	hashedPassword, err := hash.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &entity.User{
		NIP:      strings.TrimSpace(nip),
		Password: hashedPassword,
		Role:     role,
		IsActive: true,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, mapPegawaiError(err)
	}

	return user, nil
}

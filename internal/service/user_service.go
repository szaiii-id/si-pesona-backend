package service

import (
	"context"
	"errors"
	"strings"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/utils/hash"

	"github.com/jackc/pgx/v5"
)

// ==========================================
// 1. KONTRAK INTERFACE
// ==========================================
type UserService interface {
	// List user dengan filter role & status
	GetAllWithFilter(ctx context.Context, search, role string, isActive *bool, page, limit int) (*dto.UserListResponse, error)

	// Detail 1 user
	GetByID(ctx context.Context, id int) (*dto.UserResponse, error)

	// Bikin user untuk pegawai existing
	Create(ctx context.Context, req *dto.CreateUserRequest, createdBy int) (*dto.UserResponse, error)

	// Edit role & status user
	Update(ctx context.Context, id int, req *dto.UpdateUserRequest, updatedBy int) (*dto.UserResponse, error)

	// Reset password user
	ResetPassword(ctx context.Context, id int, req *dto.ResetPasswordRequest, updatedBy int) error

	// Soft delete user
	Delete(ctx context.Context, id, deletedBy int) error

	// Pegawai yang belum punya user (dropdown create)
	GetAvailablePegawai(ctx context.Context, search string, limit int) ([]dto.AvailablePegawaiResponse, error)
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type userService struct {
	userRepo  repository.UserRepository
	auditRepo repository.AuditUserRepository
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewUserService(
	userRepo repository.UserRepository,
	auditRepo repository.AuditUserRepository,
) UserService {
	return &userService{
		userRepo:  userRepo,
		auditRepo: auditRepo,
	}
}

// ==========================================
// 4. HELPER: MAPPER ENTITY -> RESPONSE
// ==========================================
func toUserMgmtResponse(u *entity.User) dto.UserResponse {
	return dto.UserResponse{
		ID:                 u.ID,
		PegawaiID:          u.PegawaiID,
		NIP:                u.NIP,
		Nama:               u.Nama,
		Role:               u.Role,
		IsActive:           u.IsActive,
		MustChangePassword: u.MustChangePassword,
		LastLoginAt:        u.LastLoginAt,
		CreatedAt:          u.CreatedAt,
	}
}

// ==========================================
// 5. HELPER: AUDIT LOG
// ==========================================
// writeAudit — bikin 1 baris audit log.
// Non-blocking: kalau gagal, tidak batalkan operasi utama.
func (s *userService) writeAudit(
	ctx context.Context,
	userID int,
	action string,
	fieldChanged, oldValue, newValue *string,
	changedBy int,
	notes *string,
) {
	audit := &entity.AuditUser{
		UserID:       userID,
		Action:       action,
		FieldChanged: fieldChanged,
		OldValue:     oldValue,
		NewValue:     newValue,
		ChangedBy:    &changedBy,
		Notes:        notes,
	}
	// Best-effort — log kalau error, tapi jangan batalkan operasi
	_ = s.auditRepo.Create(ctx, audit)
}

// ==========================================
// 6. METHOD: GET ALL WITH FILTER
// ==========================================
func (s *userService) GetAllWithFilter(
	ctx context.Context,
	search, role string,
	isActive *bool,
	page, limit int,
) (*dto.UserListResponse, error) {
	page, limit = normalizePagination(page, limit)
	offset := (page - 1) * limit
	search = strings.TrimSpace(search)
	role = strings.TrimSpace(role)

	// Validasi role kalau di-set
	if role != "" && !isValidRole(role) {
		return nil, apperror.ErrInvalidInput
	}

	list, total, err := s.userRepo.FindAllWithFilter(ctx, search, role, isActive, limit, offset)
	if err != nil {
		return nil, mapAuthError(err)
	}

	items := make([]dto.UserResponse, 0, len(list))
	for _, u := range list {
		items = append(items, toUserMgmtResponse(u))
	}

	totalPages := 0
	if total > 0 {
		totalPages = (total + limit - 1) / limit
	}

	return &dto.UserListResponse{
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
// 7. METHOD: GET BY ID
// ==========================================
func (s *userService) GetByID(ctx context.Context, id int) (*dto.UserResponse, error) {
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, mapAuthError(err)
	}

	res := toUserMgmtResponse(user)
	return &res, nil
}

// ==========================================
// 8. METHOD: CREATE
// ==========================================
// Bikin user untuk pegawai existing.
//
// Alur:
//  1. Validasi role
//  2. Cek pegawai ada (via FindByPegawaiID? tidak — cek dulu apakah sudah punya user)
//  3. Cek pegawai belum punya user aktif
//  4. Hash password
//  5. Insert user
//  6. Tulis audit log
func (s *userService) Create(
	ctx context.Context,
	req *dto.CreateUserRequest,
	createdBy int,
) (*dto.UserResponse, error) {
	// 1. Validasi role
	role := strings.TrimSpace(req.Role)
	if !isValidRole(role) {
		return nil, apperror.ErrInvalidInput
	}

	// 2. Cek pegawai belum punya user
	existing, err := s.userRepo.FindByPegawaiID(ctx, req.PegawaiID)
	if err == nil && existing != nil {
		// Sudah ada user
		return nil, apperror.ErrDuplicateData
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, mapAuthError(err)
	}

	// 3. Hash password
	hashedPassword, err := hash.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// 4. Susun entity
	user := &entity.User{
		PegawaiID:          req.PegawaiID,
		Password:           hashedPassword,
		Role:               role,
		IsActive:           true,
		MustChangePassword: true,
		CreatedBy:          &createdBy,
		UpdatedBy:          &createdBy,
	}

	// 5. Insert
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, mapAuthError(err)
	}

	// 6. Audit log
	note := "Bikin akun user baru"
	s.writeAudit(ctx, user.ID, "create", nil, nil, nil, createdBy, &note)

	// 7. Ambil ulang untuk response lengkap (dapat NIP & Nama)
	created, err := s.userRepo.FindByID(ctx, user.ID)
	if err != nil {
		return nil, mapAuthError(err)
	}

	res := toUserMgmtResponse(created)
	return &res, nil
}

// ==========================================
// 9. METHOD: UPDATE (role & status)
// ==========================================
// Alur:
//  1. Cek user ada
//  2. Validasi role
//  3. Proteksi admin terakhir
//  4. Update role (kalau berubah)
//  5. Update status (kalau berubah)
//  6. Tulis audit log
func (s *userService) Update(
	ctx context.Context,
	id int,
	req *dto.UpdateUserRequest,
	updatedBy int,
) (*dto.UserResponse, error) {
	// 1. Cek user ada
	existing, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, mapAuthError(err)
	}

	// 2. Validasi role
	newRole := strings.TrimSpace(req.Role)
	if !isValidRole(newRole) {
		return nil, apperror.ErrInvalidInput
	}

	// 3. Proteksi admin terakhir — kalau user ini admin & mau di-demote
	if existing.Role == "admin" && newRole != "admin" {
		adminCount, err := s.userRepo.CountByRole(ctx, "admin")
		if err != nil {
			return nil, mapAuthError(err)
		}
		if adminCount <= 1 {
			return nil, apperror.ErrInvalidInput // "Tidak bisa mengubah admin terakhir"
		}
	}

	// 4. Update role (kalau berubah)
	if existing.Role != newRole {
		if err := s.userRepo.UpdateRole(ctx, id, newRole, updatedBy); err != nil {
			return nil, mapAuthError(err)
		}
		field := "role"
		oldVal := existing.Role
		newVal := newRole
		s.writeAudit(ctx, id, "update_role", &field, &oldVal, &newVal, updatedBy, nil)
	}

	// 5. Update status (kalau berubah)
	if req.IsActive != nil && *req.IsActive != existing.IsActive {
		// Proteksi: admin terakhir tidak bisa dinonaktifkan
		if existing.Role == "admin" && !*req.IsActive {
			adminCount, err := s.userRepo.CountByRole(ctx, "admin")
			if err != nil {
				return nil, mapAuthError(err)
			}
			if adminCount <= 1 {
				return nil, apperror.ErrInvalidInput
			}
		}

		if err := s.userRepo.UpdateStatus(ctx, id, *req.IsActive, updatedBy); err != nil {
			return nil, mapAuthError(err)
		}

		field := "is_active"
		oldVal := boolToStr(existing.IsActive)
		newVal := boolToStr(*req.IsActive)
		action := "update_status"
		if *req.IsActive {
			action = "activate"
		} else {
			action = "deactivate"
		}
		s.writeAudit(ctx, id, action, &field, &oldVal, &newVal, updatedBy, nil)
	}

	// 6. Ambil ulang
	updated, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, mapAuthError(err)
	}

	res := toUserMgmtResponse(updated)
	return &res, nil
}

// ==========================================
// 10. METHOD: RESET PASSWORD
// ==========================================
func (s *userService) ResetPassword(
	ctx context.Context,
	id int,
	req *dto.ResetPasswordRequest,
	updatedBy int,
) error {
	// 1. Cek user ada
	existing, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return mapAuthError(err)
	}

	// 2. Proteksi: tidak bisa reset password diri sendiri
	if id == updatedBy {
		return apperror.ErrForbidden // "Gunakan menu ganti password"
	}

	// 3. Hash password baru
	hashedPassword, err := hash.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	// 4. Update password
	if err := s.userRepo.ResetPassword(ctx, id, hashedPassword, req.MustChangePassword, updatedBy); err != nil {
		return mapAuthError(err)
	}

	// 5. Audit log
	field := "password"
	_ = existing // pakai existing biar tidak "unused"
	s.writeAudit(ctx, id, "reset_password", &field, nil, nil, updatedBy, nil)

	return nil
}

// ==========================================
// 11. METHOD: DELETE (soft delete)
// ==========================================
func (s *userService) Delete(ctx context.Context, id, deletedBy int) error {
	// 1. Cek user ada
	existing, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return mapAuthError(err)
	}

	// 2. Proteksi: tidak bisa hapus diri sendiri
	if id == deletedBy {
		return apperror.ErrForbidden
	}

	// 3. Proteksi: admin terakhir tidak bisa dihapus
	if existing.Role == "admin" {
		adminCount, err := s.userRepo.CountByRole(ctx, "admin")
		if err != nil {
			return mapAuthError(err)
		}
		if adminCount <= 1 {
			return apperror.ErrInvalidInput
		}
	}

	// 4. Soft delete
	if err := s.userRepo.SoftDelete(ctx, id, deletedBy); err != nil {
		return mapAuthError(err)
	}

	// 5. Audit log
	s.writeAudit(ctx, id, "delete", nil, nil, nil, deletedBy, nil)

	return nil
}

// ==========================================
// 12. METHOD: GET AVAILABLE PEGAWAI
// ==========================================
func (s *userService) GetAvailablePegawai(
	ctx context.Context,
	search string,
	limit int,
) ([]dto.AvailablePegawaiResponse, error) {
	search = strings.TrimSpace(search)

	list, err := s.userRepo.FindPegawaiWithoutUser(ctx, search, limit)
	if err != nil {
		return nil, mapAuthError(err)
	}

	result := make([]dto.AvailablePegawaiResponse, 0, len(list))
	for _, p := range list {
		result = append(result, dto.AvailablePegawaiResponse{
			ID:   p.ID,
			NIP:  p.NIP,
			Nama: p.Nama,
		})
	}

	return result, nil
}

// ==========================================
// 13. HELPER: VALIDASI ROLE
// ==========================================
func isValidRole(role string) bool {
	switch role {
	case "admin", "operator", "pegawai", "pimpinan":
		return true
	}
	return false
}

// ==========================================
// 14. HELPER: BOOL -> STRING (untuk audit log)
// ==========================================
func boolToStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

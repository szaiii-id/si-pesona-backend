package dto

// ==========================================
// REQUEST
// ==========================================

// CreateUserRequest — bikin user untuk pegawai existing
type CreateUserRequest struct {
	PegawaiID int    `json:"pegawai_id" validate:"required,min=1"`
	Role      string `json:"role" validate:"required,oneof=admin operator pegawai pimpinan"`
	Password  string `json:"password" validate:"required,min=8,max=100"`
}

// UpdateUserRequest — edit role & status user
type UpdateUserRequest struct {
	Role     string `json:"role" validate:"required,oneof=admin operator pegawai pimpinan"`
	IsActive *bool  `json:"is_active"`
}

// ResetPasswordRequest — reset password user
type ResetPasswordRequest struct {
	NewPassword        string `json:"new_password" validate:"required,min=8,max=100"`
	MustChangePassword bool   `json:"must_change_password"`
}

// ==========================================
// RESPONSE
// ==========================================

// AvailablePegawaiResponse — pegawai yang belum punya user (untuk dropdown create)
type AvailablePegawaiResponse struct {
	ID   int    `json:"id"`
	NIP  string `json:"nip"`
	Nama string `json:"nama"`
}

package dto

// ==========================================
// REQUEST
// ==========================================

type RegisterRequest struct {
	NIP      string `json:"nip" validate:"required,min=5,max=30"`
	Password string `json:"password" validate:"required,min=8,max=100"`
	Role     string `json:"role" validate:"omitempty,oneof=admin pegawai pimpinan"`
}

type LoginRequest struct {
	NIP      string `json:"nip" validate:"required"`
	Password string `json:"password" validate:"required"`
}

// ==========================================
// RESPONSE
// ==========================================

type UserResponse struct {
	ID       int    `json:"id"`
	NIP      string `json:"nip"`
	Role     string `json:"role"`
	IsActive bool   `json:"is_active"`
}

type LoginResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

type UserListResponse struct {
	Data       []UserResponse `json:"data"`
	Pagination Pagination     `json:"pagination"`
}

type Pagination struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

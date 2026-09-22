package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/service"
	"si-pesona-backend/internal/utils/response"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

// ==========================================
// 1. STRUCT & CONSTRUCTOR
// ==========================================
type AuthHandler struct {
	service  service.AuthService
	validate *validator.Validate
}

func NewAuthHandler(service service.AuthService, validate *validator.Validate) *AuthHandler {
	return &AuthHandler{
		service:  service,
		validate: validate,
	}
}

// ==========================================
// 2. REGISTRASI ROUTING (CHI ROUTER)
// ==========================================
//
// Endpoint:
//
//	POST /auth/register  → daftar user baru
//	POST /auth/login     → login, dapat JWT
//	GET  /auth/users     → list users (search + pagination)
//
// Catatan: untuk sekarang middleware JWT BELUM diaktifkan.
// Endpoint terbuka sementara (development).
func (h *AuthHandler) RegisterRoutes(r chi.Router) {
	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", h.Register)
		r.Post("/login", h.Login)
		r.Get("/users", h.GetAll)
	})
}

// ==========================================
// 3. HELPER: PARSING PAGINATION
// ==========================================
// parsePagination mengekstrak query param page & limit.
// Default: page=1, limit=10. Limit dibatasi maksimal 100.
func parsePagination(r *http.Request) (page, limit int) {
	page = 1
	limit = 10

	if v := r.URL.Query().Get("page"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 {
			page = p
		}
	}

	if v := r.URL.Query().Get("limit"); v != "" {
		if l, err := strconv.Atoi(v); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	return page, limit
}

// ==========================================
// 4. KUMPULAN FUNGSI HANDLER
// ==========================================

// Register menangani POST /auth/register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest

	// 1. Decode JSON
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperror.ErrInvalidInput)
		return
	}

	// 2. Validasi
	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}

	// 3. Eksekusi service
	res, err := h.service.Register(r.Context(), &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, "User berhasil didaftarkan", res)
}

// Login menangani POST /auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest

	// 1. Decode JSON
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperror.ErrInvalidInput)
		return
	}

	// 2. Validasi
	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}

	// 3. Eksekusi service
	res, err := h.service.Login(r.Context(), &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Login berhasil", res)
}

// GetAll menangani GET /auth/users?search=&page=&limit=
func (h *AuthHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	page, limit := parsePagination(r)

	res, err := h.service.GetAll(r.Context(), search, page, limit)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil data users", res)
}

package handler

import (
	"net/http"
	"strconv"

	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/service"
	"si-pesona-backend/internal/utils/response"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

// ==========================================
// 1. STRUCT & CONSTRUCTOR
// ==========================================
type UserHandler struct {
	service  service.UserService
	validate *validator.Validate
}

func NewUserHandler(service service.UserService, validate *validator.Validate) *UserHandler {
	return &UserHandler{
		service:  service,
		validate: validate,
	}
}

// ==========================================
// 2. REGISTRASI ROUTING (CHI ROUTER)
// ==========================================
func (h *UserHandler) RegisterRoutes(r chi.Router) {
	r.Route("/users", func(r chi.Router) {
		r.Get("/", h.GetAll)
		r.Post("/", h.Create)

		// ⚠️ WAJIB didaftarkan SEBELUM /{id}
		//    supaya "available-pegawai" tidak dianggap ID
		r.Get("/available-pegawai", h.GetAvailablePegawai)

		// Route dengan path param
		r.Get("/{id}", h.GetByID)
		r.Patch("/{id}", h.Update)
		r.Post("/{id}/reset-password", h.ResetPassword)
		r.Delete("/{id}", h.Delete)
	})
}

// ==========================================
// 3. HELPER: PARSING PAGINATION & FILTER
// ==========================================
func parseUserFilter(r *http.Request) (page, limit int, role string, isActive *bool) {
	page = 1
	limit = 10

	// Pagination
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

	// Filter role
	role = r.URL.Query().Get("role")

	// Filter is_active
	if v := r.URL.Query().Get("is_active"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			isActive = &b
		}
	}

	return page, limit, role, isActive
}

// ==========================================
// 4. METHOD HANDLER
// ==========================================

// GetAll menangani GET /users?search=&role=&is_active=&page=&limit=
func (h *UserHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	page, limit, role, isActive := parseUserFilter(r)

	ctx, cancel := withTimeout(r)
	defer cancel()

	res, err := h.service.GetAllWithFilter(ctx, search, role, isActive, page, limit)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil data users", res)
}

// GetByID menangani GET /users/{id}
func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	res, err := h.service.GetByID(ctx, id)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil data user", res)
}

// Create menangani POST /users
// Bikin user untuk pegawai existing (yang belum punya akun).
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateUserRequest

	if err := decodeJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	createdBy := GetUserID(r.Context())

	res, err := h.service.Create(ctx, &req, createdBy)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, "User berhasil dibuat", res)
}

// Update menangani PATCH /users/{id}
// Edit role & status (aktif/nonaktif) user.
func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	var req dto.UpdateUserRequest
	if err := decodeJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	updatedBy := GetUserID(r.Context())

	res, err := h.service.Update(ctx, id, &req, updatedBy)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "User berhasil diperbarui", res)
}

// ResetPassword menangani POST /users/{id}/reset-password
// Admin/operator set password baru untuk user.
func (h *UserHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	var req dto.ResetPasswordRequest
	if err := decodeJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	updatedBy := GetUserID(r.Context())

	if err := h.service.ResetPassword(ctx, id, &req, updatedBy); err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Password berhasil direset", nil)
}

// Delete menangani DELETE /users/{id}
// Soft delete user (tanpa hapus pegawai).
func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	deletedBy := GetUserID(r.Context())

	if err := h.service.Delete(ctx, id, deletedBy); err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "User berhasil dihapus", nil)
}

// GetAvailablePegawai menangani GET /users/available-pegawai?search=&limit=
// List pegawai yang BELUM punya user aktif — untuk dropdown create.
func (h *UserHandler) GetAvailablePegawai(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")

	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if l, err := strconv.Atoi(v); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	res, err := h.service.GetAvailablePegawai(ctx, search, limit)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil data pegawai", res)
}

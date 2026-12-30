package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/service"
	"si-pesona-backend/internal/utils/response"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

// ==========================================
// 1. STRUCT & CONSTRUCTOR
// ==========================================
type PengajuanCutiHandler struct {
	service  service.PengajuanCutiService
	validate *validator.Validate
}

func NewPengajuanCutiHandler(service service.PengajuanCutiService, validate *validator.Validate) *PengajuanCutiHandler {
	return &PengajuanCutiHandler{
		service:  service,
		validate: validate,
	}
}

// ==========================================
// 2. REGISTRASI ROUTING
// ==========================================
func (h *PengajuanCutiHandler) RegisterRoutes(r chi.Router) {
	r.Route("/cuti", func(r chi.Router) {
		r.Post("/", h.Create)
		r.Get("/", h.GetAll)
		r.Get("/{id}", h.GetByID)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
	})
}

// ==========================================
// 3. HANDLER: CREATE
// ==========================================
func (h *PengajuanCutiHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreatePengajuanCutiRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperror.ErrInvalidInput)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}

	userID := GetUserID(r.Context())
	userRole := GetRole(r.Context())

	// ==========================================
	// ✅ VALIDASI ROLE
	// ==========================================
	// Admin     → boleh ajukan untuk siapa saja
	// Non-admin → hanya boleh ajukan untuk diri sendiri
	if userRole != "admin" {
		userPegawaiID, err := h.service.GetPegawaiIDByUserID(r.Context(), userID)
		if err != nil {
			response.JSON(w, http.StatusForbidden,
				"Akun Anda tidak terhubung dengan data pegawai", nil)
			return
		}

		if req.PegawaiID != userPegawaiID {
			response.JSON(w, http.StatusForbidden,
				"Anda hanya bisa mengajukan cuti untuk diri sendiri", nil)
			return
		}
	}

	res, err := h.service.Create(r.Context(), &req, userID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, "Pengajuan cuti berhasil dibuat", res)
}

// ==========================================
// 4. HANDLER: GET ALL
// ==========================================
func (h *PengajuanCutiHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	filter := repository.PengajuanCutiFilter{
		PegawaiID:     parseIntQueryCuti(r, "pegawai_id", 0),
		JenisCutiID:   parseIntQueryCuti(r, "jenis_cuti_id", 0),
		Status:        r.URL.Query().Get("status"),
		TanggalDari:   r.URL.Query().Get("tanggal_dari"),
		TanggalSampai: r.URL.Query().Get("tanggal_sampai"),
		Search:        r.URL.Query().Get("search"),
	}

	if !isCutiPrivileged(GetRole(r.Context())) {
		pegawaiID, err := h.service.GetPegawaiIDByUserID(r.Context(), GetUserID(r.Context()))
		if err != nil || pegawaiID == 0 {
			response.JSON(w, http.StatusForbidden, "Akun Anda tidak terhubung dengan data pegawai", nil)
			return
		}
		filter.PegawaiID = pegawaiID
	}

	page := parseIntQueryCuti(r, "page", 1)
	limit := parseIntQueryCuti(r, "limit", 10)

	res, err := h.service.GetAll(r.Context(), filter, page, limit)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil data pengajuan cuti", res)
}

// ==========================================
// 5. HANDLER: GET BY ID
// ==========================================
func (h *PengajuanCutiHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	res, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}
	if !isCutiPrivileged(GetRole(r.Context())) {
		pegawaiID, err := h.service.GetPegawaiIDByUserID(r.Context(), GetUserID(r.Context()))
		if err != nil || pegawaiID == 0 || res.PegawaiID != pegawaiID {
			response.Error(w, apperror.ErrForbidden)
			return
		}
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil data pengajuan cuti", res)
}

func isCutiPrivileged(role string) bool {
	return role == "admin" || role == "operator" || role == "pimpinan"
}

// ==========================================
// 6. HANDLER: UPDATE
// ==========================================
func (h *PengajuanCutiHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	var req dto.UpdatePengajuanCutiRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperror.ErrInvalidInput)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}

	userID := GetUserID(r.Context())
	userRole := GetRole(r.Context())

	// ==========================================
	// ✅ VALIDASI ROLE
	// ==========================================
	// Admin     → boleh edit pengajuan siapa saja
	// Non-admin → hanya boleh edit pengajuan sendiri
	if userRole != "admin" && userRole != "operator" {
		pengajuan, err := h.service.GetByID(r.Context(), id)
		if err != nil {
			response.Error(w, err)
			return
		}

		userPegawaiID, err := h.service.GetPegawaiIDByUserID(r.Context(), userID)
		if err != nil {
			response.JSON(w, http.StatusForbidden,
				"Akun Anda tidak terhubung dengan data pegawai", nil)
			return
		}

		if pengajuan.PegawaiID != userPegawaiID {
			response.JSON(w, http.StatusForbidden,
				"Anda hanya bisa mengedit pengajuan cuti diri sendiri", nil)
			return
		}
	}

	res, err := h.service.Update(r.Context(), id, &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Pengajuan cuti berhasil diperbarui", res)
}

// ==========================================
// 7. HANDLER: DELETE
// ==========================================
func (h *PengajuanCutiHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	userID := GetUserID(r.Context())
	userRole := GetRole(r.Context())

	// ==========================================
	// ✅ VALIDASI ROLE
	// ==========================================
	// Admin     → boleh hapus pengajuan siapa saja
	// Non-admin → hanya boleh hapus pengajuan sendiri
	if userRole != "admin" && userRole != "operator" {
		pengajuan, err := h.service.GetByID(r.Context(), id)
		if err != nil {
			response.Error(w, err)
			return
		}

		userPegawaiID, err := h.service.GetPegawaiIDByUserID(r.Context(), userID)
		if err != nil {
			response.JSON(w, http.StatusForbidden,
				"Akun Anda tidak terhubung dengan data pegawai", nil)
			return
		}

		if pengajuan.PegawaiID != userPegawaiID {
			response.JSON(w, http.StatusForbidden,
				"Anda hanya bisa menghapus pengajuan cuti diri sendiri", nil)
			return
		}
	}

	if err := h.service.Delete(r.Context(), id, userID); err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Pengajuan cuti berhasil dihapus", nil)
}

// ==========================================
// 8. HELPER: PARSE INT QUERY
// ==========================================
func parseIntQueryCuti(r *http.Request, key string, defaultVal int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return defaultVal
	}

	i, err := strconv.Atoi(v)
	if err != nil {
		return defaultVal
	}

	return i
}

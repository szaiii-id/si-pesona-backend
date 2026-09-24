package handler

import (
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
type PegawaiHandler struct {
	service  service.PegawaiService
	validate *validator.Validate
}

func NewPegawaiHandler(service service.PegawaiService, validate *validator.Validate) *PegawaiHandler {
	return &PegawaiHandler{
		service:  service,
		validate: validate,
	}
}

// ==========================================
// 2. REGISTRASI ROUTING (CHI ROUTER)
// ==========================================
func (h *PegawaiHandler) RegisterRoutes(r chi.Router) {
	r.Route("/pegawai", func(r chi.Router) {
		r.Post("/", h.Create)
		r.Get("/", h.GetAll)
		r.Get("/{id}", h.GetByID)
		r.Get("/nip/{nip}", h.GetByNIP)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
	})
}

// ==========================================
// 3. HELPER: PARSING PAGINATION
// ==========================================
func parsePegawaiPagination(r *http.Request) (page, limit int) {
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
// ⚠️ NOTE: parseID, decodeJSON, withTimeout, maxBodyBytes
// sudah dideklarasikan di riwayat_handler.go (package yang sama).
// Jadi bisa dipakai langsung di sini tanpa duplikasi.

// Create menangani POST /pegawai
func (h *PegawaiHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreatePegawaiRequest

	// Decode JSON (helper dari riwayat_handler.go)
	if err := decodeJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}

	// Validasi
	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}

	// Bungkus context dengan timeout (helper dari riwayat_handler.go)
	ctx, cancel := withTimeout(r)
	defer cancel()

	// Eksekusi service
	res, err := h.service.Create(ctx, &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, "Pegawai berhasil ditambahkan", res)
}

// GetAll menangani GET /pegawai?search=&page=&limit=
func (h *PegawaiHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	page, limit := parsePegawaiPagination(r)

	ctx, cancel := withTimeout(r)
	defer cancel()

	res, err := h.service.GetAll(ctx, search, page, limit)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil seluruh data pegawai", res)
}

// GetByID menangani GET /pegawai/{id}
func (h *PegawaiHandler) GetByID(w http.ResponseWriter, r *http.Request) {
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

	response.JSON(w, http.StatusOK, "Berhasil mengambil data pegawai", res)
}

// GetByNIP menangani GET /pegawai/nip/{nip}
func (h *PegawaiHandler) GetByNIP(w http.ResponseWriter, r *http.Request) {
	nip := chi.URLParam(r, "nip")
	if nip == "" {
		response.Error(w, apperror.ErrInvalidInput)
		return
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	res, err := h.service.GetByNIP(ctx, nip)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil data pegawai", res)
}

// Update menangani PUT /pegawai/{id}
func (h *PegawaiHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	var req dto.UpdatePegawaiRequest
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

	res, err := h.service.Update(ctx, id, &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Pegawai berhasil diperbarui", res)
}

// Delete menangani DELETE /pegawai/{id}
func (h *PegawaiHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	if err := h.service.Delete(ctx, id); err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Pegawai berhasil dihapus", nil)
}

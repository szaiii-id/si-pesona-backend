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
type SatkerHandler struct {
	service  service.SatkerService
	validate *validator.Validate
}

func NewSatkerHandler(service service.SatkerService, validate *validator.Validate) *SatkerHandler {
	return &SatkerHandler{
		service:  service,
		validate: validate,
	}
}

// ==========================================
// 2. REGISTRASI ROUTING (CHI ROUTER)
// ==========================================
func (h *SatkerHandler) RegisterRoutes(r chi.Router) {
	r.Route("/satker", func(r chi.Router) {
		r.Post("/", h.Create)
		r.Get("/", h.GetAll)

		// ⚠️ WAJIB didaftarkan SEBELUM /{id}
		//    supaya "tree" tidak dianggap ID
		r.Get("/tree", h.GetTree)

		r.Get("/{id}", h.GetByID)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
	})
}

// ==========================================
// 3. HELPER: PARSE ID
// ==========================================
func parseSatkerID(r *http.Request) (int64, error) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		return 0, apperror.ErrInvalidInput
	}
	return id, nil
}

// ==========================================
// 4. KUMPULAN FUNGSI HANDLER
// ==========================================

// Create menangani POST /satker
func (h *SatkerHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateSatuanKerjaRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperror.ErrInvalidInput)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	res, err := h.service.Create(ctx, &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, "Satuan kerja berhasil ditambahkan", res)
}

// GetAll menangani GET /satker
func (h *SatkerHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := withTimeout(r)
	defer cancel()

	res, err := h.service.GetAll(ctx)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil seluruh data satuan kerja", res)
}

// GetTree menangani GET /satker/tree
// Return hierarki terstruktur (parent → children).
func (h *SatkerHandler) GetTree(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := withTimeout(r)
	defer cancel()

	res, err := h.service.GetTree(ctx)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil hierarki satuan kerja", res)
}

// GetByID menangani GET /satker/{id}
func (h *SatkerHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseSatkerID(r)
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

	response.JSON(w, http.StatusOK, "Berhasil mengambil data satuan kerja", res)
}

// Update menangani PUT /satker/{id}
func (h *SatkerHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseSatkerID(r)
	if err != nil {
		response.Error(w, err)
		return
	}

	var req dto.UpdateSatuanKerjaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperror.ErrInvalidInput)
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

	response.JSON(w, http.StatusOK, "Satuan kerja berhasil diperbarui", res)
}

// Delete menangani DELETE /satker/{id}
// Soft delete — dengan proteksi (tidak boleh punya child/pegawai).
func (h *SatkerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseSatkerID(r)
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

	response.JSON(w, http.StatusOK, "Satuan kerja berhasil dihapus", nil)
}

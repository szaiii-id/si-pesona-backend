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
type StatusPegawaiHandler struct {
	service  service.StatusPegawaiService
	validate *validator.Validate
}

func NewStatusPegawaiHandler(service service.StatusPegawaiService, validate *validator.Validate) *StatusPegawaiHandler {
	return &StatusPegawaiHandler{
		service:  service,
		validate: validate,
	}
}

// ==========================================
// 2. REGISTRASI ROUTING (CHI ROUTER)
// ==========================================
func (h *StatusPegawaiHandler) RegisterRoutes(r chi.Router) {
	r.Route("/status-pegawai", func(r chi.Router) {
		r.Post("/", h.Create)
		r.Get("/", h.GetAll)
		r.Get("/{id}", h.GetByID)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
	})
}

// ==========================================
// 3. KUMPULAN FUNGSI HANDLER
// ==========================================

func (h *StatusPegawaiHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateStatusPegawaiRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperror.ErrInvalidInput)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}

	res, err := h.service.Create(r.Context(), &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, "Status pegawai berhasil ditambahkan", res)
}

func (h *StatusPegawaiHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	res, err := h.service.GetAll(r.Context())
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil seluruh data status pegawai", res)
}

func (h *StatusPegawaiHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.Error(w, apperror.ErrInvalidInput)
		return
	}

	res, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil data status pegawai", res)
}

func (h *StatusPegawaiHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.Error(w, apperror.ErrInvalidInput)
		return
	}

	var req dto.UpdateStatusPegawaiRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperror.ErrInvalidInput)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}

	res, err := h.service.Update(r.Context(), id, &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Status pegawai berhasil diperbarui", res)
}

func (h *StatusPegawaiHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.Error(w, apperror.ErrInvalidInput)
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Status pegawai berhasil dihapus", nil)
}

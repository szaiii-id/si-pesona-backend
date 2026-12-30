package handler

import (
	"encoding/json"
	"net/http"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/service"
	"si-pesona-backend/internal/utils/response"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

type CutiAturanHandler struct {
	service  service.CutiAturanService
	validate *validator.Validate
}

func NewCutiAturanHandler(svc service.CutiAturanService, validate *validator.Validate) *CutiAturanHandler {
	return &CutiAturanHandler{service: svc, validate: validate}
}

func (h *CutiAturanHandler) RegisterRoutes(r chi.Router) {
	r.Get("/jenis-cuti/{id}/form-schema", h.FormSchema)
	r.Post("/cuti/preview-durasi", h.PreviewDurasi)
}

func (h *CutiAturanHandler) FormSchema(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.service.GetFormSchema(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil schema form cuti", res)
}

func (h *CutiAturanHandler) PreviewDurasi(w http.ResponseWriter, r *http.Request) {
	var req dto.PreviewDurasiRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperror.ErrInvalidInput)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}
	res, err := h.service.PreviewDurasi(r.Context(), &req)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil menghitung preview durasi", res)
}

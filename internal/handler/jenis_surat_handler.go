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

type JenisSuratHandler struct {
	service  service.JenisSuratService
	validate *validator.Validate
}

func NewJenisSuratHandler(svc service.JenisSuratService, validate *validator.Validate) *JenisSuratHandler {
	return &JenisSuratHandler{service: svc, validate: validate}
}

func (h *JenisSuratHandler) MountReadRoutes(r chi.Router) {
	r.Get("/jenis-surat", h.List)
}

func (h *JenisSuratHandler) MountMutationRoutes(r chi.Router) {
	r.Put("/jenis-surat/{kode}", h.Update)
}

func (h *JenisSuratHandler) List(w http.ResponseWriter, r *http.Request) {
	res, err := h.service.List(r.Context())
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil daftar jenis surat", res)
}

func decodeJenisSuratJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return apperror.ErrInvalidInput
	}
	return nil
}

func (h *JenisSuratHandler) Update(w http.ResponseWriter, r *http.Request) {
	kode := chi.URLParam(r, "kode")
	var req dto.UpdateJenisSuratRequest
	if err := decodeJenisSuratJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: pastikan input sesuai aturan"))
		return
	}
	res, err := h.service.Update(r.Context(), kode, &req, GetUserID(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Jenis surat berhasil diperbarui", res)
}

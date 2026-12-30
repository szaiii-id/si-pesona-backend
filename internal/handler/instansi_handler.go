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

type InstansiHandler struct {
	service  service.InstansiService
	validate *validator.Validate
}

func NewInstansiHandler(svc service.InstansiService, validate *validator.Validate) *InstansiHandler {
	return &InstansiHandler{service: svc, validate: validate}
}

// RegisterRoutes mendaftarkan endpoint terproteksi.
func (h *InstansiHandler) RegisterRoutes(r chi.Router) {
	r.Get("/pengaturan/instansi", h.Get)
	r.Put("/pengaturan/instansi", h.Update)
	r.Post("/pengaturan/instansi/logo", h.UploadLogo)
	r.Delete("/pengaturan/instansi/logo", h.DeleteLogo)
}

func (h *InstansiHandler) Get(w http.ResponseWriter, r *http.Request) {
	res, err := h.service.Get(r.Context())
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil pengaturan instansi", res)
}

func (h *InstansiHandler) Update(w http.ResponseWriter, r *http.Request) {
	var req dto.UpdateInstansiRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperror.ErrInvalidInput)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}
	res, err := h.service.Update(r.Context(), &req, GetUserID(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Pengaturan instansi berhasil disimpan", res)
}

func (h *InstansiHandler) UploadLogo(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
	if err := r.ParseMultipartForm(3 << 20); err != nil {
		response.Error(w, apperror.NewBadRequest("file logo terlalu besar atau format multipart tidak valid"))
		return
	}
	file, _, err := r.FormFile("logo")
	if err != nil {
		response.Error(w, apperror.NewBadRequest("file logo wajib diisi pada field 'logo'"))
		return
	}
	defer file.Close()

	res, err := h.service.UploadLogo(r.Context(), file, GetUserID(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Logo instansi berhasil diperbarui", res)
}

func (h *InstansiHandler) DeleteLogo(w http.ResponseWriter, r *http.Request) {
	res, err := h.service.DeleteLogo(r.Context(), GetUserID(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Logo kustom dihapus, kop memakai logo default", res)
}

// Logo bersifat publik agar dapat ditampilkan langsung oleh browser.
func (h *InstansiHandler) Logo(w http.ResponseWriter, r *http.Request) {
	data, err := h.service.ReadLogo(r.Context())
	if err != nil {
		response.Error(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Disposition", `inline; filename="logo.png"`)
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

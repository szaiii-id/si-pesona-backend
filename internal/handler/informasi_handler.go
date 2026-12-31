package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/service"
	"si-pesona-backend/internal/utils/response"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

type InformasiHandler struct {
	service  service.InformasiService
	validate *validator.Validate
}

func NewInformasiHandler(svc service.InformasiService, validate *validator.Validate) *InformasiHandler {
	return &InformasiHandler{service: svc, validate: validate}
}

func (h *InformasiHandler) RegisterReadRoutes(r chi.Router) {
	r.Get("/informasi", h.List)
	r.Get("/informasi/{id}", h.GetByID)
	r.Get("/informasi/{id}/lampiran/{lampiran_id}", h.DownloadLampiran)
}

func (h *InformasiHandler) RegisterMutationRoutes(r chi.Router) {
	r.Post("/informasi", h.Create)
	r.Put("/informasi/{id}", h.Update)
	r.Delete("/informasi/{id}", h.Delete)
	r.Post("/informasi/{id}/lampiran", h.UploadLampiran)
	r.Delete("/informasi/{id}/lampiran/{lampiran_id}", h.DeleteLampiran)
}

func parseInformasiID(raw, name string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || id <= 0 {
		return 0, apperror.NewBadRequest(name + " tidak valid")
	}
	return id, nil
}

func decodeInformasiJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return apperror.ErrInvalidInput
	}
	return nil
}

func parseInformasiPagination(r *http.Request) (int, int, error) {
	page := 1
	limit := 10
	if raw := strings.TrimSpace(r.URL.Query().Get("page")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			return 0, 0, apperror.NewBadRequest("parameter page tidak valid")
		}
		page = v
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			return 0, 0, apperror.NewBadRequest("parameter limit tidak valid")
		}
		if v > 50 {
			v = 50
		}
		limit = v
	}
	return page, limit, nil
}

func (h *InformasiHandler) List(w http.ResponseWriter, r *http.Request) {
	page, limit, err := parseInformasiPagination(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	filter := repository.InformasiFilter{
		Kategori: strings.TrimSpace(r.URL.Query().Get("kategori")),
		Search:   strings.TrimSpace(r.URL.Query().Get("search")),
	}
	res, err := h.service.List(r.Context(), filter, page, limit)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil daftar informasi", res)
}

func (h *InformasiHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseInformasiID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil detail informasi", res)
}

func (h *InformasiHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateInformasiRequest
	if err := decodeInformasiJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: pastikan input sesuai aturan"))
		return
	}
	res, err := h.service.Create(r.Context(), &req, GetUserID(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, "Informasi berhasil ditambahkan", res)
}

func (h *InformasiHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseInformasiID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	var req dto.UpdateInformasiRequest
	if err := decodeInformasiJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: pastikan input sesuai aturan"))
		return
	}
	res, err := h.service.Update(r.Context(), id, &req, GetUserID(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Informasi berhasil diperbarui", res)
}

func (h *InformasiHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseInformasiID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	if err := h.service.Delete(r.Context(), id, GetUserID(r.Context())); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Informasi berhasil dihapus", nil)
}

func (h *InformasiHandler) UploadLampiran(w http.ResponseWriter, r *http.Request) {
	informasiID, err := parseInformasiID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	maxBody := int64(service.MaxInformasiLampiranFiles*service.MaxInformasiLampiranSize) + (4 << 20)
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			response.Error(w, apperror.NewBadRequest("total ukuran unggahan terlalu besar"))
			return
		}
		response.Error(w, apperror.NewBadRequest("gagal membaca form upload"))
		return
	}
	if r.MultipartForm != nil {
		defer func() { _ = r.MultipartForm.RemoveAll() }()
	}
	headers := r.MultipartForm.File["files"]
	if len(headers) == 0 {
		response.Error(w, apperror.NewBadRequest("file lampiran wajib diunggah pada field 'files'"))
		return
	}
	if len(headers) > service.MaxInformasiLampiranFiles {
		response.Error(w, apperror.NewBadRequest(fmt.Sprintf("maksimal %d file per unggahan", service.MaxInformasiLampiranFiles)))
		return
	}
	files := make([]dto.InformasiLampiranInput, 0, len(headers))
	for _, header := range headers {
		file, err := header.Open()
		if err != nil {
			response.Error(w, apperror.NewBadRequest("gagal membuka file lampiran"))
			return
		}
		data, readErr := io.ReadAll(io.LimitReader(file, service.MaxInformasiLampiranSize+1))
		_ = file.Close()
		if readErr != nil {
			response.Error(w, apperror.NewBadRequest("gagal membaca file lampiran"))
			return
		}
		files = append(files, dto.InformasiLampiranInput{NamaAsli: header.Filename, Data: data})
	}
	res, err := h.service.UploadLampiran(r.Context(), informasiID, files, GetUserID(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, "Lampiran informasi berhasil diunggah", res)
}

func (h *InformasiHandler) DownloadLampiran(w http.ResponseWriter, r *http.Request) {
	informasiID, err := parseInformasiID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	lampiranID, err := parseInformasiID(chi.URLParam(r, "lampiran_id"), "lampiran_id")
	if err != nil {
		response.Error(w, err)
		return
	}
	meta, data, err := h.service.DownloadLampiran(r.Context(), informasiID, lampiranID)
	if err != nil {
		response.Error(w, err)
		return
	}
	preview := r.URL.Query().Get("preview") == "1" &&
		(meta.MimeType == "application/pdf" || meta.MimeType == "image/jpeg" || meta.MimeType == "image/png")
	dispositionType := "attachment"
	if preview {
		dispositionType = "inline"
	}
	disposition := mime.FormatMediaType(dispositionType, map[string]string{"filename": meta.NamaAsli})
	if disposition == "" {
		disposition = fmt.Sprintf(`%s; filename="lampiran-%d"`, dispositionType, meta.ID)
	}
	w.Header().Set("Content-Type", meta.MimeType)
	w.Header().Set("Content-Disposition", disposition)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
	w.Header().Set("Cache-Control", "private, no-store")
	if _, err := w.Write(data); err != nil && !errors.Is(err, io.ErrClosedPipe) {
		return
	}
}

func (h *InformasiHandler) DeleteLampiran(w http.ResponseWriter, r *http.Request) {
	informasiID, err := parseInformasiID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	lampiranID, err := parseInformasiID(chi.URLParam(r, "lampiran_id"), "lampiran_id")
	if err != nil {
		response.Error(w, err)
		return
	}
	if err := h.service.DeleteLampiran(r.Context(), informasiID, lampiranID); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Lampiran informasi berhasil dihapus", nil)
}

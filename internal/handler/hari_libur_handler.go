package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/holiday"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/service"
	"si-pesona-backend/internal/utils/response"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

type HariLiburHandler struct {
	service  service.HariLiburService
	validate *validator.Validate
}

func NewHariLiburHandler(svc service.HariLiburService, validate *validator.Validate) *HariLiburHandler {
	return &HariLiburHandler{service: svc, validate: validate}
}

func (h *HariLiburHandler) RegisterReadRoutes(r chi.Router) {
	r.Get("/hari-libur", h.List)
	r.Get("/hari-libur/status", h.Status)
}

func (h *HariLiburHandler) RegisterMutationRoutes(r chi.Router) {
	r.Post("/hari-libur", h.Create)
	r.Get("/hari-libur/template", h.Template)
	r.Post("/hari-libur/sync", h.Sync)
	r.Post("/hari-libur/import", h.ImportExcel)
	r.Post("/hari-libur/import-ics", h.ImportICS)
	r.Put("/hari-libur/{id}", h.Update)
	r.Patch("/hari-libur/{id}/aktif", h.SetAktif)
	r.Delete("/hari-libur/{id}", h.Delete)
}

func parseID64(raw string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || id <= 0 {
		return 0, apperror.NewBadRequest("id tidak valid")
	}
	return id, nil
}

func (h *HariLiburHandler) List(w http.ResponseWriter, r *http.Request) {
	filter := repository.HariLiburFilter{
		Jenis:  strings.TrimSpace(r.URL.Query().Get("jenis")),
		Sumber: strings.TrimSpace(r.URL.Query().Get("sumber")),
		Search: strings.TrimSpace(r.URL.Query().Get("q")),
	}
	if v := strings.TrimSpace(r.URL.Query().Get("tahun")); v != "" {
		year, err := strconv.Atoi(v)
		if err != nil {
			response.Error(w, apperror.NewBadRequest("parameter tahun tidak valid"))
			return
		}
		filter.Tahun = year
	}
	if v := strings.TrimSpace(r.URL.Query().Get("is_aktif")); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			response.Error(w, apperror.NewBadRequest("parameter is_aktif tidak valid"))
			return
		}
		filter.IsAktif = &b
	}
	res, err := h.service.List(r.Context(), filter)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil data hari libur", res)
}

func (h *HariLiburHandler) Status(w http.ResponseWriter, r *http.Request) {
	res, err := h.service.Status(r.Context())
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil status hari libur", res)
}

func (h *HariLiburHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateHariLiburRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperror.ErrInvalidInput)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}
	res, err := h.service.Create(r.Context(), &req, GetUserID(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, "Hari libur berhasil ditambahkan", res)
}

func (h *HariLiburHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, err)
		return
	}
	var req dto.UpdateHariLiburRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperror.ErrInvalidInput)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}
	res, err := h.service.Update(r.Context(), id, &req, GetUserID(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Hari libur berhasil diperbarui", res)
}

func (h *HariLiburHandler) SetAktif(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, err)
		return
	}
	var req dto.SetHariLiburAktifRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperror.ErrInvalidInput)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}
	res, err := h.service.SetAktif(r.Context(), id, *req.IsAktif, GetUserID(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Status hari libur berhasil diperbarui", res)
}

func (h *HariLiburHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, err)
		return
	}
	if err := h.service.Delete(r.Context(), id); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Hari libur berhasil dihapus", nil)
}

func (h *HariLiburHandler) Sync(w http.ResponseWriter, r *http.Request) {
	var req dto.HariLiburSyncRequest
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
			response.Error(w, apperror.ErrInvalidInput)
			return
		}
	}
	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan tahun valid", nil)
		return
	}
	uid := GetUserID(r.Context())
	res, err := h.service.Sync(r.Context(), req.Tahun, &uid)
	if err != nil {
		if errors.Is(err, service.ErrHolidaySyncInProgress) {
			response.JSON(w, http.StatusConflict, "Sinkronisasi hari libur sedang berjalan", nil)
			return
		}
		if errors.Is(err, service.ErrHolidaySyncDisabled) {
			response.JSON(w, http.StatusServiceUnavailable, "Sinkronisasi hari libur belum dikonfigurasi (HOLIDAY_SYNC_URL kosong)", nil)
			return
		}
		response.Error(w, err)
		return
	}
	msg := "Sinkronisasi hari libur berhasil"
	if res.Status != "success" {
		msg = "Sinkronisasi hari libur selesai dengan kegagalan"
	}
	response.JSON(w, http.StatusOK, msg, res)
}

func (h *HariLiburHandler) Template(w http.ResponseWriter, r *http.Request) {
	buf, err := h.service.Template(r.Context())
	if err != nil {
		response.Error(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="template_hari_libur.xlsx"`)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(buf)))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(buf)
}

func (h *HariLiburHandler) readImportFile(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, holiday.MaxImportBytes+2<<20)
	if err := r.ParseMultipartForm(2 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			response.Error(w, apperror.NewBadRequest("ukuran file maksimal 5 MB"))
			return nil, false
		}
		response.Error(w, apperror.NewBadRequest("gagal membaca file upload"))
		return nil, false
	}
	if r.MultipartForm != nil {
		defer func() { _ = r.MultipartForm.RemoveAll() }()
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		response.Error(w, apperror.NewBadRequest("file wajib diunggah pada field 'file'"))
		return nil, false
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, holiday.MaxImportBytes+1))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("gagal membaca file"))
		return nil, false
	}
	if len(data) > holiday.MaxImportBytes {
		response.Error(w, apperror.NewBadRequest("ukuran file maksimal 5 MB"))
		return nil, false
	}
	if len(data) == 0 {
		response.Error(w, apperror.NewBadRequest("file kosong"))
		return nil, false
	}
	return data, true
}

func (h *HariLiburHandler) ImportExcel(w http.ResponseWriter, r *http.Request) {
	data, ok := h.readImportFile(w, r)
	if !ok {
		return
	}
	res, err := h.service.ImportExcel(r.Context(), bytes.NewReader(data), GetUserID(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Import Excel hari libur selesai diproses", res)
}

func (h *HariLiburHandler) ImportICS(w http.ResponseWriter, r *http.Request) {
	data, ok := h.readImportFile(w, r)
	if !ok {
		return
	}
	res, err := h.service.ImportICS(r.Context(), bytes.NewReader(data), GetUserID(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Import ICS hari libur selesai diproses", res)
}

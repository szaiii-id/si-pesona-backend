package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/service"
	"si-pesona-backend/internal/utils/response"
	"si-pesona-backend/internal/utils/tanggalwita"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

type SppdHandler struct {
	service  service.SppdService
	validate *validator.Validate
}

func NewSppdHandler(svc service.SppdService, validate *validator.Validate) *SppdHandler {
	return &SppdHandler{service: svc, validate: validate}
}

func (h *SppdHandler) MountReadRoutes(r chi.Router) {
	r.Get("/sppd/export/excel", h.Export)
	r.Get("/sppd", h.List)
	r.Get("/sppd/{id}", h.GetByID)
	r.Get("/sppd/{id}/dokumen", h.Dokumen)
}

func (h *SppdHandler) MountMutationRoutes(r chi.Router) {
	r.Post("/sppd", h.Create)
	r.Put("/sppd/{id}", h.Update)
	r.Delete("/sppd/{id}", h.Delete)
	r.Post("/sppd/{id}/submit", h.Submit)
	r.Post("/sppd/{id}/return", h.ReturnToDraft)
	r.Post("/sppd/{id}/terbitkan", h.Publish)
	r.Post("/sppd/{id}/selesai", h.Finish)
	r.Post("/sppd/{id}/batal", h.Cancel)
	r.Post("/surat-tugas/{id}/generate-sppd", h.GenerateFromSpt)
}

func sppdActor(r *http.Request) service.SppdActor {
	return service.SppdActor{
		UserID:    GetUserID(r.Context()),
		PegawaiID: GetPegawaiID(r.Context()),
		Role:      GetRole(r.Context()),
	}
}

func decodeSppdOptionalJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	if r.Body == nil {
		return nil
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return apperror.ErrInvalidInput
	}
	return nil
}

func parseSppdFilter(r *http.Request) (repository.SppdFilter, error) {
	var filter repository.SppdFilter
	tahun, err := parseSuratTugasTahun(r.URL.Query().Get("tahun"))
	if err != nil {
		return filter, err
	}
	filter.Tahun = tahun
	q := r.URL.Query()
	if raw := strings.TrimSpace(q.Get("bulan")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 || v > 12 {
			return filter, apperror.NewBadRequest("parameter bulan tidak valid")
		}
		filter.Bulan = v
	}
	filter.Status = strings.TrimSpace(q.Get("status"))
	filter.Search = strings.TrimSpace(q.Get("q"))
	if filter.Search == "" {
		filter.Search = strings.TrimSpace(q.Get("search"))
	}
	if raw := strings.TrimSpace(q.Get("surat_tugas_id")); raw != "" {
		id, err := parseID64(raw)
		if err != nil {
			return filter, apperror.NewBadRequest("parameter surat_tugas_id tidak valid")
		}
		filter.SuratTugasID = &id
	}
	return filter, nil
}

func (h *SppdHandler) List(w http.ResponseWriter, r *http.Request) {
	page, limit, err := parseSuratTugasPagination(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	filter, err := parseSppdFilter(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.service.List(r.Context(), filter, page, limit, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil daftar SPPD", res)
}

func (h *SppdHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id tidak valid"))
		return
	}
	res, err := h.service.GetByID(r.Context(), id, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil detail SPPD", res)
}

func (h *SppdHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.SppdRequest
	if err := decodeSuratTugasJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: pastikan input sesuai aturan"))
		return
	}
	res, err := h.service.Create(r.Context(), &req, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, "SPPD berhasil dibuat", res)
}

func (h *SppdHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id tidak valid"))
		return
	}
	var req dto.SppdRequest
	if err := decodeSuratTugasJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: pastikan input sesuai aturan"))
		return
	}
	res, err := h.service.Update(r.Context(), id, &req, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "SPPD berhasil diperbarui", res)
}

func (h *SppdHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id tidak valid"))
		return
	}
	if err := h.service.Delete(r.Context(), id, sppdActor(r)); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "SPPD berhasil dihapus", nil)
}

func (h *SppdHandler) Submit(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id tidak valid"))
		return
	}
	var req dto.SubmitDokumenRequest
	if err := decodeSppdOptionalJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.service.Submit(r.Context(), id, &req, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "SPPD berhasil diajukan ke TU", res)
}

func (h *SppdHandler) ReturnToDraft(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id tidak valid"))
		return
	}
	var req dto.ReturnDokumenRequest
	if err := decodeSuratTugasJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: catatan revisi wajib diisi"))
		return
	}
	res, err := h.service.ReturnToDraft(r.Context(), id, &req, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "SPPD dikembalikan ke draft", res)
}

func (h *SppdHandler) Publish(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id tidak valid"))
		return
	}
	var req dto.PublishNomorSuratRequest
	if err := decodeSppdOptionalJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: pastikan input sesuai aturan"))
		return
	}
	res, err := h.service.Publish(r.Context(), id, &req, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "SPPD berhasil diterbitkan", res)
}

func (h *SppdHandler) Finish(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id tidak valid"))
		return
	}
	res, err := h.service.Finish(r.Context(), id, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "SPPD berhasil diselesaikan", res)
}

func (h *SppdHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id tidak valid"))
		return
	}
	var req dto.BatalSppdRequest
	if err := decodeSuratTugasJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: alasan batal wajib diisi"))
		return
	}
	res, err := h.service.Cancel(r.Context(), id, &req, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "SPPD berhasil dibatalkan", res)
}

func (h *SppdHandler) Export(w http.ResponseWriter, r *http.Request) {
	tahun := time.Now().In(tanggalwita.Location()).Year()
	if raw := strings.TrimSpace(r.URL.Query().Get("tahun")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1900 || v > 2200 {
			response.Error(w, apperror.NewBadRequest("parameter tahun tidak valid"))
			return
		}
		tahun = v
	}
	includeBatal := true
	if raw := strings.TrimSpace(r.URL.Query().Get("include_batal")); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			response.Error(w, apperror.NewBadRequest("parameter include_batal tidak valid"))
			return
		}
		includeBatal = v
	}
	ctx, cancel := withTimeout(r)
	defer cancel()
	f, filename, err := h.service.Export(ctx, tahun, includeBatal, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", mimeXLSX)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Cache-Control", "no-store")
	if err := f.Write(w); err != nil {
		log.Printf("[Sppd Export] gagal write excel: %v", err)
	}
}

func (h *SppdHandler) Dokumen(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id tidak valid"))
		return
	}
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	if format == "" {
		format = "docx"
	}
	if format != "docx" && format != "pdf" {
		response.Error(w, apperror.NewBadRequest("format harus docx atau pdf"))
		return
	}
	lembar := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("lembar")))
	if lembar == "" {
		lembar = "1"
	}
	if lembar != "1" && lembar != "2" && lembar != "all" {
		response.Error(w, apperror.NewBadRequest("lembar harus 1, 2, atau all"))
		return
	}
	ctx, cancel := withTimeout(r)
	defer cancel()
	buf, filename, err := h.service.Dokumen(ctx, id, format, lembar, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	contentType := mimeDOCX
	if format == "pdf" {
		contentType = mimePDF
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
	w.Header().Set("Cache-Control", "no-store")
	if _, err := w.Write(buf.Bytes()); err != nil {
		log.Printf("[Sppd Dokumen] gagal write response: %v", err)
	}
}

func (h *SppdHandler) GenerateFromSpt(w http.ResponseWriter, r *http.Request) {
	sptID, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id SPT tidak valid"))
		return
	}
	var req dto.GenerateSppdFromSptRequest
	if err := decodeSppdOptionalJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: pastikan input sesuai aturan"))
		return
	}
	res, err := h.service.GenerateFromSpt(r.Context(), sptID, &req, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, "SPPD berhasil dibuat dari SPT", res)
}

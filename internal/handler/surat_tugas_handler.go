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

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

const (
	mimeXLSX = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
)

type SuratTugasHandler struct {
	service  service.SuratTugasService
	validate *validator.Validate
}

func NewSuratTugasHandler(svc service.SuratTugasService, validate *validator.Validate) *SuratTugasHandler {
	return &SuratTugasHandler{service: svc, validate: validate}
}

func (h *SuratTugasHandler) RegisterRoutes(r chi.Router) {
	r.Get("/surat-tugas/export", h.Export)
	r.Get("/surat-tugas/next-nomor", h.NextNomor)
	r.Get("/surat-tugas/defaults", h.Defaults)
	r.Get("/surat-tugas", h.List)
	r.Post("/surat-tugas", h.Create)
	r.Get("/surat-tugas/{id}/cetak", h.Cetak)
	r.Get("/surat-tugas/{id}", h.GetByID)
	r.Put("/surat-tugas/{id}", h.Update)
	r.Delete("/surat-tugas/{id}", h.Delete)
	r.Post("/surat-tugas/{id}/submit", h.Submit)
	r.Post("/surat-tugas/{id}/return", h.ReturnToDraft)
	r.Post("/surat-tugas/{id}/terbitkan", h.Publish)
	r.Post("/surat-tugas/{id}/batal", h.Cancel)
}

func suratTugasActor(r *http.Request) service.SuratTugasActor {
	return service.SuratTugasActor{
		UserID:    GetUserID(r.Context()),
		PegawaiID: GetPegawaiID(r.Context()),
		Role:      GetRole(r.Context()),
	}
}

func decodeSuratTugasJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return apperror.ErrInvalidInput
	}
	return nil
}

func parseSuratTugasTahun(raw string) (*int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 1900 || v > 2200 {
		return nil, apperror.NewBadRequest("parameter tahun tidak valid")
	}
	return &v, nil
}

func parseSuratTugasPagination(r *http.Request) (int, int, error) {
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
		if v > 100 {
			v = 100
		}
		limit = v
	}
	return page, limit, nil
}

func parseSuratTugasFilter(r *http.Request) (repository.SuratTugasFilter, error) {
	tahun, err := parseSuratTugasTahun(r.URL.Query().Get("tahun"))
	if err != nil {
		return repository.SuratTugasFilter{}, err
	}
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	if search == "" {
		search = strings.TrimSpace(r.URL.Query().Get("search"))
	}
	includeBatal := true
	if raw := strings.TrimSpace(r.URL.Query().Get("include_batal")); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return repository.SuratTugasFilter{}, apperror.NewBadRequest("parameter include_batal tidak valid")
		}
		includeBatal = v
	}
	return repository.SuratTugasFilter{Tahun: tahun, Search: search, IncludeBatal: includeBatal}, nil
}

func (h *SuratTugasHandler) List(w http.ResponseWriter, r *http.Request) {
	page, limit, err := parseSuratTugasPagination(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	filter, err := parseSuratTugasFilter(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.service.List(r.Context(), filter, page, limit, suratTugasActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil daftar surat perintah tugas", res)
}

func (h *SuratTugasHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.service.GetByID(r.Context(), int64(id), suratTugasActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil detail surat perintah tugas", res)
}

func (h *SuratTugasHandler) NextNomor(w http.ResponseWriter, r *http.Request) {
	actor := suratTugasActor(r)
	if !actor.CanManage() {
		response.Error(w, apperror.ErrForbidden)
		return
	}
	raw := strings.TrimSpace(r.URL.Query().Get("tanggal"))
	if raw == "" {
		response.Error(w, apperror.NewBadRequest("parameter tanggal wajib diisi (YYYY-MM-DD)"))
		return
	}
	tanggal, err := time.Parse("2006-01-02", raw)
	if err != nil {
		response.Error(w, apperror.NewBadRequest("parameter tanggal harus berformat YYYY-MM-DD"))
		return
	}
	tahunInput := 0
	if rawTahun := strings.TrimSpace(r.URL.Query().Get("tahun")); rawTahun != "" {
		v, err := strconv.Atoi(rawTahun)
		if err != nil || v < 1900 || v > 2200 {
			response.Error(w, apperror.NewBadRequest("parameter tahun tidak valid"))
			return
		}
		tahunInput = v
	}
	res, err := h.service.NextNomor(r.Context(), tanggal, tahunInput)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil nomor surat tugas berikutnya", res)
}

func (h *SuratTugasHandler) Defaults(w http.ResponseWriter, r *http.Request) {
	if !suratTugasActor(r).CanManage() {
		response.Error(w, apperror.ErrForbidden)
		return
	}
	pegawaiID, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("pegawai_id")))
	if err != nil || pegawaiID <= 0 {
		response.Error(w, apperror.NewBadRequest("parameter pegawai_id wajib diisi dan valid"))
		return
	}
	res, err := h.service.Defaults(r.Context(), pegawaiID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil default surat perintah tugas", res)
}

func (h *SuratTugasHandler) Create(w http.ResponseWriter, r *http.Request) {
	if !suratTugasActor(r).CanCreateDraft() {
		response.Error(w, apperror.ErrForbidden)
		return
	}
	var req dto.SuratTugasRequest
	if err := decodeSuratTugasJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: pastikan input sesuai aturan"))
		return
	}
	res, err := h.service.Create(r.Context(), &req, suratTugasActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, "Surat perintah tugas berhasil dibuat", res)
}

func (h *SuratTugasHandler) Update(w http.ResponseWriter, r *http.Request) {
	if !suratTugasActor(r).CanCreateDraft() {
		response.Error(w, apperror.ErrForbidden)
		return
	}
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	var req dto.SuratTugasRequest
	if err := decodeSuratTugasJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: pastikan input sesuai aturan"))
		return
	}
	res, err := h.service.Update(r.Context(), int64(id), &req, suratTugasActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Surat perintah tugas berhasil diperbarui", res)
}

func (h *SuratTugasHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if !suratTugasActor(r).CanCreateDraft() {
		response.Error(w, apperror.ErrForbidden)
		return
	}
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	if err := h.service.Delete(r.Context(), int64(id), suratTugasActor(r)); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Surat perintah tugas berhasil dihapus", nil)
}

func (h *SuratTugasHandler) Submit(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	var req dto.SubmitDokumenRequest
	if err := decodeOptionalJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.service.Submit(r.Context(), int64(id), &req, suratTugasActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Surat tugas berhasil diajukan ke TU", res)
}

func (h *SuratTugasHandler) ReturnToDraft(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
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
	res, err := h.service.ReturnToDraft(r.Context(), int64(id), &req, suratTugasActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Surat tugas dikembalikan ke draft", res)
}

func (h *SuratTugasHandler) Publish(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	var req dto.PublishNomorSuratRequest
	if err := decodeOptionalJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: pastikan input sesuai aturan"))
		return
	}
	res, err := h.service.Publish(r.Context(), int64(id), &req, suratTugasActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Surat tugas berhasil diterbitkan", res)
}

func (h *SuratTugasHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	var req dto.BatalDokumenRequest
	if err := decodeSuratTugasJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: alasan batal wajib diisi"))
		return
	}
	res, err := h.service.Cancel(r.Context(), int64(id), &req, suratTugasActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Surat tugas berhasil dibatalkan", res)
}

func decodeOptionalJSON(w http.ResponseWriter, r *http.Request, dst any) error {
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

func (h *SuratTugasHandler) Cetak(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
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
	ctx, cancel := withTimeout(r)
	defer cancel()
	buf, filename, err := h.service.Cetak(ctx, int64(id), format, suratTugasActor(r))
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
		log.Printf("[SuratTugas Cetak] gagal write response: %v", err)
	}
}

func (h *SuratTugasHandler) Export(w http.ResponseWriter, r *http.Request) {
	filter, err := parseSuratTugasFilter(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	ctx, cancel := withTimeout(r)
	defer cancel()
	f, filename, err := h.service.Export(ctx, filter, suratTugasActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", mimeXLSX)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Cache-Control", "no-store")
	if err := f.Write(w); err != nil {
		log.Printf("[SuratTugas Export] gagal write excel: %v", err)
	}
}

package handler

import (
	"fmt"
	"log"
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

type KwitansiHandler struct {
	service  service.KwitansiService
	validate *validator.Validate
}

func NewKwitansiHandler(svc service.KwitansiService, validate *validator.Validate) *KwitansiHandler {
	return &KwitansiHandler{service: svc, validate: validate}
}

func (h *KwitansiHandler) MountReadRoutes(r chi.Router) {
	r.Get("/kwitansi", h.List)
	r.Get("/kwitansi/{id}", h.GetByID)
	r.Get("/kwitansi/{id}/dokumen", h.Dokumen)
}

func (h *KwitansiHandler) MountMutationRoutes(r chi.Router) {
	r.Post("/kwitansi", h.Create)
	r.Put("/kwitansi/{id}", h.Update)
	r.Put("/kwitansi/{id}/rincian-biaya", h.SetRincian)
	r.Post("/kwitansi/{id}/verifikasi-ppk", h.VerifikasiPPK)
	r.Post("/kwitansi/{id}/setujui-pa", h.SetujuiPA)
	r.Post("/kwitansi/{id}/lunaskan", h.Lunaskan)
	r.Post("/kwitansi/{id}/batal", h.Batal)
}

func (h *KwitansiHandler) List(w http.ResponseWriter, r *http.Request) {
	page, limit, err := parseSuratTugasPagination(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	filter := repository.KwitansiFilter{}
	tahun, err := parseSuratTugasTahun(r.URL.Query().Get("tahun"))
	if err != nil {
		response.Error(w, err)
		return
	}
	filter.Tahun = tahun
	filter.Status = strings.TrimSpace(r.URL.Query().Get("status"))
	filter.Search = strings.TrimSpace(r.URL.Query().Get("q"))
	if filter.Search == "" {
		filter.Search = strings.TrimSpace(r.URL.Query().Get("search"))
	}
	res, err := h.service.List(r.Context(), filter, page, limit, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil daftar kwitansi", res)
}

func (h *KwitansiHandler) GetByID(w http.ResponseWriter, r *http.Request) {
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
	response.JSON(w, http.StatusOK, "Berhasil mengambil detail kwitansi", res)
}

func (h *KwitansiHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.KwitansiRequest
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
	response.JSON(w, http.StatusCreated, "Kwitansi berhasil dibuat", res)
}

func (h *KwitansiHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id tidak valid"))
		return
	}
	var req dto.KwitansiRequest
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
	response.JSON(w, http.StatusOK, "Kwitansi berhasil diperbarui", res)
}

func (h *KwitansiHandler) SetRincian(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id tidak valid"))
		return
	}
	var req dto.SetKwitansiRincianRequest
	if err := decodeSuratTugasJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("rincian_biaya_ids tidak valid"))
		return
	}
	res, err := h.service.SetRincian(r.Context(), id, &req, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Rincian biaya kwitansi berhasil diperbarui", res)
}

func (h *KwitansiHandler) VerifikasiPPK(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id tidak valid"))
		return
	}
	res, err := h.service.VerifikasiPPK(r.Context(), id, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Kwitansi diverifikasi PPK", res)
}

func (h *KwitansiHandler) SetujuiPA(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id tidak valid"))
		return
	}
	res, err := h.service.SetujuiPA(r.Context(), id, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Kwitansi disetujui PA", res)
}

func (h *KwitansiHandler) Lunaskan(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id tidak valid"))
		return
	}
	var req dto.LunaskanKwitansiRequest
	if err := decodeSuratTugasJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: no_bku dan tanggal_bku wajib diisi"))
		return
	}
	res, err := h.service.Lunaskan(r.Context(), id, &req, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Kwitansi dilunaskan", res)
}

func (h *KwitansiHandler) Batal(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id tidak valid"))
		return
	}
	var req dto.BatalKwitansiRequest
	if err := decodeSuratTugasJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: alasan_batal wajib diisi"))
		return
	}
	res, err := h.service.Batal(r.Context(), id, &req, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Kwitansi dibatalkan", res)
}

func (h *KwitansiHandler) Dokumen(w http.ResponseWriter, r *http.Request) {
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
	ctx, cancel := withTimeout(r)
	defer cancel()
	buf, filename, err := h.service.Dokumen(ctx, id, format, sppdActor(r))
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
		log.Printf("[Kwitansi Dokumen] gagal write: %v", err)
	}
}

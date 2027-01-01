package handler

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/service"
	"si-pesona-backend/internal/utils/response"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

type RincianBiayaHandler struct {
	service  service.RincianBiayaService
	validate *validator.Validate
}

func NewRincianBiayaHandler(svc service.RincianBiayaService, validate *validator.Validate) *RincianBiayaHandler {
	return &RincianBiayaHandler{service: svc, validate: validate}
}

func (h *RincianBiayaHandler) MountReadRoutes(r chi.Router) {
	r.Get("/sppd/{id}/rincian-biaya", h.Get)
	r.Get("/sppd/{id}/rincian-biaya/dokumen", h.Dokumen)
	r.Get("/sppd/{id}/rincian-biaya/dpr", h.DokumenDPR)
}

func (h *RincianBiayaHandler) MountMutationRoutes(r chi.Router) {
	r.Put("/sppd/{id}/rincian-biaya", h.Save)
	r.Post("/sppd/{id}/rincian-biaya/ajukan", h.Ajukan)
	r.Post("/sppd/{id}/rincian-biaya/setujui", h.Setujui)
	r.Post("/sppd/{id}/rincian-biaya/revisi", h.Revisi)
}

func (h *RincianBiayaHandler) sppdID(r *http.Request) (int64, error) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		return 0, apperror.NewBadRequest("id SPPD tidak valid")
	}
	return id, nil
}

func (h *RincianBiayaHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := h.sppdID(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.service.Get(r.Context(), id, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil rincian biaya", res)
}

func (h *RincianBiayaHandler) Save(w http.ResponseWriter, r *http.Request) {
	id, err := h.sppdID(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	var req dto.RincianBiayaRequest
	if err := decodeSuratTugasJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: pastikan input sesuai aturan"))
		return
	}
	res, err := h.service.Save(r.Context(), id, &req, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Rincian biaya berhasil disimpan", res)
}

func (h *RincianBiayaHandler) Ajukan(w http.ResponseWriter, r *http.Request) {
	id, err := h.sppdID(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.service.Ajukan(r.Context(), id, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Rincian biaya berhasil diajukan", res)
}

func (h *RincianBiayaHandler) Setujui(w http.ResponseWriter, r *http.Request) {
	id, err := h.sppdID(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.service.Setujui(r.Context(), id, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Rincian biaya berhasil disetujui", res)
}

func (h *RincianBiayaHandler) Revisi(w http.ResponseWriter, r *http.Request) {
	id, err := h.sppdID(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	var req dto.RevisiRincianRequest
	if err := decodeSuratTugasJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("catatan_revisi wajib diisi"))
		return
	}
	res, err := h.service.Revisi(r.Context(), id, &req, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Rincian biaya dikembalikan untuk revisi", res)
}

func (h *RincianBiayaHandler) Dokumen(w http.ResponseWriter, r *http.Request) {
	id, err := h.sppdID(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	format := r.URL.Query().Get("format")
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
		log.Printf("[RincianBiaya Dokumen] gagal write: %v", err)
	}
}

func (h *RincianBiayaHandler) DokumenDPR(w http.ResponseWriter, r *http.Request) {
	id, err := h.sppdID(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	format := r.URL.Query().Get("format")
	if format == "" {
		format = "docx"
	}
	if format != "docx" && format != "pdf" {
		response.Error(w, apperror.NewBadRequest("format harus docx atau pdf"))
		return
	}
	ctx, cancel := withTimeout(r)
	defer cancel()
	buf, filename, err := h.service.DokumenDPR(ctx, id, format, sppdActor(r))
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
		log.Printf("[RincianBiaya DPR] gagal write: %v", err)
	}
}

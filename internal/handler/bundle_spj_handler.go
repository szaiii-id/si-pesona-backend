package handler

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/service"
	"si-pesona-backend/internal/utils/response"

	"github.com/go-chi/chi/v5"
)

type BundleSPJHandler struct {
	service service.BundleSPJService
}

func NewBundleSPJHandler(svc service.BundleSPJService) *BundleSPJHandler {
	return &BundleSPJHandler{service: svc}
}

func (h *BundleSPJHandler) MountReadRoutes(r chi.Router) {
	r.Get("/sppd/{id}/bundle-spj/check", h.CheckSppd)
	r.Get("/sppd/{id}/bundle-spj", h.GenerateSppd)
	r.Get("/surat-tugas/{id}/bundle-spj/check", h.CheckSpt)
	r.Get("/surat-tugas/{id}/bundle-spj", h.GenerateSpt)
}

func (h *BundleSPJHandler) CheckSppd(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id SPPD tidak valid"))
		return
	}
	res, err := h.service.CheckSppd(r.Context(), id, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil memeriksa kelengkapan bundel SPJ", res)
}

func (h *BundleSPJHandler) CheckSpt(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id SPT tidak valid"))
		return
	}
	res, err := h.service.CheckSpt(r.Context(), id, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil memeriksa kelengkapan bundel SPJ", res)
}

func (h *BundleSPJHandler) GenerateSppd(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id SPPD tidak valid"))
		return
	}
	if err := requireBundleFormatPDF(r); err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.service.GenerateSppd(r.Context(), id, sppdActor(r))
	if err != nil {
		writeBundleError(w, err)
		return
	}
	serveBundlePDF(w, res)
}

func (h *BundleSPJHandler) GenerateSpt(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id SPT tidak valid"))
		return
	}
	if err := requireBundleFormatPDF(r); err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.service.GenerateSpt(r.Context(), id, sppdActor(r))
	if err != nil {
		writeBundleError(w, err)
		return
	}
	serveBundlePDF(w, res)
}

func requireBundleFormatPDF(r *http.Request) error {
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	if format == "" {
		format = "pdf"
	}
	if format != "pdf" {
		return apperror.NewBadRequest("format bundel SPJ harus pdf")
	}
	return nil
}

func writeBundleError(w http.ResponseWriter, err error) {
	var unproc *apperror.UnprocessableError
	if errors.As(err, &unproc) {
		response.JSON(w, http.StatusUnprocessableEntity, unproc.Message, unproc.Details)
		return
	}
	response.Error(w, err)
}

func serveBundlePDF(w http.ResponseWriter, res *service.BundleSPJResult) {
	defer res.Cleanup()
	f, err := os.Open(res.FilePath)
	if err != nil {
		response.Error(w, apperror.ErrNotFound)
		return
	}
	defer f.Close()
	filename := strings.ReplaceAll(res.Filename, `"`, "")
	w.Header().Set("Content-Type", mimePDF)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Content-Length", strconv.FormatInt(res.SizeBytes, 10))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.Copy(w, f)
}

package handler

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/service"
	"si-pesona-backend/internal/utils/response"

	"github.com/go-chi/chi/v5"
)

const (
	mimeDOCX = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	mimePDF  = "application/pdf"
)

type CutiCetakHandler struct {
	service   service.CutiCetakService
	pengajuan service.PengajuanCutiService
}

// NewCutiCetakHandler menerima pengajuanService secara opsional untuk
// memeriksa kepemilikan cuti. Di aplikasi nyata parameter ini selalu diisi.
func NewCutiCetakHandler(svc service.CutiCetakService, pengajuan ...service.PengajuanCutiService) *CutiCetakHandler {
	h := &CutiCetakHandler{service: svc}
	if len(pengajuan) > 0 {
		h.pengajuan = pengajuan[0]
	}
	return h
}

func (h *CutiCetakHandler) RegisterRoutes(r chi.Router) {
	r.Get("/cuti/{id}/cetak-surat", h.CetakSurat)
	r.Get("/cuti/{id}/cetak-formulir", h.CetakFormulir)
}

func (h *CutiCetakHandler) CetakSurat(w http.ResponseWriter, r *http.Request) {
	h.serveDocument(w, r, "surat")
}

func (h *CutiCetakHandler) CetakFormulir(w http.ResponseWriter, r *http.Request) {
	h.serveDocument(w, r, "formulir")
}

func (h *CutiCetakHandler) serveDocument(w http.ResponseWriter, r *http.Request, kind string) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	if err := h.authorize(r, id); err != nil {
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

	var (
		buf interface {
			Bytes() []byte
			Len() int
		}
		name string
	)
	if kind == "surat" {
		if format == "pdf" {
			b, filename, callErr := h.service.CetakSuratPDF(ctx, id)
			if callErr != nil {
				response.Error(w, callErr)
				return
			}
			buf, name = b, filename
		} else {
			b, filename, callErr := h.service.CetakSurat(ctx, id)
			if callErr != nil {
				response.Error(w, callErr)
				return
			}
			buf, name = b, filename
		}
	} else {
		if format == "pdf" {
			b, filename, callErr := h.service.CetakFormulirPDF(ctx, id)
			if callErr != nil {
				response.Error(w, callErr)
				return
			}
			buf, name = b, filename
		} else {
			b, filename, callErr := h.service.CetakFormulir(ctx, id)
			if callErr != nil {
				response.Error(w, callErr)
				return
			}
			buf, name = b, filename
		}
	}

	contentType := mimeDOCX
	if format == "pdf" {
		contentType = mimePDF
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, name))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", buf.Len()))
	w.Header().Set("Cache-Control", "no-store")
	if _, err := w.Write(buf.Bytes()); err != nil {
		log.Printf("[Cetak %s] gagal write response: %v", kind, err)
	}
}

func (h *CutiCetakHandler) authorize(r *http.Request, pengajuanID int) error {
	if h.pengajuan == nil {
		return nil
	}
	role := GetRole(r.Context())
	if role == "admin" || role == "operator" || role == "pimpinan" {
		return nil
	}
	pengajuan, err := h.pengajuan.GetByID(r.Context(), pengajuanID)
	if err != nil {
		return err
	}
	pegawaiID := GetPegawaiID(r.Context())
	if pegawaiID == 0 {
		return apperror.ErrForbidden
	}
	if pengajuan.PegawaiID != pegawaiID {
		return apperror.ErrForbidden
	}
	return nil
}

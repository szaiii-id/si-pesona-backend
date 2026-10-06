package handler

import (
	"fmt"
	"log"
	"net/http"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/service"
	"si-pesona-backend/internal/utils/response"

	"github.com/go-chi/chi/v5"
)

// ==========================================
// 1. STRUCT & CONSTRUCTOR
// ==========================================
type CutiCetakHandler struct {
	service service.CutiCetakService
}

func NewCutiCetakHandler(service service.CutiCetakService) *CutiCetakHandler {
	return &CutiCetakHandler{
		service: service,
	}
}

// ==========================================
// 2. REGISTRASI ROUTING
// ==========================================
// PENTING: TIDAK pakai r.Route("/cuti", ...) karena sudah dipakai
// oleh PengajuanCutiHandler. Daftarkan langsung ke parent router.
func (h *CutiCetakHandler) RegisterRoutes(r chi.Router) {
	r.Get("/cuti/{id}/cetak-surat", h.CetakSurat)
	r.Get("/cuti/{id}/cetak-formulir", h.CetakFormulir)
}

// ==========================================
// 3. HANDLER: CETAK SURAT IZIN CUTI
// ==========================================
func (h *CutiCetakHandler) CetakSurat(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	buf, filename, err := h.service.CetakSurat(ctx, id)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Set header untuk download DOCX
	w.Header().Set(
		"Content-Type",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	)
	w.Header().Set(
		"Content-Disposition",
		fmt.Sprintf(`attachment; filename="%s"`, filename),
	)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", buf.Len()))
	w.Header().Set("Cache-Control", "no-store")

	// Tulis buffer ke response
	if _, err := w.Write(buf.Bytes()); err != nil {
		log.Printf("[CetakSurat] gagal write response: %v", err)
	}
}

// ==========================================
// 4. HANDLER: CETAK FORMULIR PERMINTAAN CUTI
// ==========================================
func (h *CutiCetakHandler) CetakFormulir(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	buf, filename, err := h.service.CetakFormulir(ctx, id)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Set header untuk download DOCX
	w.Header().Set(
		"Content-Type",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	)
	w.Header().Set(
		"Content-Disposition",
		fmt.Sprintf(`attachment; filename="%s"`, filename),
	)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", buf.Len()))
	w.Header().Set("Cache-Control", "no-store")

	// Tulis buffer ke response
	if _, err := w.Write(buf.Bytes()); err != nil {
		log.Printf("[CetakFormulir] gagal write response: %v", err)
	}
}

// ==========================================
// 5. SILENCER: apperror (biar import dipakai)
// ==========================================
var _ = apperror.ErrNotFound

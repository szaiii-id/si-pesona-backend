package handler

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/service"
	"si-pesona-backend/internal/utils/response"

	"github.com/go-chi/chi/v5"
)

type LampiranCutiHandler struct {
	lampiran  service.LampiranCutiService
	pengajuan service.PengajuanCutiService
}

func NewLampiranCutiHandler(lampiran service.LampiranCutiService, pengajuan service.PengajuanCutiService) *LampiranCutiHandler {
	return &LampiranCutiHandler{lampiran: lampiran, pengajuan: pengajuan}
}

func (h *LampiranCutiHandler) RegisterRoutes(r chi.Router) {
	r.Route("/cuti/{id}/lampiran", func(r chi.Router) {
		r.Post("/", h.Upload)
		r.Get("/", h.List)
		r.Get("/{lampiran_id}", h.Download)
		r.Delete("/{lampiran_id}", h.Delete)
	})
}

func (h *LampiranCutiHandler) authorize(r *http.Request, pengajuanID int) (*dto.PengajuanCutiResponse, error) {
	p, err := h.pengajuan.GetByID(r.Context(), pengajuanID)
	if err != nil {
		return nil, err
	}
	if isCutiPrivileged(GetRole(r.Context())) {
		return p, nil
	}
	pegawaiID := GetPegawaiID(r.Context())
	if pegawaiID == 0 || p.PegawaiID != pegawaiID {
		return nil, apperror.ErrForbidden
	}
	return p, nil
}

func (h *LampiranCutiHandler) Upload(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	if _, err := h.authorize(r, id); err != nil {
		response.Error(w, err)
		return
	}
	if err := r.ParseMultipartForm(service.MaxLampiranSize + (1 << 20)); err != nil {
		response.Error(w, apperror.NewBadRequest("gagal membaca form upload"))
		return
	}
	kategori := strings.TrimSpace(r.FormValue("kategori"))
	if kategori == "" {
		response.Error(w, apperror.NewBadRequest("kategori lampiran wajib diisi"))
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		response.Error(w, apperror.NewBadRequest("file lampiran wajib diunggah"))
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, service.MaxLampiranSize+1))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("gagal membaca file lampiran"))
		return
	}
	res, err := h.lampiran.Upload(r.Context(), id, kategori, header.Filename, data, GetUserID(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, "Lampiran berhasil diunggah", res)
}

func (h *LampiranCutiHandler) List(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	if _, err := h.authorize(r, id); err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.lampiran.List(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil daftar lampiran", res)
}

func (h *LampiranCutiHandler) Download(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	lampiranID, err := parseID(chi.URLParam(r, "lampiran_id"), "lampiran_id")
	if err != nil {
		response.Error(w, err)
		return
	}
	if _, err := h.authorize(r, id); err != nil {
		response.Error(w, err)
		return
	}
	meta, data, err := h.lampiran.Download(r.Context(), id, lampiranID)
	if err != nil {
		response.Error(w, err)
		return
	}
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": meta.NamaAsli})
	if disposition == "" {
		disposition = fmt.Sprintf(`attachment; filename="lampiran-%d"`, meta.ID)
	}
	w.Header().Set("Content-Type", meta.MimeType)
	w.Header().Set("Content-Disposition", disposition)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
	w.Header().Set("Cache-Control", "no-store")
	if _, err := w.Write(data); err != nil && !errors.Is(err, io.ErrClosedPipe) {
		// response sudah terkirim; abaikan error koneksi
		return
	}
}

func (h *LampiranCutiHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	lampiranID, err := parseID(chi.URLParam(r, "lampiran_id"), "lampiran_id")
	if err != nil {
		response.Error(w, err)
		return
	}
	if _, err := h.authorize(r, id); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.lampiran.Delete(r.Context(), id, lampiranID); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Lampiran berhasil dihapus", nil)
}

package handler

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/service"
	"si-pesona-backend/internal/utils/response"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

type LaporanPDHandler struct {
	service  service.LaporanPDService
	validate *validator.Validate
}

func NewLaporanPDHandler(svc service.LaporanPDService, validate *validator.Validate) *LaporanPDHandler {
	return &LaporanPDHandler{service: svc, validate: validate}
}

func (h *LaporanPDHandler) MountReadRoutes(r chi.Router) {
	r.Get("/surat-tugas/{id}/laporan", h.Get)
	r.Get("/surat-tugas/{id}/laporan/foto/{fid}", h.GetFoto)
	r.Get("/surat-tugas/{id}/laporan/dokumen", h.Dokumen)
}

func (h *LaporanPDHandler) MountMutationRoutes(r chi.Router) {
	r.Put("/surat-tugas/{id}/laporan", h.Save)
	r.Post("/surat-tugas/{id}/laporan/foto", h.UploadFoto)
	r.Delete("/surat-tugas/{id}/laporan/foto/{fid}", h.DeleteFoto)
}

func (h *LaporanPDHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id SPT tidak valid"))
		return
	}
	res, err := h.service.Get(r.Context(), id, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil laporan perjalanan dinas", res)
}

func (h *LaporanPDHandler) Save(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id SPT tidak valid"))
		return
	}
	var req dto.LaporanPDRequest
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
	response.JSON(w, http.StatusOK, "Laporan perjalanan dinas berhasil disimpan", res)
}

func (h *LaporanPDHandler) UploadFoto(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id SPT tidak valid"))
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, service.MaxBuktiPerjalananSize+2<<20)
	if err := r.ParseMultipartForm(service.MaxBuktiPerjalananSize); err != nil {
		response.Error(w, apperror.NewBadRequest("form upload tidak valid"))
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		file, header, err = r.FormFile("foto")
	}
	if err != nil {
		response.Error(w, apperror.NewBadRequest("file foto wajib diunggah"))
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, service.MaxBuktiPerjalananSize+1))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("gagal membaca file foto"))
		return
	}
	if len(data) > service.MaxBuktiPerjalananSize {
		response.Error(w, apperror.NewBadRequest("ukuran foto maksimal 10 MB"))
		return
	}
	urutan := 0
	if raw := strings.TrimSpace(r.FormValue("urutan")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			response.Error(w, apperror.NewBadRequest("urutan tidak valid"))
			return
		}
		urutan = v
	}
	input := service.LaporanFotoUploadInput{
		KeteranganFoto: r.FormValue("keterangan_foto"),
		Urutan:         urutan,
		NamaAsli:       header.Filename,
		Data:           data,
	}
	res, err := h.service.UploadFoto(r.Context(), id, input, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, "Foto laporan berhasil diunggah", res)
}

func (h *LaporanPDHandler) DeleteFoto(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id SPT tidak valid"))
		return
	}
	fid, err := parseID64(chi.URLParam(r, "fid"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id foto tidak valid"))
		return
	}
	res, err := h.service.DeleteFoto(r.Context(), id, fid, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Foto laporan berhasil dihapus", res)
}

func (h *LaporanPDHandler) GetFoto(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id SPT tidak valid"))
		return
	}
	fid, err := parseID64(chi.URLParam(r, "fid"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id foto tidak valid"))
		return
	}
	f, data, err := h.service.GetFotoFile(r.Context(), id, fid, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	disposition := "attachment"
	if strings.TrimSpace(r.URL.Query().Get("preview")) == "1" {
		disposition = "inline"
	}
	w.Header().Set("Content-Type", f.MimeType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`%s; filename="foto_%d"`, disposition, f.ID))
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

func (h *LaporanPDHandler) Dokumen(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id SPT tidak valid"))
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
		log.Printf("[LaporanPD Dokumen] gagal write: %v", err)
	}
}

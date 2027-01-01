package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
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

type NomorSuratHandler struct {
	service  service.NomorSuratService
	validate *validator.Validate
}

func NewNomorSuratHandler(svc service.NomorSuratService, validate *validator.Validate) *NomorSuratHandler {
	return &NomorSuratHandler{service: svc, validate: validate}
}

func (h *NomorSuratHandler) MountReadRoutes(r chi.Router) {
	r.Get("/nomor-surat/{jenis}/next-number", h.NextNumber)
	r.Get("/nomor-surat/{jenis}/export/excel", h.Export)
	r.Get("/nomor-surat/{jenis}", h.List)
	r.Get("/nomor-surat/{jenis}/{id}", h.GetByID)
	r.Get("/nomor-surat/{jenis}/{id}/lampiran", h.DownloadLampiran)
	r.Get("/nomor-surat/{jenis}/{id}/audit", h.AuditInternal)
}

func (h *NomorSuratHandler) MountMutationRoutes(r chi.Router) {
	r.Post("/nomor-surat/{jenis}", h.Create)
	r.Put("/nomor-surat/{jenis}/{id}", h.Update)
	r.Delete("/nomor-surat/{jenis}/{id}", h.Delete)
	r.Post("/nomor-surat/{jenis}/{id}/submit", h.Submit)
	r.Post("/nomor-surat/{jenis}/{id}/return", h.ReturnToDraft)
	r.Post("/nomor-surat/{jenis}/{id}/terbitkan", h.Publish)
	r.Post("/nomor-surat/{jenis}/{id}/batal", h.Cancel)
	r.Post("/nomor-surat/{jenis}/{id}/lampiran", h.UploadLampiran)
	r.Delete("/nomor-surat/{jenis}/{id}/lampiran", h.DeleteLampiran)
}

func nomorSuratActor(r *http.Request) service.NomorSuratActor {
	return service.NomorSuratActor{
		UserID:    GetUserID(r.Context()),
		PegawaiID: GetPegawaiID(r.Context()),
		Role:      GetRole(r.Context()),
	}
}

func decodeNomorSuratOptionalJSON(w http.ResponseWriter, r *http.Request, dst any) error {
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

func decodeNomorSuratJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return apperror.ErrInvalidInput
	}
	return nil
}

func parseNomorSuratQueryInt(r *http.Request, key string) (*int, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return nil, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return nil, apperror.NewBadRequest("parameter " + key + " tidak valid")
	}
	return &v, nil
}

func parseNomorSuratPagination(r *http.Request) (int, int, error) {
	page, limit := 1, 10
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
		limit = v
	}
	return page, limit, nil
}

func (h *NomorSuratHandler) List(w http.ResponseWriter, r *http.Request) {
	page, limit, err := parseNomorSuratPagination(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	tahun, err := parseNomorSuratQueryInt(r, "tahun")
	if err != nil {
		response.Error(w, err)
		return
	}
	bulan, err := parseNomorSuratQueryInt(r, "bulan")
	if err != nil {
		response.Error(w, err)
		return
	}
	bulanVal := 0
	if bulan != nil {
		bulanVal = *bulan
	}
	filter := repository.NomorSuratFilter{
		Tahun:  tahun,
		Bulan:  bulanVal,
		Status: strings.TrimSpace(r.URL.Query().Get("status")),
		Search: strings.TrimSpace(r.URL.Query().Get("q")),
	}
	res, err := h.service.List(r.Context(), chi.URLParam(r, "jenis"), filter, page, limit, nomorSuratActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil daftar nomor surat", res)
}

func (h *NomorSuratHandler) AuditInternal(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	items, err := h.service.AuditInternal(r.Context(), chi.URLParam(r, "jenis"), int64(id), nomorSuratActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil riwayat audit internal", map[string]any{"data": items})
}

func (h *NomorSuratHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.service.GetByID(r.Context(), chi.URLParam(r, "jenis"), int64(id), nomorSuratActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil detail nomor surat", res)
}

func (h *NomorSuratHandler) NextNumber(w http.ResponseWriter, r *http.Request) {
	tahun := 0
	if raw := strings.TrimSpace(r.URL.Query().Get("tanggal")); raw != "" {
		t, err := time.Parse("2006-01-02", raw)
		if err != nil {
			response.Error(w, apperror.NewBadRequest("parameter tanggal harus berformat YYYY-MM-DD"))
			return
		}
		tahun = t.Year()
	}
	if tahun == 0 {
		if raw := strings.TrimSpace(r.URL.Query().Get("tahun")); raw != "" {
			v, err := strconv.Atoi(raw)
			if err != nil || v < 1900 || v > 2200 {
				response.Error(w, apperror.NewBadRequest("parameter tahun tidak valid"))
				return
			}
			tahun = v
		}
	}
	res, err := h.service.NextNumber(r.Context(), chi.URLParam(r, "jenis"), tahun)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil nomor berikutnya", res)
}

func (h *NomorSuratHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateNomorSuratRequest
	if err := decodeNomorSuratJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: pastikan input sesuai aturan"))
		return
	}
	res, err := h.service.Create(r.Context(), chi.URLParam(r, "jenis"), &req, nomorSuratActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, "Nomor surat berhasil dibuat", res)
}

func (h *NomorSuratHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	var req dto.UpdateNomorSuratRequest
	if err := decodeNomorSuratJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: pastikan input sesuai aturan"))
		return
	}
	res, err := h.service.Update(r.Context(), chi.URLParam(r, "jenis"), int64(id), &req, nomorSuratActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Nomor surat berhasil diperbarui", res)
}

func (h *NomorSuratHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	if err := h.service.Delete(r.Context(), chi.URLParam(r, "jenis"), int64(id), nomorSuratActor(r)); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Nomor surat berhasil dihapus", nil)
}

func (h *NomorSuratHandler) Submit(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	var req dto.SubmitDokumenRequest
	if err := decodeNomorSuratOptionalJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.service.Submit(r.Context(), chi.URLParam(r, "jenis"), int64(id), &req, nomorSuratActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Draft nomor surat diajukan ke TU", res)
}

func (h *NomorSuratHandler) ReturnToDraft(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	var req dto.ReturnDokumenRequest
	if err := decodeNomorSuratJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: catatan revisi wajib diisi"))
		return
	}
	res, err := h.service.ReturnToDraft(r.Context(), chi.URLParam(r, "jenis"), int64(id), &req, nomorSuratActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Draft dikembalikan ke pengusul", res)
}

func (h *NomorSuratHandler) Publish(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	var req dto.PublishNomorSuratRequest
	if err := decodeNomorSuratOptionalJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: pastikan input sesuai aturan"))
		return
	}
	res, err := h.service.Publish(r.Context(), chi.URLParam(r, "jenis"), int64(id), &req, nomorSuratActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Nomor surat berhasil diterbitkan", res)
}

func (h *NomorSuratHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	var req dto.BatalNomorSuratRequest
	if err := decodeNomorSuratJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: pastikan input sesuai aturan"))
		return
	}
	res, err := h.service.Cancel(r.Context(), chi.URLParam(r, "jenis"), int64(id), &req, nomorSuratActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Nomor surat berhasil dibatalkan", res)
}

func (h *NomorSuratHandler) UploadLampiran(w http.ResponseWriter, r *http.Request) {
	actor := nomorSuratActor(r)
	if actor.Role == "pimpinan" {
		response.Error(w, apperror.ErrForbidden)
		return
	}
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, service.MaxNomorSuratLampiranSize+(2<<20))
	if err := r.ParseMultipartForm(12 << 20); err != nil {
		response.Error(w, apperror.NewBadRequest("gagal membaca form upload"))
		return
	}
	if r.MultipartForm != nil {
		defer func() { _ = r.MultipartForm.RemoveAll() }()
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		response.Error(w, apperror.NewBadRequest("file lampiran wajib diunggah pada field 'file'"))
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, service.MaxNomorSuratLampiranSize+1))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("gagal membaca file lampiran"))
		return
	}
	res, err := h.service.UploadLampiran(r.Context(), chi.URLParam(r, "jenis"), int64(id), header.Filename, data, nomorSuratActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, "Lampiran nomor surat berhasil diunggah", res)
}

func (h *NomorSuratHandler) DownloadLampiran(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	meta, data, err := h.service.GetLampiran(r.Context(), chi.URLParam(r, "jenis"), int64(id), nomorSuratActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	nama := "lampiran"
	if meta.LampiranNamaAsli != nil {
		nama = *meta.LampiranNamaAsli
	}
	mimeType := "application/octet-stream"
	if meta.LampiranMime != nil && *meta.LampiranMime != "" {
		mimeType = *meta.LampiranMime
	}
	preview := r.URL.Query().Get("preview") == "1" &&
		(mimeType == "application/pdf" || mimeType == "image/jpeg" || mimeType == "image/png")
	dispositionType := "attachment"
	if preview {
		dispositionType = "inline"
	}
	disposition := mime.FormatMediaType(dispositionType, map[string]string{"filename": nama})
	if disposition == "" {
		disposition = fmt.Sprintf(`%s; filename="lampiran-%d"`, dispositionType, id)
	}
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Content-Disposition", disposition)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("Cache-Control", "no-store")
	if _, err := w.Write(data); err != nil && !errors.Is(err, io.ErrClosedPipe) {
		return
	}
}

func (h *NomorSuratHandler) DeleteLampiran(w http.ResponseWriter, r *http.Request) {
	actor := nomorSuratActor(r)
	if actor.Role == "pimpinan" {
		response.Error(w, apperror.ErrForbidden)
		return
	}
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	if err := h.service.DeleteLampiran(r.Context(), chi.URLParam(r, "jenis"), int64(id), nomorSuratActor(r)); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Lampiran nomor surat berhasil dihapus", nil)
}

func (h *NomorSuratHandler) Export(w http.ResponseWriter, r *http.Request) {
	if GetRole(r.Context()) == "pegawai" {
		response.Error(w, apperror.ErrForbidden)
		return
	}
	tahun := 0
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
	f, filename, err := h.service.Export(r.Context(), chi.URLParam(r, "jenis"), tahun, includeBatal)
	if err != nil {
		response.Error(w, err)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", mimeXLSX)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Cache-Control", "no-store")
	if err := f.Write(w); err != nil {
		return
	}
}

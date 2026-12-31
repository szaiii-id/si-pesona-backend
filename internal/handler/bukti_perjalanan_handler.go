package handler

import (
	"fmt"
	"io"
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

type BuktiPerjalananHandler struct {
	service  service.BuktiPerjalananService
	validate *validator.Validate
}

func NewBuktiPerjalananHandler(svc service.BuktiPerjalananService, validate *validator.Validate) *BuktiPerjalananHandler {
	return &BuktiPerjalananHandler{service: svc, validate: validate}
}

func (h *BuktiPerjalananHandler) MountReadRoutes(r chi.Router) {
	r.Get("/sppd/{id}/bukti", h.ListBySppd)
	r.Get("/bukti-perjalanan/{id}", h.GetFile)
}

func (h *BuktiPerjalananHandler) MountMutationRoutes(r chi.Router) {
	r.Post("/bukti-perjalanan", h.Upload)
	r.Post("/bukti-perjalanan/{id}/tautkan", h.Tautkan)
	r.Delete("/bukti-perjalanan/{id}", h.Delete)
}

func parseIDListForm(values []string) ([]int64, error) {
	out := make([]int64, 0)
	for _, raw := range values {
		for _, part := range strings.Split(raw, ",") {
			v := strings.TrimSpace(part)
			if v == "" {
				continue
			}
			id, err := strconv.ParseInt(v, 10, 64)
			if err != nil || id <= 0 {
				return nil, apperror.NewBadRequest("sppd_ids tidak valid")
			}
			out = append(out, id)
		}
	}
	return out, nil
}

func (h *BuktiPerjalananHandler) ListBySppd(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id SPPD tidak valid"))
		return
	}
	res, err := h.service.ListBySppd(r.Context(), id, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil bukti perjalanan", res)
}

func (h *BuktiPerjalananHandler) Upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, service.MaxBuktiPerjalananSize+2<<20)
	if err := r.ParseMultipartForm(service.MaxBuktiPerjalananSize); err != nil {
		response.Error(w, apperror.NewBadRequest("form upload tidak valid"))
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		file, header, err = r.FormFile("bukti")
	}
	if err != nil {
		response.Error(w, apperror.NewBadRequest("file bukti wajib diunggah"))
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, service.MaxBuktiPerjalananSize+1))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("gagal membaca file bukti"))
		return
	}
	if len(data) > service.MaxBuktiPerjalananSize {
		response.Error(w, apperror.NewBadRequest("ukuran file bukti maksimal 10 MB"))
		return
	}
	var nominal *int64
	if raw := strings.TrimSpace(r.FormValue("nominal_bukti")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v < 0 {
			response.Error(w, apperror.NewBadRequest("nominal_bukti tidak valid"))
			return
		}
		nominal = &v
	}
	var suratTugasID *int64
	if raw := strings.TrimSpace(r.FormValue("surat_tugas_id")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 {
			response.Error(w, apperror.NewBadRequest("surat_tugas_id tidak valid"))
			return
		}
		suratTugasID = &v
	}
	var rincianItemID *int64
	if raw := strings.TrimSpace(r.FormValue("rincian_biaya_item_id")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 {
			response.Error(w, apperror.NewBadRequest("rincian_biaya_item_id tidak valid"))
			return
		}
		rincianItemID = &v
	}
	sppdIDs := []int64{}
	if r.MultipartForm != nil {
		vals := append([]string{}, r.MultipartForm.Value["sppd_ids[]"]...)
		vals = append(vals, r.MultipartForm.Value["sppd_ids"]...)
		sppdIDs, err = parseIDListForm(vals)
		if err != nil {
			response.Error(w, err)
			return
		}
	}
	input := service.BuktiUploadInput{
		SuratTugasID:    suratTugasID,
		KeteranganBukti: r.FormValue("keterangan_bukti"),
		TanggalBukti:    r.FormValue("tanggal_bukti"),
		NominalBukti:    nominal,
		NomorReferensi:  r.FormValue("nomor_referensi"),
		NamaAsli:        header.Filename,
		Data:            data,
	}
	res, err := h.service.Upload(r.Context(), input, sppdIDs, rincianItemID, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, "Bukti perjalanan berhasil diunggah", res)
}

func (h *BuktiPerjalananHandler) GetFile(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id bukti tidak valid"))
		return
	}
	b, data, err := h.service.GetFile(r.Context(), id, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	preview := strings.TrimSpace(r.URL.Query().Get("preview")) == "1"
	disposition := "attachment"
	if preview {
		disposition = "inline"
	}
	filename := strings.ReplaceAll(b.NamaAsli, "\"", "")
	w.Header().Set("Content-Type", b.MimeType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`%s; filename="%s"`, disposition, filename))
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

func (h *BuktiPerjalananHandler) Tautkan(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id bukti tidak valid"))
		return
	}
	var req dto.TautkanBuktiRequest
	if err := decodeSuratTugasJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: sppd_ids minimal satu"))
		return
	}
	res, err := h.service.Tautkan(r.Context(), id, &req, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Bukti perjalanan berhasil ditautkan", res)
}

func (h *BuktiPerjalananHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID64(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, apperror.NewBadRequest("id bukti tidak valid"))
		return
	}
	if err := h.service.Delete(r.Context(), id, sppdActor(r)); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Bukti perjalanan berhasil dihapus", nil)
}

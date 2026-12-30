package handler

import (
	"encoding/json"
	"io"
	"sort"
	"strings"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/service"

	"net/http"
)

// decodePengajuanRequest mendukung application/json dan multipart/form-data.
// Pada multipart, field "data" berisi JSON payload dan file dikirim dengan
// nama field "lampiran_<kategori>".
func decodePengajuanRequest(r *http.Request, dst any, uploads *[]dto.LampiranUpload) error {
	ct := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))
	if idx := strings.Index(ct, ";"); idx != -1 {
		ct = strings.TrimSpace(ct[:idx])
	}
	if ct != "multipart/form-data" {
		if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
			return apperror.ErrInvalidInput
		}
		return nil
	}
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		return apperror.NewBadRequest("gagal membaca form multipart")
	}
	raw := strings.TrimSpace(r.FormValue("data"))
	if raw == "" {
		return apperror.NewBadRequest("field data wajib berisi JSON pengajuan")
	}
	if err := json.Unmarshal([]byte(raw), dst); err != nil {
		return apperror.NewBadRequest("field data bukan JSON yang valid")
	}
	files, err := parseMultipartLampiran(r)
	if err != nil {
		return err
	}
	*uploads = files
	return nil
}

func parseMultipartLampiran(r *http.Request) ([]dto.LampiranUpload, error) {
	if r.MultipartForm == nil {
		return nil, nil
	}
	fields := make([]string, 0, len(r.MultipartForm.File))
	for field := range r.MultipartForm.File {
		fields = append(fields, field)
	}
	sort.Strings(fields)

	out := make([]dto.LampiranUpload, 0)
	for _, field := range fields {
		var kategori string
		switch {
		case strings.HasPrefix(field, "lampiran_"):
			kategori = strings.TrimPrefix(field, "lampiran_")
		case field == "lampiran":
			kategori = strings.TrimSpace(r.FormValue("kategori"))
		default:
			continue
		}
		if kategori == "" {
			return nil, apperror.NewBadRequest("kategori lampiran tidak valid")
		}
		for _, fh := range r.MultipartForm.File[field] {
			if fh.Size > service.MaxLampiranSize {
				return nil, apperror.NewBadRequest("ukuran lampiran maksimal 5 MB")
			}
			f, err := fh.Open()
			if err != nil {
				return nil, apperror.NewBadRequest("gagal membaca file lampiran")
			}
			data, readErr := io.ReadAll(io.LimitReader(f, service.MaxLampiranSize+1))
			_ = f.Close()
			if readErr != nil {
				return nil, apperror.NewBadRequest("gagal membaca file lampiran")
			}
			if len(data) > service.MaxLampiranSize {
				return nil, apperror.NewBadRequest("ukuran lampiran maksimal 5 MB")
			}
			out = append(out, dto.LampiranUpload{
				Kategori: kategori,
				NamaAsli: fh.Filename,
				MimeType: fh.Header.Get("Content-Type"),
				Ukuran:   int64(len(data)),
				Data:     data,
			})
		}
	}
	return out, nil
}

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

// ==========================================
// 1. STRUCT & CONSTRUCTOR
// ==========================================
type PegawaiHandler struct {
	service       service.PegawaiService
	exportService service.PegawaiExportService
	importService service.PegawaiImportService
	validate      *validator.Validate
}

func NewPegawaiHandler(
	service service.PegawaiService,
	exportService service.PegawaiExportService,
	importService service.PegawaiImportService,
	validate *validator.Validate,
) *PegawaiHandler {
	return &PegawaiHandler{
		service:       service,
		exportService: exportService,
		importService: importService,
		validate:      validate,
	}
}

// ==========================================
// 2. REGISTRASI ROUTING (CHI ROUTER)
// ==========================================
func (h *PegawaiHandler) RegisterRoutes(r chi.Router) {
	r.Route("/pegawai", func(r chi.Router) {
		r.Post("/", h.Create)
		r.Get("/", h.GetAll)

		// ==========================================
		// F3 — Import/Export Excel
		// ⚠️ WAJIB didaftarkan SEBELUM /{id}
		//    supaya "export"/"import" tidak dianggap ID
		// ==========================================
		r.Get("/export", h.Export)
		r.Get("/import/template", h.DownloadTemplate)
		r.Post("/import/preview", h.PreviewImport)
		r.Post("/import", h.CommitImport)

		// ==========================================
		// Route dengan path param
		// ==========================================
		r.Get("/{id}", h.GetByID)
		r.Get("/nip/{nip}", h.GetByNIP)
		r.Patch("/{id}/nip", h.UpdateNIP)
		r.Get("/{id}/audit-nip", h.GetAuditNIP)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
	})
}

// ==========================================
// 3. HELPER: PARSING PAGINATION
// ==========================================
func parsePegawaiPagination(r *http.Request) (page, limit int) {
	page = 1
	limit = 10

	if v := r.URL.Query().Get("page"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 {
			page = p
		}
	}

	if v := r.URL.Query().Get("limit"); v != "" {
		if l, err := strconv.Atoi(v); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	return page, limit
}

// ==========================================
// 4. KUMPULAN FUNGSI HANDLER
// ==========================================

// Create menangani POST /pegawai
func (h *PegawaiHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreatePegawaiRequest

	if err := decodeJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	createdBy := GetUserID(r.Context())

	res, err := h.service.Create(ctx, &req, createdBy)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, "Pegawai berhasil ditambahkan", res)
}

// GetAll menangani GET /pegawai?search=&page=&limit=
func (h *PegawaiHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	page, limit := parsePegawaiPagination(r)

	ctx, cancel := withTimeout(r)
	defer cancel()

	res, err := h.service.GetAll(ctx, search, page, limit)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil seluruh data pegawai", res)
}

// GetByID menangani GET /pegawai/{id}
func (h *PegawaiHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	res, err := h.service.GetByID(ctx, id)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil data pegawai", res)
}

// GetByNIP menangani GET /pegawai/nip/{nip}
func (h *PegawaiHandler) GetByNIP(w http.ResponseWriter, r *http.Request) {
	nip := chi.URLParam(r, "nip")
	if nip == "" {
		response.Error(w, apperror.ErrInvalidInput)
		return
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	res, err := h.service.GetByNIP(ctx, nip)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil data pegawai", res)
}

// Update menangani PUT /pegawai/{id}
func (h *PegawaiHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	var req dto.UpdatePegawaiRequest
	if err := decodeJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	updatedBy := GetUserID(r.Context())

	res, err := h.service.Update(ctx, id, &req, updatedBy)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Pegawai berhasil diperbarui", res)
}

// Delete menangani DELETE /pegawai/{id}
func (h *PegawaiHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	deletedBy := GetUserID(r.Context())

	if err := h.service.Delete(ctx, id, deletedBy); err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Pegawai berhasil dihapus", nil)
}

// UpdateNIP menangani PATCH /pegawai/{id}/nip
// Admin only — perbaiki NIP + catat audit log.
func (h *PegawaiHandler) UpdateNIP(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	var req dto.UpdateNIPRequest
	if err := decodeJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	updatedBy := GetUserID(r.Context())

	res, err := h.service.UpdateNIP(ctx, id, &req, updatedBy)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "NIP pegawai berhasil diperbarui", res)
}

// GetAuditNIP menangani GET /pegawai/{id}/audit-nip
// Mengambil riwayat perubahan NIP untuk 1 pegawai.
func (h *PegawaiHandler) GetAuditNIP(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	res, err := h.service.GetAuditNIP(ctx, id)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil audit NIP", res)
}

// ==========================================
// 5. F3 — EXPORT / IMPORT EXCEL
// ==========================================

// Export menangani GET /pegawai/export
// Generate file Excel berisi semua pegawai (atau hasil search).
func (h *PegawaiHandler) Export(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")

	ctx, cancel := withTimeout(r)
	defer cancel()

	f, filename, err := h.exportService.Export(ctx, search)
	if err != nil {
		response.Error(w, err)
		return
	}
	defer f.Close()

	w.Header().Set(
		"Content-Type",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Cache-Control", "no-store")

	if err := f.Write(w); err != nil {
		log.Printf("[Export] gagal write excel: %v", err)
	}
}

// DownloadTemplate menangani GET /pegawai/import/template
// Generate file Excel kosong (header + contoh) + dropdown referensi.
func (h *PegawaiHandler) DownloadTemplate(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := withTimeout(r)
	defer cancel()

	f, filename, err := h.exportService.DownloadTemplate(ctx)
	if err != nil {
		response.Error(w, err)
		return
	}
	defer f.Close()

	w.Header().Set(
		"Content-Type",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Cache-Control", "no-store")

	if err := f.Write(w); err != nil {
		log.Printf("[DownloadTemplate] gagal write excel: %v", err)
	}
}

// PreviewImport menangani POST /pegawai/import/preview
// Upload file Excel → parse → validasi → return ringkasan (dry-run, tidak commit).
func (h *PegawaiHandler) PreviewImport(w http.ResponseWriter, r *http.Request) {
	file, _, err := r.FormFile("file")
	if err != nil {
		response.JSON(w, http.StatusBadRequest, "File Excel wajib diupload (field: file)", nil)
		return
	}
	defer file.Close()

	ctx, cancel := withTimeout(r)
	defer cancel()

	res, err := h.importService.Preview(ctx, file)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Preview import berhasil", res)
}

// CommitImport menangani POST /pegawai/import
// Upload file Excel → parse → validasi → insert (atomic).
func (h *PegawaiHandler) CommitImport(w http.ResponseWriter, r *http.Request) {
	file, _, err := r.FormFile("file")
	if err != nil {
		response.JSON(w, http.StatusBadRequest, "File Excel wajib diupload (field: file)", nil)
		return
	}
	defer file.Close()

	ctx, cancel := withTimeout(r)
	defer cancel()

	createdBy := GetUserID(r.Context())

	res, err := h.importService.Commit(ctx, file, createdBy)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Import berhasil", res)
}

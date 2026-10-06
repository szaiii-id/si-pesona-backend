package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/service"
	"si-pesona-backend/internal/utils/response"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

// ==========================================
// 1. STRUCT & CONSTRUCTOR
// ==========================================
type KuotaCutiHandler struct {
	service       service.KuotaCutiService
	exportService service.KuotaCutiExportService
	importService service.KuotaCutiImportService
	validate      *validator.Validate
}

func NewKuotaCutiHandler(
	service service.KuotaCutiService,
	exportService service.KuotaCutiExportService,
	importService service.KuotaCutiImportService,
	validate *validator.Validate,
) *KuotaCutiHandler {
	return &KuotaCutiHandler{
		service:       service,
		exportService: exportService,
		importService: importService,
		validate:      validate,
	}
}

// ==========================================
// 2. REGISTRASI ROUTING
// ==========================================
func (h *KuotaCutiHandler) RegisterRoutes(r chi.Router) {
	r.Route("/kuota-cuti", func(r chi.Router) {
		r.Get("/", h.GetAll)

		// ==========================================
		// Import/Export — WAJIB sebelum /{id}
		// ==========================================
		r.Get("/export", h.Export)
		r.Get("/import/template", h.DownloadTemplate)
		r.Post("/import/preview", h.PreviewImport)
		r.Post("/import", h.CommitImport)

		// ==========================================
		// Route dengan path param
		// ==========================================
		r.Get("/{id}", h.GetByID)
		r.Put("/{id}", h.Update)
		r.Post("/carry-over", h.TriggerCarryOver)
	})
}

// ==========================================
// 3. HANDLER: GET ALL
// ==========================================
func (h *KuotaCutiHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	// Parse query params
	filter := repository.KuotaCutiFilter{
		Tahun:       parseIntQuery(r, "tahun", 0),
		PegawaiID:   parseIntQuery(r, "pegawai_id", 0),
		JenisCutiID: parseIntQuery(r, "jenis_cuti_id", 0),
		Search:      r.URL.Query().Get("search"),
	}

	page := parseIntQuery(r, "page", 1)
	limit := parseIntQuery(r, "limit", 10)

	res, err := h.service.GetAll(r.Context(), filter, page, limit)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil data kuota cuti", res)
}

// ==========================================
// 4. HANDLER: GET BY ID
// ==========================================
func (h *KuotaCutiHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	res, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil data kuota cuti", res)
}

// ==========================================
// 5. HANDLER: UPDATE (override manual)
// ==========================================
func (h *KuotaCutiHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	var req dto.UpdateKuotaCutiRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperror.ErrInvalidInput)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}

	res, err := h.service.Update(r.Context(), id, &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Kuota cuti berhasil diperbarui", res)
}

// ==========================================
// 6. HANDLER: TRIGGER CARRY OVER
// ==========================================
func (h *KuotaCutiHandler) TriggerCarryOver(w http.ResponseWriter, r *http.Request) {
	var req dto.TriggerCarryOverRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperror.ErrInvalidInput)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}

	count, err := h.service.TriggerCarryOver(r.Context(), req.Tahun)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Carry over berhasil dijalankan", map[string]any{
		"tahun":          req.Tahun,
		"jumlah_pegawai": count,
	})
}

// ==========================================
// 7. EXPORT / IMPORT EXCEL
// ==========================================

// Export menangani GET /kuota-cuti/export
func (h *KuotaCutiHandler) Export(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := withTimeout(r)
	defer cancel()

	f, filename, err := h.exportService.Export(ctx)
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
		log.Printf("[KuotaCuti Export] gagal write excel: %v", err)
	}
}

// DownloadTemplate menangani GET /kuota-cuti/import/template
func (h *KuotaCutiHandler) DownloadTemplate(w http.ResponseWriter, r *http.Request) {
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
		log.Printf("[KuotaCuti DownloadTemplate] gagal write excel: %v", err)
	}
}

// PreviewImport menangani POST /kuota-cuti/import/preview
func (h *KuotaCutiHandler) PreviewImport(w http.ResponseWriter, r *http.Request) {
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

// CommitImport menangani POST /kuota-cuti/import
func (h *KuotaCutiHandler) CommitImport(w http.ResponseWriter, r *http.Request) {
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

// ==========================================
// 8. HELPER: PARSE INT QUERY
// ==========================================
func parseIntQuery(r *http.Request, key string, defaultVal int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return defaultVal
	}

	i, err := strconv.Atoi(v)
	if err != nil {
		return defaultVal
	}

	return i
}

package handler

import (
	"encoding/json"
	"errors"
	"io"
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
type PengajuanCutiHandler struct {
	service  service.PengajuanCutiService
	validate *validator.Validate
}

func NewPengajuanCutiHandler(service service.PengajuanCutiService, validate *validator.Validate) *PengajuanCutiHandler {
	return &PengajuanCutiHandler{
		service:  service,
		validate: validate,
	}
}

// ==========================================
// 2. REGISTRASI ROUTING
// ==========================================
func (h *PengajuanCutiHandler) RegisterRoutes(r chi.Router) {
	r.Route("/cuti", func(r chi.Router) {
		r.Post("/", h.Create)
		r.Get("/", h.GetAll)
		r.Get("/{id}", h.GetByID)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
		r.Post("/{id}/submit", h.Submit)
		r.Post("/{id}/return", h.ReturnToDraft)
		r.Post("/{id}/terbitkan", h.Publish)
		r.Post("/{id}/batal", h.Cancel)
	})
}

// ==========================================
// 3. HANDLER: CREATE
// ==========================================
func (h *PengajuanCutiHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreatePengajuanCutiRequest
	if err := decodePengajuanRequest(r, &req, &req.Lampiran); err != nil {
		response.Error(w, err)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}

	userID := GetUserID(r.Context())
	userRole := GetRole(r.Context())

	// ==========================================
	// ✅ VALIDASI ROLE
	// ==========================================
	// Admin     → boleh ajukan untuk siapa saja
	// Non-admin → hanya boleh ajukan untuk diri sendiri
	if userRole == "pimpinan" {
		response.Error(w, apperror.ErrForbidden)
		return
	}
	if userRole != "admin" && userRole != "operator" {
		userPegawaiID, err := h.service.GetPegawaiIDByUserID(r.Context(), userID)
		if err != nil {
			response.JSON(w, http.StatusForbidden,
				"Akun Anda tidak terhubung dengan data pegawai", nil)
			return
		}

		if req.PegawaiID != userPegawaiID {
			response.JSON(w, http.StatusForbidden,
				"Anda hanya bisa mengajukan cuti untuk diri sendiri", nil)
			return
		}
	}

	res, err := h.service.Create(r.Context(), &req, userID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, "Pengajuan cuti berhasil dibuat", res)
}

// ==========================================
// 4. HANDLER: GET ALL
// ==========================================
func (h *PengajuanCutiHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	filter := repository.PengajuanCutiFilter{
		PegawaiID:     parseIntQueryCuti(r, "pegawai_id", 0),
		JenisCutiID:   parseIntQueryCuti(r, "jenis_cuti_id", 0),
		Status:        r.URL.Query().Get("status"),
		TanggalDari:   r.URL.Query().Get("tanggal_dari"),
		TanggalSampai: r.URL.Query().Get("tanggal_sampai"),
		Search:        r.URL.Query().Get("search"),
	}

	if !isCutiPrivileged(GetRole(r.Context())) {
		pegawaiID, err := h.service.GetPegawaiIDByUserID(r.Context(), GetUserID(r.Context()))
		if err != nil || pegawaiID == 0 {
			response.JSON(w, http.StatusForbidden, "Akun Anda tidak terhubung dengan data pegawai", nil)
			return
		}
		filter.PegawaiID = pegawaiID
	}

	page := parseIntQueryCuti(r, "page", 1)
	limit := parseIntQueryCuti(r, "limit", 10)

	res, err := h.service.GetAll(r.Context(), filter, page, limit)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil data pengajuan cuti", res)
}

// ==========================================
// 5. HANDLER: GET BY ID
// ==========================================
func (h *PengajuanCutiHandler) GetByID(w http.ResponseWriter, r *http.Request) {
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
	if !isCutiPrivileged(GetRole(r.Context())) {
		pegawaiID, err := h.service.GetPegawaiIDByUserID(r.Context(), GetUserID(r.Context()))
		if err != nil || pegawaiID == 0 || res.PegawaiID != pegawaiID {
			response.Error(w, apperror.ErrForbidden)
			return
		}
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil data pengajuan cuti", res)
}

func isCutiPrivileged(role string) bool {
	return role == "admin" || role == "operator" || role == "pimpinan"
}

// ==========================================
// 6. HANDLER: UPDATE
// ==========================================
func (h *PengajuanCutiHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	var req dto.UpdatePengajuanCutiRequest
	if err := decodePengajuanRequest(r, &req, &req.Lampiran); err != nil {
		response.Error(w, err)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}

	userID := GetUserID(r.Context())
	userRole := GetRole(r.Context())

	// ==========================================
	// ✅ VALIDASI ROLE
	// ==========================================
	if userRole == "pimpinan" {
		response.Error(w, apperror.ErrForbidden)
		return
	}
	if userRole != "admin" && userRole != "operator" {
		pengajuan, err := h.service.GetByID(r.Context(), id)
		if err != nil {
			response.Error(w, err)
			return
		}

		userPegawaiID, err := h.service.GetPegawaiIDByUserID(r.Context(), userID)
		if err != nil {
			response.JSON(w, http.StatusForbidden,
				"Akun Anda tidak terhubung dengan data pegawai", nil)
			return
		}

		if pengajuan.PegawaiID != userPegawaiID {
			response.JSON(w, http.StatusForbidden,
				"Anda hanya bisa mengedit pengajuan cuti diri sendiri", nil)
			return
		}
	}

	res, err := h.service.Update(r.Context(), id, &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Pengajuan cuti berhasil diperbarui", res)
}

// ==========================================
// 7. HANDLER: DELETE
// ==========================================
func (h *PengajuanCutiHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	userID := GetUserID(r.Context())
	userRole := GetRole(r.Context())

	// ==========================================
	// ✅ VALIDASI ROLE
	// ==========================================
	if userRole == "pimpinan" {
		response.Error(w, apperror.ErrForbidden)
		return
	}
	if userRole != "admin" && userRole != "operator" {
		pengajuan, err := h.service.GetByID(r.Context(), id)
		if err != nil {
			response.Error(w, err)
			return
		}

		userPegawaiID, err := h.service.GetPegawaiIDByUserID(r.Context(), userID)
		if err != nil {
			response.JSON(w, http.StatusForbidden,
				"Akun Anda tidak terhubung dengan data pegawai", nil)
			return
		}

		if pengajuan.PegawaiID != userPegawaiID {
			response.JSON(w, http.StatusForbidden,
				"Anda hanya bisa menghapus pengajuan cuti diri sendiri", nil)
			return
		}
	}

	if err := h.service.Delete(r.Context(), id, userID); err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Pengajuan cuti berhasil dihapus", nil)
}

func cutiActor(r *http.Request) service.CutiActor {
	return service.CutiActor{
		UserID:    GetUserID(r.Context()),
		PegawaiID: GetPegawaiID(r.Context()),
		Role:      GetRole(r.Context()),
	}
}

func (h *PengajuanCutiHandler) Submit(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	var req dto.SubmitDokumenRequest
	if err := decodeOptionalJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.service.Submit(r.Context(), id, &req, cutiActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Pengajuan cuti berhasil diajukan ke TU", res)
}

func (h *PengajuanCutiHandler) ReturnToDraft(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	var req dto.ReturnDokumenRequest
	if err := decodeCutiJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: catatan revisi wajib diisi"))
		return
	}
	res, err := h.service.ReturnToDraft(r.Context(), id, &req, cutiActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Pengajuan cuti dikembalikan ke draft", res)
}

func (h *PengajuanCutiHandler) Publish(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	var req dto.PublishNomorSuratRequest
	if err := decodeCutiOptionalJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: pastikan input sesuai aturan"))
		return
	}
	res, err := h.service.Publish(r.Context(), id, &req, cutiActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Pengajuan cuti berhasil diterbitkan", res)
}

func (h *PengajuanCutiHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}
	var req dto.BatalDokumenRequest
	if err := decodeCutiJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, apperror.NewBadRequest("Validasi gagal: alasan batal wajib diisi"))
		return
	}
	res, err := h.service.Cancel(r.Context(), id, &req, cutiActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Pengajuan cuti berhasil dibatalkan", res)
}

func decodeCutiJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	return decodeJSONStrict(w, r, dst, false)
}

func decodeCutiOptionalJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	return decodeJSONStrict(w, r, dst, true)
}

func decodeJSONStrict(w http.ResponseWriter, r *http.Request, dst any, optional bool) error {
	if r.Body == nil {
		if optional {
			return nil
		}
		return apperror.ErrInvalidInput
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if optional && errors.Is(err, io.EOF) {
			return nil
		}
		return apperror.ErrInvalidInput
	}
	return nil
}

// ==========================================
// 8. HELPER: PARSE INT QUERY// ==========================================
// 8. HELPER: PARSE INT QUERY
// ==========================================
func parseIntQueryCuti(r *http.Request, key string, defaultVal int) int {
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

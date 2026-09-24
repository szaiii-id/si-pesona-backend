package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/service"
	"si-pesona-backend/internal/utils/response"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

// ==========================================
// KONSTANTA — TIMEOUT
// ==========================================
// Batas waktu maksimal 1 request handler. Cegah request hang
// kalau DB lambat atau pool exhausted.
const (
	requestTimeout = 10 * time.Second
	maxBodyBytes   = 1 << 20 // 1 MB
)

// ==========================================
// HELPER — PARSE ID DARI URL PARAM
// ==========================================
// parseID ambil ID dari URL param, validasi > 0.
// Return error kalau tidak valid.
func parseID(raw string, name string) (int, error) {
	id, err := strconv.Atoi(raw)
	if err != nil {
		return 0, apperror.ErrInvalidInput
	}
	if id <= 0 {
		return 0, apperror.ErrInvalidInput
	}
	return id, nil
}

// ==========================================
// HELPER — DECODE JSON BODY DENGAN LIMIT
// ==========================================
// decodeJSON decode body JSON ke dst dengan limit ukuran.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return apperror.ErrInvalidInput
	}
	return nil
}

// ==========================================
// HELPER — CONTEXT DENGAN TIMEOUT
// ==========================================
// withTimeout bungkus r.Context() dengan timeout.
// Kalau timeout, request dibatalkan otomatis.
func withTimeout(r *http.Request) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), requestTimeout)
}

// ==========================================
// RIWAYAT GOLONGAN HANDLER
// ==========================================

type RiwayatGolonganHandler struct {
	service  service.RiwayatGolonganService
	validate *validator.Validate
}

func NewRiwayatGolonganHandler(svc service.RiwayatGolonganService, validate *validator.Validate) *RiwayatGolonganHandler {
	return &RiwayatGolonganHandler{
		service:  svc,
		validate: validate,
	}
}

func (h *RiwayatGolonganHandler) RegisterRoutes(r chi.Router) {
	r.Route("/pegawai/{pegawaiID}/riwayat-golongan", func(r chi.Router) {
		r.Post("/", h.Create)
		r.Get("/", h.GetByPegawaiID)
	})

	r.Route("/riwayat-golongan", func(r chi.Router) {
		r.Get("/{id}", h.GetByID)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
	})
}

// --- Create ---
func (h *RiwayatGolonganHandler) Create(w http.ResponseWriter, r *http.Request) {
	pegawaiID, err := parseID(chi.URLParam(r, "pegawaiID"), "pegawaiID")
	if err != nil {
		response.Error(w, err)
		return
	}

	var req dto.CreateRiwayatGolonganRequest
	if err := decodeJSON(w, r, &req); err != nil {
		response.Error(w, err)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.JSON(w, http.StatusBadRequest, "Validasi gagal: pastikan input sesuai aturan", nil)
		return
	}

	// ⚠️ FIX: bungkus context dengan timeout
	ctx, cancel := withTimeout(r)
	defer cancel()

	res, err := h.service.Create(ctx, pegawaiID, &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, "Riwayat golongan berhasil ditambahkan", res)
}

// --- GetByPegawaiID ---
func (h *RiwayatGolonganHandler) GetByPegawaiID(w http.ResponseWriter, r *http.Request) {
	pegawaiID, err := parseID(chi.URLParam(r, "pegawaiID"), "pegawaiID")
	if err != nil {
		response.Error(w, err)
		return
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	res, err := h.service.GetByPegawaiID(ctx, pegawaiID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil riwayat golongan", res)
}

// --- GetByID ---
func (h *RiwayatGolonganHandler) GetByID(w http.ResponseWriter, r *http.Request) {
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

	response.JSON(w, http.StatusOK, "Berhasil mengambil riwayat golongan", res)
}

// --- Update ---
func (h *RiwayatGolonganHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	var req dto.UpdateRiwayatGolonganRequest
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

	res, err := h.service.Update(ctx, id, &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Riwayat golongan berhasil diperbarui", res)
}

// --- Delete ---
func (h *RiwayatGolonganHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	if err := h.service.Delete(ctx, id); err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Riwayat golongan berhasil dihapus", nil)
}

// ==========================================
// RIWAYAT JABATAN HANDLER
// ==========================================

type RiwayatJabatanHandler struct {
	service  service.RiwayatJabatanService
	validate *validator.Validate
}

func NewRiwayatJabatanHandler(svc service.RiwayatJabatanService, validate *validator.Validate) *RiwayatJabatanHandler {
	return &RiwayatJabatanHandler{
		service:  svc,
		validate: validate,
	}
}

func (h *RiwayatJabatanHandler) RegisterRoutes(r chi.Router) {
	r.Route("/pegawai/{pegawaiID}/riwayat-jabatan", func(r chi.Router) {
		r.Post("/", h.Create)
		r.Get("/", h.GetByPegawaiID)
	})

	r.Route("/riwayat-jabatan", func(r chi.Router) {
		r.Get("/{id}", h.GetByID)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
	})
}

// --- Create ---
func (h *RiwayatJabatanHandler) Create(w http.ResponseWriter, r *http.Request) {
	pegawaiID, err := parseID(chi.URLParam(r, "pegawaiID"), "pegawaiID")
	if err != nil {
		response.Error(w, err)
		return
	}

	var req dto.CreateRiwayatJabatanRequest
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

	res, err := h.service.Create(ctx, pegawaiID, &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, "Riwayat jabatan berhasil ditambahkan", res)
}

// --- GetByPegawaiID ---
func (h *RiwayatJabatanHandler) GetByPegawaiID(w http.ResponseWriter, r *http.Request) {
	pegawaiID, err := parseID(chi.URLParam(r, "pegawaiID"), "pegawaiID")
	if err != nil {
		response.Error(w, err)
		return
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	res, err := h.service.GetByPegawaiID(ctx, pegawaiID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Berhasil mengambil riwayat jabatan", res)
}

// --- GetByID ---
func (h *RiwayatJabatanHandler) GetByID(w http.ResponseWriter, r *http.Request) {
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

	response.JSON(w, http.StatusOK, "Berhasil mengambil riwayat jabatan", res)
}

// --- Update ---
func (h *RiwayatJabatanHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	var req dto.UpdateRiwayatJabatanRequest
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

	res, err := h.service.Update(ctx, id, &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Riwayat jabatan berhasil diperbarui", res)
}

// --- Delete ---
func (h *RiwayatJabatanHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"), "id")
	if err != nil {
		response.Error(w, err)
		return
	}

	ctx, cancel := withTimeout(r)
	defer cancel()

	if err := h.service.Delete(ctx, id); err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, "Riwayat jabatan berhasil dihapus", nil)
}

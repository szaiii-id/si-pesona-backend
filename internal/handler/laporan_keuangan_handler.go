package handler

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/service"
	"si-pesona-backend/internal/utils/response"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

type LaporanKeuanganHandler struct {
	service  service.LaporanKeuanganService
	validate *validator.Validate
}

func NewLaporanKeuanganHandler(svc service.LaporanKeuanganService, validate *validator.Validate) *LaporanKeuanganHandler {
	return &LaporanKeuanganHandler{service: svc, validate: validate}
}

func (h *LaporanKeuanganHandler) MountReadRoutes(r chi.Router) {
	r.Get("/laporan/rekap-rincian-biaya/export/excel", h.ExportRekapRincianBiaya)
	r.Get("/laporan/buku-pengeluaran-spd/export/excel", h.ExportBukuPengeluaranSPD)
}

func parseKeuanganBool(raw, name string, def bool) (bool, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return def, nil
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return false, apperror.NewBadRequest("parameter " + name + " tidak valid")
	}
	return v, nil
}

func parseKeuanganTahun(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 1900 || v > 2200 {
		return 0, apperror.NewBadRequest("parameter tahun tidak valid")
	}
	return v, nil
}

func (h *LaporanKeuanganHandler) ExportRekapRincianBiaya(w http.ResponseWriter, r *http.Request) {
	tahun, err := parseKeuanganTahun(r.URL.Query().Get("tahun"))
	if err != nil {
		response.Error(w, err)
		return
	}
	includeBatal, err := parseKeuanganBool(r.URL.Query().Get("include_batal"), "include_batal", true)
	if err != nil {
		response.Error(w, err)
		return
	}
	includePending, err := parseKeuanganBool(r.URL.Query().Get("include_pending"), "include_pending", false)
	if err != nil {
		response.Error(w, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	f, filename, err := h.service.ExportRekapRincianBiaya(ctx, tahun, includeBatal, includePending, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", mimeXLSX)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Cache-Control", "no-store")
	if err := f.Write(w); err != nil {
		log.Printf("[RekapRincianBiaya Export] gagal write excel: %v", err)
	}
}

func (h *LaporanKeuanganHandler) ExportBukuPengeluaranSPD(w http.ResponseWriter, r *http.Request) {
	tahun, err := parseKeuanganTahun(r.URL.Query().Get("tahun"))
	if err != nil {
		response.Error(w, err)
		return
	}
	includeBatal, err := parseKeuanganBool(r.URL.Query().Get("include_batal"), "include_batal", false)
	if err != nil {
		response.Error(w, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	f, filename, err := h.service.ExportBukuPengeluaranSPD(ctx, tahun, includeBatal, sppdActor(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", mimeXLSX)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Cache-Control", "no-store")
	if err := f.Write(w); err != nil {
		log.Printf("[BukuPengeluaranSPD Export] gagal write excel: %v", err)
	}
}

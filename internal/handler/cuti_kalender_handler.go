package handler

import (
	"net/http"
	"strconv"
	"strings"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/service"
	"si-pesona-backend/internal/utils/response"

	"github.com/go-chi/chi/v5"
)

type CutiKalenderHandler struct {
	service service.CutiKalenderService
}

func NewCutiKalenderHandler(svc service.CutiKalenderService) *CutiKalenderHandler {
	return &CutiKalenderHandler{service: svc}
}

func (h *CutiKalenderHandler) RegisterRoutes(r chi.Router) {
	r.Get("/cuti/kalender", h.Get)
}

func parseKalenderIntQuery(r *http.Request, key string) (int, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return 0, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 {
		return 0, apperror.NewBadRequest("parameter " + key + " tidak valid")
	}
	return value, nil
}

func (h *CutiKalenderHandler) Get(w http.ResponseWriter, r *http.Request) {
	satuanKerjaID, err := parseKalenderIntQuery(r, "satuan_kerja_id")
	if err != nil {
		response.Error(w, err)
		return
	}
	jenisCutiID, err := parseKalenderIntQuery(r, "jenis_cuti_id")
	if err != nil {
		response.Error(w, err)
		return
	}
	req := &dto.CutiKalenderRequest{
		Mulai:            strings.TrimSpace(r.URL.Query().Get("mulai")),
		Selesai:          strings.TrimSpace(r.URL.Query().Get("selesai")),
		Bulan:            strings.TrimSpace(r.URL.Query().Get("bulan")),
		RingkasanMulai:   strings.TrimSpace(r.URL.Query().Get("ringkasan_mulai")),
		RingkasanSelesai: strings.TrimSpace(r.URL.Query().Get("ringkasan_selesai")),
		SatuanKerjaID:    satuanKerjaID,
		JenisCutiID:      jenisCutiID,
		Q:                strings.TrimSpace(r.URL.Query().Get("q")),
	}
	res, err := h.service.GetKalender(r.Context(), req, GetRole(r.Context()), GetPegawaiID(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "Berhasil mengambil kalender cuti", res)
}

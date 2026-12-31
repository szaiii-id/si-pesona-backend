package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/handler"
	"si-pesona-backend/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
)

type fakeCutiKalenderService struct {
	req       *dto.CutiKalenderRequest
	role      string
	pegawaiID int
	response  *dto.CutiKalenderResponse
}

func (f *fakeCutiKalenderService) GetKalender(_ context.Context, req *dto.CutiKalenderRequest, role string, viewerPegawaiID int) (*dto.CutiKalenderResponse, error) {
	cp := *req
	f.req = &cp
	f.role = role
	f.pegawaiID = viewerPegawaiID
	if f.response != nil {
		return f.response, nil
	}
	return &dto.CutiKalenderResponse{Mulai: req.Mulai, Selesai: req.Selesai, Events: []dto.CutiKalenderEvent{}}, nil
}

var _ service.CutiKalenderService = (*fakeCutiKalenderService)(nil)

func TestCutiKalenderHandler_RoutePriorityAndQuery(t *testing.T) {
	svc := &fakeCutiKalenderService{
		response: &dto.CutiKalenderResponse{
			Mulai: "2026-12-01", Selesai: "2026-12-31",
			Events: []dto.CutiKalenderEvent{{EventKey: "rekan-1", Nama: "Rekan", JenisCutiNama: "Cuti"}},
		},
	}
	kalenderHandler := handler.NewCutiKalenderHandler(svc)

	r := chi.NewRouter()
	kalenderHandler.RegisterRoutes(r)
	r.Route("/cuti", func(r chi.Router) {
		r.Get("/{id}", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusTeapot)
		})
	})

	req := httptest.NewRequest(http.MethodGet,
		"/cuti/kalender?mulai=2026-12-01&selesai=2026-12-31&bulan=2026-12&satuan_kerja_id=3&jenis_cuti_id=2&q=budi&ringkasan_mulai=2026-12-01&ringkasan_selesai=2026-12-31",
		nil)
	ctx := context.WithValue(req.Context(), handler.ContextKeyRole, "pegawai")
	ctx = context.WithValue(ctx, handler.ContextKeyPegawaiID, 7)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "pegawai", svc.role)
	require.Equal(t, 7, svc.pegawaiID)
	require.NotNil(t, svc.req)
	require.Equal(t, "2026-12-01", svc.req.Mulai)
	require.Equal(t, "2026-12-31", svc.req.Selesai)
	require.Equal(t, "2026-12", svc.req.Bulan)
	require.Equal(t, "2026-12-01", svc.req.RingkasanMulai)
	require.Equal(t, "2026-12-31", svc.req.RingkasanSelesai)
	require.Equal(t, 3, svc.req.SatuanKerjaID)
	require.Equal(t, 2, svc.req.JenisCutiID)
	require.Equal(t, "budi", svc.req.Q)

	var payload map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &payload))
	data := payload["data"].(map[string]any)
	events := data["events"].([]any)
	require.Len(t, events, 1)
	event := events[0].(map[string]any)
	_, hasID := event["id"]
	_, hasPegawaiID := event["pegawai_id"]
	require.False(t, hasID)
	require.False(t, hasPegawaiID)

	// Path /cuti/{id} tetap berfungsi.
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/cuti/123", nil))
	require.Equal(t, http.StatusTeapot, rec2.Code)
}

func TestCutiKalenderHandler_InvalidIntQuery(t *testing.T) {
	svc := &fakeCutiKalenderService{}
	h := handler.NewCutiKalenderHandler(svc)
	r := chi.NewRouter()
	h.RegisterRoutes(r)

	req := httptest.NewRequest(http.MethodGet, "/cuti/kalender?mulai=2026-12-01&selesai=2026-12-31&satuan_kerja_id=abc", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Nil(t, svc.req)
}

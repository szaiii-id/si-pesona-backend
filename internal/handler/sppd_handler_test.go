package handler_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/handler"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

type fakeSppdService struct{}

func (f *fakeSppdService) List(context.Context, repository.SppdFilter, int, int, service.SppdActor) (*dto.SppdListResponse, error) {
	return &dto.SppdListResponse{Data: []dto.SppdResponse{}, Pagination: dto.Pagination{Page: 1, Limit: 10}}, nil
}
func (f *fakeSppdService) GetByID(context.Context, int64, service.SppdActor) (*dto.SppdResponse, error) {
	return &dto.SppdResponse{ID: 1, Status: "draft"}, nil
}
func (f *fakeSppdService) Create(context.Context, *dto.SppdRequest, service.SppdActor) (*dto.SppdResponse, error) {
	return &dto.SppdResponse{ID: 1, Status: "draft"}, nil
}
func (f *fakeSppdService) Update(context.Context, int64, *dto.SppdRequest, service.SppdActor) (*dto.SppdResponse, error) {
	return &dto.SppdResponse{ID: 1, Status: "draft"}, nil
}
func (f *fakeSppdService) Delete(context.Context, int64, service.SppdActor) error { return nil }
func (f *fakeSppdService) Publish(context.Context, int64, service.SppdActor) (*dto.SppdResponse, error) {
	return &dto.SppdResponse{ID: 1, Status: "terbit"}, nil
}
func (f *fakeSppdService) Finish(context.Context, int64, service.SppdActor) (*dto.SppdResponse, error) {
	return &dto.SppdResponse{ID: 1, Status: "selesai"}, nil
}
func (f *fakeSppdService) Cancel(context.Context, int64, *dto.BatalSppdRequest, service.SppdActor) (*dto.SppdResponse, error) {
	return &dto.SppdResponse{ID: 1, Status: "batal"}, nil
}
func (f *fakeSppdService) Export(context.Context, int, bool, service.SppdActor) (*excelize.File, string, error) {
	return excelize.NewFile(), "SPPD_2026.xlsx", nil
}
func (f *fakeSppdService) Dokumen(context.Context, int64, string, service.SppdActor) (*bytes.Buffer, string, error) {
	return bytes.NewBufferString("docx"), "sppd_1.docx", nil
}
func (f *fakeSppdService) GenerateFromSpt(context.Context, int64, *dto.GenerateSppdFromSptRequest, service.SppdActor) (*dto.SppdBatchResponse, error) {
	return &dto.SppdBatchResponse{Data: []dto.SppdResponse{}}, nil
}

var _ service.SppdService = (*fakeSppdService)(nil)

func newSppdRoleRouter() *chi.Mux {
	h := handler.NewSppdHandler(&fakeSppdService{}, validator.New())
	r := chi.NewRouter()
	r.Group(func(r chi.Router) {
		r.Use(handler.RequireRole("admin", "operator", "pimpinan"))
		h.MountReadRoutes(r)
		r.Group(func(r chi.Router) {
			r.Use(handler.RequireRole("admin", "operator"))
			h.MountMutationRoutes(r)
		})
	})
	return r
}

func TestSppdHandler_RBAC(t *testing.T) {
	router := newSppdRoleRouter()
	createBody := `{"pegawai_id":1,"tanggal_dikeluarkan":"2026-01-15","tanggal_berangkat":"2026-01-16","tanggal_kembali":"2026-01-17"}`
	cases := []struct {
		name       string
		role       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{"admin list", "admin", http.MethodGet, "/sppd", "", http.StatusOK},
		{"operator create", "operator", http.MethodPost, "/sppd", createBody, http.StatusCreated},
		{"pimpinan list", "pimpinan", http.MethodGet, "/sppd", "", http.StatusOK},
		{"pimpinan detail", "pimpinan", http.MethodGet, "/sppd/1", "", http.StatusOK},
		{"pimpinan export", "pimpinan", http.MethodGet, "/sppd/export/excel?tahun=2026", "", http.StatusOK},
		{"pimpinan dokumen", "pimpinan", http.MethodGet, "/sppd/1/dokumen?format=docx", "", http.StatusOK},
		{"pimpinan create ditolak", "pimpinan", http.MethodPost, "/sppd", createBody, http.StatusForbidden},
		{"pimpinan terbitkan ditolak", "pimpinan", http.MethodPost, "/sppd/1/terbitkan", "", http.StatusForbidden},
		{"pimpinan generate ditolak", "pimpinan", http.MethodPost, "/surat-tugas/1/generate-sppd", "", http.StatusForbidden},
		{"pegawai list ditolak", "pegawai", http.MethodGet, "/sppd", "", http.StatusForbidden},
		{"pegawai export ditolak", "pegawai", http.MethodGet, "/sppd/export/excel?tahun=2026", "", http.StatusForbidden},
		{"pegawai dokumen ditolak", "pegawai", http.MethodGet, "/sppd/1/dokumen", "", http.StatusForbidden},
		{"pegawai create ditolak", "pegawai", http.MethodPost, "/sppd", createBody, http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var body *bytes.Reader
			if tc.body != "" {
				body = bytes.NewReader([]byte(tc.body))
			} else {
				body = bytes.NewReader(nil)
			}
			req := httptest.NewRequest(tc.method, tc.path, body)
			req.Header.Set("Content-Type", "application/json")
			req = withSuratTugasAuth(req, 1, 11, tc.role)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			require.Equal(t, tc.wantStatus, rec.Code, "body: %s", rec.Body.String())
		})
	}
}

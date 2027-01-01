package handler_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/handler"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

type fakeNomorSuratService struct{}

func (f *fakeNomorSuratService) List(context.Context, string, repository.NomorSuratFilter, int, int, service.NomorSuratActor) (*dto.NomorSuratListResponse, error) {
	return &dto.NomorSuratListResponse{Data: []dto.NomorSuratResponse{}, Pagination: dto.Pagination{Page: 1, Limit: 10}}, nil
}
func (f *fakeNomorSuratService) GetByID(context.Context, string, int64, service.NomorSuratActor) (*dto.NomorSuratResponse, error) {
	return &dto.NomorSuratResponse{ID: 1, Status: "draft"}, nil
}
func (f *fakeNomorSuratService) NextNumber(context.Context, string, int) (*dto.NextNomorSuratResponse, error) {
	return &dto.NextNomorSuratResponse{NomorLengkap: "800/1/NOTA/2026", Tahun: 2026}, nil
}
func (f *fakeNomorSuratService) Create(context.Context, string, *dto.CreateNomorSuratRequest, service.NomorSuratActor) (*dto.NomorSuratResponse, error) {
	return &dto.NomorSuratResponse{ID: 1, Status: "draft"}, nil
}
func (f *fakeNomorSuratService) Update(context.Context, string, int64, *dto.UpdateNomorSuratRequest, service.NomorSuratActor) (*dto.NomorSuratResponse, error) {
	return &dto.NomorSuratResponse{ID: 1}, nil
}
func (f *fakeNomorSuratService) Delete(context.Context, string, int64, service.NomorSuratActor) error {
	return nil
}
func (f *fakeNomorSuratService) Publish(context.Context, string, int64, *dto.PublishNomorSuratRequest, service.NomorSuratActor) (*dto.NomorSuratResponse, error) {
	return &dto.NomorSuratResponse{ID: 1, Status: "terbit"}, nil
}
func (f *fakeNomorSuratService) Cancel(context.Context, string, int64, *dto.BatalNomorSuratRequest, service.NomorSuratActor) (*dto.NomorSuratResponse, error) {
	return &dto.NomorSuratResponse{ID: 1, Status: "batal"}, nil
}
func (f *fakeNomorSuratService) UploadLampiran(context.Context, string, int64, string, []byte, service.NomorSuratActor) (*dto.NomorSuratResponse, error) {
	return &dto.NomorSuratResponse{ID: 1}, nil
}
func (f *fakeNomorSuratService) GetLampiran(context.Context, string, int64, service.NomorSuratActor) (*entity.NomorSurat, []byte, error) {
	return nil, nil, nil
}
func (f *fakeNomorSuratService) DeleteLampiran(context.Context, string, int64, service.NomorSuratActor) error {
	return nil
}
func (f *fakeNomorSuratService) Submit(context.Context, string, int64, *dto.SubmitDokumenRequest, service.NomorSuratActor) (*dto.NomorSuratResponse, error) {
	return &dto.NomorSuratResponse{ID: 1, Status: "draft"}, nil
}
func (f *fakeNomorSuratService) ReturnToDraft(context.Context, string, int64, *dto.ReturnDokumenRequest, service.NomorSuratActor) (*dto.NomorSuratResponse, error) {
	return &dto.NomorSuratResponse{ID: 1, Status: "draft"}, nil
}
func (f *fakeNomorSuratService) AuditInternal(context.Context, string, int64, service.NomorSuratActor) ([]*entity.AuditInternal, error) {
	return []*entity.AuditInternal{}, nil
}
func (f *fakeNomorSuratService) Export(context.Context, string, int, bool) (*excelize.File, string, error) {
	fi := excelize.NewFile()
	return fi, "Nota_Dinas_2026.xlsx", nil
}

type fakeJenisSuratService struct{}

func (f *fakeJenisSuratService) List(context.Context) (*dto.JenisSuratListResponse, error) {
	return &dto.JenisSuratListResponse{Data: []dto.JenisSuratResponse{}}, nil
}
func (f *fakeJenisSuratService) Update(context.Context, string, *dto.UpdateJenisSuratRequest, int) (*dto.JenisSuratResponse, error) {
	return &dto.JenisSuratResponse{Kode: "nota_dinas"}, nil
}

var _ service.NomorSuratService = (*fakeNomorSuratService)(nil)
var _ service.JenisSuratService = (*fakeJenisSuratService)(nil)

func newNomorSuratRoleRouter() *chi.Mux {
	h := handler.NewNomorSuratHandler(&fakeNomorSuratService{}, validator.New())
	j := handler.NewJenisSuratHandler(&fakeJenisSuratService{}, validator.New())
	r := chi.NewRouter()
	r.Group(func(r chi.Router) {
		r.Use(handler.RequireRole("admin", "operator", "pimpinan"))
		j.MountReadRoutes(r)
		h.MountReadRoutes(r)
		r.Group(func(r chi.Router) {
			r.Use(handler.RequireRole("admin", "operator"))
			j.MountMutationRoutes(r)
			h.MountMutationRoutes(r)
		})
	})
	return r
}

func TestNomorSuratHandler_RBAC(t *testing.T) {
	router := newNomorSuratRoleRouter()
	createBody := `{"tanggal_surat":"2026-01-15","perihal":"Uji RBAC"}`

	cases := []struct {
		name       string
		role       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{"admin list", "admin", http.MethodGet, "/nomor-surat/nota_dinas", "", http.StatusOK},
		{"operator create", "operator", http.MethodPost, "/nomor-surat/nota_dinas", createBody, http.StatusCreated},
		{"pimpinan list", "pimpinan", http.MethodGet, "/nomor-surat/nota_dinas", "", http.StatusOK},
		{"pimpinan export", "pimpinan", http.MethodGet, "/nomor-surat/nota_dinas/export/excel?tahun=2026", "", http.StatusOK},
		{"pimpinan jenis list", "pimpinan", http.MethodGet, "/jenis-surat", "", http.StatusOK},
		{"pimpinan create ditolak", "pimpinan", http.MethodPost, "/nomor-surat/nota_dinas", createBody, http.StatusForbidden},
		{"pimpinan update jenis ditolak", "pimpinan", http.MethodPut, "/jenis-surat/nota_dinas", `{"nama_label":"Nota Dinas","mode_penomoran":"auto","nomor_awal":1,"format_template":"{klasifikasi}/{urut}/{instansi}/{tahun}"}`, http.StatusForbidden},
		{"pegawai list ditolak", "pegawai", http.MethodGet, "/nomor-surat/nota_dinas", "", http.StatusForbidden},
		{"pegawai export ditolak", "pegawai", http.MethodGet, "/nomor-surat/nota_dinas/export/excel?tahun=2026", "", http.StatusForbidden},
		{"pegawai jenis list ditolak", "pegawai", http.MethodGet, "/jenis-surat", "", http.StatusForbidden},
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

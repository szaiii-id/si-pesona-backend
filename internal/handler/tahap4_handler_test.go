package handler_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/handler"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

type fakeRincianBiayaService struct {
	dprErr error
}

func (f *fakeRincianBiayaService) Get(context.Context, int64, service.SppdActor) (*dto.RincianBiayaResponse, error) {
	return &dto.RincianBiayaResponse{ID: 1, Status: "draft"}, nil
}
func (f *fakeRincianBiayaService) Save(context.Context, int64, *dto.RincianBiayaRequest, service.SppdActor) (*dto.RincianBiayaResponse, error) {
	return &dto.RincianBiayaResponse{ID: 1, Status: "draft"}, nil
}
func (f *fakeRincianBiayaService) Ajukan(context.Context, int64, service.SppdActor) (*dto.RincianBiayaResponse, error) {
	return &dto.RincianBiayaResponse{ID: 1, Status: "diajukan"}, nil
}
func (f *fakeRincianBiayaService) Setujui(context.Context, int64, service.SppdActor) (*dto.RincianBiayaResponse, error) {
	return &dto.RincianBiayaResponse{ID: 1, Status: "disetujui"}, nil
}
func (f *fakeRincianBiayaService) Revisi(context.Context, int64, *dto.RevisiRincianRequest, service.SppdActor) (*dto.RincianBiayaResponse, error) {
	return &dto.RincianBiayaResponse{ID: 1, Status: "draft"}, nil
}
func (f *fakeRincianBiayaService) Dokumen(context.Context, int64, string, service.SppdActor) (*bytes.Buffer, string, error) {
	return bytes.NewBufferString("doc"), "rincian_biaya.docx", nil
}
func (f *fakeRincianBiayaService) DokumenDPR(context.Context, int64, string, service.SppdActor) (*bytes.Buffer, string, error) {
	if f.dprErr != nil {
		return nil, "", f.dprErr
	}
	return bytes.NewBufferString("dpr"), "dpr_1.docx", nil
}

var _ service.RincianBiayaService = (*fakeRincianBiayaService)(nil)

type fakeBuktiPerjalananService struct{}

func (f *fakeBuktiPerjalananService) ListBySppd(context.Context, int64, service.SppdActor) ([]dto.BuktiPerjalananResponse, error) {
	return []dto.BuktiPerjalananResponse{}, nil
}
func (f *fakeBuktiPerjalananService) Upload(context.Context, service.BuktiUploadInput, []int64, *int64, service.SppdActor) (*dto.BuktiPerjalananResponse, error) {
	return &dto.BuktiPerjalananResponse{ID: 1}, nil
}
func (f *fakeBuktiPerjalananService) GetFile(context.Context, int64, service.SppdActor) (*entity.BuktiPerjalanan, []byte, error) {
	return &entity.BuktiPerjalanan{ID: 1, NamaAsli: "bukti.pdf", MimeType: "application/pdf"}, []byte("pdf"), nil
}
func (f *fakeBuktiPerjalananService) Tautkan(context.Context, int64, *dto.TautkanBuktiRequest, service.SppdActor) (*dto.BuktiPerjalananResponse, error) {
	return &dto.BuktiPerjalananResponse{ID: 1}, nil
}
func (f *fakeBuktiPerjalananService) Delete(context.Context, int64, service.SppdActor) error {
	return nil
}

var _ service.BuktiPerjalananService = (*fakeBuktiPerjalananService)(nil)

type fakeKwitansiService struct{}

func (f *fakeKwitansiService) List(context.Context, repository.KwitansiFilter, int, int, service.SppdActor) (*dto.KwitansiListResponse, error) {
	return &dto.KwitansiListResponse{Data: []dto.KwitansiResponse{}, Pagination: dto.Pagination{Page: 1, Limit: 10}}, nil
}
func (f *fakeKwitansiService) GetByID(context.Context, int64, service.SppdActor) (*dto.KwitansiResponse, error) {
	return &dto.KwitansiResponse{ID: 1, Status: "draft"}, nil
}
func (f *fakeKwitansiService) Create(context.Context, *dto.KwitansiRequest, service.SppdActor) (*dto.KwitansiResponse, error) {
	return &dto.KwitansiResponse{ID: 1, Status: "draft"}, nil
}
func (f *fakeKwitansiService) Update(context.Context, int64, *dto.KwitansiRequest, service.SppdActor) (*dto.KwitansiResponse, error) {
	return &dto.KwitansiResponse{ID: 1, Status: "draft"}, nil
}
func (f *fakeKwitansiService) SetRincian(context.Context, int64, *dto.SetKwitansiRincianRequest, service.SppdActor) (*dto.KwitansiResponse, error) {
	return &dto.KwitansiResponse{ID: 1, Status: "draft"}, nil
}
func (f *fakeKwitansiService) VerifikasiPPK(context.Context, int64, service.SppdActor) (*dto.KwitansiResponse, error) {
	return &dto.KwitansiResponse{ID: 1, Status: "verifikasi_ppk"}, nil
}
func (f *fakeKwitansiService) SetujuiPA(context.Context, int64, service.SppdActor) (*dto.KwitansiResponse, error) {
	return &dto.KwitansiResponse{ID: 1, Status: "disetujui_pa"}, nil
}
func (f *fakeKwitansiService) Lunaskan(context.Context, int64, *dto.LunaskanKwitansiRequest, service.SppdActor) (*dto.KwitansiResponse, error) {
	return &dto.KwitansiResponse{ID: 1, Status: "lunas"}, nil
}
func (f *fakeKwitansiService) Batal(context.Context, int64, *dto.BatalKwitansiRequest, service.SppdActor) (*dto.KwitansiResponse, error) {
	return &dto.KwitansiResponse{ID: 1, Status: "batal"}, nil
}
func (f *fakeKwitansiService) Dokumen(context.Context, int64, string, service.SppdActor) (*bytes.Buffer, string, error) {
	return bytes.NewBufferString("doc"), "kwitansi.docx", nil
}

var _ service.KwitansiService = (*fakeKwitansiService)(nil)

type fakeLaporanPDService struct{}

func (f *fakeLaporanPDService) Get(context.Context, int64, service.SppdActor) (*dto.LaporanPDResponse, error) {
	return &dto.LaporanPDResponse{ID: 1, SuratTugasID: 1}, nil
}
func (f *fakeLaporanPDService) Save(context.Context, int64, *dto.LaporanPDRequest, service.SppdActor) (*dto.LaporanPDResponse, error) {
	return &dto.LaporanPDResponse{ID: 1, SuratTugasID: 1}, nil
}
func (f *fakeLaporanPDService) UploadFoto(context.Context, int64, service.LaporanFotoUploadInput, service.SppdActor) (*dto.LaporanPDResponse, error) {
	return &dto.LaporanPDResponse{ID: 1, SuratTugasID: 1}, nil
}
func (f *fakeLaporanPDService) DeleteFoto(context.Context, int64, int64, service.SppdActor) (*dto.LaporanPDResponse, error) {
	return &dto.LaporanPDResponse{ID: 1, SuratTugasID: 1}, nil
}
func (f *fakeLaporanPDService) Dokumen(context.Context, int64, string, service.SppdActor) (*bytes.Buffer, string, error) {
	return bytes.NewBufferString("doc"), "laporan_pd.docx", nil
}
func (f *fakeLaporanPDService) GetFotoFile(context.Context, int64, int64, service.SppdActor) (*entity.LaporanPDFoto, []byte, error) {
	return &entity.LaporanPDFoto{ID: 1, MimeType: "image/png"}, []byte("png"), nil
}

var _ service.LaporanPDService = (*fakeLaporanPDService)(nil)

func newTahap4RoleRouter() *chi.Mux {
	v := validator.New()
	rincianHandler := handler.NewRincianBiayaHandler(&fakeRincianBiayaService{}, v)
	buktiHandler := handler.NewBuktiPerjalananHandler(&fakeBuktiPerjalananService{}, v)
	kwitansiHandler := handler.NewKwitansiHandler(&fakeKwitansiService{}, v)
	laporanHandler := handler.NewLaporanPDHandler(&fakeLaporanPDService{}, v)
	r := chi.NewRouter()
	r.Group(func(r chi.Router) {
		r.Use(handler.RequireRole("admin", "operator", "pimpinan"))
		rincianHandler.MountReadRoutes(r)
		buktiHandler.MountReadRoutes(r)
		kwitansiHandler.MountReadRoutes(r)
		laporanHandler.MountReadRoutes(r)
		r.Group(func(r chi.Router) {
			r.Use(handler.RequireRole("admin", "operator"))
			rincianHandler.MountMutationRoutes(r)
			buktiHandler.MountMutationRoutes(r)
			kwitansiHandler.MountMutationRoutes(r)
			laporanHandler.MountMutationRoutes(r)
		})
	})
	return r
}

func TestTahap4Handler_RBAC(t *testing.T) {
	router := newTahap4RoleRouter()
	rincianBody := `{"tanggal_lampiran":"2026-01-20","items":[]}`
	kwitansiBody := `{"tahun_anggaran":2026,"jumlah_uang":100000}`
	laporanBody := `{"dasar_items":["Dasar 1"]}`
	revisiBody := `{"catatan_revisi":"Perbaiki"}`
	lunasBody := `{"no_bku":"BKU-1","tanggal_bku":"2026-01-20"}`
	batalBody := `{"alasan_batal":"Salah input"}`
	tautkanBody := `{"sppd_ids":[1]}`

	cases := []struct {
		name       string
		role       string
		method     string
		path       string
		body       string
		contentTyp string
		wantStatus int
	}{
		{"pimpinan get rincian", "pimpinan", http.MethodGet, "/sppd/1/rincian-biaya", "", "", http.StatusOK},
		{"pimpinan dokumen rincian", "pimpinan", http.MethodGet, "/sppd/1/rincian-biaya/dokumen?format=pdf", "", "", http.StatusOK},
		{"pimpinan dokumen dpr", "pimpinan", http.MethodGet, "/sppd/1/rincian-biaya/dpr?format=pdf", "", "", http.StatusOK},
		{"admin dokumen dpr", "admin", http.MethodGet, "/sppd/1/rincian-biaya/dpr?format=docx", "", "", http.StatusOK},
		{"pegawai dokumen dpr ditolak", "pegawai", http.MethodGet, "/sppd/1/rincian-biaya/dpr?format=pdf", "", "", http.StatusForbidden},
		{"pimpinan list bukti", "pimpinan", http.MethodGet, "/sppd/1/bukti", "", "", http.StatusOK},
		{"pimpinan unduh bukti", "pimpinan", http.MethodGet, "/bukti-perjalanan/1", "", "", http.StatusOK},
		{"pimpinan list kwitansi", "pimpinan", http.MethodGet, "/kwitansi", "", "", http.StatusOK},
		{"pimpinan detail kwitansi", "pimpinan", http.MethodGet, "/kwitansi/1", "", "", http.StatusOK},
		{"pimpinan dokumen kwitansi", "pimpinan", http.MethodGet, "/kwitansi/1/dokumen?format=docx", "", "", http.StatusOK},
		{"pimpinan get laporan", "pimpinan", http.MethodGet, "/surat-tugas/1/laporan", "", "", http.StatusOK},
		{"pimpinan foto laporan", "pimpinan", http.MethodGet, "/surat-tugas/1/laporan/foto/1", "", "", http.StatusOK},
		{"pimpinan dokumen laporan", "pimpinan", http.MethodGet, "/surat-tugas/1/laporan/dokumen?format=pdf", "", "", http.StatusOK},
		{"admin simpan rincian", "admin", http.MethodPut, "/sppd/1/rincian-biaya", rincianBody, "application/json", http.StatusOK},
		{"operator ajukan rincian", "operator", http.MethodPost, "/sppd/1/rincian-biaya/ajukan", "", "", http.StatusOK},
		{"admin setujui rincian", "admin", http.MethodPost, "/sppd/1/rincian-biaya/setujui", "", "", http.StatusOK},
		{"operator revisi rincian", "operator", http.MethodPost, "/sppd/1/rincian-biaya/revisi", revisiBody, "application/json", http.StatusOK},
		{"admin tautkan bukti", "admin", http.MethodPost, "/bukti-perjalanan/1/tautkan", tautkanBody, "application/json", http.StatusOK},
		{"operator hapus bukti", "operator", http.MethodDelete, "/bukti-perjalanan/1", "", "", http.StatusOK},
		{"admin buat kwitansi", "admin", http.MethodPost, "/kwitansi", kwitansiBody, "application/json", http.StatusCreated},
		{"operator ubah kwitansi", "operator", http.MethodPut, "/kwitansi/1", kwitansiBody, "application/json", http.StatusOK},
		{"admin verifikasi ppk", "admin", http.MethodPost, "/kwitansi/1/verifikasi-ppk", "", "", http.StatusOK},
		{"operator setujui pa", "operator", http.MethodPost, "/kwitansi/1/setujui-pa", "", "", http.StatusOK},
		{"admin lunaskan", "admin", http.MethodPost, "/kwitansi/1/lunaskan", lunasBody, "application/json", http.StatusOK},
		{"operator batal", "operator", http.MethodPost, "/kwitansi/1/batal", batalBody, "application/json", http.StatusOK},
		{"admin simpan laporan", "admin", http.MethodPut, "/surat-tugas/1/laporan", laporanBody, "application/json", http.StatusOK},
		{"operator hapus foto", "operator", http.MethodDelete, "/surat-tugas/1/laporan/foto/1", "", "", http.StatusOK},
		{"pimpinan simpan rincian ditolak", "pimpinan", http.MethodPut, "/sppd/1/rincian-biaya", rincianBody, "application/json", http.StatusForbidden},
		{"pimpinan ajukan rincian ditolak", "pimpinan", http.MethodPost, "/sppd/1/rincian-biaya/ajukan", "", "", http.StatusForbidden},
		{"pimpinan upload bukti ditolak", "pimpinan", http.MethodPost, "/bukti-perjalanan", "", "multipart/form-data", http.StatusForbidden},
		{"pimpinan hapus bukti ditolak", "pimpinan", http.MethodDelete, "/bukti-perjalanan/1", "", "", http.StatusForbidden},
		{"pimpinan buat kwitansi ditolak", "pimpinan", http.MethodPost, "/kwitansi", kwitansiBody, "application/json", http.StatusForbidden},
		{"pimpinan lunaskan ditolak", "pimpinan", http.MethodPost, "/kwitansi/1/lunaskan", lunasBody, "application/json", http.StatusForbidden},
		{"pimpinan simpan laporan ditolak", "pimpinan", http.MethodPut, "/surat-tugas/1/laporan", laporanBody, "application/json", http.StatusForbidden},
		{"pimpinan hapus foto ditolak", "pimpinan", http.MethodDelete, "/surat-tugas/1/laporan/foto/1", "", "", http.StatusForbidden},
		{"pegawai get rincian ditolak", "pegawai", http.MethodGet, "/sppd/1/rincian-biaya", "", "", http.StatusForbidden},
		{"pegawai list bukti ditolak", "pegawai", http.MethodGet, "/sppd/1/bukti", "", "", http.StatusForbidden},
		{"pegawai list kwitansi ditolak", "pegawai", http.MethodGet, "/kwitansi", "", "", http.StatusForbidden},
		{"pegawai buat kwitansi ditolak", "pegawai", http.MethodPost, "/kwitansi", kwitansiBody, "application/json", http.StatusForbidden},
		{"pegawai get laporan ditolak", "pegawai", http.MethodGet, "/surat-tugas/1/laporan", "", "", http.StatusForbidden},
		{"pegawai simpan laporan ditolak", "pegawai", http.MethodPut, "/surat-tugas/1/laporan", laporanBody, "application/json", http.StatusForbidden},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, bytes.NewReader([]byte(tc.body)))
			if tc.contentTyp != "" {
				req.Header.Set("Content-Type", tc.contentTyp)
			}
			req = withSuratTugasAuth(req, 1, 11, tc.role)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			require.Equal(t, tc.wantStatus, rec.Code, "body: %s", rec.Body.String())
			if tc.wantStatus == http.StatusForbidden {
				require.Contains(t, rec.Header().Get("Content-Type"), "application/json")
			}
		})
	}
}

func TestTahap4Handler_DPRFormatDanTanpaItemRiil(t *testing.T) {
	router := newTahap4RoleRouter()
	req := httptest.NewRequest(http.MethodGet, "/sppd/1/rincian-biaya/dpr?format=xlsx", nil)
	req = withSuratTugasAuth(req, 1, 11, "admin")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code)

	h := handler.NewRincianBiayaHandler(&fakeRincianBiayaService{dprErr: apperror.NewBadRequest("tidak ada item pengeluaran riil pada rincian biaya ini")}, validator.New())
	r := chi.NewRouter()
	h.MountReadRoutes(r)
	req = httptest.NewRequest(http.MethodGet, "/sppd/1/rincian-biaya/dpr?format=pdf", nil)
	req = withSuratTugasAuth(req, 1, 11, "pimpinan")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Contains(t, rec.Body.String(), "tidak ada item pengeluaran riil")
}

func TestTahap4Handler_JSONOverflowDitolak400(t *testing.T) {
	router := newTahap4RoleRouter()
	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"jumlah_uang overflow", http.MethodPost, "/kwitansi", `{"tahun_anggaran":2026,"jumlah_uang":9223372036854775808}`},
		{"ppn overflow", http.MethodPost, "/kwitansi", `{"tahun_anggaran":2026,"jumlah_uang":1000,"ppn":9223372036854775808}`},
		{"tarif_satuan overflow", http.MethodPut, "/sppd/1/rincian-biaya", `{"tanggal_lampiran":"2026-01-20","items":[{"uraian_biaya":"Tiket","qty":1,"tarif_satuan":9223372036854775808}]}`},
		{"nilai_bukti_riil overflow", http.MethodPut, "/sppd/1/rincian-biaya", `{"tanggal_lampiran":"2026-01-20","items":[{"uraian_biaya":"Tiket","qty":1,"tarif_satuan":1000,"nilai_bukti_riil":9223372036854775808}]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, bytes.NewReader([]byte(tc.body)))
			req.Header.Set("Content-Type", "application/json")
			req = withSuratTugasAuth(req, 1, 11, "admin")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			require.Equal(t, http.StatusBadRequest, rec.Code, "body: %s", rec.Body.String())
			require.Contains(t, rec.Body.String(), "format input tidak valid")
		})
	}
}

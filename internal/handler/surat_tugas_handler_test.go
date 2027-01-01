package handler_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/handler"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

type fakeSuratTugasService struct {
	lastReq      *dto.SuratTugasRequest
	lastActor    service.SuratTugasActor
	lastFilter   repository.SuratTugasFilter
	lastPage     int
	lastLimit    int
	lastID       int64
	lastFormat   string
	lastTanggal  time.Time
	lastTahun    int
	createErr    error
	exportErr    error
	nextRes      *dto.NextNomorSuratTugasResponse
	cetakBuf     *bytes.Buffer
	cetakName    string
	exportFile   *excelize.File
	exportName   string
	createCalled bool
	updateCalled bool
	deleteCalled bool
	cetakCalled  bool
	exportCalled bool
}

func (f *fakeSuratTugasService) List(_ context.Context, filter repository.SuratTugasFilter, page, limit int, actor service.SuratTugasActor) (*dto.SuratTugasListResponse, error) {
	f.lastFilter = filter
	f.lastPage = page
	f.lastLimit = limit
	f.lastActor = actor
	return &dto.SuratTugasListResponse{Data: []dto.SuratTugasResponse{}, Pagination: dto.Pagination{Page: page, Limit: limit}}, nil
}

func (f *fakeSuratTugasService) GetByID(_ context.Context, id int64, actor service.SuratTugasActor) (*dto.SuratTugasResponse, error) {
	f.lastID = id
	f.lastActor = actor
	return &dto.SuratTugasResponse{ID: id, Perihal: "Detail"}, nil
}

func (f *fakeSuratTugasService) Create(_ context.Context, req *dto.SuratTugasRequest, actor service.SuratTugasActor) (*dto.SuratTugasResponse, error) {
	f.lastReq = req
	f.lastActor = actor
	f.createCalled = true
	if f.createErr != nil {
		return nil, f.createErr
	}
	return &dto.SuratTugasResponse{ID: 1, Perihal: req.Perihal}, nil
}

func (f *fakeSuratTugasService) Update(_ context.Context, id int64, req *dto.SuratTugasRequest, actor service.SuratTugasActor) (*dto.SuratTugasResponse, error) {
	f.lastID = id
	f.lastReq = req
	f.lastActor = actor
	f.updateCalled = true
	return &dto.SuratTugasResponse{ID: id, Perihal: req.Perihal}, nil
}

func (f *fakeSuratTugasService) Delete(_ context.Context, id int64, actor service.SuratTugasActor) error {
	f.lastID = id
	f.lastActor = actor
	f.deleteCalled = true
	return nil
}

func (f *fakeSuratTugasService) Submit(_ context.Context, id int64, req *dto.SubmitDokumenRequest, actor service.SuratTugasActor) (*dto.SuratTugasResponse, error) {
	return &dto.SuratTugasResponse{ID: id, Status: "draft"}, nil
}
func (f *fakeSuratTugasService) ReturnToDraft(_ context.Context, id int64, req *dto.ReturnDokumenRequest, actor service.SuratTugasActor) (*dto.SuratTugasResponse, error) {
	return &dto.SuratTugasResponse{ID: id, Status: "draft"}, nil
}
func (f *fakeSuratTugasService) Publish(_ context.Context, id int64, req *dto.PublishNomorSuratRequest, actor service.SuratTugasActor) (*dto.SuratTugasResponse, error) {
	return &dto.SuratTugasResponse{ID: id, Status: "terbit"}, nil
}
func (f *fakeSuratTugasService) Cancel(_ context.Context, id int64, req *dto.BatalDokumenRequest, actor service.SuratTugasActor) (*dto.SuratTugasResponse, error) {
	return &dto.SuratTugasResponse{ID: id, Status: "batal"}, nil
}

func (f *fakeSuratTugasService) NextNomor(_ context.Context, tanggal time.Time, tahun int) (*dto.NextNomorSuratTugasResponse, error) {
	f.lastTanggal = tanggal
	f.lastTahun = tahun
	if f.nextRes != nil {
		return f.nextRes, nil
	}
	return &dto.NextNomorSuratTugasResponse{Tahun: tanggal.Year(), NomorUrut: 1100, NomorSurat: "800/1100/DIS/2026"}, nil
}

func (f *fakeSuratTugasService) Defaults(_ context.Context, pegawaiID int) (*dto.SuratTugasDefaultsResponse, error) {
	return &dto.SuratTugasDefaultsResponse{
		DitetapkanDi: "Contoh", PenandatanganLabel: "KEPALA DINAS",
		ParafHierarki: []string{"Kepala Bidang", "Kepala Seksi"},
	}, nil
}

func (f *fakeSuratTugasService) Cetak(_ context.Context, id int64, format string, actor service.SuratTugasActor) (*bytes.Buffer, string, error) {
	f.lastID = id
	f.lastFormat = format
	f.lastActor = actor
	f.cetakCalled = true
	if f.cetakBuf != nil {
		return f.cetakBuf, f.cetakName, nil
	}
	return bytes.NewBufferString("DOC"), "surat_perintah_tugas.pdf", nil
}

func (f *fakeSuratTugasService) Export(_ context.Context, filter repository.SuratTugasFilter, actor service.SuratTugasActor) (*excelize.File, string, error) {
	f.lastFilter = filter
	f.lastActor = actor
	f.exportCalled = true
	if f.exportErr != nil {
		return nil, "", f.exportErr
	}
	if f.exportFile != nil {
		return f.exportFile, f.exportName, nil
	}
	f.exportName = "SPT_2026.xlsx"
	return excelize.NewFile(), f.exportName, nil
}

func newSuratTugasTestRouter(svc service.SuratTugasService) *chi.Mux {
	h := handler.NewSuratTugasHandler(svc, validator.New())
	r := chi.NewRouter()
	h.RegisterRoutes(r)
	return r
}

func withSuratTugasAuth(r *http.Request, userID, pegawaiID int, role string) *http.Request {
	ctx := context.WithValue(r.Context(), handler.ContextKeyUserID, userID)
	ctx = context.WithValue(ctx, handler.ContextKeyPegawaiID, pegawaiID)
	ctx = context.WithValue(ctx, handler.ContextKeyRole, role)
	return r.WithContext(ctx)
}

func TestSuratTugasHandler_NextNomorSebelumIDDanRBAC(t *testing.T) {
	svc := &fakeSuratTugasService{}
	router := newSuratTugasTestRouter(svc)

	req := httptest.NewRequest(http.MethodGet, "/surat-tugas/next-nomor?tanggal=2026-10-02&tahun=2027", nil)
	req = withSuratTugasAuth(req, 1, 10, "admin")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, 2026, svc.lastTanggal.Year())
	require.Equal(t, 2027, svc.lastTahun)
	require.Contains(t, rec.Body.String(), `"nomor_urut":1100`)
	require.Zero(t, svc.lastID, "route /next-nomor tidak boleh dianggap /{id}")

	// Pegawai tidak boleh mengakses next-nomor.
	svc.lastTanggal = time.Time{}
	req = httptest.NewRequest(http.MethodGet, "/surat-tugas/next-nomor?tanggal=2026-10-02", nil)
	req = withSuratTugasAuth(req, 2, 11, "pegawai")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusForbidden, rec.Code)
	require.True(t, svc.lastTanggal.IsZero())

	// Tanggal wajib.
	req = httptest.NewRequest(http.MethodGet, "/surat-tugas/next-nomor", nil)
	req = withSuratTugasAuth(req, 1, 10, "admin")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code)

	// Detail /{id} tetap jalan.
	req = httptest.NewRequest(http.MethodGet, "/surat-tugas/42", nil)
	req = withSuratTugasAuth(req, 2, 11, "pegawai")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, int64(42), svc.lastID)
	require.Equal(t, "pegawai", svc.lastActor.Role)
	require.Equal(t, 11, svc.lastActor.PegawaiID)
}

func TestSuratTugasHandler_MutasiHanyaAdminOperator(t *testing.T) {
	svc := &fakeSuratTugasService{}
	router := newSuratTugasTestRouter(svc)
	payload := `{"tanggal_surat":"2026-10-02","perihal":"Rapat","untuk":"Tugas","tujuan_daerah":"Surabaya","tempat_tujuan":"Aula","tanggal_mulai":"2026-10-08","tanggal_selesai":"2026-10-10","peserta":[{"pegawai_id":11}]}`

	// Pegawai boleh membuat draft (otorisasi detail ada di service).
	req := httptest.NewRequest(http.MethodPost, "/surat-tugas", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	req = withSuratTugasAuth(req, 2, 11, "pegawai")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusCreated, rec.Code)
	require.True(t, svc.createCalled)

	req = httptest.NewRequest(http.MethodPut, "/surat-tugas/1", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	req = withSuratTugasAuth(req, 2, 11, "pegawai")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	req = httptest.NewRequest(http.MethodDelete, "/surat-tugas/1", nil)
	req = withSuratTugasAuth(req, 2, 11, "pegawai")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.True(t, svc.deleteCalled)

	// Admin boleh create/update/delete.
	req = httptest.NewRequest(http.MethodPost, "/surat-tugas", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	req = withSuratTugasAuth(req, 1, 10, "admin")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusCreated, rec.Code)
	require.True(t, svc.createCalled)
	require.Equal(t, "Rapat", svc.lastReq.Perihal)
	require.Equal(t, "admin", svc.lastActor.Role)

	req = httptest.NewRequest(http.MethodPut, "/surat-tugas/7", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	req = withSuratTugasAuth(req, 3, 12, "operator")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.True(t, svc.updateCalled)
	require.Equal(t, int64(7), svc.lastID)
	require.Equal(t, "operator", svc.lastActor.Role)

	req = httptest.NewRequest(http.MethodDelete, "/surat-tugas/7", nil)
	req = withSuratTugasAuth(req, 3, 12, "operator")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.True(t, svc.deleteCalled)

	// Body tidak dikenal ditolak.
	bad := `{"tanggal_surat":"2026-10-02","perihal":"Rapat","untuk":"Tugas","tujuan_daerah":"Surabaya","tempat_tujuan":"Aula","tanggal_mulai":"2026-10-08","tanggal_selesai":"2026-10-10","peserta":[{"pegawai_id":11}],"foo":"bar"}`
	req = httptest.NewRequest(http.MethodPost, "/surat-tugas", bytes.NewBufferString(bad))
	req.Header.Set("Content-Type", "application/json")
	req = withSuratTugasAuth(req, 1, 10, "admin")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestSuratTugasHandler_ListExportCetak(t *testing.T) {
	svc := &fakeSuratTugasService{}
	router := newSuratTugasTestRouter(svc)

	req := httptest.NewRequest(http.MethodGet, "/surat-tugas?tahun=2026&q=rapat&page=2&limit=200", nil)
	req = withSuratTugasAuth(req, 2, 11, "pegawai")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, 2, svc.lastPage)
	require.Equal(t, 100, svc.lastLimit)
	require.Equal(t, 2026, *svc.lastFilter.Tahun)
	require.Equal(t, "rapat", svc.lastFilter.Search)
	require.Equal(t, "pegawai", svc.lastActor.Role)

	// Export memakai filter yang sama dan mengembalikan xlsx.
	req = httptest.NewRequest(http.MethodGet, "/surat-tugas/export?tahun=2026&q=rapat", nil)
	req = withSuratTugasAuth(req, 2, 11, "pegawai")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.True(t, svc.exportCalled)
	require.Equal(t, 2026, *svc.lastFilter.Tahun)
	require.Equal(t, "rapat", svc.lastFilter.Search)
	require.Contains(t, rec.Header().Get("Content-Type"), "spreadsheetml")
	require.Contains(t, rec.Header().Get("Content-Disposition"), "SPT_2026.xlsx")

	// Export error diteruskan dengan status yang tepat.
	svc.exportErr = apperror.ErrForbidden
	req = httptest.NewRequest(http.MethodGet, "/surat-tugas/export", nil)
	req = withSuratTugasAuth(req, 2, 11, "pegawai")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusForbidden, rec.Code)

	// Cetak default docx, dan format pdf.
	svc.cetakBuf = bytes.NewBufferString("DOCX")
	svc.cetakName = "surat_perintah_tugas_1.docx"
	req = httptest.NewRequest(http.MethodGet, "/surat-tugas/55/cetak", nil)
	req = withSuratTugasAuth(req, 2, 11, "pegawai")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.True(t, svc.cetakCalled)
	require.Equal(t, int64(55), svc.lastID)
	require.Equal(t, "docx", svc.lastFormat)
	require.Contains(t, rec.Header().Get("Content-Type"), "wordprocessingml")
	require.Contains(t, rec.Header().Get("Content-Disposition"), "surat_perintah_tugas_1.docx")
	require.Equal(t, "DOCX", rec.Body.String())

	svc.cetakBuf = bytes.NewBufferString("%PDF")
	svc.cetakName = "surat_perintah_tugas_1.pdf"
	req = httptest.NewRequest(http.MethodGet, "/surat-tugas/55/cetak?format=pdf", nil)
	req = withSuratTugasAuth(req, 1, 10, "admin")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "pdf", svc.lastFormat)
	require.Equal(t, "application/pdf", rec.Header().Get("Content-Type"))

	req = httptest.NewRequest(http.MethodGet, "/surat-tugas/55/cetak?format=html", nil)
	req = withSuratTugasAuth(req, 1, 10, "admin")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

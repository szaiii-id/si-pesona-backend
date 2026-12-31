package handler_test

import (
	"bytes"
	"context"
	"mime/multipart"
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
)

type fakeInformasiService struct {
	createdReq *dto.CreateInformasiRequest
	files      []dto.InformasiLampiranInput
	download   *entity.LampiranInformasi
	fileData   []byte
	listFilter repository.InformasiFilter
	listPage   int
	listLimit  int
}

func (f *fakeInformasiService) List(_ context.Context, filter repository.InformasiFilter, page, limit int) (*dto.InformasiListResponse, error) {
	f.listFilter = filter
	f.listPage = page
	f.listLimit = limit
	return &dto.InformasiListResponse{Data: []dto.InformasiResponse{}, Pagination: dto.Pagination{Page: page, Limit: limit}}, nil
}
func (f *fakeInformasiService) GetByID(_ context.Context, id int64) (*dto.InformasiResponse, error) {
	return &dto.InformasiResponse{ID: id, Judul: "Detail"}, nil
}
func (f *fakeInformasiService) Create(_ context.Context, req *dto.CreateInformasiRequest, _ int) (*dto.InformasiResponse, error) {
	f.createdReq = req
	return &dto.InformasiResponse{ID: 1, Kategori: req.Kategori, Judul: req.Judul, Lampiran: []dto.LampiranInformasiResponse{}}, nil
}
func (f *fakeInformasiService) Update(_ context.Context, id int64, req *dto.UpdateInformasiRequest, _ int) (*dto.InformasiResponse, error) {
	return &dto.InformasiResponse{ID: id, Kategori: req.Kategori, Judul: req.Judul, Lampiran: []dto.LampiranInformasiResponse{}}, nil
}
func (f *fakeInformasiService) Delete(_ context.Context, _ int64, _ int) error { return nil }
func (f *fakeInformasiService) UploadLampiran(_ context.Context, _ int64, files []dto.InformasiLampiranInput, _ int) ([]dto.LampiranInformasiResponse, error) {
	f.files = files
	return []dto.LampiranInformasiResponse{{ID: 1, InformasiID: 1, NamaAsli: files[0].NamaAsli, MimeType: "application/pdf", Ukuran: int64(len(files[0].Data))}}, nil
}
func (f *fakeInformasiService) DownloadLampiran(_ context.Context, _ int64, _ int64) (*entity.LampiranInformasi, []byte, error) {
	return f.download, f.fileData, nil
}
func (f *fakeInformasiService) DeleteLampiran(_ context.Context, _, _ int64) error { return nil }

var _ service.InformasiService = (*fakeInformasiService)(nil)

func newInformasiRouter(svc service.InformasiService) *chi.Mux {
	h := handler.NewInformasiHandler(svc, validator.New())
	r := chi.NewRouter()
	h.RegisterReadRoutes(r)
	h.RegisterMutationRoutes(r)
	return r
}

func TestInformasiHandler_ListAndCreate(t *testing.T) {
	svc := &fakeInformasiService{}
	r := newInformasiRouter(svc)

	req := httptest.NewRequest(http.MethodGet, "/informasi?kategori=perpustakaan&search=panduan&page=2&limit=100", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "perpustakaan", svc.listFilter.Kategori)
	require.Equal(t, "panduan", svc.listFilter.Search)
	require.Equal(t, 2, svc.listPage)
	require.Equal(t, 50, svc.listLimit)

	body := `{"kategori":"pengumuman","judul":"Rapat Koordinasi","deskripsi":"Isi","catatan":"Catatan"}`
	req = httptest.NewRequest(http.MethodPost, "/informasi", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusCreated, rec.Code)
	require.NotNil(t, svc.createdReq)
	require.Equal(t, "pengumuman", svc.createdReq.Kategori)

	// Validasi kategori ditolak.
	bad := `{"kategori":"lain","judul":"Rapat Koordinasi"}`
	req = httptest.NewRequest(http.MethodPost, "/informasi", bytes.NewBufferString(bad))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestInformasiHandler_UploadAndDownloadDisposition(t *testing.T) {
	svc := &fakeInformasiService{
		download: &entity.LampiranInformasi{ID: 3, NamaAsli: "panduan.pdf", MimeType: "application/pdf", Ukuran: 10},
		fileData: []byte("%PDF-1.4\n"),
	}
	r := newInformasiRouter(svc)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("files", "panduan.pdf")
	require.NoError(t, err)
	_, _ = part.Write([]byte("%PDF-1.4\n"))
	require.NoError(t, writer.Close())

	req := httptest.NewRequest(http.MethodPost, "/informasi/1/lampiran", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusCreated, rec.Code)
	require.Len(t, svc.files, 1)
	require.Equal(t, "panduan.pdf", svc.files[0].NamaAsli)

	req = httptest.NewRequest(http.MethodGet, "/informasi/1/lampiran/3", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Header().Get("Content-Disposition"), "attachment")
	require.Equal(t, "application/pdf", rec.Header().Get("Content-Type"))

	req = httptest.NewRequest(http.MethodGet, "/informasi/1/lampiran/3?preview=1", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Header().Get("Content-Disposition"), "inline")
	require.Equal(t, "application/pdf", rec.Header().Get("Content-Type"))

}

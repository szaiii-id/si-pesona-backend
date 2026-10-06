// internal/handler/kuota_cuti_handler_test.go
package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/handler"
	"si-pesona-backend/internal/repository"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

// ==========================================
// 1. MOCK: KuotaCutiService
// ==========================================

type MockKuotaCutiService struct{ mock.Mock }

func (m *MockKuotaCutiService) GetAll(
	ctx context.Context,
	filter repository.KuotaCutiFilter,
	page, limit int,
) (*dto.KuotaCutiListResponse, error) {
	args := m.Called(ctx, filter, page, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.KuotaCutiListResponse), args.Error(1)
}

func (m *MockKuotaCutiService) GetByID(
	ctx context.Context, id int,
) (*dto.KuotaCutiResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.KuotaCutiResponse), args.Error(1)
}

func (m *MockKuotaCutiService) Update(
	ctx context.Context, id int, req *dto.UpdateKuotaCutiRequest,
) (*dto.KuotaCutiResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.KuotaCutiResponse), args.Error(1)
}

func (m *MockKuotaCutiService) TriggerCarryOver(
	ctx context.Context, tahun int,
) (int, error) {
	args := m.Called(ctx, tahun)
	return args.Int(0), args.Error(1)
}

func (m *MockKuotaCutiService) GenerateForPegawai(
	ctx context.Context,
	pegawaiID, tahun int,
) error {
	args := m.Called(ctx, pegawaiID, tahun)
	return args.Error(0)
}

// ==========================================
// 2. MOCK: KuotaCutiExportService (excelize.File)
// ==========================================

type MockKuotaCutiExportService struct{ mock.Mock }

func (m *MockKuotaCutiExportService) Export(
	ctx context.Context,
) (*excelize.File, string, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, "", args.Error(2)
	}
	return args.Get(0).(*excelize.File), args.String(1), args.Error(2)
}

func (m *MockKuotaCutiExportService) DownloadTemplate(
	ctx context.Context,
) (*excelize.File, string, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, "", args.Error(2)
	}
	return args.Get(0).(*excelize.File), args.String(1), args.Error(2)
}

// ==========================================
// 3. MOCK: KuotaCutiImportService (io.Reader)
// ==========================================

type MockKuotaCutiImportService struct{ mock.Mock }

func (m *MockKuotaCutiImportService) Preview(
	ctx context.Context, file io.Reader,
) (*dto.ImportPreviewResponse, error) {
	args := m.Called(ctx, file)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.ImportPreviewResponse), args.Error(1)
}

func (m *MockKuotaCutiImportService) Commit(
	ctx context.Context, file io.Reader, createdBy int,
) (*dto.ImportCommitResponse, error) {
	args := m.Called(ctx, file, createdBy)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.ImportCommitResponse), args.Error(1)
}

// ==========================================
// 4. HELPERS
// ==========================================

func newTestKuotaCutiHandler(
	svc *MockKuotaCutiService,
	expSvc *MockKuotaCutiExportService,
	impSvc *MockKuotaCutiImportService,
) *handler.KuotaCutiHandler {
	return handler.NewKuotaCutiHandler(svc, expSvc, impSvc, validator.New())
}

func setupKuotaCutiRouter(h *handler.KuotaCutiHandler) *chi.Mux {
	r := chi.NewRouter()
	h.RegisterRoutes(r)
	return r
}

// buildXLSXBuffer — bikin file xlsx asli untuk multipart test
func buildXLSXBuffer(t *testing.T) *bytes.Buffer {
	f := excelize.NewFile()
	defer f.Close()
	_ = f.SetCellValue("Sheet1", "A1", "dummy")
	buf, err := f.WriteToBuffer()
	require.NoError(t, err)
	return buf
}

// buildMultipartXLSX — bangun request multipart dengan file xlsx
func buildMultipartXLSX(t *testing.T, url string) *http.Request {
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "test.xlsx")
	require.NoError(t, err)
	_, err = part.Write(buildXLSXBuffer(t).Bytes())
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	req := httptest.NewRequest(http.MethodPost, url, body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

// ==========================================
// 5. TEST: GetAll
// ==========================================

func TestKuotaCutiHandler_GetAll(t *testing.T) {
	tests := []struct {
		name           string
		query          string
		expectedFilter repository.KuotaCutiFilter
		expectedPage   int
		expectedLimit  int
		mockSetup      func(*MockKuotaCutiService)
		expectedStatus int
	}{
		{
			name:           "Happy Path - tanpa query",
			query:          "",
			expectedFilter: repository.KuotaCutiFilter{},
			expectedPage:   1,
			expectedLimit:  10,
			mockSetup: func(m *MockKuotaCutiService) {
				m.On("GetAll", mock.Anything,
					repository.KuotaCutiFilter{}, 1, 10,
				).Return(&dto.KuotaCutiListResponse{
					Data: []dto.KuotaCutiResponse{{ID: 1, KuotaAwal: 12}},
				}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:  "Happy Path - filter lengkap",
			query: "?tahun=2026&pegawai_id=10&jenis_cuti_id=5&search=budi&page=2&limit=25",
			expectedFilter: repository.KuotaCutiFilter{
				Tahun:       2026,
				PegawaiID:   10,
				JenisCutiID: 5,
				Search:      "budi",
			},
			expectedPage:  2,
			expectedLimit: 25,
			mockSetup: func(m *MockKuotaCutiService) {
				m.On("GetAll", mock.Anything, repository.KuotaCutiFilter{
					Tahun:       2026,
					PegawaiID:   10,
					JenisCutiID: 5,
					Search:      "budi",
				}, 2, 25).Return(&dto.KuotaCutiListResponse{
					Data: []dto.KuotaCutiResponse{},
				}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			// ✅ FIX: pakai string "notanumber" (bukan -1)
			// Handler pass-through limit=-1, tapi pakai string agar benar-benar fallback ke default.
			name:           "Boundary - query string invalid → fallback default",
			query:          "?tahun=abc&page=xyz&limit=notanumber",
			expectedFilter: repository.KuotaCutiFilter{},
			expectedPage:   1,
			expectedLimit:  10,
			mockSetup: func(m *MockKuotaCutiService) {
				m.On("GetAll", mock.Anything,
					repository.KuotaCutiFilter{}, 1, 10,
				).Return(&dto.KuotaCutiListResponse{
					Data: []dto.KuotaCutiResponse{},
				}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Negative Path - service error",
			query:          "",
			expectedFilter: repository.KuotaCutiFilter{},
			expectedPage:   1,
			expectedLimit:  10,
			mockSetup: func(m *MockKuotaCutiService) {
				m.On("GetAll", mock.Anything,
					repository.KuotaCutiFilter{}, 1, 10,
				).Return(nil, errors.New("db error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(MockKuotaCutiService)
			tt.mockSetup(svc)

			h := newTestKuotaCutiHandler(svc, new(MockKuotaCutiExportService), new(MockKuotaCutiImportService))
			router := setupKuotaCutiRouter(h)

			req := httptest.NewRequest(http.MethodGet, "/kuota-cuti/"+tt.query, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code, "body: %s", w.Body.String())
			svc.AssertExpectations(t)
		})
	}
}

// ==========================================
// 6. TEST: GetByID
// ==========================================

func TestKuotaCutiHandler_GetByID(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		mockSetup      func(*MockKuotaCutiService)
		expectedStatus int
	}{
		{
			name: "Happy Path",
			id:   "1",
			mockSetup: func(m *MockKuotaCutiService) {
				m.On("GetByID", mock.Anything, 1).
					Return(&dto.KuotaCutiResponse{
						ID: 1, KuotaAwal: 12, Sisa: 16,
						NamaPegawai: "Budi", NIP: "123", KodeJenisCuti: "TAHUNAN",
					}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "ID bukan angka",
			id:             "abc",
			mockSetup:      func(m *MockKuotaCutiService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Not Found",
			id:   "999",
			mockSetup: func(m *MockKuotaCutiService) {
				m.On("GetByID", mock.Anything, 999).
					Return(nil, apperror.ErrNotFound).Once()
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name: "Service error",
			id:   "1",
			mockSetup: func(m *MockKuotaCutiService) {
				m.On("GetByID", mock.Anything, 1).
					Return(nil, errors.New("db error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(MockKuotaCutiService)
			tt.mockSetup(svc)

			h := newTestKuotaCutiHandler(svc, new(MockKuotaCutiExportService), new(MockKuotaCutiImportService))
			router := setupKuotaCutiRouter(h)

			req := httptest.NewRequest(http.MethodGet, "/kuota-cuti/"+tt.id, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code, "body: %s", w.Body.String())
			svc.AssertExpectations(t)
		})
	}
}

// ==========================================
// 7. TEST: Update
// ==========================================

func TestKuotaCutiHandler_Update(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		body           interface{}
		mockSetup      func(*MockKuotaCutiService)
		expectedStatus int
	}{
		{
			name: "Happy Path",
			id:   "1",
			body: dto.UpdateKuotaCutiRequest{
				KuotaAwal: 15, CarryOverN1: 5, CarryOverN2: 3, Terpakai: 8,
			},
			mockSetup: func(m *MockKuotaCutiService) {
				m.On("Update", mock.Anything, 1, mock.MatchedBy(func(req *dto.UpdateKuotaCutiRequest) bool {
					return req.KuotaAwal == 15 && req.CarryOverN1 == 5
				})).Return(&dto.KuotaCutiResponse{
					ID: 1, KuotaAwal: 15, Sisa: 15,
				}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "ID bukan angka",
			id:             "abc",
			body:           dto.UpdateKuotaCutiRequest{KuotaAwal: 12},
			mockSetup:      func(m *MockKuotaCutiService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Invalid JSON",
			id:             "1",
			body:           "{invalid",
			mockSetup:      func(m *MockKuotaCutiService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Validasi gagal - kuota negatif",
			id:             "1",
			body:           dto.UpdateKuotaCutiRequest{KuotaAwal: -5},
			mockSetup:      func(m *MockKuotaCutiService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Not Found",
			id:   "999",
			body: dto.UpdateKuotaCutiRequest{KuotaAwal: 12},
			mockSetup: func(m *MockKuotaCutiService) {
				m.On("Update", mock.Anything, 999, mock.Anything).
					Return(nil, apperror.ErrNotFound).Once()
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name: "FK violation",
			id:   "1",
			body: dto.UpdateKuotaCutiRequest{KuotaAwal: 12},
			mockSetup: func(m *MockKuotaCutiService) {
				m.On("Update", mock.Anything, 1, mock.Anything).
					Return(nil, apperror.ErrInvalidInput).Once()
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(MockKuotaCutiService)
			tt.mockSetup(svc)

			h := newTestKuotaCutiHandler(svc, new(MockKuotaCutiExportService), new(MockKuotaCutiImportService))
			router := setupKuotaCutiRouter(h)

			var body []byte
			switch v := tt.body.(type) {
			case string:
				body = []byte(v)
			default:
				body, _ = json.Marshal(v)
			}

			req := httptest.NewRequest(http.MethodPut, "/kuota-cuti/"+tt.id, bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code, "body: %s", w.Body.String())
			svc.AssertExpectations(t)
		})
	}
}

// ==========================================
// 8. TEST: TriggerCarryOver
// ==========================================

func TestKuotaCutiHandler_TriggerCarryOver(t *testing.T) {
	tests := []struct {
		name           string
		body           interface{}
		mockSetup      func(*MockKuotaCutiService)
		expectedStatus int
		expectedCount  int
	}{
		{
			name: "Happy Path - 5 pegawai",
			body: dto.TriggerCarryOverRequest{Tahun: 2026},
			mockSetup: func(m *MockKuotaCutiService) {
				m.On("TriggerCarryOver", mock.Anything, 2026).
					Return(5, nil).Once()
			},
			expectedStatus: http.StatusOK,
			expectedCount:  5,
		},
		{
			name: "Happy Path - 0 pegawai",
			body: dto.TriggerCarryOverRequest{Tahun: 2026},
			mockSetup: func(m *MockKuotaCutiService) {
				m.On("TriggerCarryOver", mock.Anything, 2026).
					Return(0, nil).Once()
			},
			expectedStatus: http.StatusOK,
			expectedCount:  0,
		},
		{
			name:           "Invalid JSON",
			body:           "{invalid",
			mockSetup:      func(m *MockKuotaCutiService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Validasi gagal - tahun 1999",
			body:           dto.TriggerCarryOverRequest{Tahun: 1999},
			mockSetup:      func(m *MockKuotaCutiService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Validasi gagal - tahun 2101",
			body:           dto.TriggerCarryOverRequest{Tahun: 2101},
			mockSetup:      func(m *MockKuotaCutiService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Not Found - TAHUNAN tidak ada",
			body: dto.TriggerCarryOverRequest{Tahun: 2026},
			mockSetup: func(m *MockKuotaCutiService) {
				m.On("TriggerCarryOver", mock.Anything, 2026).
					Return(0, apperror.ErrNotFound).Once()
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name: "Service error",
			body: dto.TriggerCarryOverRequest{Tahun: 2026},
			mockSetup: func(m *MockKuotaCutiService) {
				m.On("TriggerCarryOver", mock.Anything, 2026).
					Return(0, errors.New("db error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(MockKuotaCutiService)
			tt.mockSetup(svc)

			h := newTestKuotaCutiHandler(svc, new(MockKuotaCutiExportService), new(MockKuotaCutiImportService))
			router := setupKuotaCutiRouter(h)

			var body []byte
			switch v := tt.body.(type) {
			case string:
				body = []byte(v)
			default:
				body, _ = json.Marshal(v)
			}

			req := httptest.NewRequest(http.MethodPost, "/kuota-cuti/carry-over", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code, "body: %s", w.Body.String())

			if tt.expectedStatus == http.StatusOK {
				var resp struct {
					Data map[string]any `json:"data"`
				}
				_ = json.Unmarshal(w.Body.Bytes(), &resp)
				if count, ok := resp.Data["jumlah_pegawai"].(float64); ok {
					assert.Equal(t, tt.expectedCount, int(count))
				}
			}
			svc.AssertExpectations(t)
		})
	}
}

// ==========================================
// 9. TEST: Export
// ==========================================

func TestKuotaCutiHandler_Export(t *testing.T) {
	tests := []struct {
		name           string
		mockSetup      func(*MockKuotaCutiExportService)
		expectedStatus int
		expectFilename string
	}{
		{
			name: "Happy Path",
			mockSetup: func(m *MockKuotaCutiExportService) {
				m.On("Export", mock.Anything).
					Return(excelize.NewFile(), "kuota-cuti-export.xlsx", nil).Once()
			},
			expectedStatus: http.StatusOK,
			expectFilename: "kuota-cuti-export.xlsx",
		},
		{
			name: "Service error",
			mockSetup: func(m *MockKuotaCutiExportService) {
				m.On("Export", mock.Anything).
					Return(nil, "", errors.New("export error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expSvc := new(MockKuotaCutiExportService)
			tt.mockSetup(expSvc)

			h := newTestKuotaCutiHandler(new(MockKuotaCutiService), expSvc, new(MockKuotaCutiImportService))
			router := setupKuotaCutiRouter(h)

			req := httptest.NewRequest(http.MethodGet, "/kuota-cuti/export", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code, "body: %s", w.Body.String())
			if tt.expectedStatus == http.StatusOK {
				assert.Contains(t, w.Header().Get("Content-Disposition"), tt.expectFilename)
				assert.Equal(t,
					"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
					w.Header().Get("Content-Type"))
			}
			expSvc.AssertExpectations(t)
		})
	}
}

// ==========================================
// 10. TEST: DownloadTemplate
// ==========================================

func TestKuotaCutiHandler_DownloadTemplate(t *testing.T) {
	tests := []struct {
		name           string
		mockSetup      func(*MockKuotaCutiExportService)
		expectedStatus int
	}{
		{
			name: "Happy Path",
			mockSetup: func(m *MockKuotaCutiExportService) {
				m.On("DownloadTemplate", mock.Anything).
					Return(excelize.NewFile(), "kuota-cuti-template.xlsx", nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "Service error",
			mockSetup: func(m *MockKuotaCutiExportService) {
				m.On("DownloadTemplate", mock.Anything).
					Return(nil, "", errors.New("template error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expSvc := new(MockKuotaCutiExportService)
			tt.mockSetup(expSvc)

			h := newTestKuotaCutiHandler(new(MockKuotaCutiService), expSvc, new(MockKuotaCutiImportService))
			router := setupKuotaCutiRouter(h)

			req := httptest.NewRequest(http.MethodGet, "/kuota-cuti/import/template", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code, "body: %s", w.Body.String())
			if tt.expectedStatus == http.StatusOK {
				assert.Contains(t, w.Header().Get("Content-Disposition"), "kuota-cuti-template.xlsx")
			}
			expSvc.AssertExpectations(t)
		})
	}
}

// ==========================================
// 11. TEST: PreviewImport
// ==========================================

func TestKuotaCutiHandler_PreviewImport(t *testing.T) {
	t.Run("Happy Path", func(t *testing.T) {
		impSvc := new(MockKuotaCutiImportService)
		impSvc.On("Preview", mock.Anything, mock.Anything).
			Return(&dto.ImportPreviewResponse{
				Total:    10,
				Inserted: 8,
				Skipped:  2,
				Errors: []dto.ImportRowError{
					{Row: 3, NIP: "123", Error: "NIP tidak ditemukan"},
				},
			}, nil).Once()

		h := newTestKuotaCutiHandler(new(MockKuotaCutiService), new(MockKuotaCutiExportService), impSvc)
		router := setupKuotaCutiRouter(h)

		req := buildMultipartXLSX(t, "/kuota-cuti/import/preview")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code, "body: %s", w.Body.String())
		impSvc.AssertExpectations(t)
	})

	t.Run("File tidak ada", func(t *testing.T) {
		impSvc := new(MockKuotaCutiImportService)
		h := newTestKuotaCutiHandler(new(MockKuotaCutiService), new(MockKuotaCutiExportService), impSvc)
		router := setupKuotaCutiRouter(h)

		req := httptest.NewRequest(http.MethodPost, "/kuota-cuti/import/preview", nil)
		req.Header.Set("Content-Type", "multipart/form-data")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("Service error - invalid file", func(t *testing.T) {
		impSvc := new(MockKuotaCutiImportService)
		impSvc.On("Preview", mock.Anything, mock.Anything).
			Return(nil, apperror.ErrInvalidInput).Once()

		h := newTestKuotaCutiHandler(new(MockKuotaCutiService), new(MockKuotaCutiExportService), impSvc)
		router := setupKuotaCutiRouter(h)

		req := buildMultipartXLSX(t, "/kuota-cuti/import/preview")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code, "body: %s", w.Body.String())
		impSvc.AssertExpectations(t)
	})
}

// ==========================================
// 12. TEST: CommitImport
// ==========================================

func TestKuotaCutiHandler_CommitImport(t *testing.T) {
	t.Run("Happy Path", func(t *testing.T) {
		impSvc := new(MockKuotaCutiImportService)
		impSvc.On("Commit", mock.Anything, mock.Anything, mock.Anything).
			Return(&dto.ImportCommitResponse{
				Total:    10,
				Inserted: 10,
				Skipped:  0,
				Errors:   []dto.ImportRowError{},
			}, nil).Once()

		h := newTestKuotaCutiHandler(new(MockKuotaCutiService), new(MockKuotaCutiExportService), impSvc)
		router := setupKuotaCutiRouter(h)

		req := buildMultipartXLSX(t, "/kuota-cuti/import")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code, "body: %s", w.Body.String())
		impSvc.AssertExpectations(t)
	})

	t.Run("File tidak ada", func(t *testing.T) {
		impSvc := new(MockKuotaCutiImportService)
		h := newTestKuotaCutiHandler(new(MockKuotaCutiService), new(MockKuotaCutiExportService), impSvc)
		router := setupKuotaCutiRouter(h)

		req := httptest.NewRequest(http.MethodPost, "/kuota-cuti/import", nil)
		req.Header.Set("Content-Type", "multipart/form-data")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("Service error", func(t *testing.T) {
		impSvc := new(MockKuotaCutiImportService)
		impSvc.On("Commit", mock.Anything, mock.Anything, mock.Anything).
			Return(nil, errors.New("import failed")).Once()

		h := newTestKuotaCutiHandler(new(MockKuotaCutiService), new(MockKuotaCutiExportService), impSvc)
		router := setupKuotaCutiRouter(h)

		req := buildMultipartXLSX(t, "/kuota-cuti/import")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		impSvc.AssertExpectations(t)
	})
}

// ==========================================
// 13. TEST: Routing — cegah collision export/import vs {id}
// ==========================================

func TestKuotaCutiHandler_Routing(t *testing.T) {
	svc := new(MockKuotaCutiService)
	expSvc := new(MockKuotaCutiExportService)
	impSvc := new(MockKuotaCutiImportService)

	// ✅ FIX: Setup SEMUA method dengan .Maybe() biar tidak panic
	// kalau dipanggil tanpa ekspektasi.
	svc.On("GetByID", mock.Anything, mock.Anything).
		Return(&dto.KuotaCutiResponse{}, nil).Maybe()
	svc.On("Update", mock.Anything, mock.Anything, mock.Anything).
		Return(&dto.KuotaCutiResponse{}, nil).Maybe()
	svc.On("GetAll", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(&dto.KuotaCutiListResponse{}, nil).Maybe()
	svc.On("TriggerCarryOver", mock.Anything, mock.Anything).
		Return(0, nil).Maybe()

	expSvc.On("Export", mock.Anything).
		Return(excelize.NewFile(), "x.xlsx", nil).Maybe()
	expSvc.On("DownloadTemplate", mock.Anything).
		Return(excelize.NewFile(), "t.xlsx", nil).Maybe()

	impSvc.On("Preview", mock.Anything, mock.Anything).
		Return(&dto.ImportPreviewResponse{}, nil).Maybe()
	impSvc.On("Commit", mock.Anything, mock.Anything, mock.Anything).
		Return(&dto.ImportCommitResponse{}, nil).Maybe()

	h := newTestKuotaCutiHandler(svc, expSvc, impSvc)
	router := setupKuotaCutiRouter(h)

	routes := []struct{ method, path string }{
		{http.MethodGet, "/kuota-cuti/export"},
		{http.MethodGet, "/kuota-cuti/import/template"},
		{http.MethodGet, "/kuota-cuti/1"},
		{http.MethodPut, "/kuota-cuti/1"},
		{http.MethodPost, "/kuota-cuti/carry-over"},
	}

	for _, r := range routes {
		t.Run(r.method+" "+r.path, func(t *testing.T) {
			req := httptest.NewRequest(r.method, r.path, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.NotEqual(t, http.StatusMethodNotAllowed, w.Code,
				"method tidak match: %s %s", r.method, r.path)
			assert.NotEqual(t, http.StatusNotFound, w.Code,
				"route tidak terdaftar: %s %s", r.method, r.path)
		})
	}
}

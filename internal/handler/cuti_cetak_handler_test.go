// internal/handler/cuti_cetak_handler_test.go
package handler_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/handler"
	"si-pesona-backend/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

const docxMIME = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"

// ==========================================
// 1. MOCK
// ==========================================

var _ service.CutiCetakService = (*MockCutiCetakService)(nil)

type MockCutiCetakService struct{ mock.Mock }

func (m *MockCutiCetakService) CetakSurat(
	ctx context.Context, pengajuanID int,
) (*bytes.Buffer, string, error) {
	args := m.Called(ctx, pengajuanID)
	if args.Get(0) == nil {
		return nil, "", args.Error(2)
	}
	return args.Get(0).(*bytes.Buffer), args.String(1), args.Error(2)
}

func (m *MockCutiCetakService) CetakFormulir(
	ctx context.Context, pengajuanID int,
) (*bytes.Buffer, string, error) {
	args := m.Called(ctx, pengajuanID)
	if args.Get(0) == nil {
		return nil, "", args.Error(2)
	}
	return args.Get(0).(*bytes.Buffer), args.String(1), args.Error(2)
}

func (m *MockCutiCetakService) CetakSuratPDF(
	ctx context.Context, pengajuanID int,
) (*bytes.Buffer, string, error) {
	args := m.Called(ctx, pengajuanID)
	if args.Get(0) == nil {
		return nil, "", args.Error(2)
	}
	return args.Get(0).(*bytes.Buffer), args.String(1), args.Error(2)
}

func (m *MockCutiCetakService) CetakFormulirPDF(
	ctx context.Context, pengajuanID int,
) (*bytes.Buffer, string, error) {
	args := m.Called(ctx, pengajuanID)
	if args.Get(0) == nil {
		return nil, "", args.Error(2)
	}
	return args.Get(0).(*bytes.Buffer), args.String(1), args.Error(2)
}

// ==========================================
// 2. HELPERS
// ==========================================

func newTestCutiCetakHandler(svc *MockCutiCetakService) *handler.CutiCetakHandler {
	return handler.NewCutiCetakHandler(svc)
}

func setupCutiCetakRouter(h *handler.CutiCetakHandler) *chi.Mux {
	r := chi.NewRouter()
	h.RegisterRoutes(r)
	return r
}

// ==========================================
// 3. TEST: CetakSurat
// ==========================================

func TestCutiCetakHandler_CetakSurat(t *testing.T) {
	tests := []struct {
		name             string
		id               string
		mockSetup        func(*MockCutiCetakService)
		expectedStatus   int
		expectedFilename string
		expectedBody     string
	}{
		{
			name: "Happy Path",
			id:   "1",
			mockSetup: func(m *MockCutiCetakService) {
				m.On("CetakSurat", mock.Anything, 1).
					Return(
						bytes.NewBufferString("DOCX-CONTENT"),
						"surat-cuti-1.docx",
						nil,
					).Once()
			},
			expectedStatus:   http.StatusOK,
			expectedFilename: "surat-cuti-1.docx",
			expectedBody:     "DOCX-CONTENT",
		},
		{
			name:           "ID bukan angka",
			id:             "abc",
			mockSetup:      func(m *MockCutiCetakService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Not Found",
			id:   "999",
			mockSetup: func(m *MockCutiCetakService) {
				m.On("CetakSurat", mock.Anything, 999).
					Return(nil, "", apperror.ErrNotFound).Once()
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name: "Service error generic",
			id:   "1",
			mockSetup: func(m *MockCutiCetakService) {
				m.On("CetakSurat", mock.Anything, 1).
					Return(nil, "", errors.New("generate error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			// parseID menolak ID ≤ 0 sebagai invalid input → 400
			name:           "Boundary - ID nol (ditolak parseID)",
			id:             "0",
			mockSetup:      func(m *MockCutiCetakService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Boundary - ID negatif (ditolak parseID)",
			id:             "-1",
			mockSetup:      func(m *MockCutiCetakService) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(MockCutiCetakService)
			tt.mockSetup(svc)

			h := newTestCutiCetakHandler(svc)
			router := setupCutiCetakRouter(h)

			req := httptest.NewRequest(http.MethodGet, "/cuti/"+tt.id+"/cetak-surat", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code, "body: %s", w.Body.String())

			if tt.expectedStatus == http.StatusOK {
				assert.Equal(t, docxMIME, w.Header().Get("Content-Type"))
				assert.Contains(t,
					w.Header().Get("Content-Disposition"),
					tt.expectedFilename,
				)
				assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
				assert.Equal(t, tt.expectedBody, w.Body.String())
				assert.Equal(t, len(tt.expectedBody), w.Body.Len())
			}

			svc.AssertExpectations(t)
		})
	}
}

// ==========================================
// 4. TEST: CetakFormulir
// ==========================================

func TestCutiCetakHandler_CetakFormulir(t *testing.T) {
	tests := []struct {
		name             string
		id               string
		mockSetup        func(*MockCutiCetakService)
		expectedStatus   int
		expectedFilename string
		expectedBody     string
	}{
		{
			name: "Happy Path",
			id:   "1",
			mockSetup: func(m *MockCutiCetakService) {
				m.On("CetakFormulir", mock.Anything, 1).
					Return(
						bytes.NewBufferString("DOCX-FORMULIR"),
						"formulir-cuti-1.docx",
						nil,
					).Once()
			},
			expectedStatus:   http.StatusOK,
			expectedFilename: "formulir-cuti-1.docx",
			expectedBody:     "DOCX-FORMULIR",
		},
		{
			name:           "ID bukan angka",
			id:             "xyz",
			mockSetup:      func(m *MockCutiCetakService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Not Found",
			id:   "999",
			mockSetup: func(m *MockCutiCetakService) {
				m.On("CetakFormulir", mock.Anything, 999).
					Return(nil, "", apperror.ErrNotFound).Once()
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name: "Service error generic",
			id:   "1",
			mockSetup: func(m *MockCutiCetakService) {
				m.On("CetakFormulir", mock.Anything, 1).
					Return(nil, "", errors.New("generate error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(MockCutiCetakService)
			tt.mockSetup(svc)

			h := newTestCutiCetakHandler(svc)
			router := setupCutiCetakRouter(h)

			req := httptest.NewRequest(http.MethodGet, "/cuti/"+tt.id+"/cetak-formulir", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code, "body: %s", w.Body.String())

			if tt.expectedStatus == http.StatusOK {
				assert.Equal(t, docxMIME, w.Header().Get("Content-Type"))
				assert.Contains(t,
					w.Header().Get("Content-Disposition"),
					tt.expectedFilename,
				)
				assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
				assert.Equal(t, tt.expectedBody, w.Body.String())
			}

			svc.AssertExpectations(t)
		})
	}
}

// ==========================================
// 5. TEST: Routing
// ==========================================

func TestCutiCetakHandler_Routing(t *testing.T) {
	// ✅ FIX: Setup mock supaya tidak panic "unexpected call".
	// Pakai .Maybe() biar tidak wajib dipanggil.
	svc := new(MockCutiCetakService)
	svc.On("CetakSurat", mock.Anything, mock.Anything).
		Return(bytes.NewBufferString("x"), "x.docx", nil).Maybe()
	svc.On("CetakFormulir", mock.Anything, mock.Anything).
		Return(bytes.NewBufferString("x"), "x.docx", nil).Maybe()

	h := newTestCutiCetakHandler(svc)
	router := setupCutiCetakRouter(h)

	routes := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/cuti/1/cetak-surat"},
		{http.MethodGet, "/cuti/1/cetak-formulir"},
	}

	for _, r := range routes {
		t.Run(r.method+" "+r.path, func(t *testing.T) {
			req := httptest.NewRequest(r.method, r.path, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			// Route harus terdaftar → bukan 404/405
			assert.NotEqual(t, http.StatusNotFound, w.Code,
				"route tidak terdaftar: %s %s", r.method, r.path)
			assert.NotEqual(t, http.StatusMethodNotAllowed, w.Code,
				"method tidak match: %s %s", r.method, r.path)
		})
	}
}

// ==========================================
// 6. TEST: Headers
// ==========================================

func TestCutiCetakHandler_HeadersAreCorrect(t *testing.T) {
	svc := new(MockCutiCetakService)
	svc.On("CetakSurat", mock.Anything, 1).
		Return(bytes.NewBufferString("x"), "surat.docx", nil).Once()
	svc.On("CetakFormulir", mock.Anything, 1).
		Return(bytes.NewBufferString("x"), "formulir.docx", nil).Once()

	h := newTestCutiCetakHandler(svc)
	router := setupCutiCetakRouter(h)

	t.Run("CetakSurat - header DOCX", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/cuti/1/cetak-surat", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, docxMIME, w.Header().Get("Content-Type"))
		assert.Contains(t, w.Header().Get("Content-Disposition"), "attachment")
		assert.Contains(t, w.Header().Get("Content-Disposition"), "surat.docx")
		assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
		assert.NotEmpty(t, w.Header().Get("Content-Length"))
	})

	t.Run("CetakFormulir - header DOCX", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/cuti/1/cetak-formulir", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, docxMIME, w.Header().Get("Content-Type"))
		assert.Contains(t, w.Header().Get("Content-Disposition"), "formulir.docx")
	})
}

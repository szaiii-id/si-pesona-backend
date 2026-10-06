// internal/handler/jenis_cuti_handler_test.go
package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/handler"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// ==========================================
// 1. MOCK SERVICE — SESUAIKAN SIGNATURE!
// ==========================================
type MockJenisCutiServiceForHandler struct {
	mock.Mock
}

func (m *MockJenisCutiServiceForHandler) Create(
	ctx context.Context,
	req *dto.CreateJenisCutiRequest,
) (*dto.JenisCutiResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.JenisCutiResponse), args.Error(1)
}

func (m *MockJenisCutiServiceForHandler) GetAll(
	ctx context.Context,
) ([]*dto.JenisCutiResponse, error) { // ← slice of POINTER
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*dto.JenisCutiResponse), args.Error(1)
}

func (m *MockJenisCutiServiceForHandler) GetByID(
	ctx context.Context,
	id int,
) (*dto.JenisCutiResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.JenisCutiResponse), args.Error(1)
}

func (m *MockJenisCutiServiceForHandler) Update(
	ctx context.Context,
	id int,
	req *dto.UpdateJenisCutiRequest,
) (*dto.JenisCutiResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.JenisCutiResponse), args.Error(1)
}

func (m *MockJenisCutiServiceForHandler) Delete(
	ctx context.Context,
	id int,
) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ==========================================
// 2. TEST HELPERS
// ==========================================
func newTestJenisCutiHandler(svc *MockJenisCutiServiceForHandler) *handler.JenisCutiHandler {
	return handler.NewJenisCutiHandler(svc, validator.New())
}

func setupJenisCutiRouter(h *handler.JenisCutiHandler) *chi.Mux {
	r := chi.NewRouter()
	h.RegisterRoutes(r)
	return r
}

// ==========================================
// 3. TEST: Create
// ==========================================
func TestJenisCutiHandler_Create(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name           string
		body           interface{}
		mockSetup      func(*MockJenisCutiServiceForHandler)
		expectedStatus int
	}{
		{
			name: "Happy Path - Berhasil create",
			body: dto.CreateJenisCutiRequest{
				Kode: "TAHUNAN",
				Nama: "Cuti Tahunan",
				Kuota: []dto.JenisCutiKuotaRequest{
					{KategoriPegawai: "PNS", KuotaDefault: 12},
				},
			},
			mockSetup: func(m *MockJenisCutiServiceForHandler) {
				m.On("Create", mock.Anything, mock.MatchedBy(func(req *dto.CreateJenisCutiRequest) bool {
					return req.Kode == "TAHUNAN" && req.Nama == "Cuti Tahunan"
				})).Return(&dto.JenisCutiResponse{
					ID: 1, Kode: "TAHUNAN", Nama: "Cuti Tahunan",
				}, nil).Once()
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "Negative Path - Invalid JSON",
			body: "{invalid-json",
			mockSetup: func(m *MockJenisCutiServiceForHandler) {
				// tidak dipanggil
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Negative Path - Validation gagal (field kosong)",
			body: dto.CreateJenisCutiRequest{},
			mockSetup: func(m *MockJenisCutiServiceForHandler) {
				// tidak dipanggil
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Negative Path - Kode duplikat",
			body: dto.CreateJenisCutiRequest{
				Kode: "TAHUNAN",
				Nama: "Cuti Tahunan",
				Kuota: []dto.JenisCutiKuotaRequest{
					{KategoriPegawai: "PNS", KuotaDefault: 12},
				},
			},
			mockSetup: func(m *MockJenisCutiServiceForHandler) {
				m.On("Create", mock.Anything, mock.Anything).
					Return(nil, apperror.ErrDuplicateData).Once()
			},
			expectedStatus: http.StatusConflict,
		},
		{
			name: "Negative Path - Service error generic",
			body: dto.CreateJenisCutiRequest{
				Kode: "TAHUNAN",
				Nama: "Cuti Tahunan",
				Kuota: []dto.JenisCutiKuotaRequest{
					{KategoriPegawai: "PNS", KuotaDefault: 12},
				},
			},
			mockSetup: func(m *MockJenisCutiServiceForHandler) {
				m.On("Create", mock.Anything, mock.Anything).
					Return(nil, errors.New("db error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(MockJenisCutiServiceForHandler)
			tt.mockSetup(svc)

			h := newTestJenisCutiHandler(svc)
			router := setupJenisCutiRouter(h)

			var body []byte
			switch v := tt.body.(type) {
			case string:
				body = []byte(v)
			default:
				body, _ = json.Marshal(v)
			}

			req := httptest.NewRequest(http.MethodPost, "/jenis-cuti/", bytes.NewReader(body))
			req = req.WithContext(ctx)
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code,
				"body: %s", w.Body.String())
			svc.AssertExpectations(t)
		})
	}
}

// ==========================================
// 4. TEST: GetAll
// ==========================================
func TestJenisCutiHandler_GetAll(t *testing.T) {
	tests := []struct {
		name           string
		mockSetup      func(*MockJenisCutiServiceForHandler)
		expectedStatus int
	}{
		{
			name: "Happy Path - Ada data",
			mockSetup: func(m *MockJenisCutiServiceForHandler) {
				m.On("GetAll", mock.Anything).
					Return([]*dto.JenisCutiResponse{
						{ID: 1, Kode: "TAHUNAN", Nama: "Cuti Tahunan"},
						{ID: 2, Kode: "SAKIT", Nama: "Cuti Sakit"},
					}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "Edge Case - Database kosong",
			mockSetup: func(m *MockJenisCutiServiceForHandler) {
				m.On("GetAll", mock.Anything).
					Return([]*dto.JenisCutiResponse{}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "Negative Path - Service error",
			mockSetup: func(m *MockJenisCutiServiceForHandler) {
				m.On("GetAll", mock.Anything).
					Return(nil, errors.New("db error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(MockJenisCutiServiceForHandler)
			tt.mockSetup(svc)

			h := newTestJenisCutiHandler(svc)
			router := setupJenisCutiRouter(h)

			req := httptest.NewRequest(http.MethodGet, "/jenis-cuti/", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code,
				"body: %s", w.Body.String())
			svc.AssertExpectations(t)
		})
	}
}

// ==========================================
// 5. TEST: GetByID
// ==========================================
func TestJenisCutiHandler_GetByID(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		mockSetup      func(*MockJenisCutiServiceForHandler)
		expectedStatus int
	}{
		{
			name: "Happy Path - Ditemukan",
			id:   "1",
			mockSetup: func(m *MockJenisCutiServiceForHandler) {
				m.On("GetByID", mock.Anything, 1).
					Return(&dto.JenisCutiResponse{
						ID: 1, Kode: "TAHUNAN", Nama: "Cuti Tahunan",
					}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Negative Path - ID bukan angka",
			id:             "abc",
			mockSetup:      func(m *MockJenisCutiServiceForHandler) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Negative Path - Not Found",
			id:   "999",
			mockSetup: func(m *MockJenisCutiServiceForHandler) {
				m.On("GetByID", mock.Anything, 999).
					Return(nil, apperror.ErrNotFound).Once()
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name: "Negative Path - Service error",
			id:   "1",
			mockSetup: func(m *MockJenisCutiServiceForHandler) {
				m.On("GetByID", mock.Anything, 1).
					Return(nil, errors.New("db error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(MockJenisCutiServiceForHandler)
			tt.mockSetup(svc)

			h := newTestJenisCutiHandler(svc)
			router := setupJenisCutiRouter(h)

			req := httptest.NewRequest(http.MethodGet, "/jenis-cuti/"+tt.id, nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code,
				"body: %s", w.Body.String())
			svc.AssertExpectations(t)
		})
	}
}

// ==========================================
// 6. TEST: Update
// ==========================================
func TestJenisCutiHandler_Update(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		body           interface{}
		mockSetup      func(*MockJenisCutiServiceForHandler)
		expectedStatus int
	}{
		{
			name: "Happy Path - Berhasil update",
			id:   "1",
			body: dto.UpdateJenisCutiRequest{
				Kode: "TAHUNAN",
				Nama: "Cuti Tahunan Updated",
				Kuota: []dto.JenisCutiKuotaRequest{
					{KategoriPegawai: "PNS", KuotaDefault: 15},
				},
			},
			mockSetup: func(m *MockJenisCutiServiceForHandler) {
				m.On("Update", mock.Anything, 1, mock.MatchedBy(func(req *dto.UpdateJenisCutiRequest) bool {
					return req.Nama == "Cuti Tahunan Updated"
				})).Return(&dto.JenisCutiResponse{
					ID: 1, Kode: "TAHUNAN", Nama: "Cuti Tahunan Updated",
				}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Negative Path - ID bukan angka",
			id:             "abc",
			body:           dto.UpdateJenisCutiRequest{Kode: "X", Nama: "X"},
			mockSetup:      func(m *MockJenisCutiServiceForHandler) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Negative Path - Invalid JSON",
			id:             "1",
			body:           "{invalid-json",
			mockSetup:      func(m *MockJenisCutiServiceForHandler) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Negative Path - Validasi gagal",
			id:   "1",
			body: dto.UpdateJenisCutiRequest{},
			mockSetup: func(m *MockJenisCutiServiceForHandler) {
				// tidak dipanggil
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Negative Path - Not Found",
			id:   "999",
			body: dto.UpdateJenisCutiRequest{
				Kode: "TAHUNAN",
				Nama: "Cuti Tahunan",
				Kuota: []dto.JenisCutiKuotaRequest{
					{KategoriPegawai: "PNS", KuotaDefault: 12},
				},
			},
			mockSetup: func(m *MockJenisCutiServiceForHandler) {
				m.On("Update", mock.Anything, 999, mock.Anything).
					Return(nil, apperror.ErrNotFound).Once()
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name: "Negative Path - Kode duplikat",
			id:   "1",
			body: dto.UpdateJenisCutiRequest{
				Kode: "SAKIT",
				Nama: "Cuti Tahunan",
				Kuota: []dto.JenisCutiKuotaRequest{
					{KategoriPegawai: "PNS", KuotaDefault: 12},
				},
			},
			mockSetup: func(m *MockJenisCutiServiceForHandler) {
				m.On("Update", mock.Anything, 1, mock.Anything).
					Return(nil, apperror.ErrDuplicateData).Once()
			},
			expectedStatus: http.StatusConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(MockJenisCutiServiceForHandler)
			tt.mockSetup(svc)

			h := newTestJenisCutiHandler(svc)
			router := setupJenisCutiRouter(h)

			var body []byte
			switch v := tt.body.(type) {
			case string:
				body = []byte(v)
			default:
				body, _ = json.Marshal(v)
			}

			req := httptest.NewRequest(http.MethodPut, "/jenis-cuti/"+tt.id, bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code,
				"body: %s", w.Body.String())
			svc.AssertExpectations(t)
		})
	}
}

// ==========================================
// 7. TEST: Delete
// ==========================================
func TestJenisCutiHandler_Delete(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		mockSetup      func(*MockJenisCutiServiceForHandler)
		expectedStatus int
	}{
		{
			name: "Happy Path - Berhasil delete",
			id:   "1",
			mockSetup: func(m *MockJenisCutiServiceForHandler) {
				m.On("Delete", mock.Anything, 1).Return(nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Negative Path - ID bukan angka",
			id:             "xyz",
			mockSetup:      func(m *MockJenisCutiServiceForHandler) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Negative Path - Not Found",
			id:   "999",
			mockSetup: func(m *MockJenisCutiServiceForHandler) {
				m.On("Delete", mock.Anything, 999).
					Return(apperror.ErrNotFound).Once()
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name: "Negative Path - FK violation (masih dipakai)",
			id:   "1",
			mockSetup: func(m *MockJenisCutiServiceForHandler) {
				m.On("Delete", mock.Anything, 1).
					Return(apperror.ErrInvalidInput).Once()
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Negative Path - Service error generic",
			id:   "1",
			mockSetup: func(m *MockJenisCutiServiceForHandler) {
				m.On("Delete", mock.Anything, 1).
					Return(errors.New("db error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(MockJenisCutiServiceForHandler)
			tt.mockSetup(svc)

			h := newTestJenisCutiHandler(svc)
			router := setupJenisCutiRouter(h)

			req := httptest.NewRequest(http.MethodDelete, "/jenis-cuti/"+tt.id, nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code,
				"body: %s", w.Body.String())
			svc.AssertExpectations(t)
		})
	}
}

// ==========================================
// 8. TEST: Routing — pastikan route terdaftar
// ==========================================
func TestJenisCutiHandler_Routing(t *testing.T) {
	svc := new(MockJenisCutiServiceForHandler)

	// ✅ FIX: Setup semua method dengan .Maybe() biar tidak panic.
	// .Maybe() = boleh dipanggil 0x atau lebih, tidak wajib.
	svc.On("GetAll", mock.Anything).
		Return([]*dto.JenisCutiResponse{}, nil).Maybe()
	svc.On("GetByID", mock.Anything, mock.Anything).
		Return(&dto.JenisCutiResponse{ID: 1}, nil).Maybe()
	svc.On("Create", mock.Anything, mock.Anything).
		Return(&dto.JenisCutiResponse{ID: 1}, nil).Maybe()
	svc.On("Update", mock.Anything, mock.Anything, mock.Anything).
		Return(&dto.JenisCutiResponse{ID: 1}, nil).Maybe()
	svc.On("Delete", mock.Anything, mock.Anything).
		Return(nil).Maybe()

	h := newTestJenisCutiHandler(svc)
	router := setupJenisCutiRouter(h)

	routes := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/jenis-cuti/"},
		{http.MethodGet, "/jenis-cuti/"},
		{http.MethodGet, "/jenis-cuti/1"},
		{http.MethodPut, "/jenis-cuti/1"},
		{http.MethodDelete, "/jenis-cuti/1"},
	}

	for _, r := range routes {
		t.Run(r.method+" "+r.path, func(t *testing.T) {
			req := httptest.NewRequest(r.method, r.path, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			// Bukan 405/404 — artinya route terdaftar
			assert.NotEqual(t, http.StatusMethodNotAllowed, w.Code,
				"method tidak match: %s %s", r.method, r.path)
			assert.NotEqual(t, http.StatusNotFound, w.Code,
				"route tidak terdaftar: %s %s", r.method, r.path)
		})
	}
}

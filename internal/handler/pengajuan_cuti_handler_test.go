// internal/handler/pengajuan_cuti_handler_test.go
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
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// ==========================================
// 1. MOCK: PengajuanCutiService
// ==========================================

var _ service.PengajuanCutiService = (*MockPengajuanCutiService)(nil)

type MockPengajuanCutiService struct {
	mock.Mock
}

func (m *MockPengajuanCutiService) Create(
	ctx context.Context,
	req *dto.CreatePengajuanCutiRequest,
	createdBy int,
) (*dto.PengajuanCutiResponse, error) {
	args := m.Called(ctx, req, createdBy)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.PengajuanCutiResponse), args.Error(1)
}

func (m *MockPengajuanCutiService) GetAll(
	ctx context.Context,
	filter repository.PengajuanCutiFilter,
	page, limit int,
) (*dto.PengajuanCutiListResponse, error) {
	args := m.Called(ctx, filter, page, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.PengajuanCutiListResponse), args.Error(1)
}

func (m *MockPengajuanCutiService) GetByID(
	ctx context.Context,
	id int,
) (*dto.PengajuanCutiResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.PengajuanCutiResponse), args.Error(1)
}

func (m *MockPengajuanCutiService) Update(
	ctx context.Context,
	id int,
	req *dto.UpdatePengajuanCutiRequest,
) (*dto.PengajuanCutiResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.PengajuanCutiResponse), args.Error(1)
}

func (m *MockPengajuanCutiService) Delete(
	ctx context.Context,
	id, deletedBy int,
) error {
	args := m.Called(ctx, id, deletedBy)
	return args.Error(0)
}

func (m *MockPengajuanCutiService) Submit(ctx context.Context, id int, req *dto.SubmitDokumenRequest, actor service.CutiActor) (*dto.PengajuanCutiResponse, error) {
	args := m.Called(ctx, id, req, actor)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.PengajuanCutiResponse), args.Error(1)
}

func (m *MockPengajuanCutiService) ReturnToDraft(ctx context.Context, id int, req *dto.ReturnDokumenRequest, actor service.CutiActor) (*dto.PengajuanCutiResponse, error) {
	args := m.Called(ctx, id, req, actor)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.PengajuanCutiResponse), args.Error(1)
}

func (m *MockPengajuanCutiService) Publish(ctx context.Context, id int, req *dto.PublishNomorSuratRequest, actor service.CutiActor) (*dto.PengajuanCutiResponse, error) {
	args := m.Called(ctx, id, req, actor)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.PengajuanCutiResponse), args.Error(1)
}

func (m *MockPengajuanCutiService) Cancel(ctx context.Context, id int, req *dto.BatalDokumenRequest, actor service.CutiActor) (*dto.PengajuanCutiResponse, error) {
	args := m.Called(ctx, id, req, actor)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.PengajuanCutiResponse), args.Error(1)
}

func (m *MockPengajuanCutiService) GetPegawaiIDByUserID(
	ctx context.Context,
	userID int,
) (int, error) {
	args := m.Called(ctx, userID)
	return args.Int(0), args.Error(1)
}

// ==========================================
// 2. HELPERS
// ==========================================

// Context key — sesuaikan dengan handler.ContextKeyUserID (dari middleware/auth.go).
func withAuth(r *http.Request, userID int, role string) *http.Request {
	ctx := context.WithValue(r.Context(), handler.ContextKeyUserID, userID)
	ctx = context.WithValue(ctx, handler.ContextKeyRole, role)
	return r.WithContext(ctx)
}

func newTestPengajuanCutiHandler(svc *MockPengajuanCutiService) *handler.PengajuanCutiHandler {
	return handler.NewPengajuanCutiHandler(svc, validator.New())
}

func setupPengajuanCutiRouter(h *handler.PengajuanCutiHandler) *chi.Mux {
	r := chi.NewRouter()
	h.RegisterRoutes(r)
	return r
}

func jsonBody(t *testing.T, v interface{}) []byte {
	b, err := json.Marshal(v)
	assert.NoError(t, err)
	return b
}

// ✅ validCreateBody — helper: bikin body Create yang LOLOS validasi.
// Field required: PegawaiID, JenisCutiID, Alasan, TanggalMulai, TanggalSelesai,
// AlamatSelamaCuti, TeleponSelamaCuti, TanggalSurat.
func validCreateBody(pegawaiID, jenisCutiID int) dto.CreatePengajuanCutiRequest {
	return dto.CreatePengajuanCutiRequest{
		PegawaiID:         pegawaiID,
		JenisCutiID:       jenisCutiID,
		Alasan:            "Keperluan keluarga",
		TanggalMulai:      "2026-01-15",
		TanggalSelesai:    "2026-01-17",
		AlamatSelamaCuti:  "Jl. Contoh No. 1",
		TeleponSelamaCuti: "081234567890",
		TanggalSurat:      "2026-01-10",
	}
}

// ✅ validUpdateBody — helper: bikin body Update yang LOLOS validasi.
// Field required: JenisCutiID, Alasan, TanggalMulai, TanggalSelesai,
// AlamatSelamaCuti, TeleponSelamaCuti, TanggalSurat.
func validUpdateBody(jenisCutiID int) dto.UpdatePengajuanCutiRequest {
	return dto.UpdatePengajuanCutiRequest{
		JenisCutiID:       jenisCutiID,
		Alasan:            "Updated alasan",
		TanggalMulai:      "2026-01-15",
		TanggalSelesai:    "2026-01-17",
		AlamatSelamaCuti:  "Jl. Contoh No. 1",
		TeleponSelamaCuti: "081234567890",
		TanggalSurat:      "2026-01-10",
	}
}

// ==========================================
// 3. TEST: Create
// ==========================================

func TestPengajuanCutiHandler_Create(t *testing.T) {
	tests := []struct {
		name           string
		role           string
		userID         int
		body           interface{}
		mockSetup      func(*MockPengajuanCutiService)
		expectedStatus int
	}{
		{
			name:   "Happy Path - Admin boleh ajukan untuk siapa saja",
			role:   "admin",
			userID: 1,
			body:   validCreateBody(99, 1),
			mockSetup: func(m *MockPengajuanCutiService) {
				m.On("Create", mock.Anything, mock.Anything, 1).
					Return(&dto.PengajuanCutiResponse{ID: 1}, nil).Once()
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:   "Happy Path - Non-admin ajukan untuk diri sendiri",
			role:   "pegawai",
			userID: 5,
			body:   validCreateBody(10, 1),
			mockSetup: func(m *MockPengajuanCutiService) {
				m.On("GetPegawaiIDByUserID", mock.Anything, 5).
					Return(10, nil).Once()
				m.On("Create", mock.Anything, mock.Anything, 5).
					Return(&dto.PengajuanCutiResponse{ID: 1}, nil).Once()
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:   "Forbidden - Non-admin ajukan untuk orang lain",
			role:   "pegawai",
			userID: 5,
			body:   validCreateBody(99, 1),
			mockSetup: func(m *MockPengajuanCutiService) {
				m.On("GetPegawaiIDByUserID", mock.Anything, 5).
					Return(10, nil).Once()
			},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:   "Forbidden - Akun tidak terhubung ke pegawai",
			role:   "pegawai",
			userID: 5,
			body:   validCreateBody(10, 1),
			mockSetup: func(m *MockPengajuanCutiService) {
				m.On("GetPegawaiIDByUserID", mock.Anything, 5).
					Return(0, apperror.ErrNotFound).Once()
			},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "Invalid JSON",
			role:           "admin",
			userID:         1,
			body:           "{invalid",
			mockSetup:      func(m *MockPengajuanCutiService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Validasi gagal - body kosong",
			role:           "admin",
			userID:         1,
			body:           dto.CreatePengajuanCutiRequest{},
			mockSetup:      func(m *MockPengajuanCutiService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "Service error",
			role:   "admin",
			userID: 1,
			body:   validCreateBody(99, 1),
			mockSetup: func(m *MockPengajuanCutiService) {
				m.On("Create", mock.Anything, mock.Anything, 1).
					Return(nil, errors.New("db error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(MockPengajuanCutiService)
			tt.mockSetup(svc)

			h := newTestPengajuanCutiHandler(svc)
			router := setupPengajuanCutiRouter(h)

			var body []byte
			switch v := tt.body.(type) {
			case string:
				body = []byte(v)
			default:
				body = jsonBody(t, v)
			}

			req := httptest.NewRequest(http.MethodPost, "/cuti/", bytes.NewReader(body))
			req = withAuth(req, tt.userID, tt.role)
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code, "body: %s", w.Body.String())
			svc.AssertExpectations(t)
		})
	}
}

// ==========================================
// 4. TEST: GetAll
// ==========================================

func TestPengajuanCutiHandler_GetAll(t *testing.T) {
	tests := []struct {
		name           string
		role           string
		query          string
		mockSetup      func(*MockPengajuanCutiService)
		expectedStatus int
	}{
		{
			name:  "Happy Path - Admin, tanpa filter",
			role:  "admin",
			query: "",
			mockSetup: func(m *MockPengajuanCutiService) {
				m.On("GetAll", mock.Anything,
					repository.PengajuanCutiFilter{}, 1, 10,
				).Return(&dto.PengajuanCutiListResponse{
					Data: []dto.PengajuanCutiResponse{},
				}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:  "Happy Path - filter lengkap",
			role:  "admin",
			query: "?pegawai_id=10&jenis_cuti_id=1&status=pending&tanggal_dari=2026-01-01&tanggal_sampai=2026-12-31&search=budi&page=2&limit=25",
			mockSetup: func(m *MockPengajuanCutiService) {
				m.On("GetAll", mock.Anything, repository.PengajuanCutiFilter{
					PegawaiID:     10,
					JenisCutiID:   1,
					Status:        "pending",
					TanggalDari:   "2026-01-01",
					TanggalSampai: "2026-12-31",
					Search:        "budi",
				}, 2, 25).Return(&dto.PengajuanCutiListResponse{
					Data: []dto.PengajuanCutiResponse{},
				}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			// ✅ FIX: pakai "notanumber" → fallback ke default
			name:  "Boundary - query string invalid → fallback default",
			role:  "admin",
			query: "?pegawai_id=abc&page=xyz&limit=notanumber",
			mockSetup: func(m *MockPengajuanCutiService) {
				m.On("GetAll", mock.Anything,
					repository.PengajuanCutiFilter{}, 1, 10,
				).Return(&dto.PengajuanCutiListResponse{
					Data: []dto.PengajuanCutiResponse{},
				}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:  "Service error",
			role:  "admin",
			query: "",
			mockSetup: func(m *MockPengajuanCutiService) {
				m.On("GetAll", mock.Anything,
					repository.PengajuanCutiFilter{}, 1, 10,
				).Return(nil, errors.New("db error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(MockPengajuanCutiService)
			tt.mockSetup(svc)

			h := newTestPengajuanCutiHandler(svc)
			router := setupPengajuanCutiRouter(h)

			req := httptest.NewRequest(http.MethodGet, "/cuti/"+tt.query, nil)
			req = withAuth(req, 1, tt.role)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code, "body: %s", w.Body.String())
			svc.AssertExpectations(t)
		})
	}
}

// ==========================================
// 5. TEST: GetByID
// ==========================================

func TestPengajuanCutiHandler_GetByID(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		mockSetup      func(*MockPengajuanCutiService)
		expectedStatus int
	}{
		{
			name: "Happy Path",
			id:   "1",
			mockSetup: func(m *MockPengajuanCutiService) {
				m.On("GetByID", mock.Anything, 1).
					Return(&dto.PengajuanCutiResponse{ID: 1}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "ID bukan angka",
			id:             "abc",
			mockSetup:      func(m *MockPengajuanCutiService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Not Found",
			id:   "999",
			mockSetup: func(m *MockPengajuanCutiService) {
				m.On("GetByID", mock.Anything, 999).
					Return(nil, apperror.ErrNotFound).Once()
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(MockPengajuanCutiService)
			tt.mockSetup(svc)

			h := newTestPengajuanCutiHandler(svc)
			router := setupPengajuanCutiRouter(h)

			req := httptest.NewRequest(http.MethodGet, "/cuti/"+tt.id, nil)
			req = withAuth(req, 1, "admin")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code, "body: %s", w.Body.String())
			svc.AssertExpectations(t)
		})
	}
}

// ==========================================
// 6. TEST: Update
// ==========================================

func TestPengajuanCutiHandler_Update(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		role           string
		userID         int
		body           interface{}
		mockSetup      func(*MockPengajuanCutiService)
		expectedStatus int
	}{
		{
			name:   "Happy Path - Admin boleh update siapa saja",
			id:     "1",
			role:   "admin",
			userID: 1,
			body:   validUpdateBody(1),
			mockSetup: func(m *MockPengajuanCutiService) {
				m.On("Update", mock.Anything, 1, mock.Anything).
					Return(&dto.PengajuanCutiResponse{ID: 1}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:   "Happy Path - Non-admin update milik sendiri",
			id:     "1",
			role:   "pegawai",
			userID: 5,
			body:   validUpdateBody(1),
			mockSetup: func(m *MockPengajuanCutiService) {
				m.On("GetByID", mock.Anything, 1).
					Return(&dto.PengajuanCutiResponse{ID: 1, PegawaiID: 10}, nil).Once()
				m.On("GetPegawaiIDByUserID", mock.Anything, 5).
					Return(10, nil).Once()
				m.On("Update", mock.Anything, 1, mock.Anything).
					Return(&dto.PengajuanCutiResponse{ID: 1}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:   "Forbidden - Non-admin update milik orang lain",
			id:     "1",
			role:   "pegawai",
			userID: 5,
			body:   validUpdateBody(1),
			mockSetup: func(m *MockPengajuanCutiService) {
				m.On("GetByID", mock.Anything, 1).
					Return(&dto.PengajuanCutiResponse{ID: 1, PegawaiID: 99}, nil).Once()
				m.On("GetPegawaiIDByUserID", mock.Anything, 5).
					Return(10, nil).Once()
			},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:   "Forbidden - Akun tidak terhubung pegawai",
			id:     "1",
			role:   "pegawai",
			userID: 5,
			body:   validUpdateBody(1),
			mockSetup: func(m *MockPengajuanCutiService) {
				m.On("GetByID", mock.Anything, 1).
					Return(&dto.PengajuanCutiResponse{ID: 1, PegawaiID: 10}, nil).Once()
				m.On("GetPegawaiIDByUserID", mock.Anything, 5).
					Return(0, apperror.ErrNotFound).Once()
			},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:   "Not Found - GetByID error (non-admin)",
			id:     "999",
			role:   "pegawai",
			userID: 5,
			body:   validUpdateBody(1),
			mockSetup: func(m *MockPengajuanCutiService) {
				m.On("GetByID", mock.Anything, 999).
					Return(nil, apperror.ErrNotFound).Once()
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "ID bukan angka",
			id:             "abc",
			role:           "admin",
			userID:         1,
			body:           validUpdateBody(1),
			mockSetup:      func(m *MockPengajuanCutiService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Invalid JSON",
			id:             "1",
			role:           "admin",
			userID:         1,
			body:           "{invalid",
			mockSetup:      func(m *MockPengajuanCutiService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Validasi gagal - body kosong",
			id:             "1",
			role:           "admin",
			userID:         1,
			body:           dto.UpdatePengajuanCutiRequest{},
			mockSetup:      func(m *MockPengajuanCutiService) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(MockPengajuanCutiService)
			tt.mockSetup(svc)

			h := newTestPengajuanCutiHandler(svc)
			router := setupPengajuanCutiRouter(h)

			var body []byte
			switch v := tt.body.(type) {
			case string:
				body = []byte(v)
			default:
				body = jsonBody(t, v)
			}

			req := httptest.NewRequest(http.MethodPut, "/cuti/"+tt.id, bytes.NewReader(body))
			req = withAuth(req, tt.userID, tt.role)
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code, "body: %s", w.Body.String())
			svc.AssertExpectations(t)
		})
	}
}

// ==========================================
// 7. TEST: Delete
// ==========================================

func TestPengajuanCutiHandler_Delete(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		role           string
		userID         int
		mockSetup      func(*MockPengajuanCutiService)
		expectedStatus int
	}{
		{
			name:   "Happy Path - Admin boleh hapus siapa saja",
			id:     "1",
			role:   "admin",
			userID: 1,
			mockSetup: func(m *MockPengajuanCutiService) {
				m.On("Delete", mock.Anything, 1, 1).Return(nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:   "Happy Path - Non-admin hapus milik sendiri",
			id:     "1",
			role:   "pegawai",
			userID: 5,
			mockSetup: func(m *MockPengajuanCutiService) {
				m.On("GetByID", mock.Anything, 1).
					Return(&dto.PengajuanCutiResponse{ID: 1, PegawaiID: 10}, nil).Once()
				m.On("GetPegawaiIDByUserID", mock.Anything, 5).
					Return(10, nil).Once()
				m.On("Delete", mock.Anything, 1, 5).Return(nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:   "Forbidden - Non-admin hapus milik orang lain",
			id:     "1",
			role:   "pegawai",
			userID: 5,
			mockSetup: func(m *MockPengajuanCutiService) {
				m.On("GetByID", mock.Anything, 1).
					Return(&dto.PengajuanCutiResponse{ID: 1, PegawaiID: 99}, nil).Once()
				m.On("GetPegawaiIDByUserID", mock.Anything, 5).
					Return(10, nil).Once()
			},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:   "Forbidden - Akun tidak terhubung",
			id:     "1",
			role:   "pegawai",
			userID: 5,
			mockSetup: func(m *MockPengajuanCutiService) {
				m.On("GetByID", mock.Anything, 1).
					Return(&dto.PengajuanCutiResponse{ID: 1, PegawaiID: 10}, nil).Once()
				m.On("GetPegawaiIDByUserID", mock.Anything, 5).
					Return(0, apperror.ErrNotFound).Once()
			},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "ID bukan angka",
			id:             "abc",
			role:           "admin",
			userID:         1,
			mockSetup:      func(m *MockPengajuanCutiService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "Not Found",
			id:     "999",
			role:   "admin",
			userID: 1,
			mockSetup: func(m *MockPengajuanCutiService) {
				m.On("Delete", mock.Anything, 999, 1).
					Return(apperror.ErrNotFound).Once()
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(MockPengajuanCutiService)
			tt.mockSetup(svc)

			h := newTestPengajuanCutiHandler(svc)
			router := setupPengajuanCutiRouter(h)

			req := httptest.NewRequest(http.MethodDelete, "/cuti/"+tt.id, nil)
			req = withAuth(req, tt.userID, tt.role)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code, "body: %s", w.Body.String())
			svc.AssertExpectations(t)
		})
	}
}

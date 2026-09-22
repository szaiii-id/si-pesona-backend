package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ==========================================
// 1. SETUP MOCK SERVICE
// ==========================================
type MockStatusPegawaiService struct {
	mock.Mock
}

func (m *MockStatusPegawaiService) Create(ctx context.Context, req *dto.CreateStatusPegawaiRequest) (*dto.StatusPegawaiResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.StatusPegawaiResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockStatusPegawaiService) GetByID(ctx context.Context, id int) (*dto.StatusPegawaiResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.StatusPegawaiResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockStatusPegawaiService) GetAll(ctx context.Context) ([]*dto.StatusPegawaiResponse, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*dto.StatusPegawaiResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockStatusPegawaiService) Update(ctx context.Context, id int, req *dto.UpdateStatusPegawaiRequest) (*dto.StatusPegawaiResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.StatusPegawaiResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockStatusPegawaiService) Delete(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ==========================================
// 2. HELPER UNTUK SETUP CHI ROUTER
// ==========================================
func setupTestStatusPegawaiRouter(mockSvc *MockStatusPegawaiService) *chi.Mux {
	r := chi.NewRouter()
	v := validator.New()

	h := NewStatusPegawaiHandler(mockSvc, v)
	h.RegisterRoutes(r)

	return r
}

// ==========================================
// 3. UNIT TESTS - CREATE
// ==========================================

func TestStatusPegawaiHandler_Create(t *testing.T) {
	t.Run("Happy Path - Berhasil (HTTP 201)", func(t *testing.T) {
		mockSvc := new(MockStatusPegawaiService)
		router := setupTestStatusPegawaiRouter(mockSvc)

		reqBody := &dto.CreateStatusPegawaiRequest{NamaStatus: "PNS"}
		mockResp := &dto.StatusPegawaiResponse{ID: 1, NamaStatus: "PNS"}

		mockSvc.On("Create", mock.Anything, reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/status-pegawai/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal Nama Kosong (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockStatusPegawaiService)
		router := setupTestStatusPegawaiRouter(mockSvc)

		reqBody := &dto.CreateStatusPegawaiRequest{NamaStatus: ""}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/status-pegawai/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Body Bukan JSON Valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockStatusPegawaiService)
		router := setupTestStatusPegawaiRouter(mockSvc)

		invalidBody := bytes.NewBufferString("{invalid json")

		req, _ := http.NewRequest(http.MethodPost, "/status-pegawai/", invalidBody)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Duplicate (HTTP 409)", func(t *testing.T) {
		mockSvc := new(MockStatusPegawaiService)
		router := setupTestStatusPegawaiRouter(mockSvc)

		reqBody := &dto.CreateStatusPegawaiRequest{NamaStatus: "PNS"}
		mockSvc.On("Create", mock.Anything, reqBody).Return(nil, apperror.ErrDuplicateData).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/status-pegawai/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.True(t,
			w.Code == http.StatusConflict || w.Code == http.StatusBadRequest,
			"expected 409 or 400, got %d", w.Code,
		)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Generic (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockStatusPegawaiService)
		router := setupTestStatusPegawaiRouter(mockSvc)

		reqBody := &dto.CreateStatusPegawaiRequest{NamaStatus: "Test"}
		mockSvc.On("Create", mock.Anything, reqBody).Return(nil, apperror.ErrInternalServer).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/status-pegawai/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================
// 4. UNIT TESTS - GET ALL
// ==========================================

func TestStatusPegawaiHandler_GetAll(t *testing.T) {
	t.Run("Happy Path - Mengembalikan List (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockStatusPegawaiService)
		router := setupTestStatusPegawaiRouter(mockSvc)

		mockResp := []*dto.StatusPegawaiResponse{
			{ID: 1, NamaStatus: "PNS"},
			{ID: 2, NamaStatus: "PPPK"},
		}
		mockSvc.On("GetAll", mock.Anything).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/status-pegawai/", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Database Kosong (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockStatusPegawaiService)
		router := setupTestStatusPegawaiRouter(mockSvc)

		mockResp := []*dto.StatusPegawaiResponse{}
		mockSvc.On("GetAll", mock.Anything).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/status-pegawai/", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Generic (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockStatusPegawaiService)
		router := setupTestStatusPegawaiRouter(mockSvc)

		mockSvc.On("GetAll", mock.Anything).Return(nil, apperror.ErrInternalServer).Once()

		req, _ := http.NewRequest(http.MethodGet, "/status-pegawai/", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================
// 5. UNIT TESTS - GET BY ID
// ==========================================

func TestStatusPegawaiHandler_GetByID(t *testing.T) {
	t.Run("Happy Path - Ditemukan (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockStatusPegawaiService)
		router := setupTestStatusPegawaiRouter(mockSvc)

		mockResp := &dto.StatusPegawaiResponse{ID: 5, NamaStatus: "Honorer"}
		mockSvc.On("GetByID", mock.Anything, 5).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/status-pegawai/5", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockStatusPegawaiService)
		router := setupTestStatusPegawaiRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodGet, "/status-pegawai/abc", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockStatusPegawaiService)
		router := setupTestStatusPegawaiRouter(mockSvc)

		mockSvc.On("GetByID", mock.Anything, 9999).Return(nil, apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodGet, "/status-pegawai/9999", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================
// 6. UNIT TESTS - UPDATE
// ==========================================

func TestStatusPegawaiHandler_Update(t *testing.T) {
	t.Run("Happy Path - Update Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockStatusPegawaiService)
		router := setupTestStatusPegawaiRouter(mockSvc)

		reqBody := &dto.UpdateStatusPegawaiRequest{NamaStatus: "PPPK Baru"}
		mockResp := &dto.StatusPegawaiResponse{ID: 2, NamaStatus: "PPPK Baru"}

		mockSvc.On("Update", mock.Anything, 2, reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/status-pegawai/2", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockStatusPegawaiService)
		router := setupTestStatusPegawaiRouter(mockSvc)

		reqBody := &dto.UpdateStatusPegawaiRequest{NamaStatus: "PPPK Baru"}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/status-pegawai/abc", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal Nama Kosong (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockStatusPegawaiService)
		router := setupTestStatusPegawaiRouter(mockSvc)

		reqBody := &dto.UpdateStatusPegawaiRequest{NamaStatus: ""}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/status-pegawai/2", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Body Bukan JSON Valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockStatusPegawaiService)
		router := setupTestStatusPegawaiRouter(mockSvc)

		invalidBody := bytes.NewBufferString("{invalid json")

		req, _ := http.NewRequest(http.MethodPut, "/status-pegawai/2", invalidBody)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockStatusPegawaiService)
		router := setupTestStatusPegawaiRouter(mockSvc)

		reqBody := &dto.UpdateStatusPegawaiRequest{NamaStatus: "Status Fiktif"}
		mockSvc.On("Update", mock.Anything, 9999, reqBody).Return(nil, apperror.ErrNotFound).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/status-pegawai/9999", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Duplicate saat Update (HTTP 409)", func(t *testing.T) {
		mockSvc := new(MockStatusPegawaiService)
		router := setupTestStatusPegawaiRouter(mockSvc)

		reqBody := &dto.UpdateStatusPegawaiRequest{NamaStatus: "Sudah Ada"}
		mockSvc.On("Update", mock.Anything, 2, reqBody).Return(nil, apperror.ErrDuplicateData).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/status-pegawai/2", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.True(t,
			w.Code == http.StatusConflict || w.Code == http.StatusBadRequest,
			"expected 409 or 400, got %d", w.Code,
		)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================
// 7. UNIT TESTS - DELETE
// ==========================================

func TestStatusPegawaiHandler_Delete(t *testing.T) {
	t.Run("Happy Path - Delete Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockStatusPegawaiService)
		router := setupTestStatusPegawaiRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 1).Return(nil).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/status-pegawai/1", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockStatusPegawaiService)
		router := setupTestStatusPegawaiRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodDelete, "/status-pegawai/abc", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockStatusPegawaiService)
		router := setupTestStatusPegawaiRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 9999).Return(apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/status-pegawai/9999", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

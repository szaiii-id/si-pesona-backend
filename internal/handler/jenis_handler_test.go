package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"si-pesona-backend/internal/dto" // Sesuaikan dengan module path Anda

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ==========================================
// 1. SETUP MOCK SERVICE
// ==========================================
type MockJenisService struct {
	mock.Mock
}

func (m *MockJenisService) Create(ctx context.Context, req *dto.JenisRequest) (*dto.JenisResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.JenisResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisService) GetByID(ctx context.Context, id int) (*dto.JenisResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.JenisResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisService) GetAll(ctx context.Context) ([]*dto.JenisResponse, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*dto.JenisResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisService) Update(ctx context.Context, id int, req *dto.JenisRequest) (*dto.JenisResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.JenisResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisService) Delete(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ==========================================
// 2. HELPER UNTUK SETUP CHI ROUTER
// ==========================================
func setupTestJenisRouter(mockSvc *MockJenisService) *chi.Mux {
	r := chi.NewRouter()
	v := validator.New()

	h := NewJenisHandler(mockSvc, v)
	h.RegisterRoutes(r)

	return r
}

// ==========================================
// 3. UNIT TESTS
// ==========================================

func TestJenisHandler_Create(t *testing.T) {
	t.Run("Happy Path - Berhasil (HTTP 201)", func(t *testing.T) {
		mockSvc := new(MockJenisService)
		router := setupTestJenisRouter(mockSvc)

		reqBody := &dto.JenisRequest{NamaJenis: "Struktural"}
		mockResp := &dto.JenisResponse{ID: 1, NamaJenis: "Struktural"}

		// Expectation: Service dipanggil tepat 1x
		mockSvc.On("Create", mock.Anything, reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/jenis", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockJenisService)
		router := setupTestJenisRouter(mockSvc)

		// Behavioral: Service HARUS TIDAK dipanggil karena validasi gagal duluan
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)

		// Kirim request kosong (karena NamaJenis di-tag dengan validate:"required")
		reqBody := &dto.JenisRequest{NamaJenis: ""}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/jenis", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

func TestJenisHandler_GetByID(t *testing.T) {
	t.Run("Happy Path - Ditemukan (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockJenisService)
		router := setupTestJenisRouter(mockSvc)

		mockResp := &dto.JenisResponse{ID: 5, NamaJenis: "JFU"}
		mockSvc.On("GetByID", mock.Anything, 5).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/jenis/5", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400/Invalid Input)", func(t *testing.T) {
		mockSvc := new(MockJenisService)
		router := setupTestJenisRouter(mockSvc)

		mockSvc.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)

		req, _ := http.NewRequest(http.MethodGet, "/jenis/abc", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// Karena parse int gagal (Atoi), handler melempar apperror.ErrInvalidInput
		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

func TestJenisHandler_Update(t *testing.T) {
	t.Run("Happy Path - Update Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockJenisService)
		router := setupTestJenisRouter(mockSvc)

		reqBody := &dto.JenisRequest{NamaJenis: "Honorer Baru"}
		mockResp := &dto.JenisResponse{ID: 2, NamaJenis: "Honorer Baru"}

		mockSvc.On("Update", mock.Anything, 2, reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/jenis/2", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

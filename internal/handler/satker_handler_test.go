package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"si-pesona-backend/internal/dto"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ==========================================
// 1. SETUP MOCK SERVICE
// ==========================================
type MockSatkerService struct {
	mock.Mock
}

func (m *MockSatkerService) Create(ctx context.Context, req *dto.CreateSatkerRequest) (*dto.SatkerResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.SatkerResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockSatkerService) GetByID(ctx context.Context, id int64) (*dto.SatkerResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.SatkerResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockSatkerService) GetAll(ctx context.Context) ([]*dto.SatkerResponse, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*dto.SatkerResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockSatkerService) Update(ctx context.Context, id int64, req *dto.UpdateSatkerRequest) (*dto.SatkerResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.SatkerResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockSatkerService) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ==========================================
// 2. HELPER UNTUK SETUP CHI ROUTER
// ==========================================
func setupTestRouter(mockSvc *MockSatkerService) *chi.Mux {
	r := chi.NewRouter()
	v := validator.New()

	h := NewSatkerHandler(mockSvc, v)
	h.RegisterRoutes(r)

	return r
}

// ==========================================
// 3. UNIT TESTS
// ==========================================

func TestSatkerHandler_Create(t *testing.T) {
	t.Run("Happy Path - Berhasil (HTTP 201)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestRouter(mockSvc)

		reqBody := &dto.CreateSatkerRequest{NamaSatuanKerja: "Dinas Pendidikan"}
		mockResp := &dto.SatkerResponse{ID: 1, NamaSatuanKerja: "Dinas Pendidikan"}

		// Expectation: Service dipanggil tepat 1x
		mockSvc.On("Create", mock.Anything, reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/satker", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestRouter(mockSvc)

		// Behavioral: Service HARUS TIDAK dipanggil karena validasi gagal duluan
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)

		// Kirim request kosong (asumsi NamaSatuanKerja itu required di struct DTO)
		reqBody := &dto.CreateSatkerRequest{NamaSatuanKerja: ""}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/satker", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

func TestSatkerHandler_GetByID(t *testing.T) {
	t.Run("Happy Path - Ditemukan (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestRouter(mockSvc)

		mockResp := &dto.SatkerResponse{ID: 5, NamaSatuanKerja: "Dinas Sosial"}
		mockSvc.On("GetByID", mock.Anything, int64(5)).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/satker/5", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400/Invalid Input)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestRouter(mockSvc)

		mockSvc.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)

		req, _ := http.NewRequest(http.MethodGet, "/satker/abc", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// Karena parse int gagal, handler melempar apperror.ErrInvalidInput
		// Pastikan utils response.Error Anda mengubah ErrInvalidInput menjadi 400 Bad Request
		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

func TestSatkerHandler_Update(t *testing.T) {
	t.Run("Happy Path - Update Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestRouter(mockSvc)

		reqBody := &dto.UpdateSatkerRequest{NamaSatuanKerja: "Dinas Baru"}
		mockResp := &dto.SatkerResponse{ID: 2, NamaSatuanKerja: "Dinas Baru"}

		mockSvc.On("Update", mock.Anything, int64(2), reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/satker/2", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

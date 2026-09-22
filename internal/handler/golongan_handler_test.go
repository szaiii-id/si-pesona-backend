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
type MockGolonganService struct {
	mock.Mock
}

func (m *MockGolonganService) Create(ctx context.Context, req *dto.CreateGolonganRequest) (*dto.GolonganResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.GolonganResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockGolonganService) GetByID(ctx context.Context, id int) (*dto.GolonganResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.GolonganResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockGolonganService) GetAll(ctx context.Context) ([]*dto.GolonganResponse, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*dto.GolonganResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockGolonganService) Update(ctx context.Context, id int, req *dto.UpdateGolonganRequest) (*dto.GolonganResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.GolonganResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockGolonganService) Delete(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ==========================================
// 2. HELPER UNTUK SETUP CHI ROUTER
// ==========================================
func setupTestGolonganRouter(mockSvc *MockGolonganService) *chi.Mux {
	r := chi.NewRouter()
	v := validator.New()

	h := NewGolonganHandler(mockSvc, v)
	h.RegisterRoutes(r)

	return r
}

// ==========================================
// 3. UNIT TESTS - CREATE
// ==========================================

func TestGolonganHandler_Create(t *testing.T) {
	t.Run("Happy Path - Berhasil (HTTP 201)", func(t *testing.T) {
		mockSvc := new(MockGolonganService)
		router := setupTestGolonganRouter(mockSvc)

		reqBody := &dto.CreateGolonganRequest{
			Kategori:    "PNS",
			KodeRuang:   "III/a",
			NamaPangkat: "Penata Muda",
			Keterangan:  "",
		}
		mockResp := &dto.GolonganResponse{
			ID: 1, Kategori: "PNS", KodeRuang: "III/a",
			NamaPangkat: "Penata Muda", Keterangan: "",
		}

		mockSvc.On("Create", mock.Anything, reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/golongan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockGolonganService)
		router := setupTestGolonganRouter(mockSvc)

		// Kategori kosong (tag validate:"required")
		reqBody := &dto.CreateGolonganRequest{
			Kategori:    "",
			KodeRuang:   "III/a",
			NamaPangkat: "Penata Muda",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/golongan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - KodeRuang Kosong (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockGolonganService)
		router := setupTestGolonganRouter(mockSvc)

		reqBody := &dto.CreateGolonganRequest{
			Kategori:    "PNS",
			KodeRuang:   "", // validate:"required" gagal
			NamaPangkat: "Penata Muda",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/golongan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Body Bukan JSON Valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockGolonganService)
		router := setupTestGolonganRouter(mockSvc)

		invalidBody := bytes.NewBufferString("{invalid json")

		req, _ := http.NewRequest(http.MethodPost, "/golongan/", invalidBody)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Duplicate (HTTP 409/400)", func(t *testing.T) {
		mockSvc := new(MockGolonganService)
		router := setupTestGolonganRouter(mockSvc)

		reqBody := &dto.CreateGolonganRequest{
			Kategori: "PNS", KodeRuang: "III/a", NamaPangkat: "Penata",
		}
		mockSvc.On("Create", mock.Anything, reqBody).Return(nil, apperror.ErrDuplicateData).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/golongan/", bytes.NewBuffer(body))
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
// 4. UNIT TESTS - GET ALL
// ==========================================

func TestGolonganHandler_GetAll(t *testing.T) {
	t.Run("Happy Path - Mengembalikan List Golongan (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockGolonganService)
		router := setupTestGolonganRouter(mockSvc)

		mockResp := []*dto.GolonganResponse{
			{ID: 1, Kategori: "PNS", KodeRuang: "I/a", NamaPangkat: "Juru Muda"},
			{ID: 2, Kategori: "PNS", KodeRuang: "I/b", NamaPangkat: "Juru Muda Tingkat I"},
		}
		mockSvc.On("GetAll", mock.Anything).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/golongan/", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Database Kosong (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockGolonganService)
		router := setupTestGolonganRouter(mockSvc)

		mockResp := []*dto.GolonganResponse{}
		mockSvc.On("GetAll", mock.Anything).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/golongan/", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Generic (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockGolonganService)
		router := setupTestGolonganRouter(mockSvc)

		mockSvc.On("GetAll", mock.Anything).Return(nil, apperror.ErrInternalServer).Once()

		req, _ := http.NewRequest(http.MethodGet, "/golongan/", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.True(t,
			w.Code == http.StatusInternalServerError || w.Code == http.StatusBadRequest,
			"expected 500 or 400, got %d", w.Code,
		)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================
// 5. UNIT TESTS - GET BY ID
// ==========================================

func TestGolonganHandler_GetByID(t *testing.T) {
	t.Run("Happy Path - Ditemukan (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockGolonganService)
		router := setupTestGolonganRouter(mockSvc)

		mockResp := &dto.GolonganResponse{
			ID: 5, Kategori: "PNS", KodeRuang: "III/a",
			NamaPangkat: "Penata Muda",
		}
		mockSvc.On("GetByID", mock.Anything, 5).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/golongan/5", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockGolonganService)
		router := setupTestGolonganRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodGet, "/golongan/abc", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockGolonganService)
		router := setupTestGolonganRouter(mockSvc)

		mockSvc.On("GetByID", mock.Anything, 9999).Return(nil, apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodGet, "/golongan/9999", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================
// 6. UNIT TESTS - UPDATE
// ==========================================

func TestGolonganHandler_Update(t *testing.T) {
	t.Run("Happy Path - Update Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockGolonganService)
		router := setupTestGolonganRouter(mockSvc)

		reqBody := &dto.UpdateGolonganRequest{
			Kategori: "PNS", KodeRuang: "III/b", NamaPangkat: "Penata Muda Tingkat I",
		}
		mockResp := &dto.GolonganResponse{
			ID: 2, Kategori: "PNS", KodeRuang: "III/b", NamaPangkat: "Penata Muda Tingkat I",
		}

		mockSvc.On("Update", mock.Anything, 2, reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/golongan/2", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockGolonganService)
		router := setupTestGolonganRouter(mockSvc)

		reqBody := &dto.UpdateGolonganRequest{
			Kategori: "PNS", KodeRuang: "III/b", NamaPangkat: "Penata",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/golongan/abc", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal Kategori Kosong (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockGolonganService)
		router := setupTestGolonganRouter(mockSvc)

		reqBody := &dto.UpdateGolonganRequest{
			Kategori: "", KodeRuang: "III/a", NamaPangkat: "Penata",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/golongan/2", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Body Bukan JSON Valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockGolonganService)
		router := setupTestGolonganRouter(mockSvc)

		invalidBody := bytes.NewBufferString("{invalid json")

		req, _ := http.NewRequest(http.MethodPut, "/golongan/2", invalidBody)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockGolonganService)
		router := setupTestGolonganRouter(mockSvc)

		reqBody := &dto.UpdateGolonganRequest{
			Kategori: "PNS", KodeRuang: "XX", NamaPangkat: "Fiktif",
		}
		mockSvc.On("Update", mock.Anything, 9999, reqBody).Return(nil, apperror.ErrNotFound).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/golongan/9999", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================
// 7. UNIT TESTS - DELETE
// ==========================================

func TestGolonganHandler_Delete(t *testing.T) {
	t.Run("Happy Path - Delete Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockGolonganService)
		router := setupTestGolonganRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 1).Return(nil).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/golongan/1", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockGolonganService)
		router := setupTestGolonganRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodDelete, "/golongan/abc", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockGolonganService)
		router := setupTestGolonganRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 9999).Return(apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/golongan/9999", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

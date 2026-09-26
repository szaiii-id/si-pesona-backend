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
func setupTestSatkerRouter(mockSvc *MockSatkerService) *chi.Mux {
	r := chi.NewRouter()
	v := validator.New()

	h := NewSatkerHandler(mockSvc, v)
	h.RegisterRoutes(r)

	return r
}

// ==========================================
// 3. UNIT TESTS - CREATE
// ==========================================

func TestSatkerHandler_Create(t *testing.T) {
	t.Run("Happy Path - Berhasil (HTTP 201)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		reqBody := &dto.CreateSatkerRequest{NamaSatuanKerja: "Dinas Pendidikan"}
		mockResp := &dto.SatkerResponse{ID: 1, NamaSatuanKerja: "Dinas Pendidikan"}

		mockSvc.On("Create", mock.Anything, reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/satker/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Berhasil dengan Alias (HTTP 201)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		reqBody := &dto.CreateSatkerRequest{
			NamaSatuanKerja: "Sub Bagian Umum dan Kepegawaian",
			Alias:           "Unpeg",
		}
		mockResp := &dto.SatkerResponse{
			ID:              1,
			NamaSatuanKerja: "Sub Bagian Umum dan Kepegawaian",
			Alias:           "Unpeg",
		}

		mockSvc.On("Create", mock.Anything, reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/satker/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Berhasil tanpa Alias (HTTP 201)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		reqBody := &dto.CreateSatkerRequest{
			NamaSatuanKerja: "Dinas Kesehatan",
			Alias:           "",
		}
		mockResp := &dto.SatkerResponse{
			ID:              2,
			NamaSatuanKerja: "Dinas Kesehatan",
			Alias:           "",
		}

		mockSvc.On("Create", mock.Anything, reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/satker/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal Nama Kosong (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		reqBody := &dto.CreateSatkerRequest{NamaSatuanKerja: ""}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/satker/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal Alias Terlalu Panjang (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		// Alias > 50 char (validate:"omitempty,max=50")
		longAlias := ""
		for i := 0; i < 60; i++ {
			longAlias += "x"
		}

		reqBody := &dto.CreateSatkerRequest{
			NamaSatuanKerja: "Dinas Test",
			Alias:           longAlias,
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/satker/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Body Bukan JSON Valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		invalidBody := bytes.NewBufferString("{invalid json")

		req, _ := http.NewRequest(http.MethodPost, "/satker/", invalidBody)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Duplicate (HTTP 409/400)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		reqBody := &dto.CreateSatkerRequest{NamaSatuanKerja: "Dinas Duplikat"}
		mockSvc.On("Create", mock.Anything, reqBody).Return(nil, apperror.ErrDuplicateData).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/satker/", bytes.NewBuffer(body))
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

func TestSatkerHandler_GetAll(t *testing.T) {
	t.Run("Happy Path - Mengembalikan List Satker (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		mockResp := []*dto.SatkerResponse{
			{ID: 1, NamaSatuanKerja: "Dinas Pendidikan"},
			{ID: 2, NamaSatuanKerja: "Dinas Sosial"},
		}
		mockSvc.On("GetAll", mock.Anything).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/satker/", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - List dengan Alias (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		mockResp := []*dto.SatkerResponse{
			{ID: 1, NamaSatuanKerja: "Dinas Pariwisata", Alias: "Disparda"},
			{ID: 2, NamaSatuanKerja: "Sekretariat", Alias: "Sekret"},
		}
		mockSvc.On("GetAll", mock.Anything).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/satker/", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Database Kosong (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		mockResp := []*dto.SatkerResponse{}
		mockSvc.On("GetAll", mock.Anything).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/satker/", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Generic (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		mockSvc.On("GetAll", mock.Anything).Return(nil, apperror.ErrInternalServer).Once()

		req, _ := http.NewRequest(http.MethodGet, "/satker/", nil)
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

func TestSatkerHandler_GetByID(t *testing.T) {
	t.Run("Happy Path - Ditemukan (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		mockResp := &dto.SatkerResponse{ID: 5, NamaSatuanKerja: "Dinas Sosial"}
		mockSvc.On("GetByID", mock.Anything, int64(5)).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/satker/5", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Ditemukan dengan Alias (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		mockResp := &dto.SatkerResponse{
			ID:              5,
			NamaSatuanKerja: "Dinas Pariwisata",
			Alias:           "Disparda",
		}
		mockSvc.On("GetByID", mock.Anything, int64(5)).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/satker/5", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodGet, "/satker/abc", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		mockSvc.On("GetByID", mock.Anything, int64(9999)).Return(nil, apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodGet, "/satker/9999", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================
// 6. UNIT TESTS - UPDATE
// ==========================================

func TestSatkerHandler_Update(t *testing.T) {
	t.Run("Happy Path - Update Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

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

	t.Run("Happy Path - Update Alias Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		reqBody := &dto.UpdateSatkerRequest{
			NamaSatuanKerja: "Dinas Pariwisata",
			Alias:           "Disparda-Baru",
		}
		mockResp := &dto.SatkerResponse{
			ID:              2,
			NamaSatuanKerja: "Dinas Pariwisata",
			Alias:           "Disparda-Baru",
		}

		mockSvc.On("Update", mock.Anything, int64(2), reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/satker/2", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		reqBody := &dto.UpdateSatkerRequest{NamaSatuanKerja: "Dinas Baru"}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/satker/abc", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal Nama Kosong (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		reqBody := &dto.UpdateSatkerRequest{NamaSatuanKerja: ""}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/satker/2", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Body Bukan JSON Valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		invalidBody := bytes.NewBufferString("{invalid json")

		req, _ := http.NewRequest(http.MethodPut, "/satker/2", invalidBody)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		reqBody := &dto.UpdateSatkerRequest{NamaSatuanKerja: "Satker Fiktif"}
		mockSvc.On("Update", mock.Anything, int64(9999), reqBody).Return(nil, apperror.ErrNotFound).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/satker/9999", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================
// 7. UNIT TESTS - DELETE
// ==========================================

func TestSatkerHandler_Delete(t *testing.T) {
	t.Run("Happy Path - Delete Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, int64(1)).Return(nil).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/satker/1", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodDelete, "/satker/abc", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, int64(9999)).Return(apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/satker/9999", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

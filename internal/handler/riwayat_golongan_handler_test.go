package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/handler"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ==========================================================================
// 1. MOCK SERVICE
// ==========================================================================
type MockRiwayatGolonganService struct {
	mock.Mock
}

func (m *MockRiwayatGolonganService) Create(ctx context.Context, pegawaiID int, req *dto.CreateRiwayatGolonganRequest) (*dto.RiwayatGolonganResponse, error) {
	args := m.Called(ctx, pegawaiID, req)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.RiwayatGolonganResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockRiwayatGolonganService) GetByPegawaiID(ctx context.Context, pegawaiID int) ([]*dto.RiwayatGolonganResponse, error) {
	args := m.Called(ctx, pegawaiID)
	if args.Get(0) != nil {
		return args.Get(0).([]*dto.RiwayatGolonganResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockRiwayatGolonganService) GetByID(ctx context.Context, id int) (*dto.RiwayatGolonganResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.RiwayatGolonganResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockRiwayatGolonganService) Update(ctx context.Context, id int, req *dto.UpdateRiwayatGolonganRequest) (*dto.RiwayatGolonganResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.RiwayatGolonganResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockRiwayatGolonganService) Delete(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ==========================================================================
// 2. HELPER: SETUP ROUTER
// ==========================================================================
func setupTestRiwayatGolonganRouter(mockSvc *MockRiwayatGolonganService) *chi.Mux {
	r := chi.NewRouter()
	v := validator.New()

	h := handler.NewRiwayatGolonganHandler(mockSvc, v)
	h.RegisterRoutes(r)

	return r
}

// ==========================================================================
// 3. UNIT TESTS - CREATE
// ==========================================================================
func TestRiwayatGolonganHandler_Create(t *testing.T) {
	t.Run("Happy Path - Berhasil (HTTP 201)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		reqBody := &dto.CreateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "2020-01-15",
			NomorSK:     "SK/001",
			IsActive:    true,
		}
		mockResp := &dto.RiwayatGolonganResponse{
			ID: 1, PegawaiID: 10, GolonganID: 5,
			GolonganKategori: "PNS", IsActive: true,
		}

		mockSvc.On("Create", mock.Anything, 10, reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/pegawai/10/riwayat-golongan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - pegawaiID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		reqBody := &dto.CreateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "2020-01-15",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/pegawai/abc/riwayat-golongan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal GolonganID Nol (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		reqBody := &dto.CreateRiwayatGolonganRequest{
			GolonganID:  0, // required,min=1 gagal
			TMTGolongan: "2020-01-15",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/pegawai/10/riwayat-golongan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal TMTGolongan Kosong (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		reqBody := &dto.CreateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "", // required gagal
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/pegawai/10/riwayat-golongan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Body Bukan JSON Valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		invalidBody := bytes.NewBufferString("{invalid json")

		req, _ := http.NewRequest(http.MethodPost, "/pegawai/10/riwayat-golongan/", invalidBody)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Pegawai Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		reqBody := &dto.CreateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "2020-01-15",
		}
		mockSvc.On("Create", mock.Anything, 9999, reqBody).
			Return(nil, apperror.ErrNotFound).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/pegawai/9999/riwayat-golongan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Duplicate (HTTP 409/400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		reqBody := &dto.CreateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "2020-01-15",
		}
		mockSvc.On("Create", mock.Anything, 10, reqBody).
			Return(nil, apperror.ErrDuplicateData).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/pegawai/10/riwayat-golongan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.True(t,
			w.Code == http.StatusConflict || w.Code == http.StatusBadRequest,
			"expected 409 or 400, got %d", w.Code,
		)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Foreign Key Violation (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		reqBody := &dto.CreateRiwayatGolonganRequest{
			GolonganID:  99999,
			TMTGolongan: "2020-01-15",
		}
		mockSvc.On("Create", mock.Anything, 10, reqBody).
			Return(nil, apperror.ErrInvalidInput).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/pegawai/10/riwayat-golongan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Generic (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		reqBody := &dto.CreateRiwayatGolonganRequest{
			GolonganID:  5,
			TMTGolongan: "2020-01-15",
		}
		mockSvc.On("Create", mock.Anything, 10, reqBody).
			Return(nil, apperror.ErrInternalServer).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/pegawai/10/riwayat-golongan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================================================
// 4. UNIT TESTS - GET BY PEGAWAI ID
// ==========================================================================
func TestRiwayatGolonganHandler_GetByPegawaiID(t *testing.T) {
	t.Run("Happy Path - Ada Data (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		mockResp := []*dto.RiwayatGolonganResponse{
			{ID: 1, PegawaiID: 10, GolonganKodeRuang: "III/a", IsActive: false},
			{ID: 2, PegawaiID: 10, GolonganKodeRuang: "III/b", IsActive: true},
		}
		mockSvc.On("GetByPegawaiID", mock.Anything, 10).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/10/riwayat-golongan/", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Database Kosong (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		mockResp := []*dto.RiwayatGolonganResponse{}
		mockSvc.On("GetByPegawaiID", mock.Anything, 10).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/10/riwayat-golongan/", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - pegawaiID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/abc/riwayat-golongan/", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "GetByPegawaiID", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Pegawai Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		mockSvc.On("GetByPegawaiID", mock.Anything, 9999).
			Return(nil, apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/9999/riwayat-golongan/", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Generic (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		mockSvc.On("GetByPegawaiID", mock.Anything, 10).
			Return(nil, apperror.ErrInternalServer).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/10/riwayat-golongan/", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================================================
// 5. UNIT TESTS - GET BY ID
// ==========================================================================
func TestRiwayatGolonganHandler_GetByID(t *testing.T) {
	t.Run("Happy Path - Ditemukan (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		mockResp := &dto.RiwayatGolonganResponse{
			ID: 1, PegawaiID: 10,
			GolonganKategori: "PNS", GolonganKodeRuang: "III/a",
			TMTGolongan: time.Now(), IsActive: true,
		}
		mockSvc.On("GetByID", mock.Anything, 1).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/riwayat-golongan/1", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodGet, "/riwayat-golongan/abc", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Not Found (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		mockSvc.On("GetByID", mock.Anything, 9999).
			Return(nil, apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodGet, "/riwayat-golongan/9999", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Generic (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		mockSvc.On("GetByID", mock.Anything, 1).
			Return(nil, apperror.ErrInternalServer).Once()

		req, _ := http.NewRequest(http.MethodGet, "/riwayat-golongan/1", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================================================
// 6. UNIT TESTS - UPDATE
// ==========================================================================
func TestRiwayatGolonganHandler_Update(t *testing.T) {
	t.Run("Happy Path - Update Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		reqBody := &dto.UpdateRiwayatGolonganRequest{
			GolonganID:  6,
			TMTGolongan: "2021-06-01",
			IsActive:    true,
		}
		mockResp := &dto.RiwayatGolonganResponse{
			ID: 1, PegawaiID: 10, GolonganID: 6, IsActive: true,
		}

		mockSvc.On("Update", mock.Anything, 1, reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/riwayat-golongan/1", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		reqBody := &dto.UpdateRiwayatGolonganRequest{
			GolonganID:  6,
			TMTGolongan: "2021-06-01",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/riwayat-golongan/abc", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal GolonganID Nol (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		reqBody := &dto.UpdateRiwayatGolonganRequest{
			GolonganID:  0, // required,min=1 gagal
			TMTGolongan: "2021-06-01",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/riwayat-golongan/1", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal TMTGolongan Kosong (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		reqBody := &dto.UpdateRiwayatGolonganRequest{
			GolonganID:  6,
			TMTGolongan: "", // required gagal
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/riwayat-golongan/1", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Body Bukan JSON Valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		invalidBody := bytes.NewBufferString("{invalid json")

		req, _ := http.NewRequest(http.MethodPut, "/riwayat-golongan/1", invalidBody)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Not Found (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		reqBody := &dto.UpdateRiwayatGolonganRequest{
			GolonganID:  6,
			TMTGolongan: "2021-06-01",
		}
		mockSvc.On("Update", mock.Anything, 9999, reqBody).
			Return(nil, apperror.ErrNotFound).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/riwayat-golongan/9999", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Duplicate (HTTP 409/400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		reqBody := &dto.UpdateRiwayatGolonganRequest{
			GolonganID:  6,
			TMTGolongan: "2021-06-01",
		}
		mockSvc.On("Update", mock.Anything, 1, reqBody).
			Return(nil, apperror.ErrDuplicateData).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/riwayat-golongan/1", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.True(t,
			w.Code == http.StatusConflict || w.Code == http.StatusBadRequest,
			"expected 409 or 400, got %d", w.Code,
		)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================================================
// 7. UNIT TESTS - DELETE
// ==========================================================================
func TestRiwayatGolonganHandler_Delete(t *testing.T) {
	t.Run("Happy Path - Delete Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 1).Return(nil).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/riwayat-golongan/1", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodDelete, "/riwayat-golongan/abc", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Not Found (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 9999).
			Return(apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/riwayat-golongan/9999", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Riwayat Aktif Tidak Boleh Dihapus (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 1).
			Return(apperror.ErrInvalidInput).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/riwayat-golongan/1", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Generic (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockRiwayatGolonganService)
		router := setupTestRiwayatGolonganRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 1).
			Return(apperror.ErrInternalServer).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/riwayat-golongan/1", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

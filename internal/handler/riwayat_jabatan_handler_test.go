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
type MockRiwayatJabatanService struct {
	mock.Mock
}

func (m *MockRiwayatJabatanService) Create(ctx context.Context, pegawaiID int, req *dto.CreateRiwayatJabatanRequest) (*dto.RiwayatJabatanResponse, error) {
	args := m.Called(ctx, pegawaiID, req)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.RiwayatJabatanResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockRiwayatJabatanService) GetByPegawaiID(ctx context.Context, pegawaiID int) ([]*dto.RiwayatJabatanResponse, error) {
	args := m.Called(ctx, pegawaiID)
	if args.Get(0) != nil {
		return args.Get(0).([]*dto.RiwayatJabatanResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockRiwayatJabatanService) GetByID(ctx context.Context, id int) (*dto.RiwayatJabatanResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.RiwayatJabatanResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockRiwayatJabatanService) Update(ctx context.Context, id int, req *dto.UpdateRiwayatJabatanRequest) (*dto.RiwayatJabatanResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.RiwayatJabatanResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockRiwayatJabatanService) Delete(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ==========================================================================
// 2. HELPER: SETUP ROUTER
// ==========================================================================
func setupTestRiwayatJabatanRouter(mockSvc *MockRiwayatJabatanService) *chi.Mux {
	r := chi.NewRouter()
	v := validator.New()

	h := handler.NewRiwayatJabatanHandler(mockSvc, v)
	h.RegisterRoutes(r)

	return r
}

// ==========================================================================
// 3. UNIT TESTS - CREATE
// ==========================================================================
func TestRiwayatJabatanHandler_Create(t *testing.T) {
	t.Run("Happy Path - Berhasil (HTTP 201)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		reqBody := &dto.CreateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
			NomorSK:       "SK/001",
			IsActive:      true,
		}
		mockResp := &dto.RiwayatJabatanResponse{
			ID: 1, PegawaiID: 10,
			JabatanID: 5, JabatanNama: "Kepala Bagian",
			SatuanKerjaID: 3, SatuanKerjaNama: "Bagian Umum",
			IsActive: true,
		}

		mockSvc.On("Create", mock.Anything, 10, reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/pegawai/10/riwayat-jabatan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - pegawaiID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		reqBody := &dto.CreateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/pegawai/abc/riwayat-jabatan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal JabatanID Nol (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		reqBody := &dto.CreateRiwayatJabatanRequest{
			JabatanID:     0, // required,min=1 gagal
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/pegawai/10/riwayat-jabatan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal SatuanKerjaID Nol (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		reqBody := &dto.CreateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 0, // required,min=1 gagal
			TMTJabatan:    "2020-01-15",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/pegawai/10/riwayat-jabatan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal TMTJabatan Kosong (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		reqBody := &dto.CreateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "", // required gagal
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/pegawai/10/riwayat-jabatan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Body Bukan JSON Valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		invalidBody := bytes.NewBufferString("{invalid json")

		req, _ := http.NewRequest(http.MethodPost, "/pegawai/10/riwayat-jabatan/", invalidBody)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Pegawai Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		reqBody := &dto.CreateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
		}
		mockSvc.On("Create", mock.Anything, 9999, reqBody).
			Return(nil, apperror.ErrNotFound).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/pegawai/9999/riwayat-jabatan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Duplicate (HTTP 409/400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		reqBody := &dto.CreateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
		}
		mockSvc.On("Create", mock.Anything, 10, reqBody).
			Return(nil, apperror.ErrDuplicateData).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/pegawai/10/riwayat-jabatan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.True(t,
			w.Code == http.StatusConflict || w.Code == http.StatusBadRequest,
			"expected 409 or 400, got %d", w.Code,
		)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Foreign Key Violation (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		reqBody := &dto.CreateRiwayatJabatanRequest{
			JabatanID:     99999,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
		}
		mockSvc.On("Create", mock.Anything, 10, reqBody).
			Return(nil, apperror.ErrInvalidInput).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/pegawai/10/riwayat-jabatan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Generic (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		reqBody := &dto.CreateRiwayatJabatanRequest{
			JabatanID:     5,
			SatuanKerjaID: 3,
			TMTJabatan:    "2020-01-15",
		}
		mockSvc.On("Create", mock.Anything, 10, reqBody).
			Return(nil, apperror.ErrInternalServer).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/pegawai/10/riwayat-jabatan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================================================
// 4. UNIT TESTS - GET BY PEGAWAI ID
// ==========================================================================
func TestRiwayatJabatanHandler_GetByPegawaiID(t *testing.T) {
	t.Run("Happy Path - Ada Data (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		mockResp := []*dto.RiwayatJabatanResponse{
			{ID: 1, PegawaiID: 10, JabatanNama: "Staf", IsActive: false},
			{ID: 2, PegawaiID: 10, JabatanNama: "Kepala Bagian", IsActive: true},
		}
		mockSvc.On("GetByPegawaiID", mock.Anything, 10).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/10/riwayat-jabatan/", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Database Kosong (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		mockResp := []*dto.RiwayatJabatanResponse{}
		mockSvc.On("GetByPegawaiID", mock.Anything, 10).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/10/riwayat-jabatan/", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - pegawaiID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/abc/riwayat-jabatan/", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "GetByPegawaiID", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Pegawai Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		mockSvc.On("GetByPegawaiID", mock.Anything, 9999).
			Return(nil, apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/9999/riwayat-jabatan/", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Generic (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		mockSvc.On("GetByPegawaiID", mock.Anything, 10).
			Return(nil, apperror.ErrInternalServer).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/10/riwayat-jabatan/", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================================================
// 5. UNIT TESTS - GET BY ID
// ==========================================================================
func TestRiwayatJabatanHandler_GetByID(t *testing.T) {
	t.Run("Happy Path - Ditemukan (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		mockResp := &dto.RiwayatJabatanResponse{
			ID: 1, PegawaiID: 10,
			JabatanID: 5, JabatanNama: "Kepala Bagian",
			SatuanKerjaID: 3, SatuanKerjaNama: "Bagian Umum",
			TMTJabatan: time.Now(), IsActive: true,
		}
		mockSvc.On("GetByID", mock.Anything, 1).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/riwayat-jabatan/1", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodGet, "/riwayat-jabatan/abc", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Not Found (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		mockSvc.On("GetByID", mock.Anything, 9999).
			Return(nil, apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodGet, "/riwayat-jabatan/9999", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Generic (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		mockSvc.On("GetByID", mock.Anything, 1).
			Return(nil, apperror.ErrInternalServer).Once()

		req, _ := http.NewRequest(http.MethodGet, "/riwayat-jabatan/1", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================================================
// 6. UNIT TESTS - UPDATE
// ==========================================================================
func TestRiwayatJabatanHandler_Update(t *testing.T) {
	t.Run("Happy Path - Update Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		reqBody := &dto.UpdateRiwayatJabatanRequest{
			JabatanID:     6,
			SatuanKerjaID: 4,
			TMTJabatan:    "2021-06-01",
			IsActive:      true,
		}
		mockResp := &dto.RiwayatJabatanResponse{
			ID: 1, PegawaiID: 10, JabatanID: 6, IsActive: true,
		}

		mockSvc.On("Update", mock.Anything, 1, reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/riwayat-jabatan/1", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		reqBody := &dto.UpdateRiwayatJabatanRequest{
			JabatanID:     6,
			SatuanKerjaID: 4,
			TMTJabatan:    "2021-06-01",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/riwayat-jabatan/abc", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal JabatanID Nol (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		reqBody := &dto.UpdateRiwayatJabatanRequest{
			JabatanID:     0, // required,min=1 gagal
			SatuanKerjaID: 4,
			TMTJabatan:    "2021-06-01",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/riwayat-jabatan/1", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal SatuanKerjaID Nol (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		reqBody := &dto.UpdateRiwayatJabatanRequest{
			JabatanID:     6,
			SatuanKerjaID: 0, // required,min=1 gagal
			TMTJabatan:    "2021-06-01",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/riwayat-jabatan/1", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal TMTJabatan Kosong (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		reqBody := &dto.UpdateRiwayatJabatanRequest{
			JabatanID:     6,
			SatuanKerjaID: 4,
			TMTJabatan:    "", // required gagal
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/riwayat-jabatan/1", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Body Bukan JSON Valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		invalidBody := bytes.NewBufferString("{invalid json")

		req, _ := http.NewRequest(http.MethodPut, "/riwayat-jabatan/1", invalidBody)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Not Found (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		reqBody := &dto.UpdateRiwayatJabatanRequest{
			JabatanID:     6,
			SatuanKerjaID: 4,
			TMTJabatan:    "2021-06-01",
		}
		mockSvc.On("Update", mock.Anything, 9999, reqBody).
			Return(nil, apperror.ErrNotFound).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/riwayat-jabatan/9999", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Duplicate (HTTP 409/400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		reqBody := &dto.UpdateRiwayatJabatanRequest{
			JabatanID:     6,
			SatuanKerjaID: 4,
			TMTJabatan:    "2021-06-01",
		}
		mockSvc.On("Update", mock.Anything, 1, reqBody).
			Return(nil, apperror.ErrDuplicateData).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/riwayat-jabatan/1", bytes.NewBuffer(body))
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
func TestRiwayatJabatanHandler_Delete(t *testing.T) {
	t.Run("Happy Path - Delete Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 1).Return(nil).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/riwayat-jabatan/1", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodDelete, "/riwayat-jabatan/abc", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Not Found (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 9999).
			Return(apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/riwayat-jabatan/9999", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Riwayat Aktif Tidak Boleh Dihapus (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 1).
			Return(apperror.ErrInvalidInput).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/riwayat-jabatan/1", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Generic (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockRiwayatJabatanService)
		router := setupTestRiwayatJabatanRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 1).
			Return(apperror.ErrInternalServer).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/riwayat-jabatan/1", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

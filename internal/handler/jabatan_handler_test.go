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
type MockJabatanService struct {
	mock.Mock
}

func (m *MockJabatanService) Create(ctx context.Context, req *dto.CreateJabatanRequest) (*dto.JabatanResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.JabatanResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJabatanService) GetByID(ctx context.Context, id int) (*dto.JabatanResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.JabatanResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJabatanService) GetAll(ctx context.Context) ([]*dto.JabatanResponse, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*dto.JabatanResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJabatanService) Update(ctx context.Context, id int, req *dto.UpdateJabatanRequest) (*dto.JabatanResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.JabatanResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJabatanService) Delete(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ==========================================
// 2. HELPER UNTUK SETUP CHI ROUTER
// ==========================================
func setupTestJabatanRouter(mockSvc *MockJabatanService) *chi.Mux {
	r := chi.NewRouter()
	v := validator.New()

	h := NewJabatanHandler(mockSvc, v)
	h.RegisterRoutes(r)

	return r
}

// ==========================================
// 3. UNIT TESTS - CREATE
// ==========================================

func TestJabatanHandler_Create(t *testing.T) {
	t.Run("Happy Path - Berhasil (HTTP 201)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		reqBody := &dto.CreateJabatanRequest{
			NamaJabatan: "Kepala Bagian Umum",
			JenisID:     1,
			EselonID:    3,
		}
		mockResp := &dto.JabatanResponse{
			ID: 1, NamaJabatan: "Kepala Bagian Umum",
			JenisID: 1, EselonID: 3,
		}

		mockSvc.On("Create", mock.Anything, reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/jabatan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal Nama Kosong (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		reqBody := &dto.CreateJabatanRequest{
			NamaJabatan: "",
			JenisID:     1,
			EselonID:    1,
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/jabatan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal JenisID Nol (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		reqBody := &dto.CreateJabatanRequest{
			NamaJabatan: "Kepala Dinas",
			JenisID:     0, // validate:"required" gagal
			EselonID:    1,
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/jabatan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal EselonID Nol (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		reqBody := &dto.CreateJabatanRequest{
			NamaJabatan: "Kepala Dinas",
			JenisID:     1,
			EselonID:    0, // validate:"required" gagal
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/jabatan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Body Bukan JSON Valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		invalidBody := bytes.NewBufferString("{invalid json")

		req, _ := http.NewRequest(http.MethodPost, "/jabatan/", invalidBody)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Duplicate (HTTP 409/400)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		reqBody := &dto.CreateJabatanRequest{
			NamaJabatan: "Kepala Bidang",
			JenisID:     1,
			EselonID:    1,
		}
		mockSvc.On("Create", mock.Anything, reqBody).Return(nil, apperror.ErrDuplicateData).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/jabatan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.True(t,
			w.Code == http.StatusConflict || w.Code == http.StatusBadRequest,
			"expected 409 or 400, got %d", w.Code,
		)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Foreign Key Violation (HTTP 400/500)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		reqBody := &dto.CreateJabatanRequest{
			NamaJabatan: "Jabatan Hantu",
			JenisID:     99999,
			EselonID:    1,
		}
		mockSvc.On("Create", mock.Anything, reqBody).Return(nil, apperror.ErrInvalidInput).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/jabatan/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.True(t,
			w.Code == http.StatusBadRequest || w.Code == http.StatusInternalServerError,
			"expected 400 or 500, got %d", w.Code,
		)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================
// 4. UNIT TESTS - GET ALL
// ==========================================

func TestJabatanHandler_GetAll(t *testing.T) {
	t.Run("Happy Path - Mengembalikan List Jabatan (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		mockResp := []*dto.JabatanResponse{
			{ID: 1, NamaJabatan: "Kepala Dinas", JenisID: 1, EselonID: 1},
			{ID: 2, NamaJabatan: "Sekretaris", JenisID: 1, EselonID: 2},
		}
		mockSvc.On("GetAll", mock.Anything).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/jabatan/", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Database Kosong (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		mockResp := []*dto.JabatanResponse{}
		mockSvc.On("GetAll", mock.Anything).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/jabatan/", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Generic (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		mockSvc.On("GetAll", mock.Anything).Return(nil, apperror.ErrInternalServer).Once()

		req, _ := http.NewRequest(http.MethodGet, "/jabatan/", nil)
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

func TestJabatanHandler_GetByID(t *testing.T) {
	t.Run("Happy Path - Ditemukan (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		mockResp := &dto.JabatanResponse{
			ID: 5, NamaJabatan: "Kepala Bidang",
			JenisID: 1, EselonID: 2,
		}
		mockSvc.On("GetByID", mock.Anything, 5).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/jabatan/5", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodGet, "/jabatan/abc", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Negatif (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		// ID negatif akan ter-parse tapi tidak akan ditemukan
		mockSvc.On("GetByID", mock.Anything, -1).Return(nil, apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodGet, "/jabatan/-1", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		mockSvc.On("GetByID", mock.Anything, 9999).Return(nil, apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodGet, "/jabatan/9999", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================
// 6. UNIT TESTS - UPDATE
// ==========================================

func TestJabatanHandler_Update(t *testing.T) {
	t.Run("Happy Path - Update Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		reqBody := &dto.UpdateJabatanRequest{
			NamaJabatan: "Kepala Bagian Baru",
			JenisID:     2,
			EselonID:    2,
		}
		mockResp := &dto.JabatanResponse{
			ID: 2, NamaJabatan: "Kepala Bagian Baru",
			JenisID: 2, EselonID: 2,
		}

		mockSvc.On("Update", mock.Anything, 2, reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/jabatan/2", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		reqBody := &dto.UpdateJabatanRequest{
			NamaJabatan: "Kepala Bagian",
			JenisID:     1,
			EselonID:    1,
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/jabatan/abc", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal Nama Kosong (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		reqBody := &dto.UpdateJabatanRequest{
			NamaJabatan: "",
			JenisID:     1,
			EselonID:    1,
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/jabatan/2", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal JenisID Nol (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		reqBody := &dto.UpdateJabatanRequest{
			NamaJabatan: "Kepala Bagian",
			JenisID:     0,
			EselonID:    1,
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/jabatan/2", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Body Bukan JSON Valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		invalidBody := bytes.NewBufferString("{invalid json")

		req, _ := http.NewRequest(http.MethodPut, "/jabatan/2", invalidBody)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		reqBody := &dto.UpdateJabatanRequest{
			NamaJabatan: "Jabatan Fiktif",
			JenisID:     1,
			EselonID:    1,
		}
		mockSvc.On("Update", mock.Anything, 9999, reqBody).Return(nil, apperror.ErrNotFound).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/jabatan/9999", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Duplicate saat Update (HTTP 409/400)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		reqBody := &dto.UpdateJabatanRequest{
			NamaJabatan: "Sudah Ada",
			JenisID:     1,
			EselonID:    1,
		}
		mockSvc.On("Update", mock.Anything, 2, reqBody).Return(nil, apperror.ErrDuplicateData).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/jabatan/2", bytes.NewBuffer(body))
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

func TestJabatanHandler_Delete(t *testing.T) {
	t.Run("Happy Path - Delete Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 1).Return(nil).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/jabatan/1", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodDelete, "/jabatan/abc", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 9999).Return(apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/jabatan/9999", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Foreign Key Restrict (HTTP 400/500)", func(t *testing.T) {
		// Skenario: Jabatan sedang dipakai di riwayat_jabatan → DELETE ditolak
		mockSvc := new(MockJabatanService)
		router := setupTestJabatanRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 5).Return(apperror.ErrInvalidInput).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/jabatan/5", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.True(t,
			w.Code == http.StatusBadRequest || w.Code == http.StatusInternalServerError,
			"expected 400 or 500, got %d", w.Code,
		)
		mockSvc.AssertExpectations(t)
	})
}

package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"si-pesona-backend/internal/apperror" // Sesuaikan dengan module path Anda
	"si-pesona-backend/internal/dto"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ==========================================
// 1. SETUP MOCK SERVICE
// ==========================================
type MockEselonService struct {
	mock.Mock
}

func (m *MockEselonService) Create(ctx context.Context, req *dto.EselonRequest) (*dto.EselonResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.EselonResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockEselonService) GetByID(ctx context.Context, id int) (*dto.EselonResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.EselonResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockEselonService) GetAll(ctx context.Context) ([]*dto.EselonResponse, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*dto.EselonResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockEselonService) Update(ctx context.Context, id int, req *dto.EselonRequest) (*dto.EselonResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.EselonResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockEselonService) Delete(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ==========================================
// 2. HELPER UNTUK SETUP CHI ROUTER
// ==========================================
func setupTestEselonRouter(mockSvc *MockEselonService) *chi.Mux {
	r := chi.NewRouter()
	v := validator.New()

	h := NewEselonHandler(mockSvc, v)
	h.RegisterRoutes(r)

	return r
}

// ==========================================
// 3. UNIT TESTS - CREATE
// ==========================================

func TestEselonHandler_Create(t *testing.T) {
	t.Run("Happy Path - Berhasil (HTTP 201)", func(t *testing.T) {
		mockSvc := new(MockEselonService)
		router := setupTestEselonRouter(mockSvc)

		reqBody := &dto.EselonRequest{NamaEselon: "Eselon I.a"}
		mockResp := &dto.EselonResponse{ID: 1, NamaEselon: "Eselon I.a"}

		// Expectation: Service dipanggil tepat 1x
		mockSvc.On("Create", mock.Anything, reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/eselon/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockEselonService)
		router := setupTestEselonRouter(mockSvc)

		// Kirim request kosong (karena NamaEselon di-tag dengan validate:"required")
		reqBody := &dto.EselonRequest{NamaEselon: ""}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/eselon/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		// Behavioral: Service HARUS TIDAK dipanggil karena validasi gagal duluan
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Body Bukan JSON Valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockEselonService)
		router := setupTestEselonRouter(mockSvc)

		// Body bukan JSON valid
		invalidBody := bytes.NewBufferString("{invalid json")

		req, _ := http.NewRequest(http.MethodPost, "/eselon/", invalidBody)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		// Service tidak dipanggil karena decode JSON gagal
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Duplicate (HTTP 409/400)", func(t *testing.T) {
		mockSvc := new(MockEselonService)
		router := setupTestEselonRouter(mockSvc)

		reqBody := &dto.EselonRequest{NamaEselon: "Eselon Duplikat"}
		mockSvc.On("Create", mock.Anything, reqBody).Return(nil, apperror.ErrDuplicateData).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/eselon/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		// Status tergantung mapping apperror.ErrDuplicateData di response.Error
		// Umumnya 409 Conflict atau 400 Bad Request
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

func TestEselonHandler_GetAll(t *testing.T) {
	t.Run("Happy Path - Mengembalikan List Eselon (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockEselonService)
		router := setupTestEselonRouter(mockSvc)

		mockResp := []*dto.EselonResponse{
			{ID: 1, NamaEselon: "Eselon I"},
			{ID: 2, NamaEselon: "Eselon II"},
		}
		mockSvc.On("GetAll", mock.Anything).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/eselon/", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Database Kosong (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockEselonService)
		router := setupTestEselonRouter(mockSvc)

		// Empty array
		mockResp := []*dto.EselonResponse{}
		mockSvc.On("GetAll", mock.Anything).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/eselon/", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Generic (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockEselonService)
		router := setupTestEselonRouter(mockSvc)

		mockSvc.On("GetAll", mock.Anything).Return(nil, apperror.ErrInternalServer).Once()

		req, _ := http.NewRequest(http.MethodGet, "/eselon/", nil)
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

func TestEselonHandler_GetByID(t *testing.T) {
	t.Run("Happy Path - Ditemukan (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockEselonService)
		router := setupTestEselonRouter(mockSvc)

		mockResp := &dto.EselonResponse{ID: 5, NamaEselon: "Eselon II.a"}
		mockSvc.On("GetByID", mock.Anything, 5).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/eselon/5", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockEselonService)
		router := setupTestEselonRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodGet, "/eselon/abc", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// Karena parse int gagal (Atoi), handler melempar apperror.ErrInvalidInput
		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockEselonService)
		router := setupTestEselonRouter(mockSvc)

		mockSvc.On("GetByID", mock.Anything, 9999).Return(nil, apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodGet, "/eselon/9999", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================
// 6. UNIT TESTS - UPDATE
// ==========================================

func TestEselonHandler_Update(t *testing.T) {
	t.Run("Happy Path - Update Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockEselonService)
		router := setupTestEselonRouter(mockSvc)

		reqBody := &dto.EselonRequest{NamaEselon: "Eselon III.a"}
		mockResp := &dto.EselonResponse{ID: 2, NamaEselon: "Eselon III.a"}

		mockSvc.On("Update", mock.Anything, 2, reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/eselon/2", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockEselonService)
		router := setupTestEselonRouter(mockSvc)

		reqBody := &dto.EselonRequest{NamaEselon: "Eselon III.a"}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/eselon/abc", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockEselonService)
		router := setupTestEselonRouter(mockSvc)

		reqBody := &dto.EselonRequest{NamaEselon: ""}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/eselon/2", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Body Bukan JSON Valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockEselonService)
		router := setupTestEselonRouter(mockSvc)

		invalidBody := bytes.NewBufferString("{invalid json")

		req, _ := http.NewRequest(http.MethodPut, "/eselon/2", invalidBody)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockEselonService)
		router := setupTestEselonRouter(mockSvc)

		reqBody := &dto.EselonRequest{NamaEselon: "Eselon Fiktif"}
		mockSvc.On("Update", mock.Anything, 9999, reqBody).Return(nil, apperror.ErrNotFound).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/eselon/9999", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================
// 7. UNIT TESTS - DELETE
// ==========================================

func TestEselonHandler_Delete(t *testing.T) {
	t.Run("Happy Path - Delete Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockEselonService)
		router := setupTestEselonRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 1).Return(nil).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/eselon/1", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockEselonService)
		router := setupTestEselonRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodDelete, "/eselon/abc", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockEselonService)
		router := setupTestEselonRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 9999).Return(apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/eselon/9999", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

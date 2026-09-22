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
// 1. MOCK SERVICE
// ==========================================
type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) Register(ctx context.Context, req *dto.RegisterRequest) (*dto.UserResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.UserResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockAuthService) Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.LoginResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockAuthService) GetAll(ctx context.Context, search string, page, limit int) (*dto.UserListResponse, error) {
	args := m.Called(ctx, search, page, limit)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.UserListResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

// ==========================================
// 2. HELPER SETUP ROUTER
// ==========================================
func setupTestAuthRouter(mockSvc *MockAuthService) *chi.Mux {
	r := chi.NewRouter()
	v := validator.New()

	h := NewAuthHandler(mockSvc, v)
	h.RegisterRoutes(r)

	return r
}

// ==========================================
// 3. TESTS - REGISTER
// ==========================================

func TestAuthHandler_Register(t *testing.T) {
	t.Run("Happy Path - Berhasil (HTTP 201)", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		reqBody := &dto.RegisterRequest{
			NIP:      "199001012015011001",
			Password: "rahasia123",
			Role:     "admin",
		}
		mockResp := &dto.UserResponse{
			ID: 1, NIP: "199001012015011001", Role: "admin", IsActive: true,
		}

		mockSvc.On("Register", mock.Anything, reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		// NIP kosong + password pendek → validasi gagal
		reqBody := &dto.RegisterRequest{NIP: "", Password: "123"}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Register", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Body Bukan JSON (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		invalidBody := bytes.NewBufferString("{invalid json")
		req, _ := http.NewRequest(http.MethodPost, "/auth/register", invalidBody)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Register", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Duplicate NIP (HTTP 409)", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		// NIP valid (min 5 karakter) supaya lolos validasi → sampai ke service
		reqBody := &dto.RegisterRequest{NIP: "199001012015011001", Password: "rahasia123"}
		mockSvc.On("Register", mock.Anything, reqBody).Return(nil, apperror.ErrDuplicateData).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusConflict, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================
// 4. TESTS - LOGIN
// ==========================================

func TestAuthHandler_Login(t *testing.T) {
	t.Run("Happy Path - Login Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		reqBody := &dto.LoginRequest{NIP: "199001012015011001", Password: "rahasia123"}
		mockResp := &dto.LoginResponse{
			Token: "eyJhbGciOiJIUzI1NiIs...",
			User: dto.UserResponse{
				ID: 1, NIP: "199001012015011001", Role: "admin", IsActive: true,
			},
		}

		mockSvc.On("Login", mock.Anything, reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		reqBody := &dto.LoginRequest{NIP: "", Password: ""}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Login", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Kredensial Salah (HTTP 401)", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		reqBody := &dto.LoginRequest{NIP: "199001012015011001", Password: "salah"}
		mockSvc.On("Login", mock.Anything, reqBody).Return(nil, apperror.ErrUnauthorized).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusUnauthorized, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - User Nonaktif (HTTP 403)", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		reqBody := &dto.LoginRequest{NIP: "199001012015011001", Password: "rahasia123"}
		mockSvc.On("Login", mock.Anything, reqBody).Return(nil, apperror.ErrForbidden).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusForbidden, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================
// 5. TESTS - GET ALL
// ==========================================

func TestAuthHandler_GetAll(t *testing.T) {
	t.Run("Happy Path - Default page & limit", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		mockResp := &dto.UserListResponse{
			Data: []dto.UserResponse{
				{ID: 1, NIP: "111", Role: "admin", IsActive: true},
			},
			Pagination: dto.Pagination{Page: 1, Limit: 10, Total: 1, TotalPages: 1},
		}
		mockSvc.On("GetAll", mock.Anything, "", 1, 10).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/auth/users", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Query param lengkap", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		mockResp := &dto.UserListResponse{
			Data:       []dto.UserResponse{},
			Pagination: dto.Pagination{Page: 2, Limit: 5, Total: 12, TotalPages: 3},
		}
		mockSvc.On("GetAll", mock.Anything, "admin", 2, 5).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/auth/users?search=admin&page=2&limit=5", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Boundary - page & limit invalid → default", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		mockResp := &dto.UserListResponse{
			Data:       []dto.UserResponse{},
			Pagination: dto.Pagination{Page: 1, Limit: 10, Total: 0, TotalPages: 0},
		}
		mockSvc.On("GetAll", mock.Anything, "", 1, 10).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/auth/users?page=abc&limit=xyz", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Boundary - limit > 100 → fallback default", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		mockResp := &dto.UserListResponse{
			Data:       []dto.UserResponse{},
			Pagination: dto.Pagination{Page: 1, Limit: 10, Total: 0, TotalPages: 0},
		}
		mockSvc.On("GetAll", mock.Anything, "", 1, 10).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/auth/users?limit=999", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		mockSvc.On("GetAll", mock.Anything, "", 1, 10).Return(nil, apperror.ErrInternalServer).Once()

		req, _ := http.NewRequest(http.MethodGet, "/auth/users", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

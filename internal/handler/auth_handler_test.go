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
// 1. MOCK SERVICE — sesuai interface service.AuthService
// ==========================================
type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.LoginResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockAuthService) ChangePassword(ctx context.Context, userID int, req *dto.ChangePasswordRequest) error {
	args := m.Called(ctx, userID, req)
	return args.Error(0)
}

func (m *MockAuthService) GetByID(ctx context.Context, id int) (*dto.UserResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.UserResponse), args.Error(1)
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

	h := NewAuthHandler(mockSvc, v, "test")
	h.RegisterRoutes(r)

	return r
}

// ==========================================
// 3. TESTS - LOGIN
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

		// Cek cookie jwt di-set
		cookies := w.Result().Cookies()
		var jwtCookie *http.Cookie
		for _, c := range cookies {
			if c.Name == "jwt" {
				jwtCookie = c
				break
			}
		}
		require.NotNil(t, jwtCookie, "cookie jwt harus di-set")
		require.Equal(t, "eyJhbGciOiJIUzI1NiIs...", jwtCookie.Value)
		require.True(t, jwtCookie.HttpOnly, "cookie harus HttpOnly")
		require.Equal(t, "/", jwtCookie.Path)
		require.Equal(t, 86400, jwtCookie.MaxAge)

		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Response HANYA berisi user (tanpa token)", func(t *testing.T) {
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

		// Parse response body
		var respBody map[string]any
		err := json.Unmarshal(w.Body.Bytes(), &respBody)
		require.NoError(t, err)

		data, ok := respBody["data"].(map[string]any)
		require.True(t, ok, "response harus punya field 'data'")

		_, hasToken := data["token"]
		require.False(t, hasToken, "response body TIDAK boleh ada token (token di cookie)")

		_, hasUser := data["user"]
		require.True(t, hasUser, "response body harus ada user")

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

	t.Run("Negative Path - Body Bukan JSON (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		invalidBody := bytes.NewBufferString("{invalid json")
		req, _ := http.NewRequest(http.MethodPost, "/auth/login", invalidBody)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Login", mock.Anything, mock.Anything)
	})
}

// ==========================================
// 4. TESTS - LOGOUT
// ==========================================

func TestAuthHandler_Logout(t *testing.T) {
	t.Run("Happy Path - Logout Hapus Cookie (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodPost, "/auth/logout", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)

		// Cek cookie jwt di-clear
		cookies := w.Result().Cookies()
		var jwtCookie *http.Cookie
		for _, c := range cookies {
			if c.Name == "jwt" {
				jwtCookie = c
				break
			}
		}
		require.NotNil(t, jwtCookie, "response logout harus set cookie jwt (untuk hapus)")
		require.Equal(t, "", jwtCookie.Value, "cookie value harus kosong")
		require.True(t, jwtCookie.MaxAge < 0, "cookie MaxAge harus negatif (hapus)")
	})
}

// ==========================================
// 5. TESTS - ME
// ==========================================

func TestAuthHandler_Me(t *testing.T) {
	t.Run("Happy Path - Dapat Data User dari Context (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		mockUser := &dto.UserResponse{
			ID: 1, NIP: "199001012015011001", Nama: "Budi",
			Role: "admin", IsActive: true,
		}
		mockSvc.On("GetByID", mock.Anything, 1).Return(mockUser, nil).Once()

		// Setup request dengan context user_id
		req, _ := http.NewRequest(http.MethodGet, "/auth/me", nil)
		ctx := context.WithValue(req.Context(), ContextKeyUserID, 1)
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Tanpa Context User ID (HTTP 401)", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodGet, "/auth/me", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusUnauthorized, w.Code)
		mockSvc.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Service Error Not Found (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		mockSvc.On("GetByID", mock.Anything, 99).Return(nil, apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodGet, "/auth/me", nil)
		ctx := context.WithValue(req.Context(), ContextKeyUserID, 99)
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================
// 6. TESTS - CHANGE PASSWORD
// ==========================================

func TestAuthHandler_ChangePassword(t *testing.T) {
	t.Run("Happy Path - Change Password Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		reqBody := &dto.ChangePasswordRequest{
			OldPassword: "rahasia123",
			NewPassword: "rahasia456",
		}
		mockSvc.On("ChangePassword", mock.Anything, 1, reqBody).Return(nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/auth/change-password", bytes.NewBuffer(body))
		ctx := context.WithValue(req.Context(), ContextKeyUserID, 1)
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Tanpa Context User ID (HTTP 401)", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		reqBody := &dto.ChangePasswordRequest{
			OldPassword: "rahasia123",
			NewPassword: "rahasia456",
		}
		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/auth/change-password", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusUnauthorized, w.Code)
		mockSvc.AssertNotCalled(t, "ChangePassword", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Validasi Gagal Password Pendek (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		reqBody := &dto.ChangePasswordRequest{
			OldPassword: "123",
			NewPassword: "456",
		}
		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/auth/change-password", bytes.NewBuffer(body))
		ctx := context.WithValue(req.Context(), ContextKeyUserID, 1)
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "ChangePassword", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Password Lama Salah (HTTP 401)", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		reqBody := &dto.ChangePasswordRequest{
			OldPassword: "salah12345",
			NewPassword: "rahasia456",
		}
		mockSvc.On("ChangePassword", mock.Anything, 1, reqBody).Return(apperror.ErrUnauthorized).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/auth/change-password", bytes.NewBuffer(body))
		ctx := context.WithValue(req.Context(), ContextKeyUserID, 1)
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusUnauthorized, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Body Bukan JSON (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		invalidBody := bytes.NewBufferString("{invalid json")
		req, _ := http.NewRequest(http.MethodPost, "/auth/change-password", invalidBody)
		ctx := context.WithValue(req.Context(), ContextKeyUserID, 1)
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "ChangePassword", mock.Anything, mock.Anything, mock.Anything)
	})
}

// ==========================================
// 7. TESTS - GET ALL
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

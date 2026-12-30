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

func (m *MockAuthService) Refresh(ctx context.Context, refreshToken string) (*dto.TokenResponse, error) {
	args := m.Called(ctx, refreshToken)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.TokenResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockAuthService) Logout(ctx context.Context, refreshToken string) error {
	args := m.Called(ctx, refreshToken)
	return args.Error(0)
}

func (m *MockAuthService) Authenticate(ctx context.Context, accessToken string) (*dto.AuthPrincipal, error) {
	args := m.Called(ctx, accessToken)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.AuthPrincipal), args.Error(1)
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
			TokenResponse: dto.TokenResponse{
				AccessToken: "eyJhbGciOiJIUzI1NiIs...", RefreshToken: "refresh-token",
				TokenType: "Bearer", ExpiresIn: 900,
			},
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

		require.Empty(t, w.Result().Cookies(), "login tidak boleh men-set cookie")
		var respBody map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &respBody))
		data := respBody["data"].(map[string]any)
		require.Equal(t, "eyJhbGciOiJIUzI1NiIs...", data["access_token"])
		require.Equal(t, "refresh-token", data["refresh_token"])
		require.Equal(t, "Bearer", data["token_type"])

		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Response berisi token dan user", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)

		reqBody := &dto.LoginRequest{NIP: "199001012015011001", Password: "rahasia123"}
		mockResp := &dto.LoginResponse{
			TokenResponse: dto.TokenResponse{
				AccessToken: "eyJhbGciOiJIUzI1NiIs...", RefreshToken: "refresh-token",
				TokenType: "Bearer", ExpiresIn: 900,
			},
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

		var respBody map[string]any
		err := json.Unmarshal(w.Body.Bytes(), &respBody)
		require.NoError(t, err)

		data, ok := respBody["data"].(map[string]any)
		require.True(t, ok, "response harus punya field 'data'")

		_, hasAccess := data["access_token"]
		require.True(t, hasAccess, "response body harus ada access_token")
		_, hasRefresh := data["refresh_token"]
		require.True(t, hasRefresh, "response body harus ada refresh_token")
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
	t.Run("Happy Path - Logout Mencabut Refresh Token (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockAuthService)
		router := setupTestAuthRouter(mockSvc)
		mockSvc.On("Logout", mock.Anything, "refresh-token").Return(nil).Once()

		body := bytes.NewBufferString(`{"refresh_token":"refresh-token"}`)
		req, _ := http.NewRequest(http.MethodPost, "/auth/logout", body)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		require.Empty(t, w.Result().Cookies())
		mockSvc.AssertExpectations(t)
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

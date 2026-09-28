package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ==========================================================================
// 1. MOCK SERVICE — sesuai interface service.UserService
// ==========================================================================
type MockUserService struct {
	mock.Mock
}

func (m *MockUserService) GetAllWithFilter(
	ctx context.Context,
	search, role string,
	isActive *bool,
	page, limit int,
) (*dto.UserListResponse, error) {
	args := m.Called(ctx, search, role, isActive, page, limit)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.UserListResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserService) GetByID(ctx context.Context, id int) (*dto.UserResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.UserResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserService) Create(
	ctx context.Context,
	req *dto.CreateUserRequest,
	createdBy int,
) (*dto.UserResponse, error) {
	args := m.Called(ctx, req, createdBy)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.UserResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserService) Update(
	ctx context.Context,
	id int,
	req *dto.UpdateUserRequest,
	updatedBy int,
) (*dto.UserResponse, error) {
	args := m.Called(ctx, id, req, updatedBy)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.UserResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserService) ResetPassword(
	ctx context.Context,
	id int,
	req *dto.ResetPasswordRequest,
	updatedBy int,
) error {
	args := m.Called(ctx, id, req, updatedBy)
	return args.Error(0)
}

func (m *MockUserService) Delete(ctx context.Context, id, deletedBy int) error {
	args := m.Called(ctx, id, deletedBy)
	return args.Error(0)
}

func (m *MockUserService) GetAvailablePegawai(
	ctx context.Context,
	search string,
	limit int,
) ([]dto.AvailablePegawaiResponse, error) {
	args := m.Called(ctx, search, limit)
	if args.Get(0) != nil {
		return args.Get(0).([]dto.AvailablePegawaiResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

// ==========================================================================
// 2. HELPER SETUP ROUTER
// ==========================================================================
func setupTestUserRouter(mockSvc *MockUserService) *chi.Mux {
	r := chi.NewRouter()
	v := validator.New()

	h := NewUserHandler(mockSvc, v)
	h.RegisterRoutes(r)

	return r
}

// Helper: bikin request dengan context user_id (untuk handler yang butuh
// GetUserID — Create, Update, ResetPassword, Delete).
func newRequestWithUser(method, path string, body []byte, userID int) *http.Request {
	var req *http.Request
	if body != nil {
		req, _ = http.NewRequest(method, path, bytes.NewBuffer(body))
	} else {
		req, _ = http.NewRequest(method, path, nil)
	}

	ctx := context.WithValue(req.Context(), ContextKeyUserID, userID)
	return req.WithContext(ctx)
}

// ==========================================================================
// 3. TESTS — GET ALL
// ==========================================================================
func TestUserHandler_GetAll(t *testing.T) {
	t.Run("Happy Path - Default page & limit", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		mockResp := &dto.UserListResponse{
			Data: []dto.UserResponse{
				{ID: 1, NIP: "111", Nama: "A", Role: "admin", IsActive: true},
			},
			Pagination: dto.Pagination{Page: 1, Limit: 10, Total: 1, TotalPages: 1},
		}

		// isActive nil
		mockSvc.On("GetAllWithFilter", mock.Anything, "", "", (*bool)(nil), 1, 10).
			Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/users", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Query param lengkap", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		mockResp := &dto.UserListResponse{
			Data:       []dto.UserResponse{},
			Pagination: dto.Pagination{Page: 2, Limit: 5, Total: 12, TotalPages: 3},
		}

		activeTrue := true
		mockSvc.On("GetAllWithFilter", mock.Anything, "admin", "admin", &activeTrue, 2, 5).
			Return(mockResp, nil).Once()

		req, _ := http.NewRequest(
			http.MethodGet,
			"/users?search=admin&role=admin&is_active=true&page=2&limit=5",
			nil,
		)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - is_active=false", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		mockResp := &dto.UserListResponse{
			Data:       []dto.UserResponse{},
			Pagination: dto.Pagination{Page: 1, Limit: 10, Total: 0, TotalPages: 0},
		}

		activeFalse := false
		mockSvc.On("GetAllWithFilter", mock.Anything, "", "", &activeFalse, 1, 10).
			Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/users?is_active=false", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Boundary - page & limit invalid → fallback default", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		mockResp := &dto.UserListResponse{
			Data:       []dto.UserResponse{},
			Pagination: dto.Pagination{Page: 1, Limit: 10},
		}
		mockSvc.On("GetAllWithFilter", mock.Anything, "", "", (*bool)(nil), 1, 10).
			Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/users?page=abc&limit=xyz", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Boundary - limit > 100 di-clamp ke default", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		mockResp := &dto.UserListResponse{
			Data:       []dto.UserResponse{},
			Pagination: dto.Pagination{Page: 1, Limit: 10},
		}
		mockSvc.On("GetAllWithFilter", mock.Anything, "", "", (*bool)(nil), 1, 10).
			Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/users?limit=999", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		mockSvc.On("GetAllWithFilter", mock.Anything, "", "", (*bool)(nil), 1, 10).
			Return(nil, apperror.ErrInternalServer).Once()

		req, _ := http.NewRequest(http.MethodGet, "/users", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================================================
// 4. TESTS — GET BY ID
// ==========================================================================
func TestUserHandler_GetByID(t *testing.T) {
	t.Run("Happy Path - Ditemukan (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		mockResp := &dto.UserResponse{
			ID: 5, PegawaiID: 5, NIP: "555", Nama: "Budi",
			Role: "pegawai", IsActive: true,
		}
		mockSvc.On("GetByID", mock.Anything, 5).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/users/5", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID tidak valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodGet, "/users/abc", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Tidak ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		mockSvc.On("GetByID", mock.Anything, 999).Return(nil, apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodGet, "/users/999", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================================================
// 5. TESTS — CREATE
// ==========================================================================
func TestUserHandler_Create(t *testing.T) {
	t.Run("Happy Path - Berhasil bikin user (HTTP 201)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		reqBody := &dto.CreateUserRequest{
			PegawaiID: 5,
			Role:      "pegawai",
			Password:  "rahasia123",
		}
		mockResp := &dto.UserResponse{
			ID: 100, PegawaiID: 5, NIP: "555", Nama: "Budi",
			Role: "pegawai", IsActive: true,
		}

		mockSvc.On("Create", mock.Anything, reqBody, 1).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req := newRequestWithUser(http.MethodPost, "/users", body, 1)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		// Role invalid + password kosong
		reqBody := &dto.CreateUserRequest{
			PegawaiID: 0,
			Role:      "invalid",
			Password:  "",
		}

		body, _ := json.Marshal(reqBody)
		req := newRequestWithUser(http.MethodPost, "/users", body, 1)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Pegawai sudah punya user (HTTP 409)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		reqBody := &dto.CreateUserRequest{
			PegawaiID: 5,
			Role:      "pegawai",
			Password:  "rahasia123",
		}
		mockSvc.On("Create", mock.Anything, reqBody, 1).
			Return(nil, apperror.ErrDuplicateData).Once()

		body, _ := json.Marshal(reqBody)
		req := newRequestWithUser(http.MethodPost, "/users", body, 1)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusConflict, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Body bukan JSON (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		req := newRequestWithUser(
			http.MethodPost, "/users",
			[]byte("{invalid json"), 1,
		)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
	})
}

// ==========================================================================
// 6. TESTS — UPDATE
// ==========================================================================
func TestUserHandler_Update(t *testing.T) {
	t.Run("Happy Path - Update role berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		reqBody := &dto.UpdateUserRequest{Role: "operator"}
		mockResp := &dto.UserResponse{
			ID: 5, PegawaiID: 5, NIP: "555", Nama: "Budi",
			Role: "operator", IsActive: true,
		}

		mockSvc.On("Update", mock.Anything, 5, reqBody, 1).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req := newRequestWithUser(http.MethodPatch, "/users/5", body, 1)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Update status (deactivate)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		isActiveFalse := false
		reqBody := &dto.UpdateUserRequest{Role: "pegawai", IsActive: &isActiveFalse}
		mockResp := &dto.UserResponse{
			ID: 5, Role: "pegawai", IsActive: false,
		}

		mockSvc.On("Update", mock.Anything, 5, reqBody, 1).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req := newRequestWithUser(http.MethodPatch, "/users/5", body, 1)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID tidak valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		reqBody := &dto.UpdateUserRequest{Role: "pegawai"}
		body, _ := json.Marshal(reqBody)

		req := newRequestWithUser(http.MethodPatch, "/users/abc", body, 1)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update",
			mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Admin terakhir di-demote (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		reqBody := &dto.UpdateUserRequest{Role: "pegawai"}
		mockSvc.On("Update", mock.Anything, 1, reqBody, 2).
			Return(nil, apperror.ErrInvalidInput).Once()

		body, _ := json.Marshal(reqBody)
		req := newRequestWithUser(http.MethodPatch, "/users/1", body, 2)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - User tidak ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		reqBody := &dto.UpdateUserRequest{Role: "pegawai"}
		mockSvc.On("Update", mock.Anything, 999, reqBody, 1).
			Return(nil, apperror.ErrNotFound).Once()

		body, _ := json.Marshal(reqBody)
		req := newRequestWithUser(http.MethodPatch, "/users/999", body, 1)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================================================
// 7. TESTS — RESET PASSWORD
// ==========================================================================
func TestUserHandler_ResetPassword(t *testing.T) {
	t.Run("Happy Path - Reset password berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		reqBody := &dto.ResetPasswordRequest{
			NewPassword:        "newpass123",
			MustChangePassword: true,
		}
		mockSvc.On("ResetPassword", mock.Anything, 5, reqBody, 1).Return(nil).Once()

		body, _ := json.Marshal(reqBody)
		req := newRequestWithUser(http.MethodPost, "/users/5/reset-password", body, 1)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID tidak valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		reqBody := &dto.ResetPasswordRequest{
			NewPassword:        "newpass123",
			MustChangePassword: true,
		}
		body, _ := json.Marshal(reqBody)

		req := newRequestWithUser(
			http.MethodPost, "/users/abc/reset-password", body, 1,
		)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "ResetPassword",
			mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Validasi gagal password pendek (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		reqBody := &dto.ResetPasswordRequest{
			NewPassword:        "abc",
			MustChangePassword: true,
		}

		body, _ := json.Marshal(reqBody)
		req := newRequestWithUser(http.MethodPost, "/users/5/reset-password", body, 1)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "ResetPassword",
			mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Reset password diri sendiri (HTTP 403)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		reqBody := &dto.ResetPasswordRequest{
			NewPassword:        "newpass123",
			MustChangePassword: true,
		}
		mockSvc.On("ResetPassword", mock.Anything, 1, reqBody, 1).
			Return(apperror.ErrForbidden).Once()

		body, _ := json.Marshal(reqBody)
		req := newRequestWithUser(http.MethodPost, "/users/1/reset-password", body, 1)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusForbidden, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - User tidak ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		reqBody := &dto.ResetPasswordRequest{
			NewPassword:        "newpass123",
			MustChangePassword: true,
		}
		mockSvc.On("ResetPassword", mock.Anything, 999, reqBody, 1).
			Return(apperror.ErrNotFound).Once()

		body, _ := json.Marshal(reqBody)
		req := newRequestWithUser(http.MethodPost, "/users/999/reset-password", body, 1)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================================================
// 8. TESTS — DELETE
// ==========================================================================
func TestUserHandler_Delete(t *testing.T) {
	t.Run("Happy Path - Delete berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 5, 1).Return(nil).Once()

		req := newRequestWithUser(http.MethodDelete, "/users/5", nil, 1)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID tidak valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		req := newRequestWithUser(http.MethodDelete, "/users/abc", nil, 1)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Hapus diri sendiri (HTTP 403)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 1, 1).
			Return(apperror.ErrForbidden).Once()

		req := newRequestWithUser(http.MethodDelete, "/users/1", nil, 1)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusForbidden, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Admin terakhir (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 1, 2).
			Return(apperror.ErrInvalidInput).Once()

		req := newRequestWithUser(http.MethodDelete, "/users/1", nil, 2)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - User tidak ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 999, 1).
			Return(apperror.ErrNotFound).Once()

		req := newRequestWithUser(http.MethodDelete, "/users/999", nil, 1)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================================================
// 9. TESTS — GET AVAILABLE PEGAWAI
// ==========================================================================
func TestUserHandler_GetAvailablePegawai(t *testing.T) {
	t.Run("Happy Path - Return list pegawai (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		mockResp := []dto.AvailablePegawaiResponse{
			{ID: 5, NIP: "555", Nama: "Budi"},
			{ID: 6, NIP: "666", Nama: "Ani"},
		}
		mockSvc.On("GetAvailablePegawai", mock.Anything, "", 50).
			Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/users/available-pegawai", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Query param search", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		mockResp := []dto.AvailablePegawaiResponse{}
		mockSvc.On("GetAvailablePegawai", mock.Anything, "budi", 50).
			Return(mockResp, nil).Once()

		req, _ := http.NewRequest(
			http.MethodGet,
			"/users/available-pegawai?search=budi",
			nil,
		)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Custom limit", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		mockResp := []dto.AvailablePegawaiResponse{}
		mockSvc.On("GetAvailablePegawai", mock.Anything, "", 20).
			Return(mockResp, nil).Once()

		req, _ := http.NewRequest(
			http.MethodGet,
			"/users/available-pegawai?limit=20",
			nil,
		)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Boundary - limit > 100 fallback ke 50", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		mockResp := []dto.AvailablePegawaiResponse{}
		mockSvc.On("GetAvailablePegawai", mock.Anything, "", 50).
			Return(mockResp, nil).Once()

		req, _ := http.NewRequest(
			http.MethodGet,
			"/users/available-pegawai?limit=999",
			nil,
		)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Boundary - limit invalid fallback ke 50", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		mockResp := []dto.AvailablePegawaiResponse{}
		mockSvc.On("GetAvailablePegawai", mock.Anything, "", 50).
			Return(mockResp, nil).Once()

		req, _ := http.NewRequest(
			http.MethodGet,
			"/users/available-pegawai?limit=xyz",
			nil,
		)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		mockSvc.On("GetAvailablePegawai", mock.Anything, "", 50).
			Return(nil, apperror.ErrInternalServer).Once()

		req, _ := http.NewRequest(http.MethodGet, "/users/available-pegawai", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================================================
// 10. TESTS — ROUTING PRIORITY
// ==========================================================================
func TestUserHandler_Routing(t *testing.T) {
	t.Run("Route /users/available-pegawai TIDAK dianggap sebagai ID", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		mockResp := []dto.AvailablePegawaiResponse{}
		mockSvc.On("GetAvailablePegawai", mock.Anything, "", 50).
			Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/users/available-pegawai", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)

		// GetByID TIDAK boleh dipanggil (karena bukan /users/{id})
		mockSvc.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Route /users/{id} tetap berfungsi", func(t *testing.T) {
		mockSvc := new(MockUserService)
		router := setupTestUserRouter(mockSvc)

		mockResp := &dto.UserResponse{ID: 5, NIP: "555", Role: "pegawai", IsActive: true}
		mockSvc.On("GetByID", mock.Anything, 5).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/users/5", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================================================
// 11. UNUSED IMPORT GUARD — entity (dipakai di tempat lain)
// ==========================================================================
// Pakai entity di sini supaya import tidak unused (kalau nanti butuh).
var _ = errors.New
var _ = entity.User{}
var _ = assert.New

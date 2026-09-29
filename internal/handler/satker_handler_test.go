package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ==========================================
// 1. SETUP MOCK SERVICE
// ==========================================
type MockSatkerService struct {
	mock.Mock
}

func (m *MockSatkerService) Create(
	ctx context.Context,
	req *dto.CreateSatuanKerjaRequest,
) (*dto.SatuanKerjaResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.SatuanKerjaResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockSatkerService) GetByID(ctx context.Context, id int64) (*dto.SatuanKerjaResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.SatuanKerjaResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockSatkerService) GetAll(ctx context.Context) ([]*dto.SatuanKerjaResponse, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*dto.SatuanKerjaResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockSatkerService) GetTree(ctx context.Context) ([]*dto.SatuanKerjaTreeResponse, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*dto.SatuanKerjaTreeResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockSatkerService) Update(
	ctx context.Context,
	id int64,
	req *dto.UpdateSatuanKerjaRequest,
) (*dto.SatuanKerjaResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.SatuanKerjaResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockSatkerService) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ==========================================
// 2. HELPER SETUP ROUTER
// ==========================================
func setupTestSatkerRouter(mockSvc *MockSatkerService) *chi.Mux {
	r := chi.NewRouter()
	v := validator.New()

	h := NewSatkerHandler(mockSvc, v)
	h.RegisterRoutes(r)

	return r
}

// ==========================================
// 3. HELPER: pointer
// ==========================================
func strPtrHandler(s string) *string { return &s }
func i64PtrHandler(i int64) *int64   { return &i }

// ==========================================
// 4. UNIT TESTS — CREATE
// ==========================================

func TestSatkerHandler_Create(t *testing.T) {
	t.Run("Happy Path - Berhasil root (HTTP 201)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		reqBody := &dto.CreateSatuanKerjaRequest{NamaSatuanKerja: "Dinas Pendidikan"}
		mockResp := &dto.SatuanKerjaResponse{ID: 1, NamaSatuanKerja: "Dinas Pendidikan"}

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

		reqBody := &dto.CreateSatuanKerjaRequest{
			NamaSatuanKerja: "Sub Bagian Umum dan Kepegawaian",
			Alias:           "Unpeg",
		}
		mockResp := &dto.SatuanKerjaResponse{
			ID:              1,
			NamaSatuanKerja: "Sub Bagian Umum dan Kepegawaian",
			Alias:           strPtrHandler("Unpeg"),
		}

		mockSvc.On("Create", mock.Anything, reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/satker/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Berhasil dengan Parent (HTTP 201)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		parentID := int64(10)
		reqBody := &dto.CreateSatuanKerjaRequest{
			NamaSatuanKerja: "Sekretariat",
			Alias:           "Sekret",
			ParentID:        &parentID,
		}
		mockResp := &dto.SatuanKerjaResponse{
			ID:              2,
			NamaSatuanKerja: "Sekretariat",
			Alias:           strPtrHandler("Sekret"),
			ParentID:        &parentID,
			ParentNama:      strPtrHandler("Dinas Pariwisata"),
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

		reqBody := &dto.CreateSatuanKerjaRequest{NamaSatuanKerja: ""}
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

		longAlias := strings.Repeat("x", 60)

		reqBody := &dto.CreateSatuanKerjaRequest{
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

	t.Run("Negative Path - Service Error Duplicate (HTTP 409)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		reqBody := &dto.CreateSatuanKerjaRequest{NamaSatuanKerja: "Dinas Duplikat"}
		mockSvc.On("Create", mock.Anything, reqBody).Return(nil, apperror.ErrDuplicateData).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/satker/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusConflict, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Parent Not Found (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		badParent := int64(9999)
		reqBody := &dto.CreateSatuanKerjaRequest{
			NamaSatuanKerja: "Sekretariat",
			ParentID:        &badParent,
		}
		mockSvc.On("Create", mock.Anything, reqBody).Return(nil, apperror.ErrInvalidInput).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/satker/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================
// 5. UNIT TESTS — GET ALL
// ==========================================

func TestSatkerHandler_GetAll(t *testing.T) {
	t.Run("Happy Path - Mengembalikan List Satker (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		mockResp := []*dto.SatuanKerjaResponse{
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

	t.Run("Happy Path - List dengan Alias & Parent (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		parentID := int64(1)
		mockResp := []*dto.SatuanKerjaResponse{
			{ID: 1, NamaSatuanKerja: "Dinas Pariwisata", Alias: strPtrHandler("Dispar")},
			{
				ID: 2, NamaSatuanKerja: "Sekretariat", Alias: strPtrHandler("Sekret"),
				ParentID: &parentID, ParentNama: strPtrHandler("Dinas Pariwisata"),
				ChildCount: 3, PegawaiCount: 5,
			},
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

		mockResp := []*dto.SatuanKerjaResponse{}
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

		require.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================
// 6. UNIT TESTS — GET TREE (BARU)
// ==========================================

func TestSatkerHandler_GetTree(t *testing.T) {
	t.Run("Happy Path - Mengembalikan Tree (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		parentID := int64(1)
		mockResp := []*dto.SatuanKerjaTreeResponse{
			{
				ID: 1, NamaSatuanKerja: "Dinas Pariwisata",
				Alias:      strPtrHandler("Dispar"),
				ChildCount: 1, PegawaiCount: 1,
				Children: []*dto.SatuanKerjaTreeResponse{
					{
						ID: 2, NamaSatuanKerja: "Sekretariat",
						Alias:      strPtrHandler("Sekret"),
						ParentID:   &parentID,
						ChildCount: 0, PegawaiCount: 5,
						Children: []*dto.SatuanKerjaTreeResponse{},
					},
				},
			},
		}
		mockSvc.On("GetTree", mock.Anything).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/satker/tree", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Tree Kosong (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		mockResp := []*dto.SatuanKerjaTreeResponse{}
		mockSvc.On("GetTree", mock.Anything).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/satker/tree", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		mockSvc.On("GetTree", mock.Anything).Return(nil, apperror.ErrInternalServer).Once()

		req, _ := http.NewRequest(http.MethodGet, "/satker/tree", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Routing — /satker/tree TIDAK dianggap sebagai ID", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		mockResp := []*dto.SatuanKerjaTreeResponse{}
		mockSvc.On("GetTree", mock.Anything).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/satker/tree", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)

		// GetByID TIDAK boleh dipanggil
		mockSvc.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================
// 7. UNIT TESTS — GET BY ID
// ==========================================

func TestSatkerHandler_GetByID(t *testing.T) {
	t.Run("Happy Path - Ditemukan (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		mockResp := &dto.SatuanKerjaResponse{ID: 5, NamaSatuanKerja: "Dinas Sosial"}
		mockSvc.On("GetByID", mock.Anything, int64(5)).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/satker/5", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Ditemukan dengan Alias & Parent (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		parentID := int64(1)
		mockResp := &dto.SatuanKerjaResponse{
			ID:              5,
			NamaSatuanKerja: "Dinas Pariwisata",
			Alias:           strPtrHandler("Disparda"),
			ParentID:        &parentID,
			ParentNama:      strPtrHandler("Kementerian"),
			ChildCount:      3,
			PegawaiCount:    10,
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

	t.Run("Negative Path - ID Nol (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodGet, "/satker/0", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - ID Negatif (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodGet, "/satker/-1", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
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
// 8. UNIT TESTS — UPDATE
// ==========================================

func TestSatkerHandler_Update(t *testing.T) {
	t.Run("Happy Path - Update Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		reqBody := &dto.UpdateSatuanKerjaRequest{NamaSatuanKerja: "Dinas Baru"}
		mockResp := &dto.SatuanKerjaResponse{ID: 2, NamaSatuanKerja: "Dinas Baru"}

		mockSvc.On("Update", mock.Anything, int64(2), reqBody).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/satker/2", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Update Alias & Parent (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		newParentID := int64(3)
		reqBody := &dto.UpdateSatuanKerjaRequest{
			NamaSatuanKerja: "Sekretariat",
			Alias:           "Sekret-Baru",
			ParentID:        &newParentID,
		}
		mockResp := &dto.SatuanKerjaResponse{
			ID:              2,
			NamaSatuanKerja: "Sekretariat",
			Alias:           strPtrHandler("Sekret-Baru"),
			ParentID:        &newParentID,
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

		reqBody := &dto.UpdateSatuanKerjaRequest{NamaSatuanKerja: "Dinas Baru"}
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

		reqBody := &dto.UpdateSatuanKerjaRequest{NamaSatuanKerja: ""}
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

		reqBody := &dto.UpdateSatuanKerjaRequest{NamaSatuanKerja: "Satker Fiktif"}
		mockSvc.On("Update", mock.Anything, int64(9999), reqBody).Return(nil, apperror.ErrNotFound).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/satker/9999", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Circular Reference (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		childID := int64(2)
		reqBody := &dto.UpdateSatuanKerjaRequest{
			NamaSatuanKerja: "Dinas",
			ParentID:        &childID,
		}
		mockSvc.On("Update", mock.Anything, int64(1), reqBody).
			Return(nil, apperror.ErrInvalidInput).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/satker/1", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Duplicate Alias/Nama (HTTP 409)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		reqBody := &dto.UpdateSatuanKerjaRequest{NamaSatuanKerja: "Dinas Duplikat"}
		mockSvc.On("Update", mock.Anything, int64(2), reqBody).
			Return(nil, apperror.ErrDuplicateData).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/satker/2", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusConflict, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================
// 9. UNIT TESTS — DELETE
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

	t.Run("Negative Path - ID Nol (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodDelete, "/satker/0", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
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

	t.Run("Negative Path - Masih Punya Child (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, int64(1)).
			Return(apperror.ErrInvalidInput).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/satker/1", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Masih Punya Pegawai (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockSatkerService)
		router := setupTestSatkerRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, int64(1)).
			Return(apperror.ErrInvalidInput).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/satker/1", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================
// 10. UNUSED IMPORT GUARD
// ==========================================
var _ = assert.New
var _ = i64PtrHandler

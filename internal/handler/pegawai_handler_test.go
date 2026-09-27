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
// 1. MOCK SERVICE — sesuai interface service.PegawaiService
// ==========================================================================
type MockPegawaiService struct {
	mock.Mock
}

func (m *MockPegawaiService) Create(ctx context.Context, req *dto.CreatePegawaiRequest, createdBy int) (*dto.PegawaiResponse, error) {
	args := m.Called(ctx, req, createdBy)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.PegawaiResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiService) GetAll(ctx context.Context, search string, page, limit int) (*dto.PegawaiListResponse, error) {
	args := m.Called(ctx, search, page, limit)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.PegawaiListResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiService) GetByID(ctx context.Context, id int) (*dto.PegawaiResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.PegawaiResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiService) GetByNIP(ctx context.Context, nip string) (*dto.PegawaiResponse, error) {
	args := m.Called(ctx, nip)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.PegawaiResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiService) Update(ctx context.Context, id int, req *dto.UpdatePegawaiRequest, updatedBy int) (*dto.PegawaiResponse, error) {
	args := m.Called(ctx, id, req, updatedBy)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.PegawaiResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiService) Delete(ctx context.Context, id, deletedBy int) error {
	args := m.Called(ctx, id, deletedBy)
	return args.Error(0)
}

// UpdateNIP — sesuai signature interface service.PegawaiService
func (m *MockPegawaiService) UpdateNIP(ctx context.Context, id int, req *dto.UpdateNIPRequest, updatedBy int) (*dto.PegawaiResponse, error) {
	args := m.Called(ctx, id, req, updatedBy)
	if args.Get(0) != nil {
		return args.Get(0).(*dto.PegawaiResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

// GetAuditNIP — return slice of pointer, sesuai interface
func (m *MockPegawaiService) GetAuditNIP(ctx context.Context, pegawaiID int) ([]*dto.AuditNIPResponse, error) {
	args := m.Called(ctx, pegawaiID)
	if args.Get(0) != nil {
		return args.Get(0).([]*dto.AuditNIPResponse), args.Error(1)
	}
	return nil, args.Error(1)
}

// ==========================================================================
// 2. HELPER SETUP ROUTER
// ==========================================================================
func setupTestPegawaiRouter(mockSvc *MockPegawaiService) *chi.Mux {
	r := chi.NewRouter()
	v := validator.New()

	h := handler.NewPegawaiHandler(mockSvc, v)
	h.RegisterRoutes(r)

	return r
}

// createdBy/updatedBy/deletedBy di handler bernilai 0 (placeholder).
const testActorID = 0

// ==========================================================================
// 3. UNIT TESTS - CREATE
// ==========================================================================
func TestPegawaiHandler_Create(t *testing.T) {
	t.Run("Happy Path - Berhasil (HTTP 201)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			StatusPegawaiID: 1,
			Nama:            "Budi Santoso",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			NomorSKGolongan: "SK-GOL/2020",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
			NomorSKJabatan:  "SK-JAB/2020",
		}
		mockResp := &dto.PegawaiResponse{
			ID: 1, NIP: "199001012020011001", Nama: "Budi Santoso", StatusPegawaiID: 1,
		}

		mockSvc.On("Create", mock.Anything, reqBody, testActorID).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/pegawai/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal Nama Kosong (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			StatusPegawaiID: 1,
			Nama:            "",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/pegawai/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal Nama Terlalu Pendek (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			StatusPegawaiID: 1,
			Nama:            "B",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/pegawai/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal StatusPegawaiID Nol (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			StatusPegawaiID: 0,
			Nama:            "Budi",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/pegawai/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal GolonganID Nol (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			StatusPegawaiID: 1,
			Nama:            "Budi",
			GolonganID:      0,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/pegawai/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal TMT Golongan Kosong (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			StatusPegawaiID: 1,
			Nama:            "Budi",
			GolonganID:      1,
			TMTGolongan:     "",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/pegawai/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal TMT Jabatan Kosong (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			StatusPegawaiID: 1,
			Nama:            "Budi",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/pegawai/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal NIP Terlalu Pendek (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.CreatePegawaiRequest{
			NIP:             "123",
			Password:        "rahasia123",
			StatusPegawaiID: 1,
			Nama:            "Budi",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/pegawai/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal AvatarURL Tidak Valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			StatusPegawaiID: 1,
			Nama:            "Budi",
			AvatarURL:       "bukan-url",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPost, "/pegawai/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Body Bukan JSON Valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		invalidBody := bytes.NewBufferString("{invalid json")

		req, _ := http.NewRequest(http.MethodPost, "/pegawai/", invalidBody)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Duplicate (HTTP 409/400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			StatusPegawaiID: 1,
			Nama:            "Budi",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
		}
		mockSvc.On("Create", mock.Anything, reqBody, testActorID).Return(nil, apperror.ErrDuplicateData).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/pegawai/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.True(t,
			w.Code == http.StatusConflict || w.Code == http.StatusBadRequest,
			"expected 409 or 400, got %d", w.Code,
		)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Invalid Input (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			StatusPegawaiID: 1,
			Nama:            "Budi",
			GolonganID:      99999,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
		}
		mockSvc.On("Create", mock.Anything, reqBody, testActorID).Return(nil, apperror.ErrInvalidInput).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/pegawai/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Generic (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.CreatePegawaiRequest{
			NIP:             "199001012020011001",
			StatusPegawaiID: 1,
			Nama:            "Budi",
			GolonganID:      1,
			TMTGolongan:     "2020-01-15",
			JabatanID:       1,
			SatuanKerjaID:   1,
			TMTJabatan:      "2020-01-15",
		}
		mockSvc.On("Create", mock.Anything, reqBody, testActorID).Return(nil, apperror.ErrInternalServer).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/pegawai/", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================================================
// 4. UNIT TESTS - GET ALL
// ==========================================================================
func TestPegawaiHandler_GetAll(t *testing.T) {
	t.Run("Happy Path - Mengembalikan List Pegawai (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		mockResp := &dto.PegawaiListResponse{
			Data: []dto.PegawaiResponse{
				{ID: 1, Nama: "Budi", StatusPegawaiID: 1},
				{ID: 2, Nama: "Ani", StatusPegawaiID: 1},
			},
			Pagination: dto.Pagination{
				Page: 1, Limit: 10, Total: 2, TotalPages: 1,
			},
		}
		mockSvc.On("GetAll", mock.Anything, "", 1, 10).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Database Kosong (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		mockResp := &dto.PegawaiListResponse{
			Data:       []dto.PegawaiResponse{},
			Pagination: dto.Pagination{Page: 1, Limit: 10, Total: 0, TotalPages: 0},
		}
		mockSvc.On("GetAll", mock.Anything, "", 1, 10).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Search & Pagination dari Query String", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		mockResp := &dto.PegawaiListResponse{
			Data:       []dto.PegawaiResponse{},
			Pagination: dto.Pagination{Page: 2, Limit: 5, Total: 0, TotalPages: 0},
		}
		mockSvc.On("GetAll", mock.Anything, "budi", 2, 5).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/?search=budi&page=2&limit=5", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Edge Case - Page Negatif Dinormalisasi ke 1 oleh Handler", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		mockResp := &dto.PegawaiListResponse{
			Data:       []dto.PegawaiResponse{},
			Pagination: dto.Pagination{Page: 1, Limit: 10},
		}
		mockSvc.On("GetAll", mock.Anything, "", 1, 10).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/?page=-5", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Edge Case - Limit > 100 Dinormalisasi ke Default oleh Handler", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		mockResp := &dto.PegawaiListResponse{
			Data:       []dto.PegawaiResponse{},
			Pagination: dto.Pagination{Page: 1, Limit: 10},
		}
		mockSvc.On("GetAll", mock.Anything, "", 1, 10).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/?limit=9999", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Generic (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		mockSvc.On("GetAll", mock.Anything, "", 1, 10).
			Return(nil, apperror.ErrInternalServer).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================================================
// 5. UNIT TESTS - GET BY ID
// ==========================================================================
func TestPegawaiHandler_GetByID(t *testing.T) {
	t.Run("Happy Path - Ditemukan (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		mockResp := &dto.PegawaiResponse{
			ID: 5, Nama: "Budi", StatusPegawaiID: 1,
		}
		mockSvc.On("GetByID", mock.Anything, 5).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/5", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/abc", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Negatif (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/-1", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Boundary - ID Nol (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/0", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		mockSvc.On("GetByID", mock.Anything, 9999).Return(nil, apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/9999", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Generic (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		mockSvc.On("GetByID", mock.Anything, 1).
			Return(nil, apperror.ErrInternalServer).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/1", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================================================
// 6. UNIT TESTS - GET BY NIP
// ==========================================================================
func TestPegawaiHandler_GetByNIP(t *testing.T) {
	t.Run("Happy Path - Ditemukan (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		mockResp := &dto.PegawaiResponse{
			ID: 5, NIP: "199001012020011001", Nama: "Budi",
		}
		mockSvc.On("GetByNIP", mock.Anything, "199001012020011001").
			Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/nip/199001012020011001", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - NIP Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		mockSvc.On("GetByNIP", mock.Anything, "999").
			Return(nil, apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/nip/999", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Generic (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		mockSvc.On("GetByNIP", mock.Anything, "123").
			Return(nil, apperror.ErrInternalServer).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/nip/123", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================================================
// 7. UNIT TESTS - UPDATE
// ==========================================================================
func TestPegawaiHandler_Update(t *testing.T) {
	t.Run("Happy Path - Update Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.UpdatePegawaiRequest{
			StatusPegawaiID: 1,
			Nama:            "Budi Updated",
		}
		mockResp := &dto.PegawaiResponse{
			ID: 2, Nama: "Budi Updated", StatusPegawaiID: 1,
		}

		mockSvc.On("Update", mock.Anything, 2, reqBody, testActorID).Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/pegawai/2", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.UpdatePegawaiRequest{
			StatusPegawaiID: 1,
			Nama:            "Budi",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/pegawai/abc", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal Nama Kosong (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.UpdatePegawaiRequest{
			StatusPegawaiID: 1,
			Nama:            "",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/pegawai/2", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal StatusPegawaiID Nol (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.UpdatePegawaiRequest{
			StatusPegawaiID: 0,
			Nama:            "Budi",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/pegawai/2", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal AvatarURL Tidak Valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.UpdatePegawaiRequest{
			StatusPegawaiID: 1,
			Nama:            "Budi",
			AvatarURL:       "bukan-url",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPut, "/pegawai/2", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Body Bukan JSON Valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		invalidBody := bytes.NewBufferString("{invalid json")

		req, _ := http.NewRequest(http.MethodPut, "/pegawai/2", invalidBody)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.UpdatePegawaiRequest{
			StatusPegawaiID: 1,
			Nama:            "Budi",
		}
		mockSvc.On("Update", mock.Anything, 9999, reqBody, testActorID).
			Return(nil, apperror.ErrNotFound).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/pegawai/9999", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Duplicate saat Update (HTTP 409/400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.UpdatePegawaiRequest{
			StatusPegawaiID: 1,
			Nama:            "Sudah Ada",
		}
		mockSvc.On("Update", mock.Anything, 2, reqBody, testActorID).
			Return(nil, apperror.ErrDuplicateData).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPut, "/pegawai/2", bytes.NewBuffer(body))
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
// 8. UNIT TESTS - DELETE
// ==========================================================================
func TestPegawaiHandler_Delete(t *testing.T) {
	t.Run("Happy Path - Delete Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 1, testActorID).Return(nil).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/pegawai/1", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodDelete, "/pegawai/abc", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Negatif (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodDelete, "/pegawai/-1", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 9999, testActorID).Return(apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/pegawai/9999", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Foreign Key Restrict (HTTP 400/500)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		mockSvc.On("Delete", mock.Anything, 5, testActorID).Return(apperror.ErrInvalidInput).Once()

		req, _ := http.NewRequest(http.MethodDelete, "/pegawai/5", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.True(t,
			w.Code == http.StatusBadRequest || w.Code == http.StatusInternalServerError,
			"expected 400 or 500, got %d", w.Code,
		)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================================================
// 9. UNIT TESTS - UPDATE NIP (PATCH /pegawai/{id}/nip)
// ==========================================================================
func TestPegawaiHandler_UpdateNIP(t *testing.T) {
	t.Run("Happy Path - Update NIP Berhasil (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.UpdateNIPRequest{
			NIP:    "199001012020011002",
			Alasan: "Salah input NIP saat pembuatan data",
		}
		mockResp := &dto.PegawaiResponse{
			ID: 2, NIP: "199001012020011002", Nama: "Budi",
		}

		mockSvc.On("UpdateNIP", mock.Anything, 2, reqBody, testActorID).
			Return(mockResp, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPatch, "/pegawai/2/nip", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.UpdateNIPRequest{
			NIP:    "199001012020011002",
			Alasan: "Salah input NIP saat pembuatan data",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPatch, "/pegawai/abc/nip", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "UpdateNIP", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal NIP Kosong (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.UpdateNIPRequest{
			NIP:    "",
			Alasan: "Salah input NIP saat pembuatan data",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPatch, "/pegawai/2/nip", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "UpdateNIP", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal NIP Terlalu Pendek (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.UpdateNIPRequest{
			NIP:    "123",
			Alasan: "Salah input NIP saat pembuatan data",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPatch, "/pegawai/2/nip", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "UpdateNIP", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal NIP Non-Numerik (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.UpdateNIPRequest{
			NIP:    "abcdefghij",
			Alasan: "Salah input NIP saat pembuatan data",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPatch, "/pegawai/2/nip", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "UpdateNIP", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal Alasan Kosong (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.UpdateNIPRequest{
			NIP:    "199001012020011002",
			Alasan: "",
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPatch, "/pegawai/2/nip", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "UpdateNIP", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Validasi Gagal Alasan < 10 Karakter (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.UpdateNIPRequest{
			NIP:    "199001012020011002",
			Alasan: "pendek", // 6 karakter, min=10
		}
		body, _ := json.Marshal(reqBody)

		req, _ := http.NewRequest(http.MethodPatch, "/pegawai/2/nip", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "UpdateNIP", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Body Bukan JSON Valid (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		invalidBody := bytes.NewBufferString("{invalid json")

		req, _ := http.NewRequest(http.MethodPatch, "/pegawai/2/nip", invalidBody)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "UpdateNIP", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.UpdateNIPRequest{
			NIP:    "199001012020011002",
			Alasan: "Salah input NIP saat pembuatan data",
		}
		mockSvc.On("UpdateNIP", mock.Anything, 9999, reqBody, testActorID).
			Return(nil, apperror.ErrNotFound).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPatch, "/pegawai/9999/nip", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - NIP Duplikat (HTTP 409/400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.UpdateNIPRequest{
			NIP:    "199001012020011001",
			Alasan: "Salah input NIP saat pembuatan data",
		}
		mockSvc.On("UpdateNIP", mock.Anything, 2, reqBody, testActorID).
			Return(nil, apperror.ErrDuplicateData).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPatch, "/pegawai/2/nip", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.True(t,
			w.Code == http.StatusConflict || w.Code == http.StatusBadRequest,
			"expected 409 or 400, got %d", w.Code,
		)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Forbidden (Bukan Admin) (HTTP 403)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.UpdateNIPRequest{
			NIP:    "199001012020011002",
			Alasan: "Salah input NIP saat pembuatan data",
		}
		mockSvc.On("UpdateNIP", mock.Anything, 2, reqBody, testActorID).
			Return(nil, apperror.ErrForbidden).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPatch, "/pegawai/2/nip", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusForbidden, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Generic (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		reqBody := &dto.UpdateNIPRequest{
			NIP:    "199001012020011002",
			Alasan: "Salah input NIP saat pembuatan data",
		}
		mockSvc.On("UpdateNIP", mock.Anything, 2, reqBody, testActorID).
			Return(nil, apperror.ErrInternalServer).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPatch, "/pegawai/2/nip", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

// ==========================================================================
// 10. UNIT TESTS - GET AUDIT NIP (GET /pegawai/{id}/audit-nip)
// ==========================================================================
func TestPegawaiHandler_GetAuditNIP(t *testing.T) {
	t.Run("Happy Path - Mengembalikan Audit NIP (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		mockResp := []*dto.AuditNIPResponse{
			{
				ID:           1,
				PegawaiID:    5,
				NIPLama:      "199001012020011001",
				NIPBaru:      "199001012020011002",
				Alasan:       "Salah input NIP saat pembuatan data",
				DiubahOleh:   1,
				NamaPengubah: "Admin",
				CreatedAt:    time.Now(),
			},
		}
		mockSvc.On("GetAuditNIP", mock.Anything, 5).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/5/audit-nip", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Happy Path - Audit Kosong (HTTP 200)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		mockResp := []*dto.AuditNIPResponse{}
		mockSvc.On("GetAuditNIP", mock.Anything, 5).Return(mockResp, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/5/audit-nip", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - ID Bukan Angka (HTTP 400)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/abc/audit-nip", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "GetAuditNIP", mock.Anything, mock.Anything)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Data Tidak Ditemukan (HTTP 404)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		mockSvc.On("GetAuditNIP", mock.Anything, 9999).
			Return(nil, apperror.ErrNotFound).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/9999/audit-nip", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Negative Path - Service Error Generic (HTTP 500)", func(t *testing.T) {
		mockSvc := new(MockPegawaiService)
		router := setupTestPegawaiRouter(mockSvc)

		mockSvc.On("GetAuditNIP", mock.Anything, 1).
			Return(nil, apperror.ErrInternalServer).Once()

		req, _ := http.NewRequest(http.MethodGet, "/pegawai/1/audit-nip", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusInternalServerError, w.Code)
		mockSvc.AssertExpectations(t)
	})
}

package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/service"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ==========================================================================
// MOCK — KuotaCutiRepository (lengkap — 8 method)
// ==========================================================================
type MockKuotaCutiRepoForService struct{ mock.Mock }

func (m *MockKuotaCutiRepoForService) FindByID(
	ctx context.Context,
	id int,
) (*entity.KuotaCuti, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.KuotaCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockKuotaCutiRepoForService) FindByPegawaiJenisTahun(
	ctx context.Context,
	pegawaiID, jenisCutiID, tahun int,
) (*entity.KuotaCuti, error) {
	args := m.Called(ctx, pegawaiID, jenisCutiID, tahun)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.KuotaCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockKuotaCutiRepoForService) FindAll(
	ctx context.Context,
	filter repository.KuotaCutiFilter,
) ([]*entity.KuotaCuti, int, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.KuotaCuti), args.Int(1), args.Error(2)
	}
	return nil, args.Int(1), args.Error(2)
}

func (m *MockKuotaCutiRepoForService) Update(
	ctx context.Context,
	kuota *entity.KuotaCuti,
) error {
	args := m.Called(ctx, kuota)
	return args.Error(0)
}

func (m *MockKuotaCutiRepoForService) CreateBatch(
	ctx context.Context,
	list []*entity.KuotaCuti,
) error {
	args := m.Called(ctx, list)
	return args.Error(0)
}

func (m *MockKuotaCutiRepoForService) IncrementTerpakai(
	ctx context.Context,
	pegawaiID, jenisCutiID, tahun, jumlah int,
) error {
	args := m.Called(ctx, pegawaiID, jenisCutiID, tahun, jumlah)
	return args.Error(0)
}

func (m *MockKuotaCutiRepoForService) DecrementTerpakai(
	ctx context.Context,
	pegawaiID, jenisCutiID, tahun, jumlah int,
) error {
	args := m.Called(ctx, pegawaiID, jenisCutiID, tahun, jumlah)
	return args.Error(0)
}

func (m *MockKuotaCutiRepoForService) FindByPegawaiTahun(
	ctx context.Context,
	pegawaiID, tahun int,
) ([]*entity.KuotaCuti, error) {
	args := m.Called(ctx, pegawaiID, tahun)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.KuotaCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

// ✅ Method atomic baru #1 — untuk memenuhi interface JenisCutiRepository
func (m *MockJenisCutiRepoForKuota) CreateWithKuota(
	ctx context.Context,
	jenisCuti *entity.JenisCuti,
	kuotaList []*entity.JenisCutiKuota,
) error {
	args := m.Called(ctx, jenisCuti, kuotaList)
	if args.Error(0) == nil {
		jenisCuti.ID = 1
		jenisCuti.CreatedAt = time.Now()
		jenisCuti.UpdatedAt = time.Now()

		for i, k := range kuotaList {
			k.ID = 100 + i
			k.JenisCutiID = jenisCuti.ID
			k.CreatedAt = time.Now()
			k.UpdatedAt = time.Now()
		}
	}
	return args.Error(0)
}

// ✅ Method atomic baru #2
func (m *MockJenisCutiRepoForKuota) UpdateWithKuota(
	ctx context.Context,
	jenisCuti *entity.JenisCuti,
	kuotaList []*entity.JenisCutiKuota,
) error {
	args := m.Called(ctx, jenisCuti, kuotaList)
	if args.Error(0) == nil {
		for i, k := range kuotaList {
			k.ID = 200 + i
			k.JenisCutiID = jenisCuti.ID
		}
	}
	return args.Error(0)
}

// ==========================================================================
// MOCK — PegawaiRepository (lengkap — 14 method)
// ==========================================================================
type MockPegawaiRepoForKuota struct{ mock.Mock }

func (m *MockPegawaiRepoForKuota) CreateWithRiwayat(
	ctx context.Context,
	pegawai *entity.Pegawai,
	golonganID, jabatanID, satuanKerjaID int,
	tmtGolongan, nomorSKGolongan string,
	tmtJabatan, nomorSKJabatan string,
) error {
	args := m.Called(ctx, pegawai, golonganID, jabatanID, satuanKerjaID,
		tmtGolongan, nomorSKGolongan, tmtJabatan, nomorSKJabatan)
	return args.Error(0)
}

func (m *MockPegawaiRepoForKuota) CreateWithRiwayatAndUser(
	ctx context.Context,
	pegawai *entity.Pegawai,
	user *entity.User,
	golonganID, jabatanID, satuanKerjaID int,
	tmtGolongan, nomorSKGolongan string,
	tmtJabatan, nomorSKJabatan string,
) error {
	args := m.Called(ctx, pegawai, user, golonganID, jabatanID, satuanKerjaID,
		tmtGolongan, nomorSKGolongan, tmtJabatan, nomorSKJabatan)
	return args.Error(0)
}

func (m *MockPegawaiRepoForKuota) FindByID(
	ctx context.Context,
	id int,
) (*entity.Pegawai, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.Pegawai), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForKuota) FindByNIP(
	ctx context.Context,
	nip string,
) (*entity.Pegawai, error) {
	args := m.Called(ctx, nip)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.Pegawai), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForKuota) FindAll(
	ctx context.Context,
	search string,
	limit, offset int,
) ([]*entity.Pegawai, int, error) {
	args := m.Called(ctx, search, limit, offset)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.Pegawai), args.Int(1), args.Error(2)
	}
	return nil, args.Int(1), args.Error(2)
}

func (m *MockPegawaiRepoForKuota) Update(
	ctx context.Context,
	pegawai *entity.Pegawai,
) error {
	args := m.Called(ctx, pegawai)
	return args.Error(0)
}

func (m *MockPegawaiRepoForKuota) SoftDelete(
	ctx context.Context,
	id, deletedBy int,
) error {
	args := m.Called(ctx, id, deletedBy)
	return args.Error(0)
}

func (m *MockPegawaiRepoForKuota) UpdateNIP(
	ctx context.Context,
	id int,
	newNIP string,
) error {
	args := m.Called(ctx, id, newNIP)
	return args.Error(0)
}

func (m *MockPegawaiRepoForKuota) FindAllForExport(
	ctx context.Context,
	search string,
) ([]*entity.PegawaiExportView, error) {
	args := m.Called(ctx, search)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.PegawaiExportView), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForKuota) FindAllNIPs(
	ctx context.Context,
) (map[string]bool, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).(map[string]bool), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForKuota) BulkInsertWithRiwayat(
	ctx context.Context,
	items []*repository.BulkInsertPegawaiItem,
) error {
	args := m.Called(ctx, items)
	return args.Error(0)
}

func (m *MockPegawaiRepoForKuota) FindPejabatByEselon(
	ctx context.Context,
	satkerID int64,
	eselonTingkat int,
	excludeID int,
) (*entity.Pegawai, error) {
	args := m.Called(ctx, satkerID, eselonTingkat, excludeID)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.Pegawai), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForKuota) FindSatkerHierarchy(
	ctx context.Context,
	satkerID int64,
) (selfID, parentID, rootID int64, err error) {
	args := m.Called(ctx, satkerID)

	if v := args.Get(0); v != nil {
		selfID = toInt64Kuota(v)
	}
	if v := args.Get(1); v != nil {
		parentID = toInt64Kuota(v)
	}
	if v := args.Get(2); v != nil {
		rootID = toInt64Kuota(v)
	}

	return selfID, parentID, rootID, args.Error(3)
}

func (m *MockPegawaiRepoForKuota) FindPegawaiLengkap(
	ctx context.Context,
	pegawaiID int,
) (*entity.PegawaiLengkap, error) {
	args := m.Called(ctx, pegawaiID)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.PegawaiLengkap), args.Error(1)
	}
	return nil, args.Error(1)
}

// toInt64Kuota — helper konversi int/int64 dari mock.
func toInt64Kuota(v any) int64 {
	switch val := v.(type) {
	case int:
		return int64(val)
	case int64:
		return val
	case int32:
		return int64(val)
	}
	return 0
}

// ==========================================================================
// MOCK — JenisCutiRepository (lengkap — 10 method)
// ==========================================================================
type MockJenisCutiRepoForKuota struct{ mock.Mock }

func (m *MockJenisCutiRepoForKuota) Create(
	ctx context.Context,
	jenisCuti *entity.JenisCuti,
) error {
	args := m.Called(ctx, jenisCuti)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForKuota) FindByID(
	ctx context.Context,
	id int,
) (*entity.JenisCuti, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.JenisCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForKuota) FindByKode(
	ctx context.Context,
	kode string,
) (*entity.JenisCuti, error) {
	args := m.Called(ctx, kode)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.JenisCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForKuota) FindAll(
	ctx context.Context,
) ([]*entity.JenisCuti, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.JenisCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForKuota) Update(
	ctx context.Context,
	jenisCuti *entity.JenisCuti,
) error {
	args := m.Called(ctx, jenisCuti)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForKuota) Delete(
	ctx context.Context,
	id int,
) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForKuota) FindKuotaByJenisCutiID(
	ctx context.Context,
	jenisCutiID int,
) ([]*entity.JenisCutiKuota, error) {
	args := m.Called(ctx, jenisCutiID)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.JenisCutiKuota), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForKuota) CreateKuota(
	ctx context.Context,
	kuota *entity.JenisCutiKuota,
) error {
	args := m.Called(ctx, kuota)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForKuota) UpdateKuota(
	ctx context.Context,
	kuota *entity.JenisCutiKuota,
) error {
	args := m.Called(ctx, kuota)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForKuota) DeleteKuotaByJenisCutiID(
	ctx context.Context,
	jenisCutiID int,
) error {
	args := m.Called(ctx, jenisCutiID)
	return args.Error(0)
}

// ==========================================================================
// TEST — GetByID
// ==========================================================================
func TestKuotaCutiService_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Ditemukan", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.KuotaCuti{
			ID: 1, PegawaiID: 10, JenisCutiID: 5, Tahun: 2026,
			KuotaAwal: 12, CarryOverN1: 6, CarryOverN2: 3, Terpakai: 5,
		}, nil)

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{
			ID: 10, Nama: "Budi", NIP: "123",
		}, nil)

		mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{
			ID: 5, Kode: "TAHUNAN", Nama: "Cuti Tahunan",
		}, nil)

		res, err := svc.GetByID(ctx, 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, 12, res.KuotaAwal)
		assert.Equal(t, 6, res.CarryOverN1)
		assert.Equal(t, 3, res.CarryOverN2)
		assert.Equal(t, 5, res.Terpakai)
		assert.Equal(t, 16, res.Sisa) // 12 + 6 + 3 - 5 = 16
		assert.Equal(t, "Budi", res.NamaPegawai)
		assert.Equal(t, "123", res.NIP)
		assert.Equal(t, "TAHUNAN", res.KodeJenisCuti)
	})

	t.Run("Happy Path - Sisa clamp ke 0 (terpakai > kuota)", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.KuotaCuti{
			ID: 1, PegawaiID: 10, JenisCutiID: 5, Tahun: 2026,
			KuotaAwal: 12, CarryOverN1: 0, CarryOverN2: 0, Terpakai: 20,
		}, nil)

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{ID: 5}, nil)

		res, err := svc.GetByID(ctx, 1)

		require.NoError(t, err)
		assert.Equal(t, 0, res.Sisa, "sisa harus 0, bukan negatif")
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows)

		res, err := svc.GetByID(ctx, 999)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Error DB generic", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		dbErr := errors.New("timeout")
		mockRepo.On("FindByID", ctx, 1).Return(nil, dbErr)

		res, err := svc.GetByID(ctx, 1)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
	})
}

// ==========================================================================
// TEST — GetAll
// ==========================================================================
func TestKuotaCutiService_GetAll(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Ada data", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockRepo.On("FindAll", ctx, mock.AnythingOfType("repository.KuotaCutiFilter")).
			Return([]*entity.KuotaCuti{
				{ID: 1, PegawaiID: 10, JenisCutiID: 5, Tahun: 2026, KuotaAwal: 12, Terpakai: 3},
				{ID: 2, PegawaiID: 11, JenisCutiID: 5, Tahun: 2026, KuotaAwal: 12, Terpakai: 0},
			}, 2, nil)

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10, Nama: "Budi"}, nil)
		mockPegawaiRepo.On("FindByID", ctx, 11).Return(&entity.Pegawai{ID: 11, Nama: "Ani"}, nil)
		mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{ID: 5, Kode: "TAHUNAN"}, nil)

		res, err := svc.GetAll(ctx, repository.KuotaCutiFilter{}, 1, 10)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Len(t, res.Data, 2)
		assert.Equal(t, 1, res.Pagination.Page)
		assert.Equal(t, 2, res.Pagination.Total)
	})

	t.Run("Happy Path - Halaman 2, total 25", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockRepo.On("FindAll", ctx, mock.Anything).
			Return([]*entity.KuotaCuti{{ID: 11}}, 25, nil)

		mockPegawaiRepo.On("FindByID", ctx, mock.Anything).
			Return(&entity.Pegawai{ID: 1}, nil)
		mockJenisRepo.On("FindByID", ctx, mock.Anything).
			Return(&entity.JenisCuti{ID: 1}, nil)

		res, err := svc.GetAll(ctx, repository.KuotaCutiFilter{}, 2, 10)

		require.NoError(t, err)
		assert.Equal(t, 2, res.Pagination.Page)
		assert.Equal(t, 25, res.Pagination.Total)
		assert.Equal(t, 3, res.Pagination.TotalPages)
	})

	t.Run("Edge Case - Total 0", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockRepo.On("FindAll", ctx, mock.Anything).
			Return([]*entity.KuotaCuti{}, 0, nil)

		res, err := svc.GetAll(ctx, repository.KuotaCutiFilter{}, 1, 10)

		require.NoError(t, err)
		assert.Empty(t, res.Data)
		assert.Equal(t, 0, res.Pagination.TotalPages)
	})

	t.Run("Edge Case - Page negatif dinormalisasi", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockRepo.On("FindAll", ctx, mock.Anything).Return([]*entity.KuotaCuti{}, 0, nil)

		res, err := svc.GetAll(ctx, repository.KuotaCutiFilter{}, -5, 10)

		require.NoError(t, err)
		assert.Equal(t, 1, res.Pagination.Page)
	})

	t.Run("Negative Path - Error DB", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		dbErr := errors.New("connection lost")
		mockRepo.On("FindAll", ctx, mock.Anything).Return(nil, 0, dbErr)

		res, err := svc.GetAll(ctx, repository.KuotaCutiFilter{}, 1, 10)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
	})
}

// ==========================================================================
// TEST — Update (override manual)
// ==========================================================================
func TestKuotaCutiService_Update(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Update berhasil", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.KuotaCuti{
			ID: 1, PegawaiID: 10, JenisCutiID: 5, Tahun: 2026,
		}, nil).Once()

		mockRepo.On("Update", ctx, mock.MatchedBy(func(k *entity.KuotaCuti) bool {
			return k.KuotaAwal == 15 &&
				k.CarryOverN1 == 5 &&
				k.CarryOverN2 == 3 &&
				k.Terpakai == 8
		})).Return(nil).Once()

		// Ambil ulang
		mockRepo.On("FindByID", ctx, 1).Return(&entity.KuotaCuti{
			ID: 1, PegawaiID: 10, JenisCutiID: 5, Tahun: 2026,
			KuotaAwal: 15, CarryOverN1: 5, CarryOverN2: 3, Terpakai: 8,
		}, nil).Once()

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{ID: 5}, nil)

		res, err := svc.Update(ctx, 1, &dto.UpdateKuotaCutiRequest{
			KuotaAwal:   15,
			CarryOverN1: 5,
			CarryOverN2: 3,
			Terpakai:    8,
		})

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 15, res.KuotaAwal)
		assert.Equal(t, 5, res.CarryOverN1)
		assert.Equal(t, 3, res.CarryOverN2)
		assert.Equal(t, 8, res.Terpakai)
		assert.Equal(t, 15, res.Sisa) // 15 + 5 + 3 - 8 = 15
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows)

		res, err := svc.Update(ctx, 999, &dto.UpdateKuotaCutiRequest{KuotaAwal: 12})

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Update error", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		dbErr := errors.New("db down")
		mockRepo.On("FindByID", ctx, 1).Return(&entity.KuotaCuti{ID: 1}, nil).Once()
		mockRepo.On("Update", ctx, mock.Anything).Return(dbErr)

		res, err := svc.Update(ctx, 1, &dto.UpdateKuotaCutiRequest{KuotaAwal: 12})

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - FK violation (23503)", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.KuotaCuti{ID: 1}, nil).Once()
		mockRepo.On("Update", ctx, mock.Anything).Return(&pgconn.PgError{Code: "23503"})

		res, err := svc.Update(ctx, 1, &dto.UpdateKuotaCutiRequest{KuotaAwal: 12})

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, res)
	})

	t.Run("Behavioral - FindByID dipanggil 2x", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.KuotaCuti{ID: 1, PegawaiID: 10, JenisCutiID: 5}, nil)
		mockRepo.On("Update", ctx, mock.Anything).Return(nil)
		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{ID: 5}, nil)

		_, err := svc.Update(ctx, 1, &dto.UpdateKuotaCutiRequest{KuotaAwal: 12})
		require.NoError(t, err)

		mockRepo.AssertNumberOfCalls(t, "FindByID", 2)
	})
}

// ==========================================================================
// TEST — GenerateForPegawai
// ==========================================================================
func TestKuotaCutiService_GenerateForPegawai(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Generate kuota tahunan", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)

		mockJenisRepo.On("FindAll", ctx).Return([]*entity.JenisCuti{
			{ID: 1, Kode: "TAHUNAN", Nama: "Cuti Tahunan", IsActive: true},
		}, nil)

		mockJenisRepo.On("FindKuotaByJenisCutiID", ctx, 1).Return([]*entity.JenisCutiKuota{
			{JenisCutiID: 1, KategoriPegawai: "PNS", KuotaDefault: 12},
		}, nil)

		mockRepo.On("CreateBatch", ctx, mock.MatchedBy(func(list []*entity.KuotaCuti) bool {
			return len(list) == 1 &&
				list[0].PegawaiID == 10 &&
				list[0].JenisCutiID == 1 &&
				list[0].Tahun == 2026 &&
				list[0].KuotaAwal == 12
		})).Return(nil)

		err := svc.GenerateForPegawai(ctx, 10, 2026)

		require.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Happy Path - Skip jenis cuti non-aktif", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)

		mockJenisRepo.On("FindAll", ctx).Return([]*entity.JenisCuti{
			{ID: 1, Kode: "TAHUNAN", IsActive: true},
			{ID: 2, Kode: "BESAR", IsActive: false}, // skip
		}, nil)

		mockJenisRepo.On("FindKuotaByJenisCutiID", ctx, 1).Return([]*entity.JenisCutiKuota{
			{KategoriPegawai: "PNS", KuotaDefault: 12},
		}, nil)

		mockRepo.On("CreateBatch", ctx, mock.MatchedBy(func(list []*entity.KuotaCuti) bool {
			return len(list) == 1 && list[0].JenisCutiID == 1
		})).Return(nil)

		err := svc.GenerateForPegawai(ctx, 10, 2026)

		require.NoError(t, err)
	})

	t.Run("Happy Path - Skip jenis cuti kuota 0 (kecuali SAKIT)", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)

		mockJenisRepo.On("FindAll", ctx).Return([]*entity.JenisCuti{
			{ID: 1, Kode: "TAHUNAN", IsActive: true},
			{ID: 2, Kode: "SAKIT", IsActive: true}, // SAKIT tetap di-generate walau kuota 0
		}, nil)

		mockJenisRepo.On("FindKuotaByJenisCutiID", ctx, 1).Return([]*entity.JenisCutiKuota{
			{KategoriPegawai: "PNS", KuotaDefault: 12},
		}, nil)

		mockJenisRepo.On("FindKuotaByJenisCutiID", ctx, 2).Return([]*entity.JenisCutiKuota{
			{KategoriPegawai: "PNS", KuotaDefault: 0},
		}, nil)

		mockRepo.On("CreateBatch", ctx, mock.MatchedBy(func(list []*entity.KuotaCuti) bool {
			return len(list) == 2 // TAHUNAN + SAKIT
		})).Return(nil)

		err := svc.GenerateForPegawai(ctx, 10, 2026)

		require.NoError(t, err)
	})

	t.Run("Negative Path - Pegawai tidak ditemukan", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockPegawaiRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows)

		err := svc.GenerateForPegawai(ctx, 999, 2026)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		mockRepo.AssertNotCalled(t, "CreateBatch", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - CreateBatch error", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)

		mockJenisRepo.On("FindAll", ctx).Return([]*entity.JenisCuti{
			{ID: 1, Kode: "TAHUNAN", IsActive: true},
		}, nil)

		mockJenisRepo.On("FindKuotaByJenisCutiID", ctx, 1).Return([]*entity.JenisCutiKuota{
			{KategoriPegawai: "PNS", KuotaDefault: 12},
		}, nil)

		dbErr := errors.New("insert failed")
		mockRepo.On("CreateBatch", ctx, mock.Anything).Return(dbErr)

		err := svc.GenerateForPegawai(ctx, 10, 2026)

		assert.ErrorIs(t, err, dbErr)
	})
}

// ==========================================================================
// TEST — TriggerCarryOver
// ==========================================================================
func TestKuotaCutiService_TriggerCarryOver(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Insert kuota baru (belum ada)", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return([]*entity.Pegawai{
			{ID: 10, Nama: "Budi"},
		}, 1, nil)

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{
			ID: 1, Kode: "TAHUNAN", Nama: "Cuti Tahunan",
		}, nil)

		// Sisa N-1 (2025)
		mockRepo.On("FindByPegawaiJenisTahun", ctx, 10, 1, 2025).Return(&entity.KuotaCuti{
			ID: 100, PegawaiID: 10, JenisCutiID: 1, Tahun: 2025,
			KuotaAwal: 12, CarryOverN1: 0, CarryOverN2: 0, Terpakai: 8,
			// sisa = 12 - 8 = 4 → carryOverN1 = 4
		}, nil)

		// Sisa N-2 (2024)
		mockRepo.On("FindByPegawaiJenisTahun", ctx, 10, 1, 2024).Return(&entity.KuotaCuti{
			ID: 101, PegawaiID: 10, JenisCutiID: 1, Tahun: 2024,
			KuotaAwal: 12, CarryOverN1: 0, CarryOverN2: 0, Terpakai: 5,
			// sisa = 12 - 5 = 7 → carryOverN2 = min(7, 6) = 6
		}, nil)

		// Kuota tahun baru BELUM ADA
		mockRepo.On("FindByPegawaiJenisTahun", ctx, 10, 1, 2026).Return(nil, pgx.ErrNoRows)

		// Kuota default
		mockJenisRepo.On("FindKuotaByJenisCutiID", ctx, 1).Return([]*entity.JenisCutiKuota{
			{KategoriPegawai: "PNS", KuotaDefault: 12},
		}, nil)

		// Insert baru
		mockRepo.On("CreateBatch", ctx, mock.MatchedBy(func(list []*entity.KuotaCuti) bool {
			return len(list) == 1 &&
				list[0].PegawaiID == 10 &&
				list[0].Tahun == 2026 &&
				list[0].KuotaAwal == 12 &&
				list[0].CarryOverN1 == 4 &&
				list[0].CarryOverN2 == 6
		})).Return(nil)

		count, err := svc.TriggerCarryOver(ctx, 2026)

		require.NoError(t, err)
		assert.Equal(t, 1, count)
	})

	t.Run("Happy Path - Update kuota yang sudah ada", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return([]*entity.Pegawai{
			{ID: 10},
		}, 1, nil)

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{
			ID: 1, Kode: "TAHUNAN",
		}, nil)

		mockRepo.On("FindByPegawaiJenisTahun", ctx, 10, 1, 2025).Return(&entity.KuotaCuti{
			KuotaAwal: 12, Terpakai: 5,
			// sisa = 7 → carryOverN1 = 6
		}, nil)

		mockRepo.On("FindByPegawaiJenisTahun", ctx, 10, 1, 2024).Return(nil, pgx.ErrNoRows)

		// Kuota tahun baru SUDAH ADA
		existing := &entity.KuotaCuti{
			ID: 200, PegawaiID: 10, JenisCutiID: 1, Tahun: 2026,
			KuotaAwal: 12, CarryOverN1: 0, CarryOverN2: 0,
		}
		mockRepo.On("FindByPegawaiJenisTahun", ctx, 10, 1, 2026).Return(existing, nil)

		// Update carry
		mockRepo.On("Update", ctx, mock.MatchedBy(func(k *entity.KuotaCuti) bool {
			return k.ID == 200 &&
				k.CarryOverN1 == 6 &&
				k.CarryOverN2 == 0
		})).Return(nil)

		count, err := svc.TriggerCarryOver(ctx, 2026)

		require.NoError(t, err)
		assert.Equal(t, 1, count)
	})

	t.Run("Edge Case - Tidak ada pegawai", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return([]*entity.Pegawai{}, 0, nil)
		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{ID: 1}, nil)

		count, err := svc.TriggerCarryOver(ctx, 2026)

		require.NoError(t, err)
		assert.Equal(t, 0, count)
	})

	t.Run("Edge Case - Sisa N-1 di atas 6 (clamp ke 6)", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return([]*entity.Pegawai{
			{ID: 10},
		}, 1, nil)

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{ID: 1}, nil)

		// Sisa N-1 = 12 - 0 = 12 → clamp ke 6
		mockRepo.On("FindByPegawaiJenisTahun", ctx, 10, 1, 2025).Return(&entity.KuotaCuti{
			KuotaAwal: 12, Terpakai: 0,
		}, nil)

		mockRepo.On("FindByPegawaiJenisTahun", ctx, 10, 1, 2024).Return(nil, pgx.ErrNoRows)
		mockRepo.On("FindByPegawaiJenisTahun", ctx, 10, 1, 2026).Return(nil, pgx.ErrNoRows)

		mockJenisRepo.On("FindKuotaByJenisCutiID", ctx, 1).Return([]*entity.JenisCutiKuota{
			{KategoriPegawai: "PNS", KuotaDefault: 12},
		}, nil)

		mockRepo.On("CreateBatch", ctx, mock.MatchedBy(func(list []*entity.KuotaCuti) bool {
			return list[0].CarryOverN1 == 6
		})).Return(nil)

		count, err := svc.TriggerCarryOver(ctx, 2026)
		require.NoError(t, err)
		assert.Equal(t, 1, count)
	})

	t.Run("Edge Case - Sisa N-2 di atas 6 (clamp ke 6)", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return([]*entity.Pegawai{
			{ID: 10},
		}, 1, nil)

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{ID: 1}, nil)

		mockRepo.On("FindByPegawaiJenisTahun", ctx, 10, 1, 2025).Return(nil, pgx.ErrNoRows)

		// Sisa N-2 = 12 - 0 = 12 → clamp ke 6
		mockRepo.On("FindByPegawaiJenisTahun", ctx, 10, 1, 2024).Return(&entity.KuotaCuti{
			KuotaAwal: 12, Terpakai: 0,
		}, nil)

		mockRepo.On("FindByPegawaiJenisTahun", ctx, 10, 1, 2026).Return(nil, pgx.ErrNoRows)

		mockJenisRepo.On("FindKuotaByJenisCutiID", ctx, 1).Return([]*entity.JenisCutiKuota{
			{KategoriPegawai: "PNS", KuotaDefault: 12},
		}, nil)

		mockRepo.On("CreateBatch", ctx, mock.MatchedBy(func(list []*entity.KuotaCuti) bool {
			return list[0].CarryOverN2 == 6
		})).Return(nil)

		count, err := svc.TriggerCarryOver(ctx, 2026)
		require.NoError(t, err)
		assert.Equal(t, 1, count)
	})

	t.Run("Negative Path - Error FindAll pegawai", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		dbErr := errors.New("db down")
		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return(nil, 0, dbErr)

		count, err := svc.TriggerCarryOver(ctx, 2026)

		assert.ErrorIs(t, err, dbErr)
		assert.Equal(t, 0, count)
	})

	t.Run("Negative Path - Jenis cuti TAHUNAN tidak ada", func(t *testing.T) {
		mockRepo := new(MockKuotaCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForKuota)
		mockPegawaiRepo.On("FindPegawaiLengkap", mock.Anything, mock.Anything).Return((*entity.PegawaiLengkap)(nil), pgx.ErrNoRows).Maybe()
		mockJenisRepo := new(MockJenisCutiRepoForKuota)

		svc := service.NewKuotaCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo)

		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return([]*entity.Pegawai{{ID: 10}}, 1, nil)
		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(nil, pgx.ErrNoRows)

		count, err := svc.TriggerCarryOver(ctx, 2026)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Equal(t, 0, count)
	})
}

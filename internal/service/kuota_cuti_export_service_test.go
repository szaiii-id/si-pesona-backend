package service_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

// ==========================================================================
// COMPILE-TIME ASSERTIONS
// ==========================================================================
// Kalau interface berubah, error muncul di sini — bukan di test.
var _ repository.KuotaCutiRepository = (*MockKuotaCutiRepoForExport)(nil)
var _ repository.PegawaiRepository = (*MockPegawaiRepoForExportSvc)(nil)
var _ repository.JenisCutiRepository = (*MockJenisCutiRepoForExportSvc)(nil)

// ==========================================================================
// MOCK — KuotaCutiRepository (lengkap — 8 method)
// ==========================================================================
type MockKuotaCutiRepoForExport struct{ mock.Mock }

func (m *MockKuotaCutiRepoForExport) FindByID(
	ctx context.Context,
	id int,
) (*entity.KuotaCuti, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.KuotaCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockKuotaCutiRepoForExport) FindByPegawaiJenisTahun(
	ctx context.Context,
	pegawaiID, jenisCutiID, tahun int,
) (*entity.KuotaCuti, error) {
	args := m.Called(ctx, pegawaiID, jenisCutiID, tahun)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.KuotaCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockKuotaCutiRepoForExport) FindAll(
	ctx context.Context,
	filter repository.KuotaCutiFilter,
) ([]*entity.KuotaCuti, int, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.KuotaCuti), args.Int(1), args.Error(2)
	}
	return nil, args.Int(1), args.Error(2)
}

func (m *MockKuotaCutiRepoForExport) Update(
	ctx context.Context,
	kuota *entity.KuotaCuti,
) error {
	args := m.Called(ctx, kuota)
	return args.Error(0)
}

func (m *MockKuotaCutiRepoForExport) CreateBatch(
	ctx context.Context,
	list []*entity.KuotaCuti,
) error {
	args := m.Called(ctx, list)
	return args.Error(0)
}

func (m *MockKuotaCutiRepoForExport) IncrementTerpakai(
	ctx context.Context,
	pegawaiID, jenisCutiID, tahun, jumlah int,
) error {
	args := m.Called(ctx, pegawaiID, jenisCutiID, tahun, jumlah)
	return args.Error(0)
}

func (m *MockKuotaCutiRepoForExport) DecrementTerpakai(
	ctx context.Context,
	pegawaiID, jenisCutiID, tahun, jumlah int,
) error {
	args := m.Called(ctx, pegawaiID, jenisCutiID, tahun, jumlah)
	return args.Error(0)
}

func (m *MockKuotaCutiRepoForExport) FindByPegawaiTahun(
	ctx context.Context,
	pegawaiID, tahun int,
) ([]*entity.KuotaCuti, error) {
	args := m.Called(ctx, pegawaiID, tahun)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.KuotaCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

// ==========================================================================
// MOCK — PegawaiRepository (lengkap — 14 method)
// ==========================================================================
type MockPegawaiRepoForExportSvc struct{ mock.Mock }

func (m *MockPegawaiRepoForExportSvc) CreateWithRiwayat(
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

func (m *MockPegawaiRepoForExportSvc) CreateWithRiwayatAndUser(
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

func (m *MockPegawaiRepoForExportSvc) FindByID(
	ctx context.Context,
	id int,
) (*entity.Pegawai, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.Pegawai), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForExportSvc) FindByNIP(
	ctx context.Context,
	nip string,
) (*entity.Pegawai, error) {
	args := m.Called(ctx, nip)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.Pegawai), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForExportSvc) FindAll(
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

func (m *MockPegawaiRepoForExportSvc) Update(
	ctx context.Context,
	pegawai *entity.Pegawai,
) error {
	args := m.Called(ctx, pegawai)
	return args.Error(0)
}

func (m *MockPegawaiRepoForExportSvc) SoftDelete(
	ctx context.Context,
	id, deletedBy int,
) error {
	args := m.Called(ctx, id, deletedBy)
	return args.Error(0)
}

func (m *MockPegawaiRepoForExportSvc) UpdateNIP(
	ctx context.Context,
	id int,
	newNIP string,
) error {
	args := m.Called(ctx, id, newNIP)
	return args.Error(0)
}

func (m *MockPegawaiRepoForExportSvc) FindAllForExport(
	ctx context.Context,
	search string,
) ([]*entity.PegawaiExportView, error) {
	args := m.Called(ctx, search)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.PegawaiExportView), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForExportSvc) FindAllNIPs(
	ctx context.Context,
) (map[string]bool, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).(map[string]bool), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForExportSvc) BulkInsertWithRiwayat(
	ctx context.Context,
	items []*repository.BulkInsertPegawaiItem,
) error {
	args := m.Called(ctx, items)
	return args.Error(0)
}

func (m *MockPegawaiRepoForExportSvc) FindPejabatByEselon(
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

func (m *MockPegawaiRepoForExportSvc) FindSatkerHierarchy(
	ctx context.Context,
	satkerID int64,
) (selfID, parentID, rootID int64, err error) {
	args := m.Called(ctx, satkerID)

	if v := args.Get(0); v != nil {
		selfID = toInt64Export(v)
	}
	if v := args.Get(1); v != nil {
		parentID = toInt64Export(v)
	}
	if v := args.Get(2); v != nil {
		rootID = toInt64Export(v)
	}

	return selfID, parentID, rootID, args.Error(3)
}

func (m *MockPegawaiRepoForExportSvc) FindPegawaiLengkap(
	ctx context.Context,
	pegawaiID int,
) (*entity.PegawaiLengkap, error) {
	args := m.Called(ctx, pegawaiID)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.PegawaiLengkap), args.Error(1)
	}
	return nil, args.Error(1)
}

func toInt64Export(v any) int64 {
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
// MOCK — JenisCutiRepository (lengkap — 12 method)
// ==========================================================================
type MockJenisCutiRepoForExportSvc struct{ mock.Mock }

func (m *MockJenisCutiRepoForExportSvc) Create(
	ctx context.Context,
	jenisCuti *entity.JenisCuti,
) error {
	args := m.Called(ctx, jenisCuti)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForExportSvc) FindByID(
	ctx context.Context,
	id int,
) (*entity.JenisCuti, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.JenisCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForExportSvc) FindByKode(
	ctx context.Context,
	kode string,
) (*entity.JenisCuti, error) {
	args := m.Called(ctx, kode)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.JenisCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForExportSvc) FindAll(
	ctx context.Context,
) ([]*entity.JenisCuti, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.JenisCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForExportSvc) Update(
	ctx context.Context,
	jenisCuti *entity.JenisCuti,
) error {
	args := m.Called(ctx, jenisCuti)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForExportSvc) Delete(
	ctx context.Context,
	id int,
) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForExportSvc) FindKuotaByJenisCutiID(
	ctx context.Context,
	jenisCutiID int,
) ([]*entity.JenisCutiKuota, error) {
	args := m.Called(ctx, jenisCutiID)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.JenisCutiKuota), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForExportSvc) CreateKuota(
	ctx context.Context,
	kuota *entity.JenisCutiKuota,
) error {
	args := m.Called(ctx, kuota)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForExportSvc) UpdateKuota(
	ctx context.Context,
	kuota *entity.JenisCutiKuota,
) error {
	args := m.Called(ctx, kuota)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForExportSvc) DeleteKuotaByJenisCutiID(
	ctx context.Context,
	jenisCutiID int,
) error {
	args := m.Called(ctx, jenisCutiID)
	return args.Error(0)
}

// ✅ Method atomic baru #1
func (m *MockJenisCutiRepoForExportSvc) CreateWithKuota(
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
func (m *MockJenisCutiRepoForExportSvc) UpdateWithKuota(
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
// TEST — Export
// ==========================================================================
func TestKuotaCutiExportService_Export(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - 2 pegawai dengan kuota", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForExport)
		mockPegawaiRepo := new(MockPegawaiRepoForExportSvc)
		mockJenisRepo := new(MockJenisCutiRepoForExportSvc)

		svc := service.NewKuotaCutiExportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return([]*entity.Pegawai{
			{ID: 10, NIP: "199001012020011001", Nama: "Budi", GelarBelakang: "S.Kom"},
			{ID: 11, NIP: "199001012020011002", Nama: "Ani"},
		}, 2, nil).Once()

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{
			ID: 1, Kode: "TAHUNAN",
		}, nil).Once()

		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 1, mock.Anything).
			Return(&entity.KuotaCuti{
				KuotaAwal: 12, Terpakai: 5,
			}, nil).Maybe()

		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 11, 1, mock.Anything).
			Return(nil, errors.New("not found")).Maybe()

		f, filename, err := svc.Export(ctx)

		require.NoError(t, err)
		require.NotNil(t, f)
		defer f.Close()
		assert.Equal(t, "kuota-cuti-export.xlsx", filename)

		sheets := f.GetSheetList()
		assert.Contains(t, sheets, "Kuota Cuti")
		assert.Contains(t, sheets, "Referensi")

		val, err := f.GetCellValue("Kuota Cuti", "A2")
		require.NoError(t, err)
		assert.Equal(t, "199001012020011001", val)

		val, err = f.GetCellValue("Kuota Cuti", "B2")
		require.NoError(t, err)
		assert.Equal(t, "Budi, S.Kom", val)
	})

	t.Run("Happy Path - Kuota 0 → default 12", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForExport)
		mockPegawaiRepo := new(MockPegawaiRepoForExportSvc)
		mockJenisRepo := new(MockJenisCutiRepoForExportSvc)

		svc := service.NewKuotaCutiExportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return([]*entity.Pegawai{
			{ID: 10, NIP: "199001012020011001", Nama: "Budi"},
		}, 1, nil).Once()

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{
			ID: 1, Kode: "TAHUNAN",
		}, nil).Once()

		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 1, mock.Anything).
			Return(&entity.KuotaCuti{
				KuotaAwal: 0, Terpakai: 0,
			}, nil).Maybe()

		f, _, err := svc.Export(ctx)
		require.NoError(t, err)
		defer f.Close()

		val, err := f.GetCellValue("Kuota Cuti", "C2")
		require.NoError(t, err)
		assert.Equal(t, "12", val)

		val, err = f.GetCellValue("Kuota Cuti", "E2")
		require.NoError(t, err)
		assert.Equal(t, "12", val)

		val, err = f.GetCellValue("Kuota Cuti", "G2")
		require.NoError(t, err)
		assert.Equal(t, "12", val)
	})

	t.Run("Happy Path - Kuota sudah di-set (tidak jadi 12)", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForExport)
		mockPegawaiRepo := new(MockPegawaiRepoForExportSvc)
		mockJenisRepo := new(MockJenisCutiRepoForExportSvc)

		svc := service.NewKuotaCutiExportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return([]*entity.Pegawai{
			{ID: 10, NIP: "199001012020011001", Nama: "Budi"},
		}, 1, nil).Once()

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{
			ID: 1,
		}, nil).Once()

		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 1, mock.Anything).
			Return(&entity.KuotaCuti{
				KuotaAwal: 8, Terpakai: 3,
			}, nil).Maybe()

		f, _, err := svc.Export(ctx)
		require.NoError(t, err)
		defer f.Close()

		val, _ := f.GetCellValue("Kuota Cuti", "C2")
		assert.Equal(t, "8", val)

		val, _ = f.GetCellValue("Kuota Cuti", "D2")
		assert.Equal(t, "3", val)
	})

	t.Run("Happy Path - Database kosong", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForExport)
		mockPegawaiRepo := new(MockPegawaiRepoForExportSvc)
		mockJenisRepo := new(MockJenisCutiRepoForExportSvc)

		svc := service.NewKuotaCutiExportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return([]*entity.Pegawai{}, 0, nil).Once()

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{
			ID: 1,
		}, nil).Once()

		f, filename, err := svc.Export(ctx)

		require.NoError(t, err)
		require.NotNil(t, f)
		defer f.Close()
		assert.Equal(t, "kuota-cuti-export.xlsx", filename)
	})

	t.Run("Negative Path - Error FindAll pegawai", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForExport)
		mockPegawaiRepo := new(MockPegawaiRepoForExportSvc)
		mockJenisRepo := new(MockJenisCutiRepoForExportSvc)

		svc := service.NewKuotaCutiExportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		dbErr := errors.New("db down")
		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return(nil, 0, dbErr).Once()

		f, filename, err := svc.Export(ctx)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, f)
		assert.Empty(t, filename)
	})

	t.Run("Negative Path - Jenis cuti TAHUNAN tidak ada", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForExport)
		mockPegawaiRepo := new(MockPegawaiRepoForExportSvc)
		mockJenisRepo := new(MockJenisCutiRepoForExportSvc)

		svc := service.NewKuotaCutiExportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return([]*entity.Pegawai{
			{ID: 10},
		}, 1, nil).Once()

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(nil, errors.New("not found")).Once()

		f, filename, err := svc.Export(ctx)

		assert.Error(t, err)
		assert.Nil(t, f)
		assert.Empty(t, filename)
	})

	t.Run("Behavioral - Nama lengkap dengan gelar depan & belakang", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForExport)
		mockPegawaiRepo := new(MockPegawaiRepoForExportSvc)
		mockJenisRepo := new(MockJenisCutiRepoForExportSvc)

		svc := service.NewKuotaCutiExportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return([]*entity.Pegawai{
			{ID: 10, NIP: "123", Nama: "Budi", GelarDepan: "Dr.", GelarBelakang: "M.Kom"},
		}, 1, nil).Once()

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{ID: 1}, nil).Once()

		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 1, mock.Anything).
			Return(nil, errors.New("not found")).Maybe()

		f, _, err := svc.Export(ctx)
		require.NoError(t, err)
		defer f.Close()

		val, _ := f.GetCellValue("Kuota Cuti", "B2")
		assert.Equal(t, "Dr. Budi, M.Kom", val)
	})

	t.Run("Behavioral - Sheet Referensi ada 2 kolom", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForExport)
		mockPegawaiRepo := new(MockPegawaiRepoForExportSvc)
		mockJenisRepo := new(MockJenisCutiRepoForExportSvc)

		svc := service.NewKuotaCutiExportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return([]*entity.Pegawai{
			{ID: 10, NIP: "123", Nama: "Budi"},
			{ID: 11, NIP: "456", Nama: "Ani"},
		}, 2, nil).Once()

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{ID: 1}, nil).Once()

		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, mock.Anything, 1, mock.Anything).
			Return(nil, errors.New("not found")).Maybe()

		f, _, err := svc.Export(ctx)
		require.NoError(t, err)
		defer f.Close()

		val, _ := f.GetCellValue("Referensi", "A1")
		assert.Equal(t, "nip", val)

		val, _ = f.GetCellValue("Referensi", "B1")
		assert.Equal(t, "nama", val)

		val, _ = f.GetCellValue("Referensi", "A2")
		assert.Equal(t, "123", val)

		val, _ = f.GetCellValue("Referensi", "B2")
		assert.Equal(t, "Budi", val)
	})

	t.Run("Behavioral - Sheet Kuota Cuti aktif", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForExport)
		mockPegawaiRepo := new(MockPegawaiRepoForExportSvc)
		mockJenisRepo := new(MockJenisCutiRepoForExportSvc)

		svc := service.NewKuotaCutiExportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return([]*entity.Pegawai{}, 0, nil).Once()
		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{ID: 1}, nil).Once()

		f, _, err := svc.Export(ctx)
		require.NoError(t, err)
		defer f.Close()

		activeIdx := f.GetActiveSheetIndex()
		sheetName := f.GetSheetName(activeIdx)
		assert.Equal(t, "Kuota Cuti", sheetName)
	})

	t.Run("Behavioral - Header 8 kolom", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForExport)
		mockPegawaiRepo := new(MockPegawaiRepoForExportSvc)
		mockJenisRepo := new(MockJenisCutiRepoForExportSvc)

		svc := service.NewKuotaCutiExportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return([]*entity.Pegawai{}, 0, nil).Once()
		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{ID: 1}, nil).Once()

		f, _, err := svc.Export(ctx)
		require.NoError(t, err)
		defer f.Close()

		tahun := time.Now().Year()
		expectedHeaders := []string{
			"nip", "nama",
			fmt.Sprintf("kuota_%d", tahun-2), fmt.Sprintf("terpakai_%d", tahun-2),
			fmt.Sprintf("kuota_%d", tahun-1), fmt.Sprintf("terpakai_%d", tahun-1),
			fmt.Sprintf("kuota_%d", tahun), fmt.Sprintf("terpakai_%d", tahun),
		}
		for colIdx, expected := range expectedHeaders {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, 1)
			val, _ := f.GetCellValue("Kuota Cuti", cell)
			assert.Equal(t, expected, val, "kolom %d", colIdx+1)
		}
	})
}

// ==========================================================================
// TEST — DownloadTemplate
// ==========================================================================
func TestKuotaCutiExportService_DownloadTemplate(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Template dengan 2 pegawai", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForExport)
		mockPegawaiRepo := new(MockPegawaiRepoForExportSvc)
		mockJenisRepo := new(MockJenisCutiRepoForExportSvc)

		svc := service.NewKuotaCutiExportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return([]*entity.Pegawai{
			{ID: 10, NIP: "123", Nama: "Budi"},
			{ID: 11, NIP: "456", Nama: "Ani"},
		}, 2, nil).Once()

		f, filename, err := svc.DownloadTemplate(ctx)

		require.NoError(t, err)
		require.NotNil(t, f)
		defer f.Close()
		assert.Equal(t, "kuota-cuti-template.xlsx", filename)

		sheets := f.GetSheetList()
		assert.Contains(t, sheets, "Kuota Cuti")
		assert.Contains(t, sheets, "Referensi")

		val, _ := f.GetCellValue("Kuota Cuti", "A2")
		assert.Equal(t, "123", val)

		val, _ = f.GetCellValue("Kuota Cuti", "B2")
		assert.Equal(t, "Budi", val)

		val, _ = f.GetCellValue("Kuota Cuti", "C2")
		assert.Equal(t, "", val)

		val, _ = f.GetCellValue("Kuota Cuti", "H2")
		assert.Equal(t, "", val)
	})

	t.Run("Happy Path - Database kosong", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForExport)
		mockPegawaiRepo := new(MockPegawaiRepoForExportSvc)
		mockJenisRepo := new(MockJenisCutiRepoForExportSvc)

		svc := service.NewKuotaCutiExportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return([]*entity.Pegawai{}, 0, nil).Once()

		f, filename, err := svc.DownloadTemplate(ctx)

		require.NoError(t, err)
		require.NotNil(t, f)
		defer f.Close()
		assert.Equal(t, "kuota-cuti-template.xlsx", filename)
	})

	t.Run("Negative Path - Error FindAll pegawai", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForExport)
		mockPegawaiRepo := new(MockPegawaiRepoForExportSvc)
		mockJenisRepo := new(MockJenisCutiRepoForExportSvc)

		svc := service.NewKuotaCutiExportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		dbErr := errors.New("db down")
		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return(nil, 0, dbErr).Once()

		f, filename, err := svc.DownloadTemplate(ctx)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, f)
		assert.Empty(t, filename)
	})

	t.Run("Behavioral - Sheet Referensi terisi", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForExport)
		mockPegawaiRepo := new(MockPegawaiRepoForExportSvc)
		mockJenisRepo := new(MockJenisCutiRepoForExportSvc)

		svc := service.NewKuotaCutiExportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return([]*entity.Pegawai{
			{ID: 10, NIP: "123", Nama: "Budi"},
		}, 1, nil).Once()

		f, _, err := svc.DownloadTemplate(ctx)
		require.NoError(t, err)
		defer f.Close()

		val, _ := f.GetCellValue("Referensi", "A2")
		assert.Equal(t, "123", val)

		val, _ = f.GetCellValue("Referensi", "B2")
		assert.Equal(t, "Budi", val)
	})

	t.Run("Behavioral - Sheet Kuota Cuti aktif", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForExport)
		mockPegawaiRepo := new(MockPegawaiRepoForExportSvc)
		mockJenisRepo := new(MockJenisCutiRepoForExportSvc)

		svc := service.NewKuotaCutiExportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		mockPegawaiRepo.On("FindAll", ctx, "", 10000, 0).Return([]*entity.Pegawai{}, 0, nil).Once()

		f, _, err := svc.DownloadTemplate(ctx)
		require.NoError(t, err)
		defer f.Close()

		activeIdx := f.GetActiveSheetIndex()
		sheetName := f.GetSheetName(activeIdx)
		assert.Equal(t, "Kuota Cuti", sheetName)
	})
}

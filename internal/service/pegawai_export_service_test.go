package service_test

import (
	"context"
	"errors"
	"testing"

	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ==========================================
// MOCK — StatusPegawaiRepository
// ==========================================
type MockStatusPegawaiRepoForExport struct{ mock.Mock }

func (m *MockStatusPegawaiRepoForExport) Create(ctx context.Context, status *entity.StatusPegawai) error {
	args := m.Called(ctx, status)
	return args.Error(0)
}

func (m *MockStatusPegawaiRepoForExport) FindByID(ctx context.Context, id int) (*entity.StatusPegawai, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.StatusPegawai), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockStatusPegawaiRepoForExport) FindAll(ctx context.Context) ([]*entity.StatusPegawai, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.StatusPegawai), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockStatusPegawaiRepoForExport) Update(ctx context.Context, status *entity.StatusPegawai) error {
	args := m.Called(ctx, status)
	return args.Error(0)
}

func (m *MockStatusPegawaiRepoForExport) Delete(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ==========================================
// MOCK — GolonganRepository
// ==========================================
type MockGolonganRepoForExport struct{ mock.Mock }

func (m *MockGolonganRepoForExport) Create(ctx context.Context, golongan *entity.Golongan) error {
	args := m.Called(ctx, golongan)
	return args.Error(0)
}

func (m *MockGolonganRepoForExport) FindByID(ctx context.Context, id int) (*entity.Golongan, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.Golongan), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockGolonganRepoForExport) FindAll(ctx context.Context) ([]*entity.Golongan, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.Golongan), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockGolonganRepoForExport) Update(ctx context.Context, golongan *entity.Golongan) error {
	args := m.Called(ctx, golongan)
	return args.Error(0)
}

func (m *MockGolonganRepoForExport) Delete(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ==========================================
// MOCK — JabatanRepository
// ==========================================
type MockJabatanRepoForExport struct{ mock.Mock }

func (m *MockJabatanRepoForExport) Create(ctx context.Context, jabatan *entity.Jabatan) error {
	args := m.Called(ctx, jabatan)
	return args.Error(0)
}

func (m *MockJabatanRepoForExport) FindByID(ctx context.Context, id int) (*entity.Jabatan, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.Jabatan), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJabatanRepoForExport) FindAll(ctx context.Context) ([]*entity.Jabatan, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.Jabatan), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJabatanRepoForExport) Update(ctx context.Context, jabatan *entity.Jabatan) error {
	args := m.Called(ctx, jabatan)
	return args.Error(0)
}

func (m *MockJabatanRepoForExport) Delete(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ==========================================
// MOCK — SatkerRepository
// ==========================================
type MockSatkerRepoForExport struct{ mock.Mock }

func (m *MockSatkerRepoForExport) Create(ctx context.Context, satker *entity.SatuanKerja) error {
	args := m.Called(ctx, satker)
	return args.Error(0)
}

func (m *MockSatkerRepoForExport) FindByID(ctx context.Context, id int64) (*entity.SatuanKerja, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.SatuanKerja), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockSatkerRepoForExport) FindAll(ctx context.Context) ([]*entity.SatuanKerja, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.SatuanKerja), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockSatkerRepoForExport) FindAllWithParent(ctx context.Context) ([]*entity.SatuanKerja, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.SatuanKerja), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockSatkerRepoForExport) Update(ctx context.Context, satker *entity.SatuanKerja) error {
	args := m.Called(ctx, satker)
	return args.Error(0)
}

func (m *MockSatkerRepoForExport) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ==========================================
// Method baru (hierarki + computed)
// ==========================================

func (m *MockSatkerRepoForExport) CountChildren(ctx context.Context, id int64) (int, error) {
	args := m.Called(ctx, id)
	return args.Int(0), args.Error(1)
}

func (m *MockSatkerRepoForExport) CountPegawai(ctx context.Context, id int64) (int, error) {
	args := m.Called(ctx, id)
	return args.Int(0), args.Error(1)
}

func (m *MockSatkerRepoForExport) FindDescendantIDs(ctx context.Context, id int64) ([]int64, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).([]int64), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockSatkerRepoForExport) IsDescendant(ctx context.Context, ancestorID, descendantID int64) (bool, error) {
	args := m.Called(ctx, ancestorID, descendantID)
	return args.Bool(0), args.Error(1)
}

// FindPegawaiLengkap — mock method untuk cetak surat.
func (m *MockPegawaiRepository) FindPegawaiLengkap(
	ctx context.Context,
	pegawaiID int,
) (*entity.PegawaiLengkap, error) {
	args := m.Called(ctx, pegawaiID)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.PegawaiLengkap), args.Error(1)
	}
	return nil, args.Error(1)
}

// FindPejabatByEselon — mock method untuk cetak surat.
//
// Cari pejabat dengan eselon tertentu di satker tertentu.
func (m *MockPegawaiRepository) FindPejabatByEselon(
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

// FindSatkerHierarchy — mock method untuk cetak surat.
//
// Cari self, parent, dan root dari satker.
func (m *MockPegawaiRepository) FindSatkerHierarchy(
	ctx context.Context,
	satkerID int64,
) (selfID, parentID, rootID int64, err error) {
	args := m.Called(ctx, satkerID)

	// Ambil nilai dari mock — bisa int atau int64
	if v := args.Get(0); v != nil {
		selfID = toInt64(v)
	}
	if v := args.Get(1); v != nil {
		parentID = toInt64(v)
	}
	if v := args.Get(2); v != nil {
		rootID = toInt64(v)
	}

	return selfID, parentID, rootID, args.Error(3)
}

// toInt64 — helper konversi int/int64 dari mock.
func toInt64(v any) int64 {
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

// ==========================================
// TEST — Export
// ==========================================
func TestPegawaiExportService_Export(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path — generate Excel", func(t *testing.T) {
		mockPegawaiRepo := new(MockPegawaiRepository)
		mockStatusRepo := new(MockStatusPegawaiRepoForExport)
		mockGolonganRepo := new(MockGolonganRepoForExport)
		mockJabatanRepo := new(MockJabatanRepoForExport)
		mockSatkerRepo := new(MockSatkerRepoForExport)

		svc := service.NewPegawaiExportService(
			mockPegawaiRepo, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo,
		)

		mockPegawaiRepo.On("FindAllForExport", ctx, "").Return([]*entity.PegawaiExportView{
			{
				ID: 1, NIP: "199001012020011001", Nama: "Budi",
				StatusPegawai: "Aktif", GolonganKode: "III/a",
				TMTGolongan: "2020-01-15", JabatanNama: "Kepala Dinas",
				SatuanKerjaNama: "Dinas Pariwisata", TMTJabatan: "2020-01-15",
			},
		}, nil)

		mockStatusRepo.On("FindAll", ctx).Return([]*entity.StatusPegawai{
			{ID: 1, NamaStatus: "Aktif"},
		}, nil)
		mockGolonganRepo.On("FindAll", ctx).Return([]*entity.Golongan{
			{ID: 1, KodeRuang: "III/a", Kategori: "PNS"},
		}, nil)
		mockJabatanRepo.On("FindAll", ctx).Return([]*entity.Jabatan{
			{ID: 1, NamaJabatan: "Kepala Dinas"},
		}, nil)
		mockSatkerRepo.On("FindAll", ctx).Return([]*entity.SatuanKerja{
			{ID: 1, NamaSatuanKerja: "Dinas Pariwisata"},
		}, nil)

		f, filename, err := svc.Export(ctx, "")

		require.NoError(t, err)
		require.NotNil(t, f)
		defer f.Close()
		assert.Equal(t, "pegawai-export.xlsx", filename)

		sheets := f.GetSheetList()
		assert.Contains(t, sheets, "Data Pegawai")
		assert.Contains(t, sheets, "Referensi")
	})

	t.Run("Negative Path — repo error", func(t *testing.T) {
		mockPegawaiRepo := new(MockPegawaiRepository)
		mockStatusRepo := new(MockStatusPegawaiRepoForExport)
		mockGolonganRepo := new(MockGolonganRepoForExport)
		mockJabatanRepo := new(MockJabatanRepoForExport)
		mockSatkerRepo := new(MockSatkerRepoForExport)

		svc := service.NewPegawaiExportService(
			mockPegawaiRepo, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo,
		)

		mockPegawaiRepo.On("FindAllForExport", ctx, "").Return(nil, errors.New("db down"))

		f, filename, err := svc.Export(ctx, "")

		assert.Error(t, err)
		assert.Nil(t, f)
		assert.Empty(t, filename)
	})

	t.Run("Edge Case — data kosong", func(t *testing.T) {
		mockPegawaiRepo := new(MockPegawaiRepository)
		mockStatusRepo := new(MockStatusPegawaiRepoForExport)
		mockGolonganRepo := new(MockGolonganRepoForExport)
		mockJabatanRepo := new(MockJabatanRepoForExport)
		mockSatkerRepo := new(MockSatkerRepoForExport)

		svc := service.NewPegawaiExportService(
			mockPegawaiRepo, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo,
		)

		mockPegawaiRepo.On("FindAllForExport", ctx, "").Return([]*entity.PegawaiExportView{}, nil)
		mockStatusRepo.On("FindAll", ctx).Return([]*entity.StatusPegawai{}, nil)
		mockGolonganRepo.On("FindAll", ctx).Return([]*entity.Golongan{}, nil)
		mockJabatanRepo.On("FindAll", ctx).Return([]*entity.Jabatan{}, nil)
		mockSatkerRepo.On("FindAll", ctx).Return([]*entity.SatuanKerja{}, nil)

		f, filename, err := svc.Export(ctx, "")

		require.NoError(t, err)
		require.NotNil(t, f)
		defer f.Close()
		assert.Equal(t, "pegawai-export.xlsx", filename)
	})
}

// ==========================================
// TEST — DownloadTemplate
// ==========================================
func TestPegawaiExportService_DownloadTemplate(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path", func(t *testing.T) {
		mockPegawaiRepo := new(MockPegawaiRepository)
		mockStatusRepo := new(MockStatusPegawaiRepoForExport)
		mockGolonganRepo := new(MockGolonganRepoForExport)
		mockJabatanRepo := new(MockJabatanRepoForExport)
		mockSatkerRepo := new(MockSatkerRepoForExport)

		svc := service.NewPegawaiExportService(
			mockPegawaiRepo, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo,
		)

		mockStatusRepo.On("FindAll", ctx).Return([]*entity.StatusPegawai{
			{ID: 1, NamaStatus: "Aktif"},
		}, nil)
		mockGolonganRepo.On("FindAll", ctx).Return([]*entity.Golongan{
			{ID: 1, KodeRuang: "III/a", Kategori: "PNS"},
		}, nil)
		mockJabatanRepo.On("FindAll", ctx).Return([]*entity.Jabatan{
			{ID: 1, NamaJabatan: "Kepala Dinas"},
		}, nil)
		mockSatkerRepo.On("FindAll", ctx).Return([]*entity.SatuanKerja{
			{ID: 1, NamaSatuanKerja: "Dinas Pariwisata"},
		}, nil)

		f, filename, err := svc.DownloadTemplate(ctx)

		require.NoError(t, err)
		require.NotNil(t, f)
		defer f.Close()
		assert.Equal(t, "pegawai-template.xlsx", filename)
	})
}

package service_test

import (
	"bytes"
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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

// ==========================================================================
// MOCK — KuotaCutiRepository (lengkap — 8 method)
// ==========================================================================
type MockKuotaCutiRepoForImport struct{ mock.Mock }

func (m *MockKuotaCutiRepoForImport) FindByID(
	ctx context.Context,
	id int,
) (*entity.KuotaCuti, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.KuotaCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockKuotaCutiRepoForImport) FindByPegawaiJenisTahun(
	ctx context.Context,
	pegawaiID, jenisCutiID, tahun int,
) (*entity.KuotaCuti, error) {
	args := m.Called(ctx, pegawaiID, jenisCutiID, tahun)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.KuotaCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockKuotaCutiRepoForImport) FindAll(
	ctx context.Context,
	filter repository.KuotaCutiFilter,
) ([]*entity.KuotaCuti, int, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.KuotaCuti), args.Int(1), args.Error(2)
	}
	return nil, args.Int(1), args.Error(2)
}

func (m *MockKuotaCutiRepoForImport) Update(
	ctx context.Context,
	kuota *entity.KuotaCuti,
) error {
	args := m.Called(ctx, kuota)
	return args.Error(0)
}

func (m *MockKuotaCutiRepoForImport) CreateBatch(
	ctx context.Context,
	list []*entity.KuotaCuti,
) error {
	args := m.Called(ctx, list)
	return args.Error(0)
}

func (m *MockKuotaCutiRepoForImport) IncrementTerpakai(
	ctx context.Context,
	pegawaiID, jenisCutiID, tahun, jumlah int,
) error {
	args := m.Called(ctx, pegawaiID, jenisCutiID, tahun, jumlah)
	return args.Error(0)
}

func (m *MockKuotaCutiRepoForImport) DecrementTerpakai(
	ctx context.Context,
	pegawaiID, jenisCutiID, tahun, jumlah int,
) error {
	args := m.Called(ctx, pegawaiID, jenisCutiID, tahun, jumlah)
	return args.Error(0)
}

func (m *MockKuotaCutiRepoForImport) FindByPegawaiTahun(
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
func (m *MockJenisCutiRepoForImport) CreateWithKuota(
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
func (m *MockJenisCutiRepoForImport) UpdateWithKuota(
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
type MockPegawaiRepoForImport struct{ mock.Mock }

func (m *MockPegawaiRepoForImport) CreateWithRiwayat(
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

func (m *MockPegawaiRepoForImport) CreateWithRiwayatAndUser(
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

func (m *MockPegawaiRepoForImport) FindByID(
	ctx context.Context,
	id int,
) (*entity.Pegawai, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.Pegawai), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForImport) FindByNIP(
	ctx context.Context,
	nip string,
) (*entity.Pegawai, error) {
	args := m.Called(ctx, nip)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.Pegawai), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForImport) FindAll(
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

func (m *MockPegawaiRepoForImport) Update(
	ctx context.Context,
	pegawai *entity.Pegawai,
) error {
	args := m.Called(ctx, pegawai)
	return args.Error(0)
}

func (m *MockPegawaiRepoForImport) SoftDelete(
	ctx context.Context,
	id, deletedBy int,
) error {
	args := m.Called(ctx, id, deletedBy)
	return args.Error(0)
}

func (m *MockPegawaiRepoForImport) UpdateNIP(
	ctx context.Context,
	id int,
	newNIP string,
) error {
	args := m.Called(ctx, id, newNIP)
	return args.Error(0)
}

func (m *MockPegawaiRepoForImport) FindAllForExport(
	ctx context.Context,
	search string,
) ([]*entity.PegawaiExportView, error) {
	args := m.Called(ctx, search)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.PegawaiExportView), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForImport) FindAllNIPs(
	ctx context.Context,
) (map[string]bool, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).(map[string]bool), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForImport) BulkInsertWithRiwayat(
	ctx context.Context,
	items []*repository.BulkInsertPegawaiItem,
) error {
	args := m.Called(ctx, items)
	return args.Error(0)
}

func (m *MockPegawaiRepoForImport) FindPejabatByEselon(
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

func (m *MockPegawaiRepoForImport) FindSatkerHierarchy(
	ctx context.Context,
	satkerID int64,
) (selfID, parentID, rootID int64, err error) {
	args := m.Called(ctx, satkerID)

	if v := args.Get(0); v != nil {
		selfID = toInt64Import(v)
	}
	if v := args.Get(1); v != nil {
		parentID = toInt64Import(v)
	}
	if v := args.Get(2); v != nil {
		rootID = toInt64Import(v)
	}

	return selfID, parentID, rootID, args.Error(3)
}

func (m *MockPegawaiRepoForImport) FindPegawaiLengkap(
	ctx context.Context,
	pegawaiID int,
) (*entity.PegawaiLengkap, error) {
	args := m.Called(ctx, pegawaiID)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.PegawaiLengkap), args.Error(1)
	}
	return nil, args.Error(1)
}

func toInt64Import(v any) int64 {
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
type MockJenisCutiRepoForImport struct{ mock.Mock }

func (m *MockJenisCutiRepoForImport) Create(
	ctx context.Context,
	jenisCuti *entity.JenisCuti,
) error {
	args := m.Called(ctx, jenisCuti)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForImport) FindByID(
	ctx context.Context,
	id int,
) (*entity.JenisCuti, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.JenisCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForImport) FindByKode(
	ctx context.Context,
	kode string,
) (*entity.JenisCuti, error) {
	args := m.Called(ctx, kode)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.JenisCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForImport) FindAll(
	ctx context.Context,
) ([]*entity.JenisCuti, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.JenisCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForImport) Update(
	ctx context.Context,
	jenisCuti *entity.JenisCuti,
) error {
	args := m.Called(ctx, jenisCuti)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForImport) Delete(
	ctx context.Context,
	id int,
) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForImport) FindKuotaByJenisCutiID(
	ctx context.Context,
	jenisCutiID int,
) ([]*entity.JenisCutiKuota, error) {
	args := m.Called(ctx, jenisCutiID)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.JenisCutiKuota), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForImport) CreateKuota(
	ctx context.Context,
	kuota *entity.JenisCutiKuota,
) error {
	args := m.Called(ctx, kuota)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForImport) UpdateKuota(
	ctx context.Context,
	kuota *entity.JenisCutiKuota,
) error {
	args := m.Called(ctx, kuota)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForImport) DeleteKuotaByJenisCutiID(
	ctx context.Context,
	jenisCutiID int,
) error {
	args := m.Called(ctx, jenisCutiID)
	return args.Error(0)
}

// ==========================================================================
// HELPER — Buat file Excel dummy untuk test
// ==========================================================================
//
// Bikin file Excel dengan sheet "Kuota Cuti" + header + data.
// Format header: nip | nama | kuota_N2 | terpakai_N2 | kuota_N1 | terpakai_N1 | kuota_N | terpakai_N
func createExcelFile(t *testing.T, header []string, data [][]any) []byte {
	t.Helper()

	f := excelize.NewFile()
	defer f.Close()

	// Set sheet name
	defaultSheet := f.GetSheetName(0)
	require.NoError(t, f.SetSheetName(defaultSheet, "Kuota Cuti"))

	// Tulis header
	for colIdx, h := range header {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 1)
		require.NoError(t, f.SetCellValue("Kuota Cuti", cell, h))
	}

	// Tulis data
	for rowIdx, row := range data {
		excelRow := rowIdx + 2
		for colIdx, val := range row {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, excelRow)
			require.NoError(t, f.SetCellValue("Kuota Cuti", cell, val))
		}
	}

	// Tulis ke buffer
	var buf bytes.Buffer
	require.NoError(t, f.Write(&buf))

	return buf.Bytes()
}

// buildDefaultHeader — header dinamis sesuai tahun sekarang
func buildDefaultHeader() []string {
	return []string{
		"nip", "nama",
		"kuota_2024", "terpakai_2024",
		"kuota_2025", "terpakai_2025",
		"kuota_2026", "terpakai_2026",
	}
}

// ==========================================================================
// TEST — Preview
// ==========================================================================
func TestKuotaCutiImportService_Preview(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - 2 baris valid", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		excelData := createExcelFile(t, buildDefaultHeader(), [][]any{
			{"199001012020011001", "Budi", 12, 5, 12, 8, 12, 0},
			{"199001012020011002", "Ani", 12, 0, 12, 0, 12, 0},
		})

		mockPegawaiRepo.On("FindByNIP", ctx, "199001012020011001").Return(&entity.Pegawai{
			ID: 10, NIP: "199001012020011001",
		}, nil).Once()
		mockPegawaiRepo.On("FindByNIP", ctx, "199001012020011002").Return(&entity.Pegawai{
			ID: 11, NIP: "199001012020011002",
		}, nil).Once()

		resp, err := svc.Preview(ctx, bytes.NewReader(excelData))

		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Equal(t, 2, resp.Total)
		assert.Equal(t, 2, resp.Inserted)
		assert.Empty(t, resp.Errors)
	})

	t.Run("Happy Path - 1 valid, 1 error (NIP tidak ditemukan)", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		excelData := createExcelFile(t, buildDefaultHeader(), [][]any{
			{"199001012020011001", "Budi", 12, 5, 12, 8, 12, 0},
			{"999999999999999999", "Tidak Ada", 12, 0, 12, 0, 12, 0},
		})

		mockPegawaiRepo.On("FindByNIP", ctx, "199001012020011001").Return(&entity.Pegawai{
			ID: 10, NIP: "199001012020011001",
		}, nil).Once()
		mockPegawaiRepo.On("FindByNIP", ctx, "999999999999999999").Return(nil, pgx.ErrNoRows).Once()

		resp, err := svc.Preview(ctx, bytes.NewReader(excelData))

		require.NoError(t, err)
		assert.Equal(t, 2, resp.Total)
		assert.Equal(t, 1, resp.Inserted)
		require.Len(t, resp.Errors, 1)
		assert.Equal(t, 3, resp.Errors[0].Row)
		assert.Contains(t, resp.Errors[0].Error, "tidak ditemukan")
	})

	t.Run("Negative Path - File Excel tidak valid", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		invalidFile := []byte("ini bukan file excel")

		resp, err := svc.Preview(ctx, bytes.NewReader(invalidFile))

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, resp)
	})

	t.Run("Edge Case - File kosong (hanya header)", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		excelData := createExcelFile(t, buildDefaultHeader(), [][]any{})

		resp, err := svc.Preview(ctx, bytes.NewReader(excelData))

		require.NoError(t, err)
		assert.Equal(t, 0, resp.Total)
		assert.Equal(t, 0, resp.Inserted)
	})

	t.Run("Negative Path - NIP kosong", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		excelData := createExcelFile(t, buildDefaultHeader(), [][]any{
			{"", "Budi", 12, 5, 12, 8, 12, 0},
		})

		resp, err := svc.Preview(ctx, bytes.NewReader(excelData))

		require.NoError(t, err)
		require.Len(t, resp.Errors, 1)
		assert.Contains(t, resp.Errors[0].Error, "NIP wajib diisi")
	})

	t.Run("Negative Path - NIP mengandung huruf", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		excelData := createExcelFile(t, buildDefaultHeader(), [][]any{
			{"E2E12345", "Budi", 12, 5, 12, 8, 12, 0},
		})

		resp, err := svc.Preview(ctx, bytes.NewReader(excelData))

		require.NoError(t, err)
		require.Len(t, resp.Errors, 1)
		assert.Contains(t, resp.Errors[0].Error, "NIP harus berupa angka")
	})

	t.Run("Negative Path - Nama kosong", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		excelData := createExcelFile(t, buildDefaultHeader(), [][]any{
			{"199001012020011001", "", 12, 5, 12, 8, 12, 0},
		})

		mockPegawaiRepo.On("FindByNIP", ctx, "199001012020011001").Return(&entity.Pegawai{
			ID: 10,
		}, nil).Maybe()

		resp, err := svc.Preview(ctx, bytes.NewReader(excelData))

		require.NoError(t, err)
		require.Len(t, resp.Errors, 1)
		assert.Contains(t, resp.Errors[0].Error, "Nama wajib diisi")
	})

	t.Run("Negative Path - Kuota di luar 0-24", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		excelData := createExcelFile(t, buildDefaultHeader(), [][]any{
			{"199001012020011001", "Budi", 25, 5, 12, 8, 12, 0}, // 25 > 24
		})

		mockPegawaiRepo.On("FindByNIP", ctx, "199001012020011001").Return(&entity.Pegawai{
			ID: 10,
		}, nil).Maybe()

		resp, err := svc.Preview(ctx, bytes.NewReader(excelData))

		require.NoError(t, err)
		require.Len(t, resp.Errors, 1)
		assert.Contains(t, resp.Errors[0].Error, "Kuota N-2 harus 0-24")
	})

	t.Run("Negative Path - Terpakai di luar 0-24", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		excelData := createExcelFile(t, buildDefaultHeader(), [][]any{
			{"199001012020011001", "Budi", 12, 99, 12, 8, 12, 0}, // 99 > 24
		})

		mockPegawaiRepo.On("FindByNIP", ctx, "199001012020011001").Return(&entity.Pegawai{
			ID: 10,
		}, nil).Maybe()

		resp, err := svc.Preview(ctx, bytes.NewReader(excelData))

		require.NoError(t, err)
		require.Len(t, resp.Errors, 1)
		assert.Contains(t, resp.Errors[0].Error, "Terpakai N-2 harus 0-24")
	})
}

// ==========================================================================
// TEST — Commit
// ==========================================================================
func TestKuotaCutiImportService_Commit(t *testing.T) {
	ctx := context.Background()
	const createdBy = 7
	tahunN := time.Now().Year()
	tahunN1 := tahunN - 1
	tahunN2 := tahunN - 2

	t.Run("Happy Path - 1 pegawai (3 baris)", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		excelData := createExcelFile(t, buildDefaultHeader(), [][]any{
			{"199001012020011001", "Budi", 12, 5, 12, 8, 12, 0},
		})

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{
			ID: 1, Kode: "TAHUNAN",
		}, nil).Once()

		mockPegawaiRepo.On("FindByNIP", ctx, "199001012020011001").Return(&entity.Pegawai{
			ID: 10,
		}, nil).Once()

		// resolveTerpakai: dari Excel → return nilai
		// TIDAK perlu FindByPegawaiJenisTahun karena Terpakai dari Excel non-nil

		mockKuotaRepo.On("CreateBatch", ctx, mock.MatchedBy(func(list []*entity.KuotaCuti) bool {
			return len(list) == 3 &&
				list[0].Tahun == tahunN2 &&
				list[0].KuotaAwal == 12 &&
				list[0].Terpakai == 5 &&
				list[1].Tahun == tahunN1 &&
				list[1].Terpakai == 8 &&
				list[2].Tahun == tahunN &&
				list[2].CarryOverN1 == 4 && // sisa 2025 = 12 - 8 = 4
				list[2].CarryOverN2 == 6 // sisa 2024 = 12 - 5 = 7, clamp 6
		})).Return(nil).Once()

		resp, err := svc.Commit(ctx, bytes.NewReader(excelData), createdBy)

		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Equal(t, 1, resp.Total)
		assert.Equal(t, 1, resp.Inserted)
		assert.Empty(t, resp.Errors)
	})

	t.Run("Happy Path - Terpakai kosong → ambil dari DB", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		// Terpakai kosong (nil)
		excelData := createExcelFile(t, buildDefaultHeader(), [][]any{
			{"199001012020011001", "Budi", 12, nil, 12, nil, 12, nil},
		})

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{
			ID: 1, Kode: "TAHUNAN",
		}, nil).Once()

		mockPegawaiRepo.On("FindByNIP", ctx, "199001012020011001").Return(&entity.Pegawai{
			ID: 10,
		}, nil).Once()

		// resolveTerpakai → ambil dari DB
		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 1, tahunN2).Return(&entity.KuotaCuti{
			Terpakai: 3,
		}, nil).Once()
		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 1, tahunN1).Return(&entity.KuotaCuti{
			Terpakai: 7,
		}, nil).Once()
		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 1, tahunN).Return(&entity.KuotaCuti{
			Terpakai: 2,
		}, nil).Once()

		mockKuotaRepo.On("CreateBatch", ctx, mock.MatchedBy(func(list []*entity.KuotaCuti) bool {
			return len(list) == 3 &&
				list[0].Terpakai == 3 &&
				list[1].Terpakai == 7 &&
				list[2].Terpakai == 2
		})).Return(nil).Once()

		resp, err := svc.Commit(ctx, bytes.NewReader(excelData), createdBy)

		require.NoError(t, err)
		assert.Equal(t, 1, resp.Inserted)
	})

	t.Run("Happy Path - 2 pegawai (6 baris)", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		excelData := createExcelFile(t, buildDefaultHeader(), [][]any{
			{"199001012020011001", "Budi", 12, 0, 12, 0, 12, 0},
			{"199001012020011002", "Ani", 12, 0, 12, 0, 12, 0},
		})

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{
			ID: 1,
		}, nil).Once()

		mockPegawaiRepo.On("FindByNIP", ctx, "199001012020011001").Return(&entity.Pegawai{
			ID: 10,
		}, nil).Once()
		mockPegawaiRepo.On("FindByNIP", ctx, "199001012020011002").Return(&entity.Pegawai{
			ID: 11,
		}, nil).Once()

		mockKuotaRepo.On("CreateBatch", ctx, mock.MatchedBy(func(list []*entity.KuotaCuti) bool {
			return len(list) == 6
		})).Return(nil).Once()

		resp, err := svc.Commit(ctx, bytes.NewReader(excelData), createdBy)

		require.NoError(t, err)
		assert.Equal(t, 2, resp.Inserted)
	})

	t.Run("Negative Path - File Excel tidak valid", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		invalidFile := []byte("bukan excel")

		resp, err := svc.Commit(ctx, bytes.NewReader(invalidFile), createdBy)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, resp)
	})

	t.Run("Negative Path - Jenis cuti TAHUNAN tidak ada", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		excelData := createExcelFile(t, buildDefaultHeader(), [][]any{
			{"199001012020011001", "Budi", 12, 0, 12, 0, 12, 0},
		})

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(nil, pgx.ErrNoRows).Once()

		resp, err := svc.Commit(ctx, bytes.NewReader(excelData), createdBy)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, resp)
	})

	t.Run("Negative Path - Ada 1 baris invalid → tolak semua (STRICT)", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		excelData := createExcelFile(t, buildDefaultHeader(), [][]any{
			{"199001012020011001", "Budi", 12, 0, 12, 0, 12, 0},
			{"", "Invalid", 12, 0, 12, 0, 12, 0}, // NIP kosong
		})

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{
			ID: 1,
		}, nil).Once()

		mockPegawaiRepo.On("FindByNIP", ctx, "199001012020011001").Return(&entity.Pegawai{
			ID: 10,
		}, nil).Maybe()

		resp, err := svc.Commit(ctx, bytes.NewReader(excelData), createdBy)

		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Equal(t, 2, resp.Total)
		assert.Equal(t, 0, resp.Inserted)
		require.Len(t, resp.Errors, 1)

		// CreateBatch TIDAK dipanggil karena ada error
		mockKuotaRepo.AssertNotCalled(t, "CreateBatch", mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - CreateBatch error", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		excelData := createExcelFile(t, buildDefaultHeader(), [][]any{
			{"199001012020011001", "Budi", 12, 0, 12, 0, 12, 0},
		})

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{
			ID: 1,
		}, nil).Once()

		mockPegawaiRepo.On("FindByNIP", ctx, "199001012020011001").Return(&entity.Pegawai{
			ID: 10,
		}, nil).Once()

		dbErr := errors.New("db down")
		mockKuotaRepo.On("CreateBatch", ctx, mock.Anything).Return(dbErr).Once()

		resp, err := svc.Commit(ctx, bytes.NewReader(excelData), createdBy)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, resp)
	})

	t.Run("Behavioral - Carry over di-clamp max 6", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		// N-2: kuota 12, terpakai 0 → sisa 12 → carry_n2 = min(12, 6) = 6
		// N-1: kuota 12, terpakai 0 → sisa 12 → carry_n1 = min(12, 6) = 6
		excelData := createExcelFile(t, buildDefaultHeader(), [][]any{
			{"199001012020011001", "Budi", 12, 0, 12, 0, 12, 0},
		})

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{
			ID: 1,
		}, nil).Once()

		mockPegawaiRepo.On("FindByNIP", ctx, "199001012020011001").Return(&entity.Pegawai{
			ID: 10,
		}, nil).Once()

		mockKuotaRepo.On("CreateBatch", ctx, mock.MatchedBy(func(list []*entity.KuotaCuti) bool {
			return list[2].CarryOverN1 == 6 && list[2].CarryOverN2 == 6
		})).Return(nil).Once()

		resp, err := svc.Commit(ctx, bytes.NewReader(excelData), createdBy)

		require.NoError(t, err)
		assert.Equal(t, 1, resp.Inserted)
	})

	t.Run("Behavioral - Carry over 0 kalau sisa 0", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		// N-2: kuota 12, terpakai 12 → sisa 0 → carry_n2 = 0
		// N-1: kuota 12, terpakai 12 → sisa 0 → carry_n1 = 0
		excelData := createExcelFile(t, buildDefaultHeader(), [][]any{
			{"199001012020011001", "Budi", 12, 12, 12, 12, 12, 0},
		})

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{
			ID: 1,
		}, nil).Once()

		mockPegawaiRepo.On("FindByNIP", ctx, "199001012020011001").Return(&entity.Pegawai{
			ID: 10,
		}, nil).Once()

		mockKuotaRepo.On("CreateBatch", ctx, mock.MatchedBy(func(list []*entity.KuotaCuti) bool {
			return list[2].CarryOverN1 == 0 && list[2].CarryOverN2 == 0
		})).Return(nil).Once()

		resp, err := svc.Commit(ctx, bytes.NewReader(excelData), createdBy)

		require.NoError(t, err)
		assert.Equal(t, 1, resp.Inserted)
	})

	t.Run("Behavioral - ID pegawai di-resolve dari NIP", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		excelData := createExcelFile(t, buildDefaultHeader(), [][]any{
			{"199001012020011001", "Budi", 12, 0, 12, 0, 12, 0},
		})

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{
			ID: 1,
		}, nil).Once()

		mockPegawaiRepo.On("FindByNIP", ctx, "199001012020011001").Return(&entity.Pegawai{
			ID: 42, // ← ID pegawai
		}, nil).Once()

		mockKuotaRepo.On("CreateBatch", ctx, mock.MatchedBy(func(list []*entity.KuotaCuti) bool {
			return len(list) == 3 &&
				list[0].PegawaiID == 42 &&
				list[1].PegawaiID == 42 &&
				list[2].PegawaiID == 42
		})).Return(nil).Once()

		_, err := svc.Commit(ctx, bytes.NewReader(excelData), createdBy)
		require.NoError(t, err)
	})

	t.Run("Behavioral - Tahun dinamis (N-2, N-1, N)", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		excelData := createExcelFile(t, buildDefaultHeader(), [][]any{
			{"199001012020011001", "Budi", 12, 0, 12, 0, 12, 0},
		})

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{
			ID: 1,
		}, nil).Once()

		mockPegawaiRepo.On("FindByNIP", ctx, "199001012020011001").Return(&entity.Pegawai{
			ID: 10,
		}, nil).Once()

		// N = tahun sekarang, N-1, N-2
		mockKuotaRepo.On("CreateBatch", ctx, mock.MatchedBy(func(list []*entity.KuotaCuti) bool {
			// Tahun dinamis — cek urutan
			return len(list) == 3 &&
				list[1].Tahun == list[0].Tahun+1 &&
				list[2].Tahun == list[1].Tahun+1
		})).Return(nil).Once()

		_, err := svc.Commit(ctx, bytes.NewReader(excelData), createdBy)
		require.NoError(t, err)
	})

	t.Run("Edge Case - File kosong (hanya header)", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		excelData := createExcelFile(t, buildDefaultHeader(), [][]any{})

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{
			ID: 1,
		}, nil).Once()

		resp, err := svc.Commit(ctx, bytes.NewReader(excelData), createdBy)

		require.NoError(t, err)
		assert.Equal(t, 0, resp.Total)
		assert.Equal(t, 0, resp.Inserted)
		// CreateBatch TIDAK dipanggil
		mockKuotaRepo.AssertNotCalled(t, "CreateBatch", mock.Anything, mock.Anything)
	})

	t.Run("Edge Case - resolveTerpakai: DB tidak ada → default 0", func(t *testing.T) {
		mockKuotaRepo := new(MockKuotaCutiRepoForImport)
		mockPegawaiRepo := new(MockPegawaiRepoForImport)
		mockJenisRepo := new(MockJenisCutiRepoForImport)

		svc := service.NewKuotaCutiImportService(
			mockKuotaRepo, mockPegawaiRepo, mockJenisRepo,
		)

		excelData := createExcelFile(t, buildDefaultHeader(), [][]any{
			{"199001012020011001", "Budi", 12, nil, 12, nil, 12, nil},
		})

		mockJenisRepo.On("FindByKode", ctx, "TAHUNAN").Return(&entity.JenisCuti{
			ID: 1,
		}, nil).Once()

		mockPegawaiRepo.On("FindByNIP", ctx, "199001012020011001").Return(&entity.Pegawai{
			ID: 10,
		}, nil).Once()

		// DB tidak ada → pgx.ErrNoRows
		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 1, mock.Anything).
			Return(nil, pgx.ErrNoRows).Maybe()

		mockKuotaRepo.On("CreateBatch", ctx, mock.MatchedBy(func(list []*entity.KuotaCuti) bool {
			return list[0].Terpakai == 0 &&
				list[1].Terpakai == 0 &&
				list[2].Terpakai == 0
		})).Return(nil).Once()

		resp, err := svc.Commit(ctx, bytes.NewReader(excelData), createdBy)

		require.NoError(t, err)
		assert.Equal(t, 1, resp.Inserted)
	})
}

// ==========================================================================
// MOCK — export helper untuk DTO
// ==========================================================================
var _ = dto.ImportPreviewResponse{}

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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ==========================================================================
// COMPILE-TIME ASSERTIONS
// ==========================================================================
// Kalau interface berubah, error muncul di sini — bukan di test.
var _ repository.PengajuanCutiRepository = (*MockPengajuanCutiRepoForService)(nil)
var _ repository.PegawaiRepository = (*MockPegawaiRepoForPengajuan)(nil)
var _ repository.JenisCutiRepository = (*MockJenisCutiRepoForPengajuan)(nil)
var _ repository.KuotaCutiRepository = (*MockKuotaCutiRepoForPengajuan)(nil)
var _ repository.UserRepository = (*MockUserRepoForPengajuan)(nil)

// ==========================================================================
// MOCK — PengajuanCutiRepository (lengkap — 8 method)
// ==========================================================================
type MockPengajuanCutiRepoForService struct{ mock.Mock }

func (m *MockPengajuanCutiRepoForService) Create(
	ctx context.Context,
	pengajuan *entity.PengajuanCuti,
	liburList []*entity.PengajuanCutiLibur,
) error {
	args := m.Called(ctx, pengajuan, liburList)
	if args.Error(0) == nil {
		pengajuan.ID = 1
		pengajuan.CreatedAt = time.Now()
		pengajuan.UpdatedAt = time.Now()
	}
	return args.Error(0)
}

func (m *MockPengajuanCutiRepoForService) FindByID(
	ctx context.Context,
	id int,
) (*entity.PengajuanCuti, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.PengajuanCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPengajuanCutiRepoForService) FindAll(
	ctx context.Context,
	filter repository.PengajuanCutiFilter,
) ([]*entity.PengajuanCuti, int, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.PengajuanCuti), args.Int(1), args.Error(2)
	}
	return nil, args.Int(1), args.Error(2)
}

func (m *MockPengajuanCutiRepoForService) Update(
	ctx context.Context,
	pengajuan *entity.PengajuanCuti,
	liburList []*entity.PengajuanCutiLibur,
) error {
	args := m.Called(ctx, pengajuan, liburList)
	return args.Error(0)
}

func (m *MockPengajuanCutiRepoForService) SoftDelete(
	ctx context.Context,
	id, deletedBy int,
) error {
	args := m.Called(ctx, id, deletedBy)
	return args.Error(0)
}

func (m *MockPengajuanCutiRepoForService) FindLiburByPengajuanID(
	ctx context.Context,
	pengajuanID int,
) ([]*entity.PengajuanCutiLibur, error) {
	args := m.Called(ctx, pengajuanID)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.PengajuanCutiLibur), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPengajuanCutiRepoForService) DeleteLiburByPengajuanID(
	ctx context.Context,
	pengajuanID int,
) error {
	args := m.Called(ctx, pengajuanID)
	return args.Error(0)
}

func (m *MockPengajuanCutiRepoForService) CountOverlap(
	ctx context.Context,
	pegawaiID int,
	tanggalMulai, tanggalSelesai string,
	excludeID int,
) (int, error) {
	args := m.Called(ctx, pegawaiID, tanggalMulai, tanggalSelesai, excludeID)
	return args.Int(0), args.Error(1)
}

// ==========================================================================
// MOCK — PegawaiRepository (lengkap — 14 method)
// ==========================================================================
type MockPegawaiRepoForPengajuan struct{ mock.Mock }

func (m *MockPegawaiRepoForPengajuan) CreateWithRiwayat(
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

func (m *MockPegawaiRepoForPengajuan) CreateWithRiwayatAndUser(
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

func (m *MockPegawaiRepoForPengajuan) FindByID(
	ctx context.Context,
	id int,
) (*entity.Pegawai, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.Pegawai), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForPengajuan) FindByNIP(
	ctx context.Context,
	nip string,
) (*entity.Pegawai, error) {
	args := m.Called(ctx, nip)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.Pegawai), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForPengajuan) FindAll(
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

func (m *MockPegawaiRepoForPengajuan) Update(
	ctx context.Context,
	pegawai *entity.Pegawai,
) error {
	args := m.Called(ctx, pegawai)
	return args.Error(0)
}

func (m *MockPegawaiRepoForPengajuan) SoftDelete(
	ctx context.Context,
	id, deletedBy int,
) error {
	args := m.Called(ctx, id, deletedBy)
	return args.Error(0)
}

func (m *MockPegawaiRepoForPengajuan) UpdateNIP(
	ctx context.Context,
	id int,
	newNIP string,
) error {
	args := m.Called(ctx, id, newNIP)
	return args.Error(0)
}

func (m *MockPegawaiRepoForPengajuan) FindAllForExport(
	ctx context.Context,
	search string,
) ([]*entity.PegawaiExportView, error) {
	args := m.Called(ctx, search)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.PegawaiExportView), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForPengajuan) FindAllNIPs(
	ctx context.Context,
) (map[string]bool, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).(map[string]bool), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForPengajuan) BulkInsertWithRiwayat(
	ctx context.Context,
	items []*repository.BulkInsertPegawaiItem,
) error {
	args := m.Called(ctx, items)
	return args.Error(0)
}

func (m *MockPegawaiRepoForPengajuan) FindPejabatByEselon(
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

func (m *MockPegawaiRepoForPengajuan) FindSatkerHierarchy(
	ctx context.Context,
	satkerID int64,
) (selfID, parentID, rootID int64, err error) {
	args := m.Called(ctx, satkerID)

	if v := args.Get(0); v != nil {
		selfID = toInt64Pengajuan(v)
	}
	if v := args.Get(1); v != nil {
		parentID = toInt64Pengajuan(v)
	}
	if v := args.Get(2); v != nil {
		rootID = toInt64Pengajuan(v)
	}

	return selfID, parentID, rootID, args.Error(3)
}

func (m *MockPegawaiRepoForPengajuan) FindPegawaiLengkap(
	ctx context.Context,
	pegawaiID int,
) (*entity.PegawaiLengkap, error) {
	args := m.Called(ctx, pegawaiID)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.PegawaiLengkap), args.Error(1)
	}
	return nil, args.Error(1)
}

func toInt64Pengajuan(v any) int64 {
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
// MOCK — JenisCutiRepository (lengkap — 12 method, termasuk 2 atomic)
// ==========================================================================
type MockJenisCutiRepoForPengajuan struct{ mock.Mock }

func (m *MockJenisCutiRepoForPengajuan) Create(
	ctx context.Context,
	jenisCuti *entity.JenisCuti,
) error {
	args := m.Called(ctx, jenisCuti)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForPengajuan) FindByID(
	ctx context.Context,
	id int,
) (*entity.JenisCuti, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.JenisCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForPengajuan) FindByKode(
	ctx context.Context,
	kode string,
) (*entity.JenisCuti, error) {
	args := m.Called(ctx, kode)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.JenisCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForPengajuan) FindAll(
	ctx context.Context,
) ([]*entity.JenisCuti, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.JenisCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForPengajuan) Update(
	ctx context.Context,
	jenisCuti *entity.JenisCuti,
) error {
	args := m.Called(ctx, jenisCuti)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForPengajuan) Delete(
	ctx context.Context,
	id int,
) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForPengajuan) FindKuotaByJenisCutiID(
	ctx context.Context,
	jenisCutiID int,
) ([]*entity.JenisCutiKuota, error) {
	args := m.Called(ctx, jenisCutiID)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.JenisCutiKuota), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForPengajuan) CreateKuota(
	ctx context.Context,
	kuota *entity.JenisCutiKuota,
) error {
	args := m.Called(ctx, kuota)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForPengajuan) UpdateKuota(
	ctx context.Context,
	kuota *entity.JenisCutiKuota,
) error {
	args := m.Called(ctx, kuota)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForPengajuan) DeleteKuotaByJenisCutiID(
	ctx context.Context,
	jenisCutiID int,
) error {
	args := m.Called(ctx, jenisCutiID)
	return args.Error(0)
}

// ✅ Method atomic baru #1
func (m *MockJenisCutiRepoForPengajuan) CreateWithKuota(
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
func (m *MockJenisCutiRepoForPengajuan) UpdateWithKuota(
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
// MOCK — KuotaCutiRepository (lengkap — 8 method)
// ==========================================================================
type MockKuotaCutiRepoForPengajuan struct{ mock.Mock }

func (m *MockKuotaCutiRepoForPengajuan) FindByID(
	ctx context.Context,
	id int,
) (*entity.KuotaCuti, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.KuotaCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockKuotaCutiRepoForPengajuan) FindByPegawaiJenisTahun(
	ctx context.Context,
	pegawaiID, jenisCutiID, tahun int,
) (*entity.KuotaCuti, error) {
	args := m.Called(ctx, pegawaiID, jenisCutiID, tahun)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.KuotaCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockKuotaCutiRepoForPengajuan) FindAll(
	ctx context.Context,
	filter repository.KuotaCutiFilter,
) ([]*entity.KuotaCuti, int, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.KuotaCuti), args.Int(1), args.Error(2)
	}
	return nil, args.Int(1), args.Error(2)
}

func (m *MockKuotaCutiRepoForPengajuan) Update(
	ctx context.Context,
	kuota *entity.KuotaCuti,
) error {
	args := m.Called(ctx, kuota)
	return args.Error(0)
}

func (m *MockKuotaCutiRepoForPengajuan) CreateBatch(
	ctx context.Context,
	list []*entity.KuotaCuti,
) error {
	args := m.Called(ctx, list)
	return args.Error(0)
}

func (m *MockKuotaCutiRepoForPengajuan) IncrementTerpakai(
	ctx context.Context,
	pegawaiID, jenisCutiID, tahun, jumlah int,
) error {
	args := m.Called(ctx, pegawaiID, jenisCutiID, tahun, jumlah)
	return args.Error(0)
}

func (m *MockKuotaCutiRepoForPengajuan) DecrementTerpakai(
	ctx context.Context,
	pegawaiID, jenisCutiID, tahun, jumlah int,
) error {
	args := m.Called(ctx, pegawaiID, jenisCutiID, tahun, jumlah)
	return args.Error(0)
}

func (m *MockKuotaCutiRepoForPengajuan) FindByPegawaiTahun(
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
// MOCK — UserRepository (lengkap — 14 method)
// ==========================================================================
type MockUserRepoForPengajuan struct{ mock.Mock }

func (m *MockUserRepoForPengajuan) Create(
	ctx context.Context,
	user *entity.User,
) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepoForPengajuan) FindByID(
	ctx context.Context,
	id int,
) (*entity.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.User), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserRepoForPengajuan) FindByPegawaiID(
	ctx context.Context,
	pegawaiID int,
) (*entity.User, error) {
	args := m.Called(ctx, pegawaiID)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.User), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserRepoForPengajuan) FindByNIP(
	ctx context.Context,
	nip string,
) (*entity.User, error) {
	args := m.Called(ctx, nip)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.User), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserRepoForPengajuan) FindAll(
	ctx context.Context,
	search string,
	limit, offset int,
) ([]*entity.User, int, error) {
	args := m.Called(ctx, search, limit, offset)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.User), args.Int(1), args.Error(2)
	}
	return nil, args.Int(1), args.Error(2)
}

func (m *MockUserRepoForPengajuan) Update(
	ctx context.Context,
	user *entity.User,
) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepoForPengajuan) UpdatePassword(
	ctx context.Context,
	id int,
	hashedPassword string,
	mustChange bool,
) error {
	return nil
}

func (m *MockUserRepoForPengajuan) UpdateLastLogin(
	ctx context.Context,
	id int,
) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserRepoForPengajuan) SoftDelete(
	ctx context.Context,
	id, deletedBy int,
) error {
	args := m.Called(ctx, id, deletedBy)
	return args.Error(0)
}

func (m *MockUserRepoForPengajuan) FindAllWithFilter(
	ctx context.Context,
	search, role string,
	isActive *bool,
	limit, offset int,
) ([]*entity.User, int, error) {
	args := m.Called(ctx, search, role, isActive, limit, offset)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.User), args.Int(1), args.Error(2)
	}
	return nil, args.Int(1), args.Error(2)
}

func (m *MockUserRepoForPengajuan) UpdateRole(
	ctx context.Context,
	id int,
	role string,
	updatedBy int,
) error {
	args := m.Called(ctx, id, role, updatedBy)
	return args.Error(0)
}

func (m *MockUserRepoForPengajuan) UpdateStatus(
	ctx context.Context,
	id int,
	isActive bool,
	updatedBy int,
) error {
	args := m.Called(ctx, id, isActive, updatedBy)
	return args.Error(0)
}

func (m *MockUserRepoForPengajuan) ResetPassword(
	ctx context.Context,
	id int,
	hashedPassword string,
	mustChange bool,
	updatedBy int,
) error {
	args := m.Called(ctx, id, hashedPassword, mustChange, updatedBy)
	return args.Error(0)
}

func (m *MockUserRepoForPengajuan) FindPegawaiWithoutUser(
	ctx context.Context,
	search string,
	limit int,
) ([]*entity.Pegawai, error) {
	args := m.Called(ctx, search, limit)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.Pegawai), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserRepoForPengajuan) CountByRole(
	ctx context.Context,
	role string,
) (int, error) {
	args := m.Called(ctx, role)
	return args.Int(0), args.Error(1)
}

// ==========================================================================
// TEST — GetPegawaiIDByUserID
// ==========================================================================
func TestPengajuanCutiService_GetPegawaiIDByUserID(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - User ditemukan", func(t *testing.T) {
		mockRepo := new(MockPengajuanCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
		mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
		mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
		mockUserRepo := new(MockUserRepoForPengajuan)

		svc := service.NewPengajuanCutiService(
			mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo,
		)

		mockUserRepo.On("FindByID", ctx, 5).Return(&entity.User{
			ID:        5,
			PegawaiID: 10,
			Role:      "pegawai",
		}, nil).Once()

		pegawaiID, err := svc.GetPegawaiIDByUserID(ctx, 5)

		require.NoError(t, err)
		assert.Equal(t, 10, pegawaiID)
	})

	t.Run("Negative Path - User tidak ditemukan", func(t *testing.T) {
		mockRepo := new(MockPengajuanCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
		mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
		mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
		mockUserRepo := new(MockUserRepoForPengajuan)

		svc := service.NewPengajuanCutiService(
			mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo,
		)

		mockUserRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows).Once()

		pegawaiID, err := svc.GetPegawaiIDByUserID(ctx, 999)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Equal(t, 0, pegawaiID)
	})
}

// ==========================================================================
// TEST — GetByID
// ==========================================================================
func TestPengajuanCutiService_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Ditemukan", func(t *testing.T) {
		mockRepo := new(MockPengajuanCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
		mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
		mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
		mockUserRepo := new(MockUserRepoForPengajuan)

		svc := service.NewPengajuanCutiService(
			mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo,
		)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.PengajuanCuti{
			ID:                1,
			PegawaiID:         10,
			JenisCutiID:       5,
			Alasan:            "Keperluan keluarga",
			TanggalMulai:      time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			TanggalSelesai:    time.Date(2026, 1, 7, 0, 0, 0, 0, time.UTC),
			JumlahHariKerja:   3,
			AlamatSelamaCuti:  "Jl. Contoh",
			TeleponSelamaCuti: "081234567890",
			TanggalSurat:      time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC),
			SisaN2:            0,
			SisaN1:            0,
			SisaN:             9,
			CarryN2:           0,
			CarryN1:           0,
			SisaNRumus:        "12 + 0 + 0 - 3 = 9",
			Status:            "aktif",
		}, nil).Once()

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{
			ID: 10, Nama: "Budi", NIP: "123",
		}, nil).Once()

		mockPegawaiRepo.On("FindPegawaiLengkap", ctx, 10).Return(&entity.PegawaiLengkap{
			ID:                10,
			Nama:              "Budi",
			NIP:               "123",
			JabatanNama:       "Staf",
			GolonganKodeRuang: "III/a",
			SatuanKerjaNama:   "Dinas",
			StatusPegawai:     "Aktif",
		}, nil).Once()

		mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{
			ID: 5, Kode: "TAHUNAN", Nama: "Cuti Tahunan",
		}, nil).Once()

		mockRepo.On("FindLiburByPengajuanID", ctx, 1).Return([]*entity.PengajuanCutiLibur{}, nil).Once()

		res, err := svc.GetByID(ctx, 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, "Keperluan keluarga", res.Alasan)
		assert.Equal(t, 9, res.SisaN)
		assert.Equal(t, "12 + 0 + 0 - 3 = 9", res.SisaNRumus)
		assert.Equal(t, "Budi", res.NamaPegawai)
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		mockRepo := new(MockPengajuanCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
		mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
		mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
		mockUserRepo := new(MockUserRepoForPengajuan)

		svc := service.NewPengajuanCutiService(
			mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo,
		)

		mockRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows).Once()

		res, err := svc.GetByID(ctx, 999)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
	})
}

// ==========================================================================
// TEST — GetAll
// ==========================================================================
func TestPengajuanCutiService_GetAll(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Ada data", func(t *testing.T) {
		mockRepo := new(MockPengajuanCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
		mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
		mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
		mockUserRepo := new(MockUserRepoForPengajuan)

		svc := service.NewPengajuanCutiService(
			mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo,
		)

		mockRepo.On("FindAll", ctx, mock.AnythingOfType("repository.PengajuanCutiFilter")).
			Return([]*entity.PengajuanCuti{
				{
					ID: 1, PegawaiID: 10, JenisCutiID: 5, JumlahHariKerja: 3,
					TanggalMulai: time.Now(), TanggalSelesai: time.Now(),
					TanggalSurat: time.Now(),
				},
			}, 1, nil).Once()

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10, Nama: "Budi"}, nil)
		mockPegawaiRepo.On("FindPegawaiLengkap", ctx, 10).Return(&entity.PegawaiLengkap{ID: 10}, nil)
		mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{ID: 5, Kode: "TAHUNAN"}, nil)
		mockRepo.On("FindLiburByPengajuanID", ctx, 1).Return([]*entity.PengajuanCutiLibur{}, nil)

		res, err := svc.GetAll(ctx, repository.PengajuanCutiFilter{}, 1, 10)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Len(t, res.Data, 1)
		assert.Equal(t, 1, res.Pagination.Total)
	})

	t.Run("Negative Path - Error DB", func(t *testing.T) {
		mockRepo := new(MockPengajuanCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
		mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
		mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
		mockUserRepo := new(MockUserRepoForPengajuan)

		svc := service.NewPengajuanCutiService(
			mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo,
		)

		dbErr := errors.New("db down")
		mockRepo.On("FindAll", ctx, mock.Anything).Return(nil, 0, dbErr).Once()

		res, err := svc.GetAll(ctx, repository.PengajuanCutiFilter{}, 1, 10)

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, res)
	})
}

// ==========================================================================
// TEST — Create
// ==========================================================================
func TestPengajuanCutiService_CreateDraftDanUpdate(t *testing.T) {
	ctx := context.Background()
	const createdBy = 7

	setup := func() (*MockPengajuanCutiRepoForService, *MockPegawaiRepoForPengajuan, *MockJenisCutiRepoForPengajuan, *MockKuotaCutiRepoForPengajuan, *MockUserRepoForPengajuan, service.PengajuanCutiService) {
		mockRepo := new(MockPengajuanCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
		mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
		mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
		mockUserRepo := new(MockUserRepoForPengajuan)
		svc := service.NewPengajuanCutiService(mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo)
		return mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo, svc
	}

	t.Run("Create draft tanpa nomor dan tanpa potong kuota", func(t *testing.T) {
		mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, _, svc := setup()
		req := &dto.CreatePengajuanCutiRequest{
			PegawaiID: 10, JenisCutiID: 5, Alasan: "Keperluan keluarga",
			TanggalMulai: "2026-01-05", TanggalSelesai: "2026-01-07", TanggalSurat: "2026-01-03",
		}
		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10, Nama: "Budi", NIP: "123"}, nil).Once()
		mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{ID: 5, Kode: "TAHUNAN", Nama: "Cuti Tahunan"}, nil).Maybe()
		mockRepo.On("Create", ctx, mock.MatchedBy(func(p *entity.PengajuanCuti) bool {
			return p.PegawaiID == 10 && p.Status == "draft" && p.JumlahHariKerja == 3 &&
				p.NomorSuratID == nil && p.NomorSuratKeluar == "" && p.TahunSurat == 2026
		}), mock.Anything).Return(nil).Once()
		mockRepo.On("FindByID", ctx, 1).Return(&entity.PengajuanCuti{
			ID: 1, PegawaiID: 10, JenisCutiID: 5, JumlahHariKerja: 3,
			TanggalMulai:   time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			TanggalSelesai: time.Date(2026, 1, 7, 0, 0, 0, 0, time.UTC),
			TanggalSurat:   time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC),
			TahunSurat:     2026, Status: "draft",
		}, nil).Once()
		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10, Nama: "Budi"}, nil)
		mockPegawaiRepo.On("FindPegawaiLengkap", ctx, 10).Return(&entity.PegawaiLengkap{ID: 10}, nil)
		mockRepo.On("FindLiburByPengajuanID", ctx, 1).Return([]*entity.PengajuanCutiLibur{}, nil)

		res, err := svc.Create(ctx, req, createdBy)
		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, "draft", res.Status)
		assert.Empty(t, res.NomorSuratKeluar)
		mockKuotaRepo.AssertNotCalled(t, "IncrementTerpakai", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		mockRepo.AssertNotCalled(t, "CountOverlap", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Tanggal selesai sebelum mulai", func(t *testing.T) {
		_, _, _, _, _, svc := setup()
		res, err := svc.Create(ctx, &dto.CreatePengajuanCutiRequest{
			PegawaiID: 10, JenisCutiID: 5, TanggalMulai: "2026-01-10", TanggalSelesai: "2026-01-05", TanggalSurat: "2026-01-03",
		}, createdBy)
		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, res)
	})

	t.Run("Update draft mempertahankan status draft dan mengikuti tahun tanggal surat", func(t *testing.T) {
		mockRepo, mockPegawaiRepo, mockJenisRepo, _, _, svc := setup()
		existing := &entity.PengajuanCuti{
			ID: 1, PegawaiID: 10, JenisCutiID: 5, JumlahHariKerja: 3, Status: "draft",
			Alasan: "Lama", TanggalMulai: time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			TanggalSelesai: time.Date(2026, 1, 7, 0, 0, 0, 0, time.UTC),
			TanggalSurat:   time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC), TahunSurat: 2026,
		}
		mockRepo.On("FindByID", ctx, 1).Return(existing, nil).Twice()
		mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{ID: 5, Kode: "TAHUNAN"}, nil).Maybe()
		mockRepo.On("Update", ctx, mock.MatchedBy(func(p *entity.PengajuanCuti) bool {
			return p.Status == "draft" && p.TahunSurat == 2026 && p.NomorSuratID == nil
		}), mock.Anything).Return(nil).Once()
		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10, Nama: "Budi"}, nil)
		mockPegawaiRepo.On("FindPegawaiLengkap", ctx, 10).Return(&entity.PegawaiLengkap{ID: 10}, nil)
		mockRepo.On("FindLiburByPengajuanID", ctx, 1).Return([]*entity.PengajuanCutiLibur{}, nil)

		res, err := svc.Update(ctx, 1, &dto.UpdatePengajuanCutiRequest{
			JenisCutiID: 5, Alasan: "Updated", TanggalMulai: "2026-01-05",
			TanggalSelesai: "2026-01-07", AlamatSelamaCuti: "Jl. Contoh",
			TeleponSelamaCuti: "081234567890", TanggalSurat: "2026-01-03",
		})
		require.NoError(t, err)
		assert.Equal(t, "draft", res.Status)
		assert.Equal(t, 2026, res.TahunSurat)
	})
}

func TestPengajuanCutiService_DeleteDraft(t *testing.T) {
	ctx := context.Background()
	newSvc := func() (*MockPengajuanCutiRepoForService, service.PengajuanCutiService) {
		mockRepo := new(MockPengajuanCutiRepoForService)
		svc := service.NewPengajuanCutiService(mockRepo, new(MockPegawaiRepoForPengajuan), new(MockJenisCutiRepoForPengajuan), new(MockKuotaCutiRepoForPengajuan), new(MockUserRepoForPengajuan))
		return mockRepo, svc
	}
	t.Run("Draft dapat dihapus", func(t *testing.T) {
		mockRepo, svc := newSvc()
		mockRepo.On("FindByID", ctx, 1).Return(&entity.PengajuanCuti{ID: 1, Status: "draft"}, nil).Once()
		mockRepo.On("SoftDelete", ctx, 1, 7).Return(nil).Once()
		require.NoError(t, svc.Delete(ctx, 1, 7))
	})
	t.Run("Cuti aktif tidak dapat dihapus", func(t *testing.T) {
		mockRepo, svc := newSvc()
		mockRepo.On("FindByID", ctx, 1).Return(&entity.PengajuanCuti{ID: 1, Status: "aktif"}, nil).Once()
		err := svc.Delete(ctx, 1, 7)
		require.Error(t, err)
		mockRepo.AssertNotCalled(t, "SoftDelete", mock.Anything, mock.Anything, mock.Anything)
	})
	t.Run("Not found", func(t *testing.T) {
		mockRepo, svc := newSvc()
		mockRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows).Once()
		assert.ErrorIs(t, svc.Delete(ctx, 999, 7), apperror.ErrNotFound)
	})
}

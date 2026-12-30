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
func TestPengajuanCutiService_Create(t *testing.T) {
	ctx := context.Background()
	const createdBy = 7

	t.Run("Happy Path - Auto-create kuota baru", func(t *testing.T) {
		mockRepo := new(MockPengajuanCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
		mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
		mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
		mockUserRepo := new(MockUserRepoForPengajuan)

		svc := service.NewPengajuanCutiService(
			mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo,
		)

		req := &dto.CreatePengajuanCutiRequest{
			PegawaiID:      10,
			JenisCutiID:    5,
			Alasan:         "Keperluan keluarga",
			TanggalMulai:   "2026-01-05",
			TanggalSelesai: "2026-01-07",
			TanggalSurat:   "2026-01-03",
		}

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{
			ID: 10, Nama: "Budi", NIP: "123",
		}, nil).Once()

		mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{
			ID: 5, Kode: "TAHUNAN", Nama: "Cuti Tahunan",
		}, nil).Once()

		mockRepo.On("CountOverlap", ctx, 10, "2026-01-05", "2026-01-07", 0).Return(0, nil).Once()

		// Kuota 2026 BELUM ADA → auto-create
		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2026).Return(nil, pgx.ErrNoRows).Once()
		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2025).Return(nil, pgx.ErrNoRows).Once()
		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2024).Return(nil, pgx.ErrNoRows).Once()

		mockJenisRepo.On("FindKuotaByJenisCutiID", ctx, 5).Return([]*entity.JenisCutiKuota{
			{KategoriPegawai: "PNS", KuotaDefault: 12},
		}, nil).Maybe()

		mockKuotaRepo.On("CreateBatch", ctx, mock.MatchedBy(func(list []*entity.KuotaCuti) bool {
			return len(list) == 1 &&
				list[0].PegawaiID == 10 &&
				list[0].JenisCutiID == 5 &&
				list[0].Tahun == 2026 &&
				list[0].KuotaAwal == 12 &&
				list[0].Terpakai == 0
		})).Return(nil).Once()

		// Ambil ulang kuota setelah create
		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2026).Return(&entity.KuotaCuti{
			ID: 100, PegawaiID: 10, JenisCutiID: 5, Tahun: 2026,
			KuotaAwal: 12, CarryOverN1: 0, CarryOverN2: 0, Terpakai: 0,
		}, nil).Once()

		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2025).Return(nil, pgx.ErrNoRows).Once()
		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2024).Return(nil, pgx.ErrNoRows).Once()
		mockJenisRepo.On("FindKuotaByJenisCutiID", ctx, 5).Return([]*entity.JenisCutiKuota{
			{KategoriPegawai: "PNS", KuotaDefault: 12, ButuhMasaKerjaMin: 0},
		}, nil).Maybe()

		mockRepo.On("Create", ctx, mock.MatchedBy(func(p *entity.PengajuanCuti) bool {
			return p.PegawaiID == 10 &&
				p.JenisCutiID == 5 &&
				p.JumlahHariKerja == 3 &&
				p.SisaN == 9 &&
				p.SisaNRumus == "12 + 0 + 0 - 3 = 9"
		}), mock.Anything).Return(nil).Once()

		mockKuotaRepo.On("IncrementTerpakai", ctx, 10, 5, 2026, 3).Return(nil).Once()

		mockRepo.On("FindByID", ctx, 1).Return(&entity.PengajuanCuti{
			ID: 1, PegawaiID: 10, JenisCutiID: 5, JumlahHariKerja: 3,
			TanggalMulai:   time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			TanggalSelesai: time.Date(2026, 1, 7, 0, 0, 0, 0, time.UTC),
			TanggalSurat:   time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC),
			SisaN:          9, SisaNRumus: "12 + 0 + 0 - 3 = 9",
			Status: "aktif",
		}, nil).Once()

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10, Nama: "Budi"}, nil)
		mockPegawaiRepo.On("FindPegawaiLengkap", ctx, 10).Return(&entity.PegawaiLengkap{ID: 10}, nil)
		mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{ID: 5, Kode: "TAHUNAN"}, nil)
		mockRepo.On("FindLiburByPengajuanID", ctx, 1).Return([]*entity.PengajuanCutiLibur{}, nil)

		res, err := svc.Create(ctx, req, createdBy)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 9, res.SisaN)
		assert.Equal(t, "12 + 0 + 0 - 3 = 9", res.SisaNRumus)
	})

	t.Run("Negative Path - Tanggal selesai sebelum mulai", func(t *testing.T) {
		mockRepo := new(MockPengajuanCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
		mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
		mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
		mockUserRepo := new(MockUserRepoForPengajuan)

		svc := service.NewPengajuanCutiService(
			mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo,
		)

		req := &dto.CreatePengajuanCutiRequest{
			PegawaiID:      10,
			JenisCutiID:    5,
			TanggalMulai:   "2026-01-10",
			TanggalSelesai: "2026-01-05",
			TanggalSurat:   "2026-01-03",
		}

		res, err := svc.Create(ctx, req, createdBy)

		assert.ErrorIs(t, err, apperror.ErrInvalidInput)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Pegawai tidak ditemukan", func(t *testing.T) {
		mockRepo := new(MockPengajuanCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
		mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
		mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
		mockUserRepo := new(MockUserRepoForPengajuan)

		svc := service.NewPengajuanCutiService(
			mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo,
		)

		req := &dto.CreatePengajuanCutiRequest{
			PegawaiID:      999,
			JenisCutiID:    5,
			TanggalMulai:   "2026-01-05",
			TanggalSelesai: "2026-01-07",
			TanggalSurat:   "2026-01-03",
		}

		mockPegawaiRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows).Once()

		res, err := svc.Create(ctx, req, createdBy)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Jenis cuti tidak ditemukan", func(t *testing.T) {
		mockRepo := new(MockPengajuanCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
		mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
		mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
		mockUserRepo := new(MockUserRepoForPengajuan)

		svc := service.NewPengajuanCutiService(
			mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo,
		)

		req := &dto.CreatePengajuanCutiRequest{
			PegawaiID:      10,
			JenisCutiID:    999,
			TanggalMulai:   "2026-01-05",
			TanggalSelesai: "2026-01-07",
			TanggalSurat:   "2026-01-03",
		}

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil).Once()
		mockJenisRepo.On("FindByID", ctx, 999).Return(nil, pgx.ErrNoRows).Once()

		res, err := svc.Create(ctx, req, createdBy)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Overlap cuti", func(t *testing.T) {
		mockRepo := new(MockPengajuanCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
		mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
		mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
		mockUserRepo := new(MockUserRepoForPengajuan)

		svc := service.NewPengajuanCutiService(
			mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo,
		)

		req := &dto.CreatePengajuanCutiRequest{
			PegawaiID:      10,
			JenisCutiID:    5,
			TanggalMulai:   "2026-01-05",
			TanggalSelesai: "2026-01-07",
			TanggalSurat:   "2026-01-03",
		}

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil).Once()
		mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{ID: 5, Kode: "TAHUNAN"}, nil).Once()
		mockRepo.On("CountOverlap", ctx, 10, "2026-01-05", "2026-01-07", 0).Return(1, nil).Once()

		res, err := svc.Create(ctx, req, createdBy)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "bertabrakan")
		assert.Nil(t, res)
	})

	t.Run("Negative Path - Kuota tidak cukup", func(t *testing.T) {
		mockRepo := new(MockPengajuanCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
		mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
		mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
		mockUserRepo := new(MockUserRepoForPengajuan)

		svc := service.NewPengajuanCutiService(
			mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo,
		)

		req := &dto.CreatePengajuanCutiRequest{
			PegawaiID:      10,
			JenisCutiID:    5,
			TanggalMulai:   "2026-01-05",
			TanggalSelesai: "2026-01-15",
			TanggalSurat:   "2026-01-03",
		}

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil).Once()
		mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{ID: 5, Kode: "TAHUNAN"}, nil).Once()
		mockRepo.On("CountOverlap", ctx, 10, "2026-01-05", "2026-01-15", 0).Return(0, nil).Once()

		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2026).Return(&entity.KuotaCuti{
			ID: 100, PegawaiID: 10, JenisCutiID: 5, Tahun: 2026,
			KuotaAwal: 12, CarryOverN1: 0, CarryOverN2: 0, Terpakai: 10,
		}, nil).Once()

		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2025).Return(nil, pgx.ErrNoRows).Once()
		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2024).Return(nil, pgx.ErrNoRows).Once()

		res, err := svc.Create(ctx, req, createdBy)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "kuota tidak cukup")
		assert.Nil(t, res)
	})
}

// ==========================================================================
// TEST — Update
// ==========================================================================
func TestPengajuanCutiService_Update(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Edit 5 hari → 7 hari", func(t *testing.T) {
		mockRepo := new(MockPengajuanCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
		mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
		mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
		mockUserRepo := new(MockUserRepoForPengajuan)

		svc := service.NewPengajuanCutiService(
			mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo,
		)

		existing := &entity.PengajuanCuti{
			ID: 1, PegawaiID: 10, JenisCutiID: 5,
			JumlahHariKerja: 5,
			TanggalMulai:    time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			TanggalSelesai:  time.Date(2026, 1, 9, 0, 0, 0, 0, time.UTC),
			Status:          "aktif",
		}

		mockRepo.On("FindByID", ctx, 1).Return(existing, nil).Once()
		mockRepo.On("CountOverlap", ctx, 10, "2026-01-05", "2026-01-13", 1).Return(0, nil).Once()

		mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{
			ID: 5, Kode: "TAHUNAN",
		}, nil).Maybe()

		mockKuotaRepo.On("IncrementTerpakai", ctx, 10, 5, 2026, 2).Return(nil).Once()

		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2026).Return(&entity.KuotaCuti{
			KuotaAwal: 12, Terpakai: 7,
		}, nil).Maybe()
		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2025).Return(nil, pgx.ErrNoRows).Maybe()
		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2024).Return(nil, pgx.ErrNoRows).Maybe()

		mockRepo.On("Update", ctx, mock.MatchedBy(func(p *entity.PengajuanCuti) bool {
			return p.JumlahHariKerja == 7
		}), mock.Anything).Return(nil).Once()

		mockRepo.On("FindByID", ctx, 1).Return(&entity.PengajuanCuti{
			ID: 1, PegawaiID: 10, JenisCutiID: 5,
			JumlahHariKerja: 7,
			TanggalMulai:    time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			TanggalSelesai:  time.Date(2026, 1, 13, 0, 0, 0, 0, time.UTC),
			TanggalSurat:    time.Now(),
		}, nil).Once()

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockPegawaiRepo.On("FindPegawaiLengkap", ctx, 10).Return(&entity.PegawaiLengkap{ID: 10}, nil)
		mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{ID: 5, Kode: "TAHUNAN"}, nil)
		mockRepo.On("FindLiburByPengajuanID", ctx, 1).Return([]*entity.PengajuanCutiLibur{}, nil)

		res, err := svc.Update(ctx, 1, &dto.UpdatePengajuanCutiRequest{
			JenisCutiID:    5,
			Alasan:         "Updated",
			TanggalMulai:   "2026-01-05",
			TanggalSelesai: "2026-01-13",
			TanggalSurat:   "2026-01-03",
		})

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 7, res.JumlahHariKerja)
	})

	t.Run("Happy Path - Edit 7 hari → 5 hari", func(t *testing.T) {
		mockRepo := new(MockPengajuanCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
		mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
		mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
		mockUserRepo := new(MockUserRepoForPengajuan)

		svc := service.NewPengajuanCutiService(
			mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo,
		)

		existing := &entity.PengajuanCuti{
			ID: 1, PegawaiID: 10, JenisCutiID: 5,
			JumlahHariKerja: 7,
			TanggalMulai:    time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			TanggalSelesai:  time.Date(2026, 1, 13, 0, 0, 0, 0, time.UTC),
			Status:          "aktif",
		}

		mockRepo.On("FindByID", ctx, 1).Return(existing, nil).Once()
		mockRepo.On("CountOverlap", ctx, 10, "2026-01-05", "2026-01-09", 1).Return(0, nil).Once()

		mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{ID: 5, Kode: "TAHUNAN"}, nil).Maybe()

		mockKuotaRepo.On("DecrementTerpakai", ctx, 10, 5, 2026, 2).Return(nil).Once()

		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2026).Return(&entity.KuotaCuti{
			KuotaAwal: 12, Terpakai: 5,
		}, nil).Maybe()
		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2025).Return(nil, pgx.ErrNoRows).Maybe()
		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2024).Return(nil, pgx.ErrNoRows).Maybe()

		mockRepo.On("Update", ctx, mock.Anything, mock.Anything).Return(nil).Once()

		mockRepo.On("FindByID", ctx, 1).Return(&entity.PengajuanCuti{
			ID: 1, PegawaiID: 10, JenisCutiID: 5, JumlahHariKerja: 5,
			TanggalMulai:   time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			TanggalSelesai: time.Date(2026, 1, 9, 0, 0, 0, 0, time.UTC),
			TanggalSurat:   time.Now(),
		}, nil).Once()

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockPegawaiRepo.On("FindPegawaiLengkap", ctx, 10).Return(&entity.PegawaiLengkap{ID: 10}, nil)
		mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{ID: 5, Kode: "TAHUNAN"}, nil)
		mockRepo.On("FindLiburByPengajuanID", ctx, 1).Return([]*entity.PengajuanCutiLibur{}, nil)

		res, err := svc.Update(ctx, 1, &dto.UpdatePengajuanCutiRequest{
			JenisCutiID:    5,
			Alasan:         "Updated",
			TanggalMulai:   "2026-01-05",
			TanggalSelesai: "2026-01-09",
			TanggalSurat:   "2026-01-03",
		})

		require.NoError(t, err)
		assert.Equal(t, 5, res.JumlahHariKerja)
	})

	t.Run("Happy Path - Jumlah hari sama", func(t *testing.T) {
		mockRepo := new(MockPengajuanCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
		mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
		mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
		mockUserRepo := new(MockUserRepoForPengajuan)

		svc := service.NewPengajuanCutiService(
			mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo,
		)

		existing := &entity.PengajuanCuti{
			ID: 1, PegawaiID: 10, JenisCutiID: 5, JumlahHariKerja: 5,
			TanggalMulai:   time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			TanggalSelesai: time.Date(2026, 1, 9, 0, 0, 0, 0, time.UTC),
		}

		mockRepo.On("FindByID", ctx, 1).Return(existing, nil).Once()
		mockRepo.On("CountOverlap", ctx, 10, "2026-01-05", "2026-01-09", 1).Return(0, nil).Once()

		mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{ID: 5, Kode: "TAHUNAN"}, nil).Maybe()

		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2026).Return(&entity.KuotaCuti{
			KuotaAwal: 12, Terpakai: 5,
		}, nil).Maybe()
		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2025).Return(nil, pgx.ErrNoRows).Maybe()
		mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2024).Return(nil, pgx.ErrNoRows).Maybe()

		mockRepo.On("Update", ctx, mock.Anything, mock.Anything).Return(nil).Once()

		mockRepo.On("FindByID", ctx, 1).Return(&entity.PengajuanCuti{
			ID: 1, PegawaiID: 10, JenisCutiID: 5, JumlahHariKerja: 5,
			TanggalMulai:   time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			TanggalSelesai: time.Date(2026, 1, 9, 0, 0, 0, 0, time.UTC),
			TanggalSurat:   time.Now(),
		}, nil).Once()

		mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10}, nil)
		mockPegawaiRepo.On("FindPegawaiLengkap", ctx, 10).Return(&entity.PegawaiLengkap{ID: 10}, nil)
		mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{ID: 5, Kode: "TAHUNAN"}, nil)
		mockRepo.On("FindLiburByPengajuanID", ctx, 1).Return([]*entity.PengajuanCutiLibur{}, nil)

		_, err := svc.Update(ctx, 1, &dto.UpdatePengajuanCutiRequest{
			JenisCutiID:    5,
			Alasan:         "Updated",
			TanggalMulai:   "2026-01-05",
			TanggalSelesai: "2026-01-09",
			TanggalSurat:   "2026-01-03",
		})

		require.NoError(t, err)

		// Increment/Decrement TIDAK dipanggil
		mockKuotaRepo.AssertNotCalled(t, "IncrementTerpakai",
			mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		mockKuotaRepo.AssertNotCalled(t, "DecrementTerpakai",
			mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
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

		res, err := svc.Update(ctx, 999, &dto.UpdatePengajuanCutiRequest{})

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Nil(t, res)
		mockRepo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Overlap setelah update", func(t *testing.T) {
		mockRepo := new(MockPengajuanCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
		mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
		mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
		mockUserRepo := new(MockUserRepoForPengajuan)

		svc := service.NewPengajuanCutiService(
			mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo,
		)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.PengajuanCuti{
			ID: 1, PegawaiID: 10, JenisCutiID: 5, JumlahHariKerja: 3,
			TanggalMulai:   time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			TanggalSelesai: time.Date(2026, 1, 7, 0, 0, 0, 0, time.UTC),
		}, nil).Once()

		mockRepo.On("CountOverlap", ctx, 10, "2026-01-15", "2026-01-17", 1).Return(1, nil).Once()

		res, err := svc.Update(ctx, 1, &dto.UpdatePengajuanCutiRequest{
			JenisCutiID:    5,
			TanggalMulai:   "2026-01-15",
			TanggalSelesai: "2026-01-17",
			TanggalSurat:   "2026-01-03",
		})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "bertabrakan")
		assert.Nil(t, res)
	})
}

// ==========================================================================
// TEST — Delete
// ==========================================================================
func TestPengajuanCutiService_Delete(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Delete + DecrementTerpakai", func(t *testing.T) {
		mockRepo := new(MockPengajuanCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
		mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
		mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
		mockUserRepo := new(MockUserRepoForPengajuan)

		svc := service.NewPengajuanCutiService(
			mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo,
		)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.PengajuanCuti{
			ID: 1, PegawaiID: 10, JenisCutiID: 5, JumlahHariKerja: 3,
			TanggalMulai: time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
		}, nil).Once()

		mockRepo.On("SoftDelete", ctx, 1, 7).Return(nil).Once()

		mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{
			ID: 5, Kode: "TAHUNAN",
		}, nil).Once()

		mockKuotaRepo.On("DecrementTerpakai", ctx, 10, 5, 2026, 3).Return(nil).Once()

		err := svc.Delete(ctx, 1, 7)

		require.NoError(t, err)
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

		err := svc.Delete(ctx, 999, 7)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		mockRepo.AssertNotCalled(t, "SoftDelete",
			mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("Happy Path - Cuti SAKIT tidak decrement terpakai", func(t *testing.T) {
		mockRepo := new(MockPengajuanCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
		mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
		mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
		mockUserRepo := new(MockUserRepoForPengajuan)

		svc := service.NewPengajuanCutiService(
			mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo,
		)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.PengajuanCuti{
			ID: 1, PegawaiID: 10, JenisCutiID: 5, JumlahHariKerja: 3,
			TanggalMulai: time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
		}, nil).Once()

		mockRepo.On("SoftDelete", ctx, 1, 7).Return(nil).Once()

		mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{
			ID: 5, Kode: "SAKIT",
		}, nil).Once()

		err := svc.Delete(ctx, 1, 7)

		require.NoError(t, err)
		mockKuotaRepo.AssertNotCalled(t, "DecrementTerpakai",
			mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("Negative Path - Error SoftDelete", func(t *testing.T) {
		mockRepo := new(MockPengajuanCutiRepoForService)
		mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
		mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
		mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
		mockUserRepo := new(MockUserRepoForPengajuan)

		svc := service.NewPengajuanCutiService(
			mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo,
		)

		mockRepo.On("FindByID", ctx, 1).Return(&entity.PengajuanCuti{ID: 1}, nil).Once()

		dbErr := errors.New("db down")
		mockRepo.On("SoftDelete", ctx, 1, 7).Return(dbErr).Once()

		err := svc.Delete(ctx, 1, 7)

		assert.ErrorIs(t, err, dbErr)
	})
}

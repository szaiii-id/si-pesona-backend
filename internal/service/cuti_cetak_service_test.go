package service_test

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ==========================================================================
// MOCK — PengajuanCutiRepository (lengkap — 8 method)
// ==========================================================================
type MockPengajuanRepoForCetak struct{ mock.Mock }

func (m *MockPengajuanRepoForCetak) Create(
	ctx context.Context,
	pengajuan *entity.PengajuanCuti,
	liburList []*entity.PengajuanCutiLibur,
) error {
	args := m.Called(ctx, pengajuan, liburList)
	return args.Error(0)
}

func (m *MockPengajuanRepoForCetak) FindByID(
	ctx context.Context,
	id int,
) (*entity.PengajuanCuti, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.PengajuanCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPengajuanRepoForCetak) FindAll(
	ctx context.Context,
	filter repository.PengajuanCutiFilter,
) ([]*entity.PengajuanCuti, int, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.PengajuanCuti), args.Int(1), args.Error(2)
	}
	return nil, args.Int(1), args.Error(2)
}

func (m *MockPengajuanRepoForCetak) Update(
	ctx context.Context,
	pengajuan *entity.PengajuanCuti,
	liburList []*entity.PengajuanCutiLibur,
) error {
	args := m.Called(ctx, pengajuan, liburList)
	return args.Error(0)
}

func (m *MockPengajuanRepoForCetak) SoftDelete(
	ctx context.Context,
	id, deletedBy int,
) error {
	args := m.Called(ctx, id, deletedBy)
	return args.Error(0)
}

func (m *MockPengajuanRepoForCetak) FindLiburByPengajuanID(
	ctx context.Context,
	pengajuanID int,
) ([]*entity.PengajuanCutiLibur, error) {
	args := m.Called(ctx, pengajuanID)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.PengajuanCutiLibur), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPengajuanRepoForCetak) DeleteLiburByPengajuanID(
	ctx context.Context,
	pengajuanID int,
) error {
	args := m.Called(ctx, pengajuanID)
	return args.Error(0)
}

func (m *MockPengajuanRepoForCetak) CountOverlap(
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
type MockPegawaiRepoForCetak struct{ mock.Mock }

func (m *MockPegawaiRepoForCetak) CreateWithRiwayat(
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

func (m *MockPegawaiRepoForCetak) CreateWithRiwayatAndUser(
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

func (m *MockPegawaiRepoForCetak) FindByID(
	ctx context.Context,
	id int,
) (*entity.Pegawai, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.Pegawai), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForCetak) FindByNIP(
	ctx context.Context,
	nip string,
) (*entity.Pegawai, error) {
	args := m.Called(ctx, nip)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.Pegawai), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForCetak) FindAll(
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

func (m *MockPegawaiRepoForCetak) Update(
	ctx context.Context,
	pegawai *entity.Pegawai,
) error {
	args := m.Called(ctx, pegawai)
	return args.Error(0)
}

func (m *MockPegawaiRepoForCetak) SoftDelete(
	ctx context.Context,
	id, deletedBy int,
) error {
	args := m.Called(ctx, id, deletedBy)
	return args.Error(0)
}

func (m *MockPegawaiRepoForCetak) UpdateNIP(
	ctx context.Context,
	id int,
	newNIP string,
) error {
	args := m.Called(ctx, id, newNIP)
	return args.Error(0)
}

func (m *MockPegawaiRepoForCetak) FindAllForExport(
	ctx context.Context,
	search string,
) ([]*entity.PegawaiExportView, error) {
	args := m.Called(ctx, search)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.PegawaiExportView), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForCetak) FindAllNIPs(
	ctx context.Context,
) (map[string]bool, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).(map[string]bool), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockPegawaiRepoForCetak) BulkInsertWithRiwayat(
	ctx context.Context,
	items []*repository.BulkInsertPegawaiItem,
) error {
	args := m.Called(ctx, items)
	return args.Error(0)
}

func (m *MockPegawaiRepoForCetak) FindPejabatByEselon(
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

func (m *MockPegawaiRepoForCetak) FindSatkerHierarchy(
	ctx context.Context,
	satkerID int64,
) (selfID, parentID, rootID int64, err error) {
	args := m.Called(ctx, satkerID)

	if v := args.Get(0); v != nil {
		selfID = toInt64Cetak(v)
	}
	if v := args.Get(1); v != nil {
		parentID = toInt64Cetak(v)
	}
	if v := args.Get(2); v != nil {
		rootID = toInt64Cetak(v)
	}

	return selfID, parentID, rootID, args.Error(3)
}

func (m *MockPegawaiRepoForCetak) FindPegawaiLengkap(
	ctx context.Context,
	pegawaiID int,
) (*entity.PegawaiLengkap, error) {
	args := m.Called(ctx, pegawaiID)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.PegawaiLengkap), args.Error(1)
	}
	return nil, args.Error(1)
}

func toInt64Cetak(v any) int64 {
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
type MockJenisCutiRepoForCetak struct{ mock.Mock }

func (m *MockJenisCutiRepoForCetak) Create(
	ctx context.Context,
	jenisCuti *entity.JenisCuti,
) error {
	args := m.Called(ctx, jenisCuti)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForCetak) FindByID(
	ctx context.Context,
	id int,
) (*entity.JenisCuti, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.JenisCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForCetak) FindByKode(
	ctx context.Context,
	kode string,
) (*entity.JenisCuti, error) {
	args := m.Called(ctx, kode)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.JenisCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForCetak) FindAll(
	ctx context.Context,
) ([]*entity.JenisCuti, error) {
	args := m.Called(ctx)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.JenisCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForCetak) Update(
	ctx context.Context,
	jenisCuti *entity.JenisCuti,
) error {
	args := m.Called(ctx, jenisCuti)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForCetak) Delete(
	ctx context.Context,
	id int,
) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForCetak) FindKuotaByJenisCutiID(
	ctx context.Context,
	jenisCutiID int,
) ([]*entity.JenisCutiKuota, error) {
	args := m.Called(ctx, jenisCutiID)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.JenisCutiKuota), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockJenisCutiRepoForCetak) CreateKuota(
	ctx context.Context,
	kuota *entity.JenisCutiKuota,
) error {
	args := m.Called(ctx, kuota)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForCetak) UpdateKuota(
	ctx context.Context,
	kuota *entity.JenisCutiKuota,
) error {
	args := m.Called(ctx, kuota)
	return args.Error(0)
}

func (m *MockJenisCutiRepoForCetak) DeleteKuotaByJenisCutiID(
	ctx context.Context,
	jenisCutiID int,
) error {
	args := m.Called(ctx, jenisCutiID)
	return args.Error(0)
}

// ==========================================================================
// MOCK — KuotaCutiRepository (lengkap — 8 method)
// ==========================================================================
type MockKuotaCutiRepoForCetak struct{ mock.Mock }

func (m *MockKuotaCutiRepoForCetak) FindByID(
	ctx context.Context,
	id int,
) (*entity.KuotaCuti, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.KuotaCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockKuotaCutiRepoForCetak) FindByPegawaiJenisTahun(
	ctx context.Context,
	pegawaiID, jenisCutiID, tahun int,
) (*entity.KuotaCuti, error) {
	args := m.Called(ctx, pegawaiID, jenisCutiID, tahun)
	if args.Get(0) != nil {
		return args.Get(0).(*entity.KuotaCuti), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockKuotaCutiRepoForCetak) FindAll(
	ctx context.Context,
	filter repository.KuotaCutiFilter,
) ([]*entity.KuotaCuti, int, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) != nil {
		return args.Get(0).([]*entity.KuotaCuti), args.Int(1), args.Error(2)
	}
	return nil, args.Int(1), args.Error(2)
}

func (m *MockKuotaCutiRepoForCetak) Update(
	ctx context.Context,
	kuota *entity.KuotaCuti,
) error {
	args := m.Called(ctx, kuota)
	return args.Error(0)
}

func (m *MockKuotaCutiRepoForCetak) CreateBatch(
	ctx context.Context,
	list []*entity.KuotaCuti,
) error {
	args := m.Called(ctx, list)
	return args.Error(0)
}

func (m *MockKuotaCutiRepoForCetak) IncrementTerpakai(
	ctx context.Context,
	pegawaiID, jenisCutiID, tahun, jumlah int,
) error {
	args := m.Called(ctx, pegawaiID, jenisCutiID, tahun, jumlah)
	return args.Error(0)
}

func (m *MockKuotaCutiRepoForCetak) DecrementTerpakai(
	ctx context.Context,
	pegawaiID, jenisCutiID, tahun, jumlah int,
) error {
	args := m.Called(ctx, pegawaiID, jenisCutiID, tahun, jumlah)
	return args.Error(0)
}

func (m *MockKuotaCutiRepoForCetak) FindByPegawaiTahun(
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
func (m *MockJenisCutiRepoForCetak) CreateWithKuota(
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
func (m *MockJenisCutiRepoForCetak) UpdateWithKuota(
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
// HELPER — Setup semua mock untuk fetchData & fetchPejabat
// ==========================================================================
//
// setupMockFetchData — setup mock untuk semua method yang dipanggil
// oleh `fetchData` dan `fetchPejabat`.
//
// Pakai `.Maybe()` supaya test tidak gagal kalau method tidak dipanggil.
//
// Parameter:
//   - satkerID  : ID satker (0 = kosong / data tidak lengkap)
//   - pegawaiID : ID pegawai (untuk exclude di FindPejabatByEselon)
func setupMockFetchData(
	mockPegawaiRepo *MockPegawaiRepoForCetak,
	mockKuotaRepo *MockKuotaCutiRepoForCetak,
	ctx context.Context,
	satkerID int64,
	pegawaiID int,
	jenisCutiID int,
	tahun int,
) {
	// ── fetchData ──
	// FindPegawaiLengkap — return lengkap
	mockPegawaiRepo.On("FindPegawaiLengkap", ctx, pegawaiID).
		Return(&entity.PegawaiLengkap{
			ID:                pegawaiID,
			Nama:              "Budi",
			NIP:               "123",
			JabatanNama:       "Staf",
			GolonganKodeRuang: "III/a",
			SatuanKerjaID:     int(satkerID),
			SatuanKerjaNama:   "Dinas",
			StatusPegawai:     "Aktif",
		}, nil).Maybe()

	// FindByPegawaiJenisTahun (kuota) — return nil, error (tidak ada)
	mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, pegawaiID, jenisCutiID, tahun).
		Return(nil, errors.New("not found")).Maybe()

	// ── fetchPejabat ──
	// FindSatkerHierarchy
	mockPegawaiRepo.On("FindSatkerHierarchy", ctx, satkerID).
		Return(satkerID, int64(0), int64(0), nil).Maybe()

	// FindPejabatByEselon — return nil (tidak ada pejabat)
	mockPegawaiRepo.On("FindPejabatByEselon", ctx, satkerID, 3, pegawaiID).
		Return(nil, errors.New("not found")).Maybe()
}

// ==========================================================================
// MOCK — InstansiProvider & Converter
// ==========================================================================
type MockInstansiProviderForCetak struct {
	Data    *entity.PengaturanInstansi
	Logo    []byte
	LogoErr error
}

func (m *MockInstansiProviderForCetak) GetEntity(ctx context.Context) (*entity.PengaturanInstansi, error) {
	if m.Data == nil {
		return &entity.PengaturanInstansi{ID: 1, Pemprov: "PEMERINTAH PROVINSI", Dinas: "DINAS", Kota: "Banjarbaru", KodeKlasifikasiSurat: "800", KodeInstansiSurat: "Dispar"}, nil
	}
	return m.Data, nil
}

func (m *MockInstansiProviderForCetak) ReadLogo(ctx context.Context) ([]byte, error) {
	if m.LogoErr != nil || len(m.Logo) == 0 {
		return nil, errors.New("tidak ada logo")
	}
	return m.Logo, nil
}

type fakeConverterForCetak struct{ called bool }

func (f *fakeConverterForCetak) ConvertDOCXToPDF(ctx context.Context, filename string, docx []byte) ([]byte, error) {
	f.called = true
	return []byte("%PDF-1.4 fake"), nil
}

func setupCetakHappyMocks(ctx context.Context) (
	*MockPengajuanRepoForCetak,
	*MockPegawaiRepoForCetak,
	*MockJenisCutiRepoForCetak,
	*MockKuotaCutiRepoForCetak,
) {
	mockPengajuan := new(MockPengajuanRepoForCetak)
	mockPegawai := new(MockPegawaiRepoForCetak)
	mockJenis := new(MockJenisCutiRepoForCetak)
	mockKuota := new(MockKuotaCutiRepoForCetak)

	tahun := 2027
	jenis := &entity.JenisCuti{ID: 5, Kode: "TAHUNAN", Nama: "Cuti Tahunan", IsActive: true}
	mockPengajuan.On("FindByID", ctx, 1).Return(&entity.PengajuanCuti{
		ID: 1, PegawaiID: 10, JenisCutiID: 5,
		Alasan: "Keperluan keluarga", TanggalMulai: time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC),
		TanggalSelesai:  time.Date(2027, 2, 3, 0, 0, 0, 0, time.UTC),
		JumlahHariKerja: 3, AlamatSelamaCuti: "Banjarbaru", TeleponSelamaCuti: "08123",
		KodeKlasifikasiSurat: "800", NomorSuratKeluar: "001", NamaInstansi: "DISPAR", TahunSurat: 2026,
		TanggalSurat: time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC),
		SisaN:        9, SisaN1: 12, SisaN2: 0, CarryN1: 6, CarryN2: 0, SisaNRumus: "12 + 6 + 0 - 3 = 9",
	}, nil)
	mockPegawai.On("FindByID", ctx, 10).Return(&entity.Pegawai{
		ID: 10, NIP: "198506082024211010", Nama: "Muchlis Ridhani, S.Kom", NamaPanggilan: "Muchlis",
	}, nil)
	mockJenis.On("FindByID", ctx, 5).Return(jenis, nil)
	mockKuota.On("FindByPegawaiJenisTahun", ctx, 10, 5, tahun).
		Return(&entity.KuotaCuti{ID: 1, PegawaiID: 10, JenisCutiID: 5, Tahun: tahun, KuotaAwal: 12}, nil).Maybe()
	mockJenis.On("FindAll", ctx).Return([]*entity.JenisCuti{
		jenis,
		{ID: 6, Kode: "BESAR", Nama: "Cuti Besar", IsActive: true},
		{ID: 7, Kode: "SAKIT", Nama: "Cuti Sakit", IsActive: true},
	}, nil).Maybe()
	mockPegawai.On("FindPegawaiLengkap", ctx, 10).Return(&entity.PegawaiLengkap{
		ID: 10, NIP: "198506082024211010", Nama: "Muchlis Ridhani, S.Kom",
		JabatanNama: "Ahli Pertama - Pranata Komputer", GolonganKodeRuang: "III/a",
		GolonganKategori: "PNS", SatuanKerjaID: 0, SatuanKerjaNama: "Sub Bagian Perencanaan, Keuangan, dan Aset",
		TMTJabatan: "2024-03-01",
	}, nil)
	mockPegawai.On("FindSatkerHierarchy", ctx, int64(0)).
		Return(int64(0), int64(0), int64(0), nil).Maybe()

	return mockPengajuan, mockPegawai, mockJenis, mockKuota
}

func TestCutiCetakService_CetakSurat(t *testing.T) {
	ctx := context.Background()

	t.Run("Negative Path - Pengajuan tidak ditemukan", func(t *testing.T) {
		mockPengajuan := new(MockPengajuanRepoForCetak)
		mockPengajuan.On("FindByID", ctx, 999).Return(nil, os.ErrNotExist).Once()
		svc := service.NewCutiCetakService(mockPengajuan, new(MockPegawaiRepoForCetak), new(MockJenisCutiRepoForCetak), new(MockKuotaCutiRepoForCetak), &MockInstansiProviderForCetak{})
		buf, filename, err := svc.CetakSurat(ctx, 999)
		require.Error(t, err)
		assert.Nil(t, buf)
		assert.Empty(t, filename)
		assert.Contains(t, err.Error(), "pengajuan tidak ditemukan")
	})

	t.Run("Negative Path - Pegawai tidak ditemukan", func(t *testing.T) {
		mockPengajuan := new(MockPengajuanRepoForCetak)
		mockPegawai := new(MockPegawaiRepoForCetak)
		mockPengajuan.On("FindByID", ctx, 1).Return(&entity.PengajuanCuti{ID: 1, PegawaiID: 10, JenisCutiID: 5}, nil).Once()
		mockPegawai.On("FindByID", ctx, 10).Return(nil, os.ErrNotExist).Once()
		svc := service.NewCutiCetakService(mockPengajuan, mockPegawai, new(MockJenisCutiRepoForCetak), new(MockKuotaCutiRepoForCetak), &MockInstansiProviderForCetak{})
		_, _, err := svc.CetakSurat(ctx, 1)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "pegawai tidak ditemukan")
	})

	t.Run("Happy Path - surat DOCX digenerate dari kode", func(t *testing.T) {
		mockPengajuan, mockPegawai, mockJenis, mockKuota := setupCetakHappyMocks(ctx)
		svc := service.NewCutiCetakService(mockPengajuan, mockPegawai, mockJenis, mockKuota, &MockInstansiProviderForCetak{})

		buf, filename, err := svc.CetakSurat(ctx, 1)
		require.NoError(t, err)
		require.NotNil(t, buf)
		assert.Equal(t, "surat_izin_cuti_muchlis.docx", filename)
		assert.True(t, bytes.HasPrefix(buf.Bytes(), []byte("PK")))
		zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
		require.NoError(t, err)
		var foundDoc bool
		for _, f := range zr.File {
			if f.Name == "word/document.xml" {
				foundDoc = true
				rc, err := f.Open()
				require.NoError(t, err)
				data, _ := io.ReadAll(rc)
				rc.Close()
				text := string(data)
				assert.Contains(t, text, "SURAT IZIN CUTI TAHUNAN")
				assert.Contains(t, text, "Muchlis Ridhani, S.Kom")
				assert.NotContains(t, text, "{{")
			}
		}
		assert.True(t, foundDoc)
	})

	t.Run("Happy Path - PDF memakai converter", func(t *testing.T) {
		mockPengajuan, mockPegawai, mockJenis, mockKuota := setupCetakHappyMocks(ctx)
		conv := &fakeConverterForCetak{}
		svc := service.NewCutiCetakService(mockPengajuan, mockPegawai, mockJenis, mockKuota, &MockInstansiProviderForCetak{}, service.WithConverter(conv))
		buf, filename, err := svc.CetakSuratPDF(ctx, 1)
		require.NoError(t, err)
		assert.True(t, conv.called)
		assert.Equal(t, "surat_izin_cuti_muchlis.pdf", filename)
		assert.Equal(t, "%PDF-1.4 fake", buf.String())
	})
}

func TestCutiCetakService_CetakFormulir(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - formulir DOCX digenerate dari kode", func(t *testing.T) {
		mockPengajuan, mockPegawai, mockJenis, mockKuota := setupCetakHappyMocks(ctx)
		svc := service.NewCutiCetakService(mockPengajuan, mockPegawai, mockJenis, mockKuota, &MockInstansiProviderForCetak{})
		buf, filename, err := svc.CetakFormulir(ctx, 1)
		require.NoError(t, err)
		assert.Equal(t, "formulir_permintaan_cuti_muchlis.docx", filename)
		zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
		require.NoError(t, err)
		text := ""
		for _, f := range zr.File {
			if f.Name == "word/document.xml" {
				rc, _ := f.Open()
				data, _ := io.ReadAll(rc)
				rc.Close()
				text = string(data)
			}
		}
		assert.Contains(t, text, "FORMULIR PERMINTAAN DAN PEMBERIAN CUTI")
		assert.Contains(t, text, "Muchlis Ridhani, S.Kom")
		assert.NotContains(t, text, "{{")
	})

	t.Run("Negative Path - pengajuan tidak ada", func(t *testing.T) {
		mockPengajuan := new(MockPengajuanRepoForCetak)
		mockPengajuan.On("FindByID", ctx, 999).Return(nil, os.ErrNotExist).Once()
		svc := service.NewCutiCetakService(mockPengajuan, new(MockPegawaiRepoForCetak), new(MockJenisCutiRepoForCetak), new(MockKuotaCutiRepoForCetak), &MockInstansiProviderForCetak{})
		_, _, err := svc.CetakFormulir(ctx, 999)
		require.Error(t, err)
	})
}

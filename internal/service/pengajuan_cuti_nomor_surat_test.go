package service_test

import (
	"context"
	"testing"
	"time"

	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/service"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func ptrStringCutiNomor(v string) *string { return &v }
func ptrIntCutiNomor(v int) *int          { return &v }

func TestPengajuanCutiService_NomorSuratTerpisahDefaultInstansi(t *testing.T) {
	ctx := context.Background()
	const createdBy = 7

	mockRepo := new(MockPengajuanCutiRepoForService)
	mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
	mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
	mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
	mockUserRepo := new(MockUserRepoForPengajuan)

	instansi := &entity.PengaturanInstansi{
		ID:                   1,
		KodeKlasifikasiSurat: "800.1.11.4",
		KodeInstansiSurat:    "Dispar",
	}
	svc := service.NewPengajuanCutiService(
		mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo,
		service.WithInstansiProvider(&MockInstansiProviderForCetak{Data: instansi}),
	)

	req := &dto.CreatePengajuanCutiRequest{
		PegawaiID:         10,
		JenisCutiID:       5,
		Alasan:            "Keperluan keluarga",
		TanggalMulai:      "2026-01-05",
		TanggalSelesai:    "2026-01-07",
		AlamatSelamaCuti:  "Jl. Contoh",
		TeleponSelamaCuti: "081234567890",
		NomorSuratKeluar:  " 1893 ",
		TanggalSurat:      "2026-01-03",
	}

	mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{
		ID: 10, Nama: "Budi", NIP: "199001012020011001",
	}, nil).Once()
	mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{
		ID: 5, Kode: "TAHUNAN", Nama: "Cuti Tahunan",
	}, nil).Maybe()
	mockRepo.On("CountOverlap", ctx, 10, "2026-01-05", "2026-01-07", 0).Return(0, nil).Once()
	mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2026).Return(&entity.KuotaCuti{
		ID: 100, PegawaiID: 10, JenisCutiID: 5, Tahun: 2026,
		KuotaAwal: 12, Terpakai: 0,
	}, nil).Once()
	mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2025).Return(nil, pgx.ErrNoRows).Maybe()
	mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2024).Return(nil, pgx.ErrNoRows).Maybe()
	mockJenisRepo.On("FindKuotaByJenisCutiID", ctx, 5).Return([]*entity.JenisCutiKuota{}, nil).Maybe()

	mockRepo.On("Create", ctx, mock.MatchedBy(func(p *entity.PengajuanCuti) bool {
		return p.KodeKlasifikasiSurat == "800.1.11.4" &&
			p.NomorSuratKeluar == "1893" &&
			p.NamaInstansi == "DISPAR" &&
			p.TahunSurat == 2026
	}), mock.Anything).Return(nil).Once()
	mockKuotaRepo.On("IncrementTerpakai", ctx, 10, 5, 2026, 3).Return(nil).Once()

	stored := &entity.PengajuanCuti{
		ID: 1, PegawaiID: 10, JenisCutiID: 5,
		Alasan:               "Keperluan keluarga",
		TanggalMulai:         time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
		TanggalSelesai:       time.Date(2026, 1, 7, 0, 0, 0, 0, time.UTC),
		TanggalSurat:         time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC),
		KodeKlasifikasiSurat: "800.1.11.4",
		NomorSuratKeluar:     "1893",
		NamaInstansi:         "DISPAR",
		TahunSurat:           2026,
		JumlahHariKerja:      3,
		Status:               "aktif",
	}
	mockRepo.On("FindByID", ctx, 1).Return(stored, nil).Once()
	mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10, Nama: "Budi"}, nil)
	mockPegawaiRepo.On("FindPegawaiLengkap", ctx, 10).Return(&entity.PegawaiLengkap{ID: 10}, nil)
	mockRepo.On("FindLiburByPengajuanID", ctx, 1).Return([]*entity.PengajuanCutiLibur{}, nil)

	res, err := svc.Create(ctx, req, createdBy)
	require.NoError(t, err)
	require.NotNil(t, res)
	assert.Equal(t, "800.1.11.4", res.KodeKlasifikasiSurat)
	assert.Equal(t, "1893", res.NomorSuratKeluar)
	assert.Equal(t, "DISPAR", res.NamaInstansi)
	assert.Equal(t, 2026, res.TahunSurat)
	assert.Equal(t, "800.1.11.4/1893/DISPAR/2026", res.NomorSuratLengkap)
}

func TestPengajuanCutiService_UpdateNomorSuratMempertahankanSnapshotInstansi(t *testing.T) {
	ctx := context.Background()

	mockRepo := new(MockPengajuanCutiRepoForService)
	mockPegawaiRepo := new(MockPegawaiRepoForPengajuan)
	mockJenisRepo := new(MockJenisCutiRepoForPengajuan)
	mockKuotaRepo := new(MockKuotaCutiRepoForPengajuan)
	mockUserRepo := new(MockUserRepoForPengajuan)

	// Pengaturan instansi saat ini berbeda dari snapshot surat lama.
	instansi := &entity.PengaturanInstansi{
		ID:                   1,
		KodeKlasifikasiSurat: "800.1.02",
		KodeInstansiSurat:    "Dispendik",
	}
	svc := service.NewPengajuanCutiService(
		mockRepo, mockPegawaiRepo, mockJenisRepo, mockKuotaRepo, mockUserRepo,
		service.WithInstansiProvider(&MockInstansiProviderForCetak{Data: instansi}),
	)

	existing := &entity.PengajuanCuti{
		ID: 1, PegawaiID: 10, JenisCutiID: 5, JumlahHariKerja: 3,
		Alasan:               "Lama",
		TanggalMulai:         time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
		TanggalSelesai:       time.Date(2026, 1, 7, 0, 0, 0, 0, time.UTC),
		TanggalSurat:         time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC),
		KodeKlasifikasiSurat: "800.1.11.4",
		NomorSuratKeluar:     "001",
		NamaInstansi:         "DISPAR",
		TahunSurat:           2026,
		Status:               "aktif",
	}

	mockRepo.On("FindByID", ctx, 1).Return(existing, nil).Twice()
	mockRepo.On("CountOverlap", ctx, 10, "2026-01-05", "2026-01-07", 1).Return(0, nil).Once()
	mockJenisRepo.On("FindByID", ctx, 5).Return(&entity.JenisCuti{ID: 5, Kode: "TAHUNAN"}, nil).Maybe()
	mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2026).Return(&entity.KuotaCuti{
		KuotaAwal: 12, Terpakai: 3,
	}, nil).Maybe()
	mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2025).Return(nil, pgx.ErrNoRows).Maybe()
	mockKuotaRepo.On("FindByPegawaiJenisTahun", ctx, 10, 5, 2024).Return(nil, pgx.ErrNoRows).Maybe()

	mockRepo.On("Update", ctx, mock.MatchedBy(func(p *entity.PengajuanCuti) bool {
		return p.KodeKlasifikasiSurat == "800.9.9" &&
			p.NomorSuratKeluar == "1893" &&
			p.NamaInstansi == "DISPAR" &&
			p.TahunSurat == 2027
	}), mock.Anything).Return(nil).Once()

	mockPegawaiRepo.On("FindByID", ctx, 10).Return(&entity.Pegawai{ID: 10, Nama: "Budi"}, nil)
	mockPegawaiRepo.On("FindPegawaiLengkap", ctx, 10).Return(&entity.PegawaiLengkap{ID: 10}, nil)
	mockRepo.On("FindLiburByPengajuanID", ctx, 1).Return([]*entity.PengajuanCutiLibur{}, nil)

	res, err := svc.Update(ctx, 1, &dto.UpdatePengajuanCutiRequest{
		JenisCutiID:          5,
		Alasan:               "Updated",
		TanggalMulai:         "2026-01-05",
		TanggalSelesai:       "2026-01-07",
		AlamatSelamaCuti:     "Jl. Contoh",
		TeleponSelamaCuti:    "081234567890",
		KodeKlasifikasiSurat: ptrStringCutiNomor(" 800.9.9 "),
		NomorSuratKeluar:     " 1893 ",
		TahunSurat:           ptrIntCutiNomor(2027),
		TanggalSurat:         "2026-01-03",
	})
	require.NoError(t, err)
	require.NotNil(t, res)
	assert.Equal(t, "800.9.9", res.KodeKlasifikasiSurat)
	assert.Equal(t, "1893", res.NomorSuratKeluar)
	assert.Equal(t, "DISPAR", res.NamaInstansi)
	assert.Equal(t, 2027, res.TahunSurat)
	assert.Equal(t, "800.9.9/1893/DISPAR/2027", res.NomorSuratLengkap)
}

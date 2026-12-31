package service

import (
	"context"
	"testing"
	"time"

	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"

	"github.com/stretchr/testify/require"
)

type fakeCutiKalenderRepo struct {
	rows        []*entity.CutiKalenderRow
	summary     *entity.CutiKalenderSummary
	lastEvent   *repository.CutiKalenderFilter
	lastSummary *repository.CutiKalenderFilter
}

func (f *fakeCutiKalenderRepo) FindEvents(_ context.Context, filter repository.CutiKalenderFilter) ([]*entity.CutiKalenderRow, error) {
	cp := filter
	f.lastEvent = &cp
	return f.rows, nil
}

func (f *fakeCutiKalenderRepo) Summarize(_ context.Context, filter repository.CutiKalenderFilter) (*entity.CutiKalenderSummary, error) {
	cp := filter
	f.lastSummary = &cp
	return f.summary, nil
}

func cutiKalenderFixtureRows() []*entity.CutiKalenderRow {
	mulai := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	selesai := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	return []*entity.CutiKalenderRow{
		{
			ID: 11, PegawaiID: 2, Nama: "Budi Santoso", NIP: "199001012020011002",
			Jabatan: "Kepala Sekolah", SatuanKerja: "SMA Negeri 1",
			JenisCutiID: 1, JenisCutiKode: "TAHUNAN", JenisCutiNama: "Cuti Tahunan",
			TanggalMulai: mulai, TanggalSelesai: selesai, DurasiNilai: 3,
			SatuanDurasi: "hari_kerja", Status: "aktif",
		},
		{
			ID: 12, PegawaiID: 1, Nama: "Siti Aminah", NIP: "199001012020011001",
			Jabatan: "Guru", SatuanKerja: "SMA Negeri 1",
			JenisCutiID: 2, JenisCutiKode: "SAKIT", JenisCutiNama: "Cuti Sakit",
			TanggalMulai: mulai, TanggalSelesai: selesai, DurasiNilai: 3,
			SatuanDurasi: "hari_kalender", Status: "aktif",
		},
	}
}

func TestCutiKalenderService_AdminFullAndFilters(t *testing.T) {
	repo := &fakeCutiKalenderRepo{
		rows: cutiKalenderFixtureRows(),
		summary: &entity.CutiKalenderSummary{
			TotalPegawai: 2, TotalPengajuan: 2,
			PerJenis: []*entity.CutiKalenderSummaryJenis{
				{JenisCutiID: 1, Kode: "TAHUNAN", Nama: "Cuti Tahunan", Jumlah: 1},
			},
		},
	}
	svc := NewCutiKalenderService(repo)
	res, err := svc.GetKalender(context.Background(), &dto.CutiKalenderRequest{
		Mulai: "2026-12-01", Selesai: "2026-12-31", Bulan: "2026-12",
		SatuanKerjaID: 1, JenisCutiID: 2, Q: "budi",
	}, "admin", 99)
	require.NoError(t, err)
	require.Equal(t, 2, repo.lastEvent.JenisCutiID)
	require.True(t, repo.lastEvent.SearchNIP)
	require.True(t, repo.lastEvent.IncludePerJenis)
	require.Equal(t, time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), repo.lastSummary.RingkasanMulai)
	require.Equal(t, time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), repo.lastSummary.RingkasanSelesai)

	require.Len(t, res.Events, 2)
	first := res.Events[0]
	require.NotNil(t, first.ID)
	require.NotNil(t, first.PegawaiID)
	require.Equal(t, "Budi Santoso", first.Nama)
	require.Equal(t, "199001012020011002", first.NIP)
	require.Equal(t, "TAHUNAN", first.JenisCutiKode)
	require.Equal(t, "Cuti Tahunan", first.JenisCutiNama)
	require.Equal(t, 3, first.DurasiNilai)
	require.NotNil(t, res.Summary.PerJenis)
	require.Len(t, *res.Summary.PerJenis, 1)
}

func TestCutiKalenderService_PegawaiMaskingAndAntiLeak(t *testing.T) {
	repo := &fakeCutiKalenderRepo{
		rows: cutiKalenderFixtureRows(),
		summary: &entity.CutiKalenderSummary{
			TotalPegawai: 2, TotalPengajuan: 3,
			PerJenis: []*entity.CutiKalenderSummaryJenis{
				{JenisCutiID: 1, Kode: "TAHUNAN", Nama: "Cuti Tahunan", Jumlah: 2},
			},
		},
	}
	svc := NewCutiKalenderService(repo)
	res, err := svc.GetKalender(context.Background(), &dto.CutiKalenderRequest{
		Mulai: "2026-12-01", Selesai: "2026-12-31", Bulan: "2026-12",
		JenisCutiID: 2, Q: "199001012020011002",
	}, "pegawai", 1)
	require.NoError(t, err)
	// Filter jenis diabaikan diam-diam; q hanya nama, tidak NIP.
	require.Equal(t, 0, repo.lastEvent.JenisCutiID)
	require.False(t, repo.lastEvent.SearchNIP)
	require.False(t, repo.lastEvent.IncludePerJenis)
	require.Nil(t, res.Summary.PerJenis)
	require.Equal(t, 2, res.Summary.TotalPegawai)
	require.Equal(t, 3, res.Summary.TotalPengajuan)
	require.Len(t, res.Events, 2)

	rekan := res.Events[0]
	require.False(t, rekan.IsMilikSendiri)
	require.Nil(t, rekan.ID)
	require.Nil(t, rekan.PegawaiID)
	require.Nil(t, rekan.JenisCutiID)
	require.Empty(t, rekan.NIP)
	require.Empty(t, rekan.Jabatan)
	require.Empty(t, rekan.DurasiNilai)
	require.Empty(t, rekan.SatuanDurasi)
	require.Empty(t, rekan.Status)
	require.Equal(t, "Budi Santoso", rekan.Nama)
	require.Equal(t, "SMA Negeri 1", rekan.SatuanKerja)
	require.Equal(t, "CUTI", rekan.JenisCutiKode)
	require.Equal(t, "Cuti", rekan.JenisCutiNama)
	require.Equal(t, "rekan-1", rekan.EventKey)
	require.NotEqual(t, "11", rekan.EventKey)

	milik := res.Events[1]
	require.True(t, milik.IsMilikSendiri)
	require.NotNil(t, milik.ID)
	require.Equal(t, 12, *milik.ID)
	require.Equal(t, "199001012020011001", milik.NIP)
	require.Equal(t, "Guru", milik.Jabatan)
	require.Equal(t, "SAKIT", milik.JenisCutiKode)
	require.Equal(t, "Cuti Sakit", milik.JenisCutiNama)
	require.Equal(t, "pengajuan-12", milik.EventKey)
}

func TestCutiKalenderService_Validation(t *testing.T) {
	svc := NewCutiKalenderService(&fakeCutiKalenderRepo{summary: &entity.CutiKalenderSummary{}})
	cases := []dto.CutiKalenderRequest{
		{Mulai: "", Selesai: "2026-12-31"},
		{Mulai: "2026-12-01", Selesai: "bukan-tanggal"},
		{Mulai: "2026-12-31", Selesai: "2026-12-01"},
		{Mulai: "2026-01-01", Selesai: "2026-04-04"}, // 94 hari
		{Mulai: "2026-12-01", Selesai: "2026-12-31", Bulan: "2026-13"},
		{Mulai: "2026-12-01", Selesai: "2026-12-31", RingkasanMulai: "2026-12-01", RingkasanSelesai: "2026-11-01"},
	}
	for _, req := range cases {
		_, err := svc.GetKalender(context.Background(), &req, "admin", 1)
		require.Error(t, err)
	}
	// Tepat 93 hari masih valid.
	_, err := svc.GetKalender(context.Background(), &dto.CutiKalenderRequest{
		Mulai: "2026-01-01", Selesai: "2026-04-03",
	}, "admin", 1)
	require.NoError(t, err)
}

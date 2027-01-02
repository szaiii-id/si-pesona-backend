package service

import (
	"context"
	"fmt"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/repository"
	excelutil "si-pesona-backend/internal/service/excel"
	"si-pesona-backend/internal/utils/tanggalwita"

	"github.com/xuri/excelize/v2"
)

type LaporanKeuanganService interface {
	ExportRekapRincianBiaya(ctx context.Context, tahun int, includeBatal, includePending bool, actor SppdActor) (*excelize.File, string, error)
	ExportBukuPengeluaranSPD(ctx context.Context, tahun int, includeBatal bool, actor SppdActor) (*excelize.File, string, error)
}

type laporanKeuanganService struct {
	repo repository.LaporanKeuanganRepository
}

func NewLaporanKeuanganService(repo repository.LaporanKeuanganRepository) LaporanKeuanganService {
	return &laporanKeuanganService{repo: repo}
}

func (s *laporanKeuanganService) ExportRekapRincianBiaya(
	ctx context.Context,
	tahun int,
	includeBatal, includePending bool,
	actor SppdActor,
) (*excelize.File, string, error) {
	if !actor.CanRead() {
		return nil, "", apperror.ErrForbidden
	}
	if tahun == 0 {
		tahun = tanggalwita.Today().Year()
	}
	if tahun < 1900 || tahun > 2200 {
		return nil, "", apperror.NewBadRequest("tahun harus antara 1900 dan 2200")
	}
	rows, err := s.repo.FindRekapRincianBiaya(ctx, tahun, includeBatal, includePending)
	if err != nil {
		return nil, "", err
	}
	f, err := excelutil.BuildRekapRincianBiayaExportFile(rows)
	if err != nil {
		return nil, "", err
	}
	filename := fmt.Sprintf("Rekap_Rincian_Biaya_%d.xlsx", tahun)
	return f, filename, nil
}

func (s *laporanKeuanganService) ExportBukuPengeluaranSPD(
	ctx context.Context,
	tahun int,
	includeBatal bool,
	actor SppdActor,
) (*excelize.File, string, error) {
	if !actor.CanRead() {
		return nil, "", apperror.ErrForbidden
	}
	if tahun == 0 {
		tahun = tanggalwita.Today().Year()
	}
	if tahun < 1900 || tahun > 2200 {
		return nil, "", apperror.NewBadRequest("tahun harus antara 1900 dan 2200")
	}
	rows, err := s.repo.FindBukuPengeluaranSPD(ctx, tahun, includeBatal)
	if err != nil {
		return nil, "", err
	}
	f, err := excelutil.BuildBukuPengeluaranSPDExportFile(rows)
	if err != nil {
		return nil, "", err
	}
	filename := fmt.Sprintf("Buku_Pengeluaran_SPD_%d.xlsx", tahun)
	return f, filename, nil
}

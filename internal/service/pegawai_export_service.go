package service

import (
	"context"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/repository"
	excelutil "si-pesona-backend/internal/service/excel"

	"github.com/xuri/excelize/v2"
)

// ==========================================
// INTERFACE
// ==========================================
type PegawaiExportService interface {
	Export(ctx context.Context, search string) (*excelize.File, string, error)
	DownloadTemplate(ctx context.Context) (*excelize.File, string, error)
}

// ==========================================
// IMPLEMENTASI
// ==========================================
type pegawaiExportService struct {
	pegawaiRepo       repository.PegawaiRepository
	statusPegawaiRepo repository.StatusPegawaiRepository
	golonganRepo      repository.GolonganRepository
	jabatanRepo       repository.JabatanRepository
	satkerRepo        repository.SatkerRepository
}

func NewPegawaiExportService(
	pegawaiRepo repository.PegawaiRepository,
	statusPegawaiRepo repository.StatusPegawaiRepository,
	golonganRepo repository.GolonganRepository,
	jabatanRepo repository.JabatanRepository,
	satkerRepo repository.SatkerRepository,
) PegawaiExportService {
	return &pegawaiExportService{
		pegawaiRepo:       pegawaiRepo,
		statusPegawaiRepo: statusPegawaiRepo,
		golonganRepo:      golonganRepo,
		jabatanRepo:       jabatanRepo,
		satkerRepo:        satkerRepo,
	}
}

// ==========================================
// EXPORT
// ==========================================
func (s *pegawaiExportService) Export(
	ctx context.Context,
	search string,
) (*excelize.File, string, error) {
	pegawaiList, err := s.pegawaiRepo.FindAllForExport(ctx, search)
	if err != nil {
		return nil, "", mapPegawaiError(err)
	}

	rows := make([]dto.PegawaiExportRow, 0, len(pegawaiList))
	for _, p := range pegawaiList {
		rows = append(rows, dto.PegawaiExportRow{
			NIP:             p.NIP,
			Nama:            p.Nama,
			GelarDepan:      p.GelarDepan,
			GelarBelakang:   p.GelarBelakang,
			NamaPanggilan:   p.NamaPanggilan,
			StatusPegawai:   p.StatusPegawai,
			PendidikanAkhir: p.PendidikanAkhir,
			Golongan:        p.GolonganKode,
			TMTGolongan:     p.TMTGolongan,
			NomorSKGolongan: p.NomorSKGolongan,
			Jabatan:         p.JabatanNama,
			SatuanKerja:     p.SatuanKerjaNama,
			TMTJabatan:      p.TMTJabatan,
			NomorSKJabatan:  p.NomorSKJabatan,
		})
	}

	ref, err := s.buildReferensi(ctx)
	if err != nil {
		return nil, "", err
	}

	f, err := excelutil.BuildExportFile(rows, ref)
	if err != nil {
		return nil, "", apperror.ErrInternalServer
	}

	return f, excelutil.ContohNamaFileExport + ".xlsx", nil
}

// ==========================================
// DOWNLOAD TEMPLATE
// ==========================================
func (s *pegawaiExportService) DownloadTemplate(ctx context.Context) (*excelize.File, string, error) {
	ref, err := s.buildReferensi(ctx)
	if err != nil {
		return nil, "", err
	}

	f, err := excelutil.BuildTemplateFile(ref)
	if err != nil {
		return nil, "", apperror.ErrInternalServer
	}

	return f, excelutil.ContohNamaFileTemplate + ".xlsx", nil
}

// ==========================================
// HELPER — build referensi dari master data
// ==========================================
func (s *pegawaiExportService) buildReferensi(ctx context.Context) (dto.ReferensiData, error) {
	// Status pegawai
	statusList, err := s.statusPegawaiRepo.FindAll(ctx)
	if err != nil {
		return dto.ReferensiData{}, mapPegawaiError(err)
	}
	statusNames := make([]string, 0, len(statusList))
	for _, st := range statusList {
		statusNames = append(statusNames, st.NamaStatus)
	}

	// Golongan
	golonganList, err := s.golonganRepo.FindAll(ctx)
	if err != nil {
		return dto.ReferensiData{}, mapPegawaiError(err)
	}
	golonganKodes := make([]string, 0, len(golonganList))
	golonganKategori := make([]string, 0, len(golonganList))
	for _, g := range golonganList {
		golonganKodes = append(golonganKodes, g.KodeRuang)
		golonganKategori = append(golonganKategori, g.Kategori)
	}

	// Jabatan
	jabatanList, err := s.jabatanRepo.FindAll(ctx)
	if err != nil {
		return dto.ReferensiData{}, mapPegawaiError(err)
	}
	jabatanNames := make([]string, 0, len(jabatanList))
	for _, j := range jabatanList {
		jabatanNames = append(jabatanNames, j.NamaJabatan)
	}

	// Satuan kerja
	satkerList, err := s.satkerRepo.FindAll(ctx)
	if err != nil {
		return dto.ReferensiData{}, mapPegawaiError(err)
	}
	satkerNames := make([]string, 0, len(satkerList))
	for _, sk := range satkerList {
		satkerNames = append(satkerNames, sk.NamaSatuanKerja)
	}

	return dto.ReferensiData{
		StatusPegawai:    statusNames,
		Golongan:         golonganKodes,
		GolonganKategori: golonganKategori,
		Jabatan:          jabatanNames,
		SatuanKerja:      satkerNames,
	}, nil
}

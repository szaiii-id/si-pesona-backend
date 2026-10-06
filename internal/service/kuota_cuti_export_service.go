package service

import (
	"context"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/repository"
	excelutil "si-pesona-backend/internal/service/excel"

	"github.com/xuri/excelize/v2"
)

// ==========================================
// KONSTANTA DEFAULT
// ==========================================
// Kuota awal cuti tahunan default = 12.
// Dipakai kalau di DB kuota_awal = 0 (belum di-set).
const DefaultKuotaAwalTahunan = 12

// ==========================================
// INTERFACE
// ==========================================
type KuotaCutiExportService interface {
	Export(ctx context.Context) (*excelize.File, string, error)
	DownloadTemplate(ctx context.Context) (*excelize.File, string, error)
}

// ==========================================
// IMPLEMENTASI
// ==========================================
type kuotaCutiExportService struct {
	kuotaRepo     repository.KuotaCutiRepository
	pegawaiRepo   repository.PegawaiRepository
	jenisCutiRepo repository.JenisCutiRepository
}

func NewKuotaCutiExportService(
	kuotaRepo repository.KuotaCutiRepository,
	pegawaiRepo repository.PegawaiRepository,
	jenisCutiRepo repository.JenisCutiRepository,
) KuotaCutiExportService {
	return &kuotaCutiExportService{
		kuotaRepo:     kuotaRepo,
		pegawaiRepo:   pegawaiRepo,
		jenisCutiRepo: jenisCutiRepo,
	}
}

// ==========================================
// EXPORT
// ==========================================
//
// Generate file Excel berisi kuota cuti semua pegawai untuk tahun dinamis:
//   - N-2 (tahun berjalan - 2)
//   - N-1 (tahun berjalan - 1)
//   - N   (tahun berjalan)
//
// Opsi B — export KUOTA AWAL + TERPAKAI (bukan sisa),
// supaya bisa di-import balik tanpa merusak data (idempotent).
//
// ✅ Default kuota = 12 kalau di DB kuota_awal = 0.
func (s *kuotaCutiExportService) Export(
	ctx context.Context,
) (*excelize.File, string, error) {
	// Tahun dinamis
	tahunN := time.Now().Year()
	tahunN1 := tahunN - 1
	tahunN2 := tahunN - 2

	// 1. Ambil semua pegawai
	listPegawai, _, err := s.pegawaiRepo.FindAll(ctx, "", 10000, 0)
	if err != nil {
		return nil, "", mapKuotaCutiError(err)
	}

	// 2. Ambil jenis cuti TAHUNAN
	jenisCutiTahunan, err := s.jenisCutiRepo.FindByKode(ctx, "TAHUNAN")
	if err != nil {
		return nil, "", mapKuotaCutiError(err)
	}

	// 3. Build rows
	rows := make([]dto.KuotaCutiExportRow, 0, len(listPegawai))

	for _, p := range listPegawai {
		// Nilai default 0 kalau data kuota tidak ada
		var (
			kuotaN2, terpakaiN2 int
			kuotaN1, terpakaiN1 int
			kuotaN, terpakaiN   int
		)

		// N-2
		if kuota, err := s.kuotaRepo.FindByPegawaiJenisTahun(ctx, p.ID, jenisCutiTahunan.ID, tahunN2); err == nil && kuota != nil {
			kuotaN2 = kuota.KuotaAwal
			terpakaiN2 = kuota.Terpakai
		}
		// ✅ Default 12 kalau kuota 0 / tidak ada
		if kuotaN2 == 0 {
			kuotaN2 = DefaultKuotaAwalTahunan
		}

		// N-1
		if kuota, err := s.kuotaRepo.FindByPegawaiJenisTahun(ctx, p.ID, jenisCutiTahunan.ID, tahunN1); err == nil && kuota != nil {
			kuotaN1 = kuota.KuotaAwal
			terpakaiN1 = kuota.Terpakai
		}
		// ✅ Default 12 kalau kuota 0 / tidak ada
		if kuotaN1 == 0 {
			kuotaN1 = DefaultKuotaAwalTahunan
		}

		// N
		if kuota, err := s.kuotaRepo.FindByPegawaiJenisTahun(ctx, p.ID, jenisCutiTahunan.ID, tahunN); err == nil && kuota != nil {
			kuotaN = kuota.KuotaAwal
			terpakaiN = kuota.Terpakai
		}
		// ✅ Default 12 kalau kuota 0 / tidak ada
		if kuotaN == 0 {
			kuotaN = DefaultKuotaAwalTahunan
		}

		// Nama lengkap dengan gelar
		namaLengkap := p.Nama
		if p.GelarDepan != "" {
			namaLengkap = p.GelarDepan + " " + namaLengkap
		}
		if p.GelarBelakang != "" {
			namaLengkap = namaLengkap + ", " + p.GelarBelakang
		}

		rows = append(rows, dto.KuotaCutiExportRow{
			NIP:        p.NIP,
			Nama:       namaLengkap,
			KuotaN2:    kuotaN2,
			TerpakaiN2: terpakaiN2,
			KuotaN1:    kuotaN1,
			TerpakaiN1: terpakaiN1,
			KuotaN:     kuotaN,
			TerpakaiN:  terpakaiN,
		})
	}

	// 4. Build referensi untuk sheet 2
	ref := dto.KuotaCutiReferensiData{
		NIPs:  make([]string, 0, len(listPegawai)),
		Namas: make([]string, 0, len(listPegawai)),
	}
	for _, p := range listPegawai {
		ref.NIPs = append(ref.NIPs, p.NIP)
		ref.Namas = append(ref.Namas, p.Nama)
	}

	// 5. Build Excel
	f, err := excelutil.BuildKuotaCutiExportFile(rows, ref)
	if err != nil {
		return nil, "", apperror.ErrInternalServer
	}

	return f, excelutil.ContohNamaFileExportKuota + ".xlsx", nil
}

// ==========================================
// DOWNLOAD TEMPLATE
// ==========================================
//
// Generate template import kosong:
//   - Sheet "Kuota Cuti" — header + NIP + nama semua pegawai
//     (kolom kuota_YYYY & terpakai_YYYY kosong)
//   - Sheet "Referensi"  — daftar pegawai (live dari DB)
func (s *kuotaCutiExportService) DownloadTemplate(
	ctx context.Context,
) (*excelize.File, string, error) {
	// 1. Ambil semua pegawai untuk referensi
	listPegawai, _, err := s.pegawaiRepo.FindAll(ctx, "", 10000, 0)
	if err != nil {
		return nil, "", mapKuotaCutiError(err)
	}

	ref := dto.KuotaCutiReferensiData{
		NIPs:  make([]string, 0, len(listPegawai)),
		Namas: make([]string, 0, len(listPegawai)),
	}
	for _, p := range listPegawai {
		ref.NIPs = append(ref.NIPs, p.NIP)
		ref.Namas = append(ref.Namas, p.Nama)
	}

	// 2. Build template Excel
	f, err := excelutil.BuildKuotaCutiTemplateFile(ref)
	if err != nil {
		return nil, "", apperror.ErrInternalServer
	}

	return f, excelutil.ContohNamaFileTemplateKuota + ".xlsx", nil
}

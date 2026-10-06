package service

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"
	excelutil "si-pesona-backend/internal/service/excel"
)

// ==========================================
// INTERFACE
// ==========================================
type KuotaCutiImportService interface {
	Preview(ctx context.Context, file io.Reader) (*dto.ImportPreviewResponse, error)
	Commit(ctx context.Context, file io.Reader, createdBy int) (*dto.ImportCommitResponse, error)
}

// ==========================================
// IMPLEMENTASI
// ==========================================
type kuotaCutiImportService struct {
	kuotaRepo     repository.KuotaCutiRepository
	pegawaiRepo   repository.PegawaiRepository
	jenisCutiRepo repository.JenisCutiRepository
}

func NewKuotaCutiImportService(
	kuotaRepo repository.KuotaCutiRepository,
	pegawaiRepo repository.PegawaiRepository,
	jenisCutiRepo repository.JenisCutiRepository,
) KuotaCutiImportService {
	return &kuotaCutiImportService{
		kuotaRepo:     kuotaRepo,
		pegawaiRepo:   pegawaiRepo,
		jenisCutiRepo: jenisCutiRepo,
	}
}

// ==========================================
// PREVIEW (dry-run)
// ==========================================
func (s *kuotaCutiImportService) Preview(
	ctx context.Context,
	file io.Reader,
) (*dto.ImportPreviewResponse, error) {
	rows, err := excelutil.ParseKuotaCutiImportFile(file)
	if err != nil {
		return nil, apperror.ErrInvalidInput
	}

	resp := &dto.ImportPreviewResponse{
		Total:  len(rows),
		Errors: []dto.ImportRowError{},
	}

	for i := range rows {
		row := &rows[i]

		if errMsg := s.validateRow(ctx, row); errMsg != "" {
			resp.Errors = append(resp.Errors, dto.ImportRowError{
				Row:   row.RowNumber,
				NIP:   row.NIP,
				Error: errMsg,
			})
			continue
		}

		resp.Inserted++
	}

	return resp, nil
}

// ==========================================
// COMMIT (atomic)
// ==========================================
func (s *kuotaCutiImportService) Commit(
	ctx context.Context,
	file io.Reader,
	createdBy int,
) (*dto.ImportCommitResponse, error) {
	rows, err := excelutil.ParseKuotaCutiImportFile(file)
	if err != nil {
		return nil, apperror.ErrInvalidInput
	}

	resp := &dto.ImportCommitResponse{
		Total:  len(rows),
		Errors: []dto.ImportRowError{},
	}

	// Ambil jenis cuti TAHUNAN
	jenisCutiTahunan, err := s.jenisCutiRepo.FindByKode(ctx, "TAHUNAN")
	if err != nil {
		return nil, mapKuotaCutiError(err)
	}

	// Tahun dinamis: N-2, N-1, N
	tahunN := time.Now().Year()
	tahunN1 := tahunN - 1
	tahunN2 := tahunN - 2

	var allKuota []*entity.KuotaCuti

	for i := range rows {
		row := &rows[i]

		if errMsg := s.validateRow(ctx, row); errMsg != "" {
			resp.Errors = append(resp.Errors, dto.ImportRowError{
				Row:   row.RowNumber,
				NIP:   row.NIP,
				Error: errMsg,
			})
			continue
		}

		pegawaiID := *row.PegawaiID

		// ── Baris N-2 ──
		terpakaiN2 := s.resolveTerpakai(
			ctx, pegawaiID, jenisCutiTahunan.ID, tahunN2, row.TerpakaiN2,
		)
		allKuota = append(allKuota, &entity.KuotaCuti{
			PegawaiID:   pegawaiID,
			JenisCutiID: jenisCutiTahunan.ID,
			Tahun:       tahunN2,
			KuotaAwal:   row.KuotaN2,
			Terpakai:    terpakaiN2,
		})

		// ── Baris N-1 ──
		terpakaiN1 := s.resolveTerpakai(
			ctx, pegawaiID, jenisCutiTahunan.ID, tahunN1, row.TerpakaiN1,
		)
		allKuota = append(allKuota, &entity.KuotaCuti{
			PegawaiID:   pegawaiID,
			JenisCutiID: jenisCutiTahunan.ID,
			Tahun:       tahunN1,
			KuotaAwal:   row.KuotaN1,
			Terpakai:    terpakaiN1,
		})

		// ── Baris N ──
		terpakaiN := s.resolveTerpakai(
			ctx, pegawaiID, jenisCutiTahunan.ID, tahunN, row.TerpakaiN,
		)

		// Carry over dihitung dari SISA = kuota_awal - terpakai
		//   sisa_N2 = max(0, kuota_N2 - terpakai_N2)
		//   sisa_N1 = max(0, kuota_N1 - terpakai_N1)
		//   carry_n1 = MIN(sisa_N1, 6)
		//   carry_n2 = MIN(sisa_N2, 6)
		sisaN2 := row.KuotaN2 - terpakaiN2
		if sisaN2 < 0 {
			sisaN2 = 0
		}
		sisaN1 := row.KuotaN1 - terpakaiN1
		if sisaN1 < 0 {
			sisaN1 = 0
		}

		carryN1 := sisaN1
		if carryN1 > 6 {
			carryN1 = 6
		}
		carryN2 := sisaN2
		if carryN2 > 6 {
			carryN2 = 6
		}

		allKuota = append(allKuota, &entity.KuotaCuti{
			PegawaiID:   pegawaiID,
			JenisCutiID: jenisCutiTahunan.ID,
			Tahun:       tahunN,
			KuotaAwal:   row.KuotaN,
			CarryOverN1: carryN1,
			CarryOverN2: carryN2,
			Terpakai:    terpakaiN,
		})
	}

	// STRICT — kalau ada error, tolak semua
	if len(resp.Errors) > 0 {
		return resp, nil
	}

	if len(allKuota) == 0 {
		return resp, nil
	}

	// Insert batch — pakai ON CONFLICT (update kuota_awal + terpakai + carry)
	if err := s.kuotaRepo.CreateBatch(ctx, allKuota); err != nil {
		return nil, mapKuotaCutiError(err)
	}

	resp.Inserted = len(allKuota) / 3
	return resp, nil
}

// ==========================================
// HELPER — resolve terpakai
// ==========================================
//
// Kalau nilai dari Excel ada (non-nil) → pakai itu.
// Kalau nil (kosong) → ambil dari DB (jangan sentuh).
// Kalau DB tidak ada → default 0.
func (s *kuotaCutiImportService) resolveTerpakai(
	ctx context.Context,
	pegawaiID, jenisCutiID, tahun int,
	dariExcel *int,
) int {
	if dariExcel != nil {
		return *dariExcel
	}

	// Kosong → ambil dari DB
	if k, err := s.kuotaRepo.FindByPegawaiJenisTahun(
		ctx, pegawaiID, jenisCutiID, tahun,
	); err == nil && k != nil {
		return k.Terpakai
	}

	// DB tidak ada → default 0
	return 0
}

// ==========================================
// VALIDASI 1 BARIS + RESOLVE PEGAWAI ID
// ==========================================
//
// Return "" kalau valid, pesan error kalau tidak.
func (s *kuotaCutiImportService) validateRow(
	ctx context.Context,
	row *dto.KuotaCutiImportRow,
) string {
	// Trim
	row.NIP = strings.TrimSpace(row.NIP)
	row.Nama = strings.TrimSpace(row.Nama)

	// === NIP ===
	if row.NIP == "" {
		return "NIP wajib diisi"
	}
	if !isNumeric(row.NIP) {
		return "NIP harus berupa angka"
	}
	if len(row.NIP) < 5 || len(row.NIP) > 30 {
		return "NIP harus 5-30 digit"
	}

	// === Nama ===
	if row.Nama == "" {
		return "Nama wajib diisi"
	}

	// === Kuota — validasi 0-24 ===
	if row.KuotaN2 < 0 || row.KuotaN2 > 24 {
		return fmt.Sprintf("Kuota N-2 harus 0-24 (nilai: %d)", row.KuotaN2)
	}
	if row.KuotaN1 < 0 || row.KuotaN1 > 24 {
		return fmt.Sprintf("Kuota N-1 harus 0-24 (nilai: %d)", row.KuotaN1)
	}
	if row.KuotaN < 0 || row.KuotaN > 24 {
		return fmt.Sprintf("Kuota N harus 0-24 (nilai: %d)", row.KuotaN)
	}

	// === Terpakai — validasi 0-24 (hanya kalau diisi) ===
	if row.TerpakaiN2 != nil && (*row.TerpakaiN2 < 0 || *row.TerpakaiN2 > 24) {
		return fmt.Sprintf("Terpakai N-2 harus 0-24 (nilai: %d)", *row.TerpakaiN2)
	}
	if row.TerpakaiN1 != nil && (*row.TerpakaiN1 < 0 || *row.TerpakaiN1 > 24) {
		return fmt.Sprintf("Terpakai N-1 harus 0-24 (nilai: %d)", *row.TerpakaiN1)
	}
	if row.TerpakaiN != nil && (*row.TerpakaiN < 0 || *row.TerpakaiN > 24) {
		return fmt.Sprintf("Terpakai N harus 0-24 (nilai: %d)", *row.TerpakaiN)
	}

	// === Resolve NIP → PegawaiID ===
	pegawai, err := s.pegawaiRepo.FindByNIP(ctx, row.NIP)
	if err != nil {
		return "NIP tidak ditemukan di sistem: " + row.NIP
	}
	row.PegawaiID = &pegawai.ID

	return ""
}

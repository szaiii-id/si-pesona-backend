package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ==========================================
// KONSTANTA
// ==========================================
const (
	maxCarryOverPerTahun = 6  // maksimal carry over per tahun
	maxTotalCutiTahunan  = 24 // 12 + 6 + 6
)

// ==========================================
// 1. KONTRAK INTERFACE
// ==========================================
type KuotaCutiService interface {
	GetAll(ctx context.Context, filter repository.KuotaCutiFilter, page, limit int) (*dto.KuotaCutiListResponse, error)
	GetByID(ctx context.Context, id int) (*dto.KuotaCutiResponse, error)
	Update(ctx context.Context, id int, req *dto.UpdateKuotaCutiRequest) (*dto.KuotaCutiResponse, error)
	TriggerCarryOver(ctx context.Context, tahun int) (int, error)
	GenerateForPegawai(ctx context.Context, pegawaiID, tahun int) error
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type kuotaCutiService struct {
	repo          repository.KuotaCutiRepository
	pegawaiRepo   repository.PegawaiRepository
	jenisCutiRepo repository.JenisCutiRepository
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewKuotaCutiService(
	repo repository.KuotaCutiRepository,
	pegawaiRepo repository.PegawaiRepository,
	jenisCutiRepo repository.JenisCutiRepository,
) KuotaCutiService {
	return &kuotaCutiService{
		repo:          repo,
		pegawaiRepo:   pegawaiRepo,
		jenisCutiRepo: jenisCutiRepo,
	}
}

// ==========================================
// 4. HELPER: MAPPING ERROR
// ==========================================
func mapKuotaCutiError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return apperror.ErrNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return apperror.ErrDuplicateData
		case "23503":
			return apperror.ErrInvalidInput
		case "23514":
			return apperror.ErrInvalidInput
		}
	}

	return err
}

// ==========================================
// 5. HELPER: HITUNG SISA
// ==========================================
func hitungSisa(k *entity.KuotaCuti) int {
	sisa := k.KuotaAwal + k.CarryOverN1 + k.CarryOverN2 - k.Terpakai
	if sisa < 0 {
		return 0
	}
	return sisa
}

// ==========================================
// 6. HELPER: MAPPER ENTITY -> RESPONSE
// ==========================================
func toKuotaCutiResponse(k *entity.KuotaCuti) *dto.KuotaCutiResponse {
	return &dto.KuotaCutiResponse{
		ID:               k.ID,
		PegawaiID:        k.PegawaiID,
		JenisCutiID:      k.JenisCutiID,
		Tahun:            k.Tahun,
		KuotaAwal:        k.KuotaAwal,
		CarryOverN1:      k.CarryOverN1,
		CarryOverN2:      k.CarryOverN2,
		Terpakai:         k.Terpakai,
		Sisa:             hitungSisa(k),
		IsManualOverride: k.IsManualOverride,
		CreatedAt:        k.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:        k.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

// ==========================================
// 7. GET ALL
// ==========================================
func (s *kuotaCutiService) GetAll(
	ctx context.Context,
	filter repository.KuotaCutiFilter,
	page, limit int,
) (*dto.KuotaCutiListResponse, error) {
	page, limit = normalizePagination(page, limit)
	filter.Limit = limit
	filter.Offset = (page - 1) * limit

	list, total, err := s.repo.FindAll(ctx, filter)
	if err != nil {
		return nil, mapKuotaCutiError(err)
	}

	items := make([]dto.KuotaCutiResponse, 0, len(list))
	for _, k := range list {
		resp := s.enrichResponse(ctx, k)
		items = append(items, *resp)
	}

	totalPages := 0
	if total > 0 {
		totalPages = (total + limit - 1) / limit
	}

	return &dto.KuotaCutiListResponse{
		Data: items,
		Pagination: dto.Pagination{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

// ==========================================
// 8. GET BY ID
// ==========================================
func (s *kuotaCutiService) GetByID(ctx context.Context, id int) (*dto.KuotaCutiResponse, error) {
	kuota, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapKuotaCutiError(err)
	}

	return s.enrichResponse(ctx, kuota), nil
}

// ==========================================
// 9. ENRICH RESPONSE (join data pegawai & jenis cuti)
// ==========================================
func (s *kuotaCutiService) enrichResponse(ctx context.Context, k *entity.KuotaCuti) *dto.KuotaCutiResponse {
	resp := toKuotaCutiResponse(k)

	// Ambil data pegawai
	pegawai, err := s.pegawaiRepo.FindByID(ctx, k.PegawaiID)
	if err == nil && pegawai != nil {
		resp.NamaPegawai = pegawai.Nama
		resp.NIP = pegawai.NIP
	}

	// Ambil data jenis cuti
	jenisCuti, err := s.jenisCutiRepo.FindByID(ctx, k.JenisCutiID)
	if err == nil && jenisCuti != nil {
		resp.KodeJenisCuti = jenisCuti.Kode
		resp.NamaJenisCuti = jenisCuti.Nama
	}

	return resp
}

// ==========================================
// 10. UPDATE (override manual)
// ==========================================
func (s *kuotaCutiService) Update(
	ctx context.Context,
	id int,
	req *dto.UpdateKuotaCutiRequest,
) (*dto.KuotaCutiResponse, error) {
	// Verifikasi ada
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapKuotaCutiError(err)
	}

	// Update
	existing.KuotaAwal = req.KuotaAwal
	existing.CarryOverN1 = req.CarryOverN1
	existing.CarryOverN2 = req.CarryOverN2
	existing.Terpakai = req.Terpakai

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, mapKuotaCutiError(err)
	}

	// Ambil ulang
	updated, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapKuotaCutiError(err)
	}

	return s.enrichResponse(ctx, updated), nil
}

// ==========================================
// 11. GENERATE KUOTA UNTUK 1 PEGAWAI
// ==========================================
func (s *kuotaCutiService) GenerateForPegawai(ctx context.Context, pegawaiID, tahun int) error {
	// 1. Ambil data pegawai
	pegawai, err := s.pegawaiRepo.FindByID(ctx, pegawaiID)
	if err != nil {
		return mapKuotaCutiError(err)
	}

	// 2. Tentukan kategori pegawai
	kategori := s.determineKategoriPegawai(ctx, pegawaiID)

	// 3. Ambil semua jenis cuti
	listJenisCuti, err := s.jenisCutiRepo.FindAll(ctx)
	if err != nil {
		return mapKuotaCutiError(err)
	}

	// 4. Susun kuota untuk setiap jenis cuti
	var list []*entity.KuotaCuti
	for _, jc := range listJenisCuti {
		if !jc.IsActive {
			continue
		}

		// Ambil kuota default untuk kategori ini
		kuotaList, err := s.jenisCutiRepo.FindKuotaByJenisCutiID(ctx, jc.ID)
		if err != nil {
			continue
		}

		var kuotaDefault int
		for _, k := range kuotaList {
			if k.KategoriPegawai == kategori {
				kuotaDefault = k.KuotaDefault
				break
			}
		}

		// Skip kalau kuota 0 & tidak ada aturan khusus
		if kuotaDefault == 0 && jc.Kode != "SAKIT" {
			continue
		}

		list = append(list, &entity.KuotaCuti{
			PegawaiID:   pegawaiID,
			JenisCutiID: jc.ID,
			Tahun:       tahun,
			KuotaAwal:   kuotaDefault,
		})
	}

	// 5. Batch insert
	if err := s.repo.CreateBatch(ctx, list); err != nil {
		return mapKuotaCutiError(err)
	}

	_ = pegawai // suppress unused
	return nil
}

// ==========================================
// 12. TRIGGER CARRY OVER
// ==========================================
//
// Aturan:
//  1. Sisa N-1 (tahun lalu)      → carry_over_n1, MAX 6
//  2. Sisa N-2 (2 tahun lalu)     → carry_over_n2, MAX 6
//  3. Sisa N-3 (3 tahun lalu)     → HANGUS
//
// Logic:
//   - Kalau kuota tahun baru SUDAH ADA → UPDATE carry-nya
//   - Kalau BELUM ADA → INSERT baru
func (s *kuotaCutiService) TriggerCarryOver(ctx context.Context, tahunBaru int) (int, error) {
	tahunLalu := tahunBaru - 1
	tahunDuaLalu := tahunBaru - 2

	// 1. Ambil semua pegawai aktif
	listPegawai, _, err := s.pegawaiRepo.FindAll(ctx, "", 10000, 0)
	if err != nil {
		return 0, mapKuotaCutiError(err)
	}

	// 2. Ambil jenis cuti TAHUNAN
	jenisCutiTahunan, err := s.jenisCutiRepo.FindByKode(ctx, "TAHUNAN")
	if err != nil {
		return 0, mapKuotaCutiError(err)
	}

	count := 0
	for _, pegawai := range listPegawai {
		// ── Sisa N-1 (tahun lalu) ──
		var carryOverN1 int
		kuotaLalu, err := s.repo.FindByPegawaiJenisTahun(ctx, pegawai.ID, jenisCutiTahunan.ID, tahunLalu)
		if err == nil && kuotaLalu != nil {
			sisaLalu := hitungSisa(kuotaLalu)
			if sisaLalu > maxCarryOverPerTahun {
				sisaLalu = maxCarryOverPerTahun
			}
			carryOverN1 = sisaLalu
		}

		// ── Sisa N-2 (2 tahun lalu) ──
		var carryOverN2 int
		kuotaDuaLalu, err := s.repo.FindByPegawaiJenisTahun(ctx, pegawai.ID, jenisCutiTahunan.ID, tahunDuaLalu)
		if err == nil && kuotaDuaLalu != nil {
			sisaDuaLalu := hitungSisa(kuotaDuaLalu)
			if sisaDuaLalu > maxCarryOverPerTahun {
				sisaDuaLalu = maxCarryOverPerTahun
			}
			carryOverN2 = sisaDuaLalu
		}

		// ── Cek kuota tahun baru sudah ada? ──
		kuotaBaru, err := s.repo.FindByPegawaiJenisTahun(ctx, pegawai.ID, jenisCutiTahunan.ID, tahunBaru)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			continue
		}

		if kuotaBaru != nil {
			// ✅ SUDAH ADA → UPDATE carry-nya
			kuotaBaru.CarryOverN1 = carryOverN1
			kuotaBaru.CarryOverN2 = carryOverN2

			if err := s.repo.Update(ctx, kuotaBaru); err != nil {
				continue
			}
		} else {
			// ✅ BELUM ADA → INSERT baru
			kategori := s.determineKategoriPegawai(ctx, pegawai.ID)
			kuotaDefaultTahunan := s.getKuotaDefault(ctx, jenisCutiTahunan.ID, kategori)

			newKuota := &entity.KuotaCuti{
				PegawaiID:   pegawai.ID,
				JenisCutiID: jenisCutiTahunan.ID,
				Tahun:       tahunBaru,
				KuotaAwal:   kuotaDefaultTahunan,
				CarryOverN1: carryOverN1,
				CarryOverN2: carryOverN2,
				Terpakai:    0,
			}

			if err := s.repo.CreateBatch(ctx, []*entity.KuotaCuti{newKuota}); err != nil {
				continue
			}
		}

		count++
	}

	return count, nil
}

// ==========================================
// 13. HELPER: TENTUKAN KATEGORI PEGAWAI
// ==========================================
func (s *kuotaCutiService) determineKategoriPegawai(ctx context.Context, pegawaiID int) string {
	lengkap, err := s.pegawaiRepo.FindPegawaiLengkap(ctx, pegawaiID)
	if err == nil && lengkap != nil {
		if kategori := strings.ToUpper(strings.TrimSpace(lengkap.GolonganKategori)); kategori != "" {
			return kategori
		}
	}
	return "PNS"
}

// ==========================================
// 14. HELPER: GET KUOTA DEFAULT
// ==========================================
func (s *kuotaCutiService) getKuotaDefault(ctx context.Context, jenisCutiID int, kategori string) int {
	kuotaList, err := s.jenisCutiRepo.FindKuotaByJenisCutiID(ctx, jenisCutiID)
	if err != nil {
		return 0
	}

	for _, k := range kuotaList {
		if strings.EqualFold(k.KategoriPegawai, kategori) {
			return k.KuotaDefault
		}
	}

	return 0
}

// ==========================================
// 16. EXPORT: HITUNG SISA (untuk dipakai modul lain)
// ==========================================
func HitungSisaKuota(k *entity.KuotaCuti) int {
	return hitungSisa(k)
}

// ==========================================
// 17. EXPORT: KONSTANTA
// ==========================================
const (
	MaxCarryOverPerTahun = maxCarryOverPerTahun
	MaxTotalCutiTahunan  = maxTotalCutiTahunan
)

// ==========================================
// 18. HELPER: TIME
// ==========================================
func tahunSekarangKuotaCuti() int {
	return time.Now().Year()
}

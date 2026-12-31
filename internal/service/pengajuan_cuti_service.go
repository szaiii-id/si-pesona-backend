package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/utils/cuti"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ==========================================
// KONSTANTA BISNIS (business rules)
// ==========================================
// Max carry over — diatur di service, bukan DB
// supaya kalau aturan berubah, cukup ubah di sini.
const MaxCarryOver = 6

// ==========================================
// 1. KONTRAK INTERFACE
// ==========================================
type PengajuanCutiService interface {
	Create(ctx context.Context, req *dto.CreatePengajuanCutiRequest, createdBy int) (*dto.PengajuanCutiResponse, error)
	GetAll(ctx context.Context, filter repository.PengajuanCutiFilter, page, limit int) (*dto.PengajuanCutiListResponse, error)
	GetByID(ctx context.Context, id int) (*dto.PengajuanCutiResponse, error)
	Update(ctx context.Context, id int, req *dto.UpdatePengajuanCutiRequest) (*dto.PengajuanCutiResponse, error)
	Delete(ctx context.Context, id, deletedBy int) error
	GetPegawaiIDByUserID(ctx context.Context, userID int) (int, error)
}

// ==========================================
// 2. IMPLEMENTASI STRUCT
// ==========================================
type pengajuanCutiService struct {
	repo          repository.PengajuanCutiRepository
	pegawaiRepo   repository.PegawaiRepository
	jenisCutiRepo repository.JenisCutiRepository
	kuotaRepo     repository.KuotaCutiRepository
	userRepo      repository.UserRepository
	hariLiburRepo repository.HariLiburRepository
	lampiranRepo  repository.LampiranCutiRepository
	uploadDir     string
	instansi      InstansiProvider
}

type PengajuanCutiOption func(*pengajuanCutiService)

func WithHariLiburRepository(repo repository.HariLiburRepository) PengajuanCutiOption {
	return func(s *pengajuanCutiService) { s.hariLiburRepo = repo }
}

func WithLampiranSupport(repo repository.LampiranCutiRepository, uploadDir string) PengajuanCutiOption {
	return func(s *pengajuanCutiService) {
		s.lampiranRepo = repo
		s.uploadDir = uploadDir
	}
}

func WithInstansiProvider(provider InstansiProvider) PengajuanCutiOption {
	return func(s *pengajuanCutiService) { s.instansi = provider }
}

// ==========================================
// 3. CONSTRUCTOR
// ==========================================
func NewPengajuanCutiService(
	repo repository.PengajuanCutiRepository,
	pegawaiRepo repository.PegawaiRepository,
	jenisCutiRepo repository.JenisCutiRepository,
	kuotaRepo repository.KuotaCutiRepository,
	userRepo repository.UserRepository,
	opts ...PengajuanCutiOption,
) PengajuanCutiService {
	s := &pengajuanCutiService{
		repo:          repo,
		pegawaiRepo:   pegawaiRepo,
		jenisCutiRepo: jenisCutiRepo,
		kuotaRepo:     kuotaRepo,
		userRepo:      userRepo,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// ==========================================
// 4. HELPER: MAPPING ERROR
// ==========================================
type atomicPengajuanCutiRepository interface {
	CreateAtomic(ctx context.Context, pengajuan *entity.PengajuanCuti, liburList []*entity.PengajuanCutiLibur, quota *repository.QuotaChange) error
	UpdateAtomic(ctx context.Context, pengajuan *entity.PengajuanCuti, liburList []*entity.PengajuanCutiLibur, quotaChanges []repository.QuotaChange) error
	SoftDeleteAtomic(ctx context.Context, id, deletedBy int, quota *repository.QuotaChange) error
}

func mapPengajuanCutiError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, repository.ErrKuotaTidakCukup) {
		return apperror.NewBadRequest("kuota cuti tidak mencukupi")
	}

	if errors.Is(err, repository.ErrNomorSuratDuplikat) {
		return apperror.NewConflict("nomor surat keluar sudah digunakan")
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
// 5. HELPER: PARSE TANGGAL
// ==========================================
func parseTanggal(s string) (time.Time, error) {
	return time.Parse("2006-01-02", strings.TrimSpace(s))
}

// ==========================================
// 6. HELPER: HITUNG SNAPSHOT KUOTA
// ==========================================
//
// Menghitung 6 nilai snapshot dari data kuota N-2, N-1, N:
//   - sisaN2, sisaN1, sisaN   → sisa MURNI (kuota − terpakai)
//   - carryN2, carryN1        → carry ke N (MIN(sisa, max))
//   - sisaNRumus              → rumus string total tersedia di N
//
// ⚠️ PENTING: parameter kuotaN HARUS sudah termasuk jumlahHari yang diajukan.
//
//	(Lihat pemanggilan di Create/Update — pakai kuotaSetelahPakai.)
func hitungSnapshotKuota(
	kuotaN2, kuotaN1, kuotaN *entity.KuotaCuti,
) (sisaN2, sisaN1, sisaN, carryN2, carryN1 int, sisaNRumus string) {
	// --- Sisa MURNI per tahun ---
	if kuotaN2 != nil {
		sisaN2 = kuotaN2.KuotaAwal - kuotaN2.Terpakai
		if sisaN2 < 0 {
			sisaN2 = 0
		}
	}
	if kuotaN1 != nil {
		sisaN1 = kuotaN1.KuotaAwal - kuotaN1.Terpakai
		if sisaN1 < 0 {
			sisaN1 = 0
		}
	}
	if kuotaN != nil {
		sisaN = kuotaN.KuotaAwal - kuotaN.Terpakai
		if sisaN < 0 {
			sisaN = 0
		}
	}

	// --- Carry ke N ---
	carryN2 = sisaN2
	if carryN2 > MaxCarryOver {
		carryN2 = MaxCarryOver
	}
	carryN1 = sisaN1
	if carryN1 > MaxCarryOver {
		carryN1 = MaxCarryOver
	}

	// --- Rumus total tersedia di N ---
	// Format: "{kuota} + {carry_n1} + {carry_n2} - {terpakai} = {sisa}"
	if kuotaN != nil {
		sisaNRumus = fmt.Sprintf(
			"%d + %d + %d - %d = %d",
			kuotaN.KuotaAwal,
			carryN1,
			carryN2,
			kuotaN.Terpakai,
			sisaN,
		)
	}

	return
}

func applyQuotaToSnapshot(k *entity.KuotaCuti, changes []repository.QuotaChange) {
	if k == nil {
		return
	}
	for _, c := range changes {
		if c.PegawaiID == k.PegawaiID && c.JenisCutiID == k.JenisCutiID && c.Tahun == k.Tahun {
			k.Terpakai += c.Delta
			if k.Terpakai < 0 {
				k.Terpakai = 0
			}
		}
	}
}

// ==========================================
// 7. CREATE — ATOMIC (validasi + insert + kurangi kuota)
// ==========================================
func (s *pengajuanCutiService) Create(
	ctx context.Context,
	req *dto.CreatePengajuanCutiRequest,
	createdBy int,
) (*dto.PengajuanCutiResponse, error) {
	// --- 1. Parse tanggal ---
	tanggalMulai, err := parseTanggal(req.TanggalMulai)
	if err != nil {
		return nil, apperror.ErrInvalidInput
	}
	tanggalSelesai, err := parseTanggal(req.TanggalSelesai)
	if err != nil {
		return nil, apperror.ErrInvalidInput
	}
	tanggalSurat, err := parseTanggal(req.TanggalSurat)
	if err != nil {
		return nil, apperror.ErrInvalidInput
	}

	// --- 2. Validasi tanggal ---
	if tanggalSelesai.Before(tanggalMulai) {
		return nil, apperror.ErrInvalidInput
	}

	// --- 3. Cek pegawai ada ---
	pegawai, err := s.pegawaiRepo.FindByID(ctx, req.PegawaiID)
	if err != nil {
		return nil, mapPengajuanCutiError(err)
	}

	// --- 4. Cek jenis cuti ada ---
	jenisCuti, err := s.jenisCutiRepo.FindByID(ctx, req.JenisCutiID)
	if err != nil {
		return nil, mapPengajuanCutiError(err)
	}
	rule := cuti.CariRule(jenisCuti.Kode)
	dataTambahan, err := rule.ValidateData(req.DataTambahan)
	if err != nil {
		return nil, apperror.NewBadRequest(err.Error())
	}
	if err := s.validasiLampiranCreate(rule, req.Lampiran); err != nil {
		return nil, err
	}

	// --- 5. Cek overlap cuti ---
	overlapCount, err := s.repo.CountOverlap(
		ctx,
		req.PegawaiID,
		tanggalMulai.Format("2006-01-02"),
		tanggalSelesai.Format("2006-01-02"),
		0,
	)
	if err != nil {
		return nil, mapPengajuanCutiError(err)
	}
	if overlapCount > 0 {
		return nil, apperror.NewBadRequest("tanggal cuti bertabrakan dengan pengajuan lain")
	}

	// --- 6. Hitung libur & durasi sesuai jenis cuti ---
	liburList, hasilDurasi, err := s.hitungDurasiPengajuan(ctx, rule, tanggalMulai, tanggalSelesai, req.TanggalLibur)
	if err != nil {
		return nil, err
	}
	jumlahHari := hasilDurasi.JumlahHari

	// --- 7. Ambil kuota tahun berjalan ---
	tahun := tanggalMulai.Year()
	kuota, err := s.kuotaRepo.FindByPegawaiJenisTahun(ctx, req.PegawaiID, req.JenisCutiID, tahun)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, mapPengajuanCutiError(err)
	}

	// ==========================================
	// ✅ AUTO-CREATE KUOTA + AUTO-TRIGGER CARRY OVER
	// ==========================================
	if kuota == nil {
		// Ambil kuota default sesuai kategori pegawai (dari golongan aktif).
		kategori := "PNS"
		if lengkap, err := s.pegawaiRepo.FindPegawaiLengkap(ctx, pegawai.ID); err == nil && lengkap != nil {
			if k := strings.ToUpper(strings.TrimSpace(lengkap.GolonganKategori)); k != "" {
				kategori = k
			}
		}
		defaultKuota := 12 // fallback
		if kuotaList, err := s.jenisCutiRepo.FindKuotaByJenisCutiID(ctx, req.JenisCutiID); err == nil {
			found := false
			for _, k := range kuotaList {
				if strings.EqualFold(k.KategoriPegawai, kategori) {
					defaultKuota = k.KuotaDefault
					found = true
					break
				}
			}
			if !found {
				for _, k := range kuotaList {
					if strings.EqualFold(k.KategoriPegawai, "PNS") {
						defaultKuota = k.KuotaDefault
						break
					}
				}
			}
		}

		// Hitung carry over dari tahun lalu & 2 tahun lalu
		var carryN1, carryN2 int

		// Sisa N-1 (tahun lalu)
		if kuotaN1, err := s.kuotaRepo.FindByPegawaiJenisTahun(ctx, req.PegawaiID, req.JenisCutiID, tahun-1); err == nil && kuotaN1 != nil {
			sisaN1 := kuotaN1.KuotaAwal + kuotaN1.CarryOverN1 + kuotaN1.CarryOverN2 - kuotaN1.Terpakai
			if sisaN1 < 0 {
				sisaN1 = 0
			}
			carryN1 = sisaN1
			if carryN1 > MaxCarryOver {
				carryN1 = MaxCarryOver
			}
		}

		// Sisa N-2 (2 tahun lalu)
		if kuotaN2, err := s.kuotaRepo.FindByPegawaiJenisTahun(ctx, req.PegawaiID, req.JenisCutiID, tahun-2); err == nil && kuotaN2 != nil {
			sisaN2 := kuotaN2.KuotaAwal + kuotaN2.CarryOverN1 + kuotaN2.CarryOverN2 - kuotaN2.Terpakai
			if sisaN2 < 0 {
				sisaN2 = 0
			}
			carryN2 = sisaN2
			if carryN2 > MaxCarryOver {
				carryN2 = MaxCarryOver
			}
		}

		newKuota := &entity.KuotaCuti{
			PegawaiID:   req.PegawaiID,
			JenisCutiID: req.JenisCutiID,
			Tahun:       tahun,
			KuotaAwal:   defaultKuota,
			CarryOverN1: carryN1,
			CarryOverN2: carryN2,
			Terpakai:    0,
		}

		if err := s.kuotaRepo.CreateBatch(ctx, []*entity.KuotaCuti{newKuota}); err != nil {
			return nil, fmt.Errorf("gagal auto-create kuota: %w", err)
		}

		// Ambil ulang kuota setelah di-create
		kuota, _ = s.kuotaRepo.FindByPegawaiJenisTahun(ctx, req.PegawaiID, req.JenisCutiID, tahun)
	}

	// --- 8. Ambil kuota N-1 dan N-2 (untuk snapshot) ---
	kuotaN1, _ := s.kuotaRepo.FindByPegawaiJenisTahun(ctx, req.PegawaiID, req.JenisCutiID, tahun-1)
	kuotaN2, _ := s.kuotaRepo.FindByPegawaiJenisTahun(ctx, req.PegawaiID, req.JenisCutiID, tahun-2)

	// ==========================================
	// ✅ FIX: Hitung snapshot SETELAH pengajuan
	// ==========================================
	// Buat salinan kuota dengan terpakai + jumlahHari
	// supaya snapshot mencerminkan sisa SETELAH cuti diambil.
	kuotaSetelahPakai := kuota
	if kuota != nil {
		copyKuota := *kuota
		copyKuota.Terpakai += jumlahHari
		kuotaSetelahPakai = &copyKuota
	}

	// --- 9. Hitung snapshot (sisa murni + carry + rumus) ---
	sisaN2, sisaN1, sisaN, carryN2, carryN1, sisaNRumus := hitungSnapshotKuota(kuotaN2, kuotaN1, kuotaSetelahPakai)

	// --- 10. Validasi kuota cukup (Cuti Sakit tidak memakai kuota) ---
	// Total tersedia = kuota + carry_n1 + carry_n2 - terpakai
	if kuota != nil && jenisCuti.Kode != "SAKIT" {
		totalTersedia := kuota.KuotaAwal + kuota.CarryOverN1 + kuota.CarryOverN2 - kuota.Terpakai
		if totalTersedia < 0 {
			totalTersedia = 0
		}
		if totalTersedia < jumlahHari {
			return nil, apperror.NewBadRequest(fmt.Sprintf("kuota tidak cukup: sisa %d hari, diminta %d hari", totalTersedia, jumlahHari))
		}
	}

	// --- 11. Validasi masa kerja (khusus Cuti Besar & CLTN) ---
	kuotaList, _ := s.jenisCutiRepo.FindKuotaByJenisCutiID(ctx, req.JenisCutiID)
	for _, k := range kuotaList {
		if k.ButuhMasaKerjaMin > 0 {
			masaKerjaTahun := 0
			if mk, err := cuti.HitungMasaKerjaDariNIP(pegawai.NIP, tanggalSurat); err == nil {
				masaKerjaTahun = mk.Tahun
			} else {
				if pegawaiLengkap, err := s.pegawaiRepo.FindPegawaiLengkap(ctx, pegawai.ID); err == nil && pegawaiLengkap != nil {
					if pegawaiLengkap.TMTJabatan != "" {
						if tmtJabatan, err := time.Parse("2006-01-02", pegawaiLengkap.TMTJabatan); err == nil {
							mk := cuti.HitungMasaKerjaDariTMT(tmtJabatan, tanggalSurat)
							masaKerjaTahun = mk.Tahun
						}
					}
				}
			}

			if masaKerjaTahun < k.ButuhMasaKerjaMin {
				return nil, apperror.NewBadRequest(fmt.Sprintf(
					"masa kerja minimal %d tahun untuk %s, saat ini %d tahun",
					k.ButuhMasaKerjaMin, jenisCuti.Nama, masaKerjaTahun,
				))
			}
			break
		}
	}

	// --- 12. Susun entity ---
	kodeKlasifikasiDefault, namaInstansi := s.instansiSnapshot(ctx)
	kodeKlasifikasi := resolveKodeKlasifikasiSurat(req.KodeKlasifikasiSurat, kodeKlasifikasiDefault)
	tahunSurat, err := resolveTahunSurat(req.TahunSurat, tanggalSurat.Year())
	if err != nil {
		return nil, err
	}
	pengajuan := &entity.PengajuanCuti{
		PegawaiID:            req.PegawaiID,
		JenisCutiID:          req.JenisCutiID,
		Alasan:               strings.TrimSpace(req.Alasan),
		TanggalMulai:         tanggalMulai,
		TanggalSelesai:       tanggalSelesai,
		JumlahHariKerja:      jumlahHari,
		DataTambahan:         dataTambahan,
		FormSchemaVersion:    rule.SchemaVersion,
		DurasiNilai:          hasilDurasi.DurasiNilai,
		SatuanDurasi:         string(hasilDurasi.Satuan),
		AlamatSelamaCuti:     strings.TrimSpace(req.AlamatSelamaCuti),
		TeleponSelamaCuti:    strings.TrimSpace(req.TeleponSelamaCuti),
		KodeKlasifikasiSurat: kodeKlasifikasi,
		NomorSuratKeluar:     strings.TrimSpace(req.NomorSuratKeluar),
		NamaInstansi:         namaInstansi,
		TahunSurat:           tahunSurat,
		TanggalSurat:         tanggalSurat,
		SisaN2:               sisaN2,
		SisaN1:               sisaN1,
		SisaN:                sisaN,
		CarryN2:              carryN2,
		CarryN1:              carryN1,
		SisaNRumus:           sisaNRumus,
		Status:               "aktif",
		CreatedBy:            &createdBy,
	}

	var quotaChange *repository.QuotaChange
	if kuota != nil && jenisCuti.Kode != "SAKIT" {
		quotaChange = &repository.QuotaChange{
			PegawaiID: req.PegawaiID, JenisCutiID: req.JenisCutiID, Tahun: tahun, Delta: jumlahHari,
		}
	}

	// --- 13-14. Insert pengajuan + libur + kuota secara atomik ---
	if atomicRepo, ok := s.repo.(atomicPengajuanCutiRepository); ok {
		if err := atomicRepo.CreateAtomic(ctx, pengajuan, liburList, quotaChange); err != nil {
			return nil, mapPengajuanCutiError(err)
		}
	} else {
		if err := s.repo.Create(ctx, pengajuan, liburList); err != nil {
			return nil, mapPengajuanCutiError(err)
		}
		if quotaChange != nil {
			if err := s.kuotaRepo.IncrementTerpakai(ctx, req.PegawaiID, req.JenisCutiID, tahun, jumlahHari); err != nil {
				return nil, mapPengajuanCutiError(err)
			}
		}
	}

	if err := s.simpanLampiranPengajuan(ctx, pengajuan.ID, req.Lampiran, createdBy); err != nil {
		_ = s.Delete(ctx, pengajuan.ID, createdBy)
		return nil, err
	}

	// --- 15. Ambil ulang data ---
	return s.GetByID(ctx, pengajuan.ID)
}

// ==========================================
// 7. GET ALL
// ==========================================
func (s *pengajuanCutiService) GetAll(
	ctx context.Context,
	filter repository.PengajuanCutiFilter,
	page, limit int,
) (*dto.PengajuanCutiListResponse, error) {
	page, limit = normalizePagination(page, limit)
	filter.Limit = limit
	filter.Offset = (page - 1) * limit

	list, total, err := s.repo.FindAll(ctx, filter)
	if err != nil {
		return nil, mapPengajuanCutiError(err)
	}

	items := make([]dto.PengajuanCutiResponse, 0, len(list))
	for _, p := range list {
		resp := s.enrichResponse(ctx, p)
		items = append(items, *resp)
	}

	totalPages := 0
	if total > 0 {
		totalPages = (total + limit - 1) / limit
	}

	return &dto.PengajuanCutiListResponse{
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
func (s *pengajuanCutiService) GetByID(ctx context.Context, id int) (*dto.PengajuanCutiResponse, error) {
	pengajuan, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapPengajuanCutiError(err)
	}

	return s.enrichResponse(ctx, pengajuan), nil
}

// ==========================================
// 9. ENRICH RESPONSE
// ==========================================
func (s *pengajuanCutiService) enrichResponse(
	ctx context.Context,
	p *entity.PengajuanCuti,
) *dto.PengajuanCutiResponse {
	durasiNilai, satuanDurasi, durasiLabel := effectiveDurasiSnapshot(p)
	dataTambahan := p.DataTambahan
	if dataTambahan == nil {
		dataTambahan = map[string]string{}
	}
	tahunSurat := p.TahunSurat
	if tahunSurat == 0 {
		tahunSurat = p.TanggalSurat.Year()
	}
	resp := &dto.PengajuanCutiResponse{
		ID:                   p.ID,
		NomorSuratID:         p.NomorSuratID,
		PegawaiID:            p.PegawaiID,
		JenisCutiID:          p.JenisCutiID,
		Alasan:               p.Alasan,
		TanggalMulai:         p.TanggalMulai.Format("2006-01-02"),
		TanggalSelesai:       p.TanggalSelesai.Format("2006-01-02"),
		JumlahHariKerja:      p.JumlahHariKerja,
		DataTambahan:         dataTambahan,
		FormSchemaVersion:    p.FormSchemaVersion,
		DurasiNilai:          durasiNilai,
		SatuanDurasi:         satuanDurasi,
		DurasiLabel:          durasiLabel,
		AlamatSelamaCuti:     p.AlamatSelamaCuti,
		TeleponSelamaCuti:    p.TeleponSelamaCuti,
		KodeKlasifikasiSurat: p.KodeKlasifikasiSurat,
		NomorSuratKeluar:     p.NomorSuratKeluar,
		NamaInstansi:         p.NamaInstansi,
		TahunSurat:           tahunSurat,
		NomorSuratLengkap:    formatNomorSuratDariKode(p.KodeKlasifikasiSurat, p.NamaInstansi, p.NomorSuratKeluar, tahunSurat),
		TanggalSurat:         p.TanggalSurat.Format("2006-01-02"),
		Status:               p.Status,
		CreatedAt:            p.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:            p.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	// ==========================================
	// ✅ SNAPSHOT DARI DB (bukan hitung ulang)
	// ==========================================
	// Snapshot sisa murni + carry + rumus diambil langsung dari entity
	// (sudah dihitung saat Create, tersimpan di DB)
	resp.SisaN2 = p.SisaN2
	resp.SisaN1 = p.SisaN1
	resp.SisaN = p.SisaN
	resp.CarryN2 = p.CarryN2
	resp.CarryN1 = p.CarryN1
	resp.SisaNRumus = p.SisaNRumus

	// ==========================================
	// Ambil data pegawai
	// ==========================================
	pegawai, err := s.pegawaiRepo.FindByID(ctx, p.PegawaiID)
	if err == nil && pegawai != nil {
		resp.NamaPegawai = pegawai.Nama
		resp.NIP = pegawai.NIP

		// Ambil pegawai lengkap (untuk jabatan, golongan, satker, TMT Jabatan)
		pegawaiLengkap, err := s.pegawaiRepo.FindPegawaiLengkap(ctx, pegawai.ID)
		if err == nil && pegawaiLengkap != nil {
			resp.Jabatan = pegawaiLengkap.JabatanNama
			if resp.Jabatan == "" {
				resp.Jabatan = "-"
			}

			resp.Golongan = pegawaiLengkap.GolonganKodeRuang
			if resp.Golongan == "" {
				resp.Golongan = "-"
			}

			resp.SatuanKerja = pegawaiLengkap.SatuanKerjaNama
			if resp.SatuanKerja == "" {
				resp.SatuanKerja = "-"
			}

			resp.KategoriPegawai = pegawaiLengkap.StatusPegawai
			if resp.KategoriPegawai == "" {
				resp.KategoriPegawai = "-"
			}

			// Masa kerja: NIP (PNS) → fallback TMT Jabatan (PPPK)
			if mk, err := cuti.HitungMasaKerjaDariNIP(pegawai.NIP, p.TanggalSurat); err == nil {
				resp.MasaKerja = mk.Format()
			} else if pegawaiLengkap.TMTJabatan != "" {
				if tmtJabatan, err := time.Parse("2006-01-02", pegawaiLengkap.TMTJabatan); err == nil {
					mk := cuti.HitungMasaKerjaDariTMT(tmtJabatan, p.TanggalSurat)
					resp.MasaKerja = mk.Format()
				} else {
					resp.MasaKerja = "-"
				}
			} else {
				resp.MasaKerja = "-"
			}
		} else {
			// Fallback kalau FindPegawaiLengkap gagal
			if mk, err := cuti.HitungMasaKerjaDariNIP(pegawai.NIP, p.TanggalSurat); err == nil {
				resp.MasaKerja = mk.Format()
			} else {
				resp.MasaKerja = "-"
			}
		}
	}

	// ==========================================
	// Ambil data jenis cuti
	// ==========================================
	jenisCuti, err := s.jenisCutiRepo.FindByID(ctx, p.JenisCutiID)
	if err == nil && jenisCuti != nil {
		resp.KodeJenisCuti = jenisCuti.Kode
		resp.NamaJenisCuti = jenisCuti.Nama
	}

	// ==========================================
	// Ambil tanggal libur & lampiran
	// ==========================================
	liburList, err := s.repo.FindLiburByPengajuanID(ctx, p.ID)
	if err == nil {
		resp.TanggalLibur = make([]dto.PengajuanCutiLiburResponse, 0, len(liburList))
		for _, l := range liburList {
			resp.TanggalLibur = append(resp.TanggalLibur, dto.PengajuanCutiLiburResponse{
				ID:         l.ID,
				Tanggal:    l.Tanggal.Format("2006-01-02"),
				Keterangan: l.Keterangan,
			})
		}
	}
	resp.Lampiran = s.lampiranResponses(ctx, p.ID)

	return resp
}

// ==========================================
// 10. UPDATE
// ==========================================
func (s *pengajuanCutiService) Update(
	ctx context.Context,
	id int,
	req *dto.UpdatePengajuanCutiRequest,
) (*dto.PengajuanCutiResponse, error) {
	// --- 1. Cek pengajuan ada ---
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapPengajuanCutiError(err)
	}

	// ==========================================
	// ✅ SIMPAN nilai LAMA sebelum diubah
	// ==========================================
	jumlahHariLama := existing.JumlahHariKerja
	jenisCutiIDLama := existing.JenisCutiID
	tahunLama := existing.TanggalMulai.Year()

	// --- 2. Parse tanggal ---
	tanggalMulai, err := parseTanggal(req.TanggalMulai)
	if err != nil {
		return nil, apperror.ErrInvalidInput
	}
	tanggalSelesai, err := parseTanggal(req.TanggalSelesai)
	if err != nil {
		return nil, apperror.ErrInvalidInput
	}
	tanggalSurat, err := parseTanggal(req.TanggalSurat)
	if err != nil {
		return nil, apperror.ErrInvalidInput
	}

	if tanggalSelesai.Before(tanggalMulai) {
		return nil, apperror.ErrInvalidInput
	}

	// --- 3. Cek overlap (exclude pengajuan ini) ---
	overlapCount, err := s.repo.CountOverlap(
		ctx,
		existing.PegawaiID,
		tanggalMulai.Format("2006-01-02"),
		tanggalSelesai.Format("2006-01-02"),
		id,
	)
	if err != nil {
		return nil, mapPengajuanCutiError(err)
	}
	if overlapCount > 0 {
		return nil, apperror.NewBadRequest("tanggal cuti bertabrakan dengan pengajuan lain")
	}

	jenisCutiBaru, err := s.jenisCutiRepo.FindByID(ctx, req.JenisCutiID)
	if err != nil {
		return nil, mapPengajuanCutiError(err)
	}
	rule := cuti.CariRule(jenisCutiBaru.Kode)
	dataTambahan, err := rule.ValidateData(req.DataTambahan)
	if err != nil {
		return nil, apperror.NewBadRequest(err.Error())
	}
	if err := s.validasiLampiranUpdate(ctx, id, rule, req.Lampiran); err != nil {
		return nil, err
	}

	// --- 4. Hitung libur & durasi BARU sesuai jenis cuti ---
	liburList, hasilDurasi, err := s.hitungDurasiPengajuan(ctx, rule, tanggalMulai, tanggalSelesai, req.TanggalLibur)
	if err != nil {
		return nil, err
	}
	jumlahHari := hasilDurasi.JumlahHari

	// --- 5. Update field dasar ---
	kodeKlasifikasiDefault, namaInstansiDefault := s.instansiSnapshot(ctx)
	kodeKlasifikasiFallback := existing.KodeKlasifikasiSurat
	if kodeKlasifikasiFallback == "" {
		kodeKlasifikasiFallback = kodeKlasifikasiDefault
	}
	kodeKlasifikasi := resolveKodeKlasifikasiSurat(req.KodeKlasifikasiSurat, kodeKlasifikasiFallback)
	tahunSuratFallback := existing.TahunSurat
	if tahunSuratFallback == 0 {
		tahunSuratFallback = tanggalSurat.Year()
	}
	tahunSurat, err := resolveTahunSurat(req.TahunSurat, tahunSuratFallback)
	if err != nil {
		return nil, err
	}
	namaInstansi := existing.NamaInstansi
	if namaInstansi == "" {
		namaInstansi = namaInstansiDefault
	}

	existing.JenisCutiID = req.JenisCutiID
	existing.Alasan = strings.TrimSpace(req.Alasan)
	existing.TanggalMulai = tanggalMulai
	existing.TanggalSelesai = tanggalSelesai
	existing.JumlahHariKerja = jumlahHari
	existing.DataTambahan = dataTambahan
	existing.FormSchemaVersion = rule.SchemaVersion
	existing.DurasiNilai = hasilDurasi.DurasiNilai
	existing.SatuanDurasi = string(hasilDurasi.Satuan)
	existing.AlamatSelamaCuti = strings.TrimSpace(req.AlamatSelamaCuti)
	existing.TeleponSelamaCuti = strings.TrimSpace(req.TeleponSelamaCuti)
	existing.KodeKlasifikasiSurat = kodeKlasifikasi
	existing.NomorSuratKeluar = strings.TrimSpace(req.NomorSuratKeluar)
	existing.NamaInstansi = namaInstansi
	existing.TahunSurat = tahunSurat
	existing.TanggalSurat = tanggalSurat

	// ==========================================
	// ✅ FIX UTAMA: SUSUN PERUBAHAN KUOTA
	// ==========================================
	jenisCutiLama, _ := s.jenisCutiRepo.FindByID(ctx, jenisCutiIDLama)

	lamaPakaiKuota := jenisCutiLama != nil && jenisCutiLama.Kode != "SAKIT"
	baruPakaiKuota := jenisCutiBaru != nil && jenisCutiBaru.Kode != "SAKIT"

	tahun := tanggalMulai.Year()
	changes := make([]repository.QuotaChange, 0, 2)

	// ── Skenario 1: Lama & baru sama-sama pakai kuota ──
	if lamaPakaiKuota && baruPakaiKuota {
		if jenisCutiIDLama == req.JenisCutiID && tahunLama == tahun {
			if jumlahHariLama != jumlahHari {
				changes = append(changes, repository.QuotaChange{
					PegawaiID: existing.PegawaiID, JenisCutiID: req.JenisCutiID, Tahun: tahun,
					Delta: jumlahHari - jumlahHariLama,
				})
			}
		} else {
			changes = append(changes,
				repository.QuotaChange{PegawaiID: existing.PegawaiID, JenisCutiID: jenisCutiIDLama, Tahun: tahunLama, Delta: -jumlahHariLama},
				repository.QuotaChange{PegawaiID: existing.PegawaiID, JenisCutiID: req.JenisCutiID, Tahun: tahun, Delta: jumlahHari},
			)
		}
	}
	// ── Skenario 2: Lama pakai kuota, baru tidak ──
	if lamaPakaiKuota && !baruPakaiKuota {
		changes = append(changes, repository.QuotaChange{PegawaiID: existing.PegawaiID, JenisCutiID: jenisCutiIDLama, Tahun: tahunLama, Delta: -jumlahHariLama})
	}
	// ── Skenario 3: Lama tidak, baru pakai ──
	if !lamaPakaiKuota && baruPakaiKuota {
		changes = append(changes, repository.QuotaChange{PegawaiID: existing.PegawaiID, JenisCutiID: req.JenisCutiID, Tahun: tahun, Delta: jumlahHari})
	}

	atomicRepo, isAtomic := s.repo.(atomicPengajuanCutiRepository)
	if !isAtomic {
		for _, c := range changes {
			var applyErr error
			if c.Delta > 0 {
				applyErr = s.kuotaRepo.IncrementTerpakai(ctx, c.PegawaiID, c.JenisCutiID, c.Tahun, c.Delta)
			} else {
				applyErr = s.kuotaRepo.DecrementTerpakai(ctx, c.PegawaiID, c.JenisCutiID, c.Tahun, -c.Delta)
			}
			if applyErr != nil {
				return nil, mapPengajuanCutiError(applyErr)
			}
		}
	}

	// --- Hitung snapshot berdasarkan kuota setelah perubahan ---
	kuota, _ := s.kuotaRepo.FindByPegawaiJenisTahun(ctx, existing.PegawaiID, existing.JenisCutiID, tahun)
	kuotaN1, _ := s.kuotaRepo.FindByPegawaiJenisTahun(ctx, existing.PegawaiID, existing.JenisCutiID, tahun-1)
	kuotaN2, _ := s.kuotaRepo.FindByPegawaiJenisTahun(ctx, existing.PegawaiID, existing.JenisCutiID, tahun-2)
	if isAtomic {
		applyQuotaToSnapshot(kuota, changes)
		applyQuotaToSnapshot(kuotaN1, changes)
		applyQuotaToSnapshot(kuotaN2, changes)
	}

	sisaN2, sisaN1, sisaN, carryN2, carryN1, sisaNRumus := hitungSnapshotKuota(kuotaN2, kuotaN1, kuota)
	existing.SisaN2 = sisaN2
	existing.SisaN1 = sisaN1
	existing.SisaN = sisaN
	existing.CarryN2 = carryN2
	existing.CarryN1 = carryN1
	existing.SisaNRumus = sisaNRumus

	// --- 6. Update pengajuan + kuota secara atomik ---
	if isAtomic {
		if err := atomicRepo.UpdateAtomic(ctx, existing, liburList, changes); err != nil {
			return nil, mapPengajuanCutiError(err)
		}
	} else if err := s.repo.Update(ctx, existing, liburList); err != nil {
		return nil, mapPengajuanCutiError(err)
	}

	if err := s.simpanLampiranPengajuan(ctx, id, req.Lampiran, 0); err != nil {
		return nil, err
	}

	// --- 7. Ambil ulang data ---
	return s.GetByID(ctx, id)
}

// ==========================================
// 11. DELETE (soft delete)
// ==========================================
func (s *pengajuanCutiService) Delete(ctx context.Context, id, deletedBy int) error {
	// --- 1. Cek ada ---
	pengajuan, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return mapPengajuanCutiError(err)
	}

	tahun := pengajuan.TanggalMulai.Year()

	// --- 2. Implementasi atomik (repository nyata) ---
	if atomicRepo, ok := s.repo.(atomicPengajuanCutiRepository); ok {
		jenisCuti, err := s.jenisCutiRepo.FindByID(ctx, pengajuan.JenisCutiID)
		var quota *repository.QuotaChange
		if err == nil && jenisCuti != nil && jenisCuti.Kode != "SAKIT" {
			quota = &repository.QuotaChange{
				PegawaiID: pengajuan.PegawaiID, JenisCutiID: pengajuan.JenisCutiID,
				Tahun: tahun, Delta: -pengajuan.JumlahHariKerja,
			}
		}
		if err := atomicRepo.SoftDeleteAtomic(ctx, id, deletedBy, quota); err != nil {
			return mapPengajuanCutiError(err)
		}
		return nil
	}

	// --- 3. Fallback untuk repository non-atomik (mock/legacy) ---
	if err := s.repo.SoftDelete(ctx, id, deletedBy); err != nil {
		return mapPengajuanCutiError(err)
	}
	jenisCuti, err := s.jenisCutiRepo.FindByID(ctx, pengajuan.JenisCutiID)
	if err == nil && jenisCuti != nil && jenisCuti.Kode != "SAKIT" {
		if err := s.kuotaRepo.DecrementTerpakai(ctx, pengajuan.PegawaiID, pengajuan.JenisCutiID, tahun, pengajuan.JumlahHariKerja); err != nil {
			return mapPengajuanCutiError(err)
		}
	}
	return nil
}

// ==========================================
// 12. HELPER: KOMPONEN & FORMAT NOMOR SURAT
// ==========================================
func (s *pengajuanCutiService) instansiSnapshot(ctx context.Context) (kodeKlasifikasi, namaInstansi string) {
	if s.instansi == nil {
		return "", ""
	}
	instansi, err := s.instansi.GetEntity(ctx)
	if err != nil || instansi == nil {
		return "", ""
	}
	return strings.TrimSpace(instansi.KodeKlasifikasiSurat), strings.ToUpper(strings.TrimSpace(instansi.KodeInstansiSurat))
}

func resolveKodeKlasifikasiSurat(input *string, fallback string) string {
	if input != nil {
		if v := strings.TrimSpace(*input); v != "" {
			return v
		}
	}
	return strings.TrimSpace(fallback)
}

func resolveTahunSurat(input *int, fallback int) (int, error) {
	tahun := fallback
	if input != nil {
		tahun = *input
	}
	if tahun < 1900 || tahun > 2200 {
		return 0, apperror.NewBadRequest("tahun surat harus antara 1900 dan 2200")
	}
	return tahun, nil
}

func formatNomorSuratDariKode(kodeKlasifikasi, kodeInstansi, nomorUrut string, tahun int) string {
	nomorDisplay := strings.TrimSpace(nomorUrut)
	if nomorDisplay == "" {
		nomorDisplay = "..........."
	}
	parts := make([]string, 0, 4)
	if v := strings.TrimSpace(kodeKlasifikasi); v != "" {
		parts = append(parts, v)
	}
	parts = append(parts, nomorDisplay)
	if v := strings.ToUpper(strings.TrimSpace(kodeInstansi)); v != "" {
		parts = append(parts, v)
	}
	parts = append(parts, fmt.Sprintf("%d", tahun))
	return strings.Join(parts, "/")
}

// ==========================================
// 13. HELPER: AMBIL PEGAWAI_ID DARI USER
// ==========================================
//
// Dipakai untuk validasi role di handler:
//   - Admin       → boleh ajukan untuk siapa saja
//   - Non-admin   → hanya boleh ajukan untuk diri sendiri
//
// Cara: user_id → user.pegawai_id
func (s *pengajuanCutiService) GetPegawaiIDByUserID(
	ctx context.Context,
	userID int,
) (int, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return 0, mapPengajuanCutiError(err)
	}
	return user.PegawaiID, nil
}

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
	"si-pesona-backend/internal/utils/nomorurut"
	"si-pesona-backend/internal/utils/tanggalwita"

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
type CutiActor struct {
	UserID    int
	PegawaiID int
	Role      string
}

type PengajuanCutiService interface {
	Create(ctx context.Context, req *dto.CreatePengajuanCutiRequest, createdBy int) (*dto.PengajuanCutiResponse, error)
	GetAll(ctx context.Context, filter repository.PengajuanCutiFilter, page, limit int) (*dto.PengajuanCutiListResponse, error)
	GetByID(ctx context.Context, id int) (*dto.PengajuanCutiResponse, error)
	Update(ctx context.Context, id int, req *dto.UpdatePengajuanCutiRequest) (*dto.PengajuanCutiResponse, error)
	Delete(ctx context.Context, id, deletedBy int) error
	Submit(ctx context.Context, id int, req *dto.SubmitDokumenRequest, actor CutiActor) (*dto.PengajuanCutiResponse, error)
	ReturnToDraft(ctx context.Context, id int, req *dto.ReturnDokumenRequest, actor CutiActor) (*dto.PengajuanCutiResponse, error)
	Publish(ctx context.Context, id int, req *dto.PublishNomorSuratRequest, actor CutiActor) (*dto.PengajuanCutiResponse, error)
	Cancel(ctx context.Context, id int, req *dto.BatalDokumenRequest, actor CutiActor) (*dto.PengajuanCutiResponse, error)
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
	if errors.Is(err, repository.ErrNomorManualWajib) {
		return apperror.NewBadRequest("mode manual wajib mengisi nomor urut saat menerbitkan")
	}
	if errors.Is(err, repository.ErrInvalidNomorSuratState) {
		return apperror.NewConflict("status pengajuan cuti tidak mengizinkan aksi ini")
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
	pegawai, err := s.pegawaiRepo.FindByID(ctx, req.PegawaiID)
	if err != nil {
		return nil, mapPengajuanCutiError(err)
	}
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
	liburList, hasilDurasi, err := s.hitungDurasiPengajuan(ctx, rule, tanggalMulai, tanggalSelesai, req.TanggalLibur)
	if err != nil {
		return nil, err
	}
	kodeKlasifikasiDefault, namaInstansi := s.instansiSnapshot(ctx)
	kodeKlasifikasi := resolveKodeKlasifikasiSurat(req.KodeKlasifikasiSurat, kodeKlasifikasiDefault)
	tahunSurat := tanggalwita.Normalize(tanggalSurat).Year()
	if tahunSurat < 1900 || tahunSurat > 2200 {
		return nil, apperror.NewBadRequest("tahun surat harus antara 1900 dan 2200")
	}
	pengajuan := &entity.PengajuanCuti{
		PegawaiID:            req.PegawaiID,
		JenisCutiID:          req.JenisCutiID,
		Alasan:               strings.TrimSpace(req.Alasan),
		TanggalMulai:         tanggalMulai,
		TanggalSelesai:       tanggalSelesai,
		JumlahHariKerja:      hasilDurasi.JumlahHari,
		DataTambahan:         dataTambahan,
		FormSchemaVersion:    rule.SchemaVersion,
		DurasiNilai:          hasilDurasi.DurasiNilai,
		SatuanDurasi:         string(hasilDurasi.Satuan),
		AlamatSelamaCuti:     strings.TrimSpace(req.AlamatSelamaCuti),
		TeleponSelamaCuti:    strings.TrimSpace(req.TeleponSelamaCuti),
		KodeKlasifikasiSurat: kodeKlasifikasi,
		NomorSuratKeluar:     "",
		NamaInstansi:         namaInstansi,
		TahunSurat:           tahunSurat,
		TanggalSurat:         tanggalSurat,
		Status:               "draft",
		AlasanAudit:          strings.TrimSpace(req.AlasanAudit),
		CreatedBy:            &createdBy,
	}
	if err := s.repo.Create(ctx, pengajuan, liburList); err != nil {
		return nil, mapPengajuanCutiError(err)
	}
	if err := s.simpanLampiranPengajuan(ctx, pengajuan.ID, req.Lampiran, createdBy); err != nil {
		_ = s.repo.SoftDelete(ctx, pengajuan.ID, createdBy)
		return nil, err
	}
	_ = pegawai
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
		NomorUrutFormatted:   nomorUrutFormattedDariKomponen(p.NomorSuratKeluar),
		TanggalSurat:         p.TanggalSurat.Format("2006-01-02"),
		Status:               p.Status,
		AlasanBatal:          p.AlasanBatal,
		AlasanAudit:          p.AlasanAudit,
		SubmittedAt:          formatOptionalTime(p.SubmittedAt),
		SubmittedBy:          p.SubmittedBy,
		CatatanRevisi:        p.CatatanRevisi,
		PublishedAt:          formatOptionalTime(p.PublishedAt),
		PublishedBy:          p.PublishedBy,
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
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapPengajuanCutiError(err)
	}
	if existing.Status != "draft" {
		return nil, apperror.NewConflict("hanya pengajuan cuti draft yang dapat diubah")
	}
	if existing.SubmittedAt != nil {
		return nil, apperror.NewConflict("draft yang sudah diajukan terkunci; minta operator mengembalikan ke draft")
	}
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
	jenisCuti, err := s.jenisCutiRepo.FindByID(ctx, req.JenisCutiID)
	if err != nil {
		return nil, mapPengajuanCutiError(err)
	}
	rule := cuti.CariRule(jenisCuti.Kode)
	dataTambahan, err := rule.ValidateData(req.DataTambahan)
	if err != nil {
		return nil, apperror.NewBadRequest(err.Error())
	}
	if err := s.validasiLampiranUpdate(ctx, id, rule, req.Lampiran); err != nil {
		return nil, err
	}
	liburList, hasilDurasi, err := s.hitungDurasiPengajuan(ctx, rule, tanggalMulai, tanggalSelesai, req.TanggalLibur)
	if err != nil {
		return nil, err
	}
	kodeKlasifikasiDefault, namaInstansiDefault := s.instansiSnapshot(ctx)
	kodeKlasifikasiFallback := existing.KodeKlasifikasiSurat
	if kodeKlasifikasiFallback == "" {
		kodeKlasifikasiFallback = kodeKlasifikasiDefault
	}
	existing.JenisCutiID = req.JenisCutiID
	existing.Alasan = strings.TrimSpace(req.Alasan)
	existing.TanggalMulai = tanggalMulai
	existing.TanggalSelesai = tanggalSelesai
	existing.JumlahHariKerja = hasilDurasi.JumlahHari
	existing.DataTambahan = dataTambahan
	existing.FormSchemaVersion = rule.SchemaVersion
	existing.DurasiNilai = hasilDurasi.DurasiNilai
	existing.SatuanDurasi = string(hasilDurasi.Satuan)
	existing.AlamatSelamaCuti = strings.TrimSpace(req.AlamatSelamaCuti)
	existing.TeleponSelamaCuti = strings.TrimSpace(req.TeleponSelamaCuti)
	existing.KodeKlasifikasiSurat = resolveKodeKlasifikasiSurat(req.KodeKlasifikasiSurat, kodeKlasifikasiFallback)
	if existing.NamaInstansi == "" {
		existing.NamaInstansi = namaInstansiDefault
	}
	existing.TahunSurat = tanggalwita.Normalize(tanggalSurat).Year()
	existing.TanggalSurat = tanggalSurat
	existing.AlasanAudit = strings.TrimSpace(req.AlasanAudit)
	existing.Status = "draft"
	existing.NomorSuratKeluar = ""
	existing.NomorSuratID = nil
	if err := s.repo.Update(ctx, existing, liburList); err != nil {
		return nil, mapPengajuanCutiError(err)
	}
	if err := s.simpanLampiranPengajuan(ctx, id, req.Lampiran, 0); err != nil {
		return nil, err
	}
	return s.GetByID(ctx, id)
}

func (s *pengajuanCutiService) Delete(ctx context.Context, id, deletedBy int) error {
	pengajuan, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return mapPengajuanCutiError(err)
	}
	if pengajuan.Status != "draft" {
		return apperror.NewConflict("hanya pengajuan cuti draft yang dapat dihapus; gunakan pembatalan untuk cuti aktif")
	}
	if pengajuan.SubmittedAt != nil {
		return apperror.NewConflict("draft yang sudah diajukan tidak dapat dihapus")
	}
	if err := s.repo.SoftDelete(ctx, id, deletedBy); err != nil {
		return mapPengajuanCutiError(err)
	}
	return nil
}

func (s *pengajuanCutiService) Submit(ctx context.Context, id int, req *dto.SubmitDokumenRequest, actor CutiActor) (*dto.PengajuanCutiResponse, error) {
	if !canMutateDraftRole(actor.Role) {
		return nil, apperror.ErrForbidden
	}
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapPengajuanCutiError(err)
	}
	if p.Status != "draft" {
		return nil, apperror.NewConflict("hanya draft yang dapat diajukan")
	}
	if p.SubmittedAt != nil {
		return nil, apperror.NewConflict("draft sudah diajukan")
	}
	if isPegawai(actor.Role) && (actor.PegawaiID <= 0 || p.PegawaiID != actor.PegawaiID) {
		return nil, apperror.ErrForbidden
	}
	alasan := strings.TrimSpace(p.AlasanAudit)
	if req != nil && strings.TrimSpace(req.AlasanAudit) != "" {
		alasan = strings.TrimSpace(req.AlasanAudit)
	}
	decision := EvaluateTemporal(p.TanggalSurat, nil)
	if decision.NeedsAuditReason() && alasan == "" {
		return nil, apperror.NewBadRequest("alasan_audit wajib diisi untuk backdate atau penugasan susulan")
	}
	repo, ok := s.repo.(interface {
		SubmitDraft(context.Context, int, int, string) error
	})
	if !ok {
		return nil, apperror.ErrServiceUnavailable
	}
	if err := repo.SubmitDraft(ctx, id, actor.UserID, alasan); err != nil {
		return nil, mapPengajuanCutiError(err)
	}
	return s.GetByID(ctx, id)
}

func (s *pengajuanCutiService) ReturnToDraft(ctx context.Context, id int, req *dto.ReturnDokumenRequest, actor CutiActor) (*dto.PengajuanCutiResponse, error) {
	if !canPublishRole(actor.Role) {
		return nil, apperror.ErrForbidden
	}
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapPengajuanCutiError(err)
	}
	if p.Status != "draft" || p.SubmittedAt == nil {
		return nil, apperror.NewConflict("hanya draft yang sudah diajukan yang dapat dikembalikan")
	}
	catatan := ""
	if req != nil {
		catatan = strings.TrimSpace(req.CatatanRevisi)
	}
	if catatan == "" {
		return nil, apperror.NewBadRequest("catatan_revisi wajib diisi")
	}
	repo, ok := s.repo.(interface {
		ReturnDraft(context.Context, int, int, string) error
	})
	if !ok {
		return nil, apperror.ErrServiceUnavailable
	}
	if err := repo.ReturnDraft(ctx, id, actor.UserID, catatan); err != nil {
		return nil, mapPengajuanCutiError(err)
	}
	return s.GetByID(ctx, id)
}

func (s *pengajuanCutiService) Publish(ctx context.Context, id int, req *dto.PublishNomorSuratRequest, actor CutiActor) (*dto.PengajuanCutiResponse, error) {
	if !canPublishRole(actor.Role) {
		return nil, apperror.ErrForbidden
	}
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapPengajuanCutiError(err)
	}
	if p.Status != "draft" {
		return nil, apperror.NewConflict("hanya draft cuti yang dapat diterbitkan")
	}
	alasan := strings.TrimSpace(p.AlasanAudit)
	if req != nil && strings.TrimSpace(req.AlasanAudit) != "" {
		alasan = strings.TrimSpace(req.AlasanAudit)
	}
	decision, err := validateTemporalPublish(actor.Role, p.TanggalSurat, nil, alasan)
	if err != nil {
		return nil, err
	}
	overlap, err := s.repo.CountOverlap(ctx, p.PegawaiID, p.TanggalMulai.Format("2006-01-02"), p.TanggalSelesai.Format("2006-01-02"), p.ID)
	if err != nil {
		return nil, mapPengajuanCutiError(err)
	}
	if overlap > 0 {
		return nil, apperror.NewBadRequest("tanggal cuti bertabrakan dengan pengajuan lain yang sudah aktif")
	}
	jenisCuti, err := s.jenisCutiRepo.FindByID(ctx, p.JenisCutiID)
	if err != nil {
		return nil, mapPengajuanCutiError(err)
	}
	tahun := p.TanggalMulai.Year()
	var quotaChange *repository.QuotaChange
	var kuotaSetelah *entity.KuotaCuti
	if jenisCuti.Kode != "SAKIT" {
		kuota, err := s.pastikanKuotaCuti(ctx, p.PegawaiID, p.JenisCutiID, jenisCuti, tahun)
		if err != nil {
			return nil, err
		}
		totalTersedia := kuota.KuotaAwal + kuota.CarryOverN1 + kuota.CarryOverN2 - kuota.Terpakai
		if totalTersedia < 0 {
			totalTersedia = 0
		}
		if totalTersedia < p.JumlahHariKerja {
			return nil, apperror.NewBadRequest(fmt.Sprintf("kuota tidak cukup: sisa %d hari, diminta %d hari", totalTersedia, p.JumlahHariKerja))
		}
		quotaChange = &repository.QuotaChange{PegawaiID: p.PegawaiID, JenisCutiID: p.JenisCutiID, Tahun: tahun, Delta: p.JumlahHariKerja}
		cp := *kuota
		cp.Terpakai += p.JumlahHariKerja
		kuotaSetelah = &cp
	} else {
		kuotaSetelah, _ = s.kuotaRepo.FindByPegawaiJenisTahun(ctx, p.PegawaiID, p.JenisCutiID, tahun)
	}
	kuotaN1, _ := s.kuotaRepo.FindByPegawaiJenisTahun(ctx, p.PegawaiID, p.JenisCutiID, tahun-1)
	kuotaN2, _ := s.kuotaRepo.FindByPegawaiJenisTahun(ctx, p.PegawaiID, p.JenisCutiID, tahun-2)
	p.SisaN2, p.SisaN1, p.SisaN, p.CarryN2, p.CarryN1, p.SisaNRumus = hitungSnapshotKuota(kuotaN2, kuotaN1, kuotaSetelah)
	var manual *int
	if req != nil && strings.TrimSpace(req.NomorUrut) != "" {
		v, parseErr := nomorurut.Parse(req.NomorUrut)
		if parseErr != nil {
			return nil, apperror.NewBadRequest("nomor urut tidak valid")
		}
		manual = &v
	}
	repo, ok := s.repo.(interface {
		PublishDraft(context.Context, *entity.PengajuanCuti, *repository.QuotaChange, *int, int, string, bool, bool) error
	})
	if !ok {
		return nil, apperror.ErrServiceUnavailable
	}
	if err := repo.PublishDraft(ctx, p, quotaChange, manual, actor.UserID, alasan, decision.IsBackdate, decision.IsSusulan); err != nil {
		return nil, mapPengajuanCutiError(err)
	}
	return s.GetByID(ctx, id)
}

func (s *pengajuanCutiService) Cancel(ctx context.Context, id int, req *dto.BatalDokumenRequest, actor CutiActor) (*dto.PengajuanCutiResponse, error) {
	if !canPublishRole(actor.Role) {
		return nil, apperror.ErrForbidden
	}
	alasan := ""
	if req != nil {
		alasan = strings.TrimSpace(req.AlasanBatal)
	}
	if alasan == "" {
		return nil, apperror.NewBadRequest("alasan_batal wajib diisi")
	}
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapPengajuanCutiError(err)
	}
	if p.Status != "aktif" {
		return nil, apperror.NewConflict("hanya cuti aktif yang dapat dibatalkan")
	}
	jenisCuti, _ := s.jenisCutiRepo.FindByID(ctx, p.JenisCutiID)
	var quota *repository.QuotaChange
	if jenisCuti != nil && jenisCuti.Kode != "SAKIT" {
		quota = &repository.QuotaChange{PegawaiID: p.PegawaiID, JenisCutiID: p.JenisCutiID, Tahun: p.TanggalMulai.Year(), Delta: -p.JumlahHariKerja}
	}
	repo, ok := s.repo.(interface {
		CancelActive(context.Context, int, int, string, *repository.QuotaChange) error
	})
	if !ok {
		return nil, apperror.ErrServiceUnavailable
	}
	if err := repo.CancelActive(ctx, id, actor.UserID, alasan, quota); err != nil {
		return nil, mapPengajuanCutiError(err)
	}
	return s.GetByID(ctx, id)
}

// ==========================================
// 12. HELPER: KOMPONEN & FORMAT NOMOR SURAT
// ==========================================
func (s *pengajuanCutiService) pastikanKuotaCuti(ctx context.Context, pegawaiID, jenisCutiID int, jenisCuti *entity.JenisCuti, tahun int) (*entity.KuotaCuti, error) {
	kuota, err := s.kuotaRepo.FindByPegawaiJenisTahun(ctx, pegawaiID, jenisCutiID, tahun)
	if err == nil && kuota != nil {
		return kuota, nil
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, mapPengajuanCutiError(err)
	}
	kategori := "PNS"
	if lengkap, err := s.pegawaiRepo.FindPegawaiLengkap(ctx, pegawaiID); err == nil && lengkap != nil {
		if k := strings.ToUpper(strings.TrimSpace(lengkap.GolonganKategori)); k != "" {
			kategori = k
		}
	}
	defaultKuota := 12
	if list, err := s.jenisCutiRepo.FindKuotaByJenisCutiID(ctx, jenisCutiID); err == nil {
		found := false
		for _, k := range list {
			if strings.EqualFold(k.KategoriPegawai, kategori) {
				defaultKuota = k.KuotaDefault
				found = true
				break
			}
		}
		if !found {
			for _, k := range list {
				if strings.EqualFold(k.KategoriPegawai, "PNS") {
					defaultKuota = k.KuotaDefault
					break
				}
			}
		}
	}
	var carryN1, carryN2 int
	if k, err := s.kuotaRepo.FindByPegawaiJenisTahun(ctx, pegawaiID, jenisCutiID, tahun-1); err == nil && k != nil {
		sisa := k.KuotaAwal + k.CarryOverN1 + k.CarryOverN2 - k.Terpakai
		if sisa > 0 {
			carryN1 = sisa
			if carryN1 > MaxCarryOver {
				carryN1 = MaxCarryOver
			}
		}
	}
	if k, err := s.kuotaRepo.FindByPegawaiJenisTahun(ctx, pegawaiID, jenisCutiID, tahun-2); err == nil && k != nil {
		sisa := k.KuotaAwal + k.CarryOverN1 + k.CarryOverN2 - k.Terpakai
		if sisa > 0 {
			carryN2 = sisa
			if carryN2 > MaxCarryOver {
				carryN2 = MaxCarryOver
			}
		}
	}
	newKuota := &entity.KuotaCuti{
		PegawaiID: pegawaiID, JenisCutiID: jenisCutiID, Tahun: tahun,
		KuotaAwal: defaultKuota, CarryOverN1: carryN1, CarryOverN2: carryN2, Terpakai: 0,
	}
	if err := s.kuotaRepo.CreateBatch(ctx, []*entity.KuotaCuti{newKuota}); err != nil {
		return nil, mapPengajuanCutiError(err)
	}
	kuota, err = s.kuotaRepo.FindByPegawaiJenisTahun(ctx, pegawaiID, jenisCutiID, tahun)
	if err != nil {
		return nil, mapPengajuanCutiError(err)
	}
	_ = jenisCuti
	return kuota, nil
}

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

func nomorUrutFormattedDariKomponen(nomor string) string {
	raw := strings.TrimSpace(nomor)
	if raw == "" {
		return ""
	}
	if v, err := nomorurut.Parse(raw); err == nil {
		return nomorurut.Format(v)
	}
	return ""
}

func formatNomorSuratDariKode(kodeKlasifikasi, kodeInstansi, nomorUrut string, tahun int) string {
	nomorDisplay := strings.TrimSpace(nomorUrut)
	if nomorDisplay == "" {
		nomorDisplay = "..........."
	} else if v, err := nomorurut.Parse(nomorDisplay); err == nil {
		nomorDisplay = nomorurut.Format(v)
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

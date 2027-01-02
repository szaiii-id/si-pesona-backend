package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/docgen"
	"si-pesona-backend/internal/dokumen"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/platform/converter"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/utils/imageutil"
	"si-pesona-backend/internal/utils/nomorurut"

	"github.com/jackc/pgx/v5"
)

const (
	bundleMaxBytes       = int64(100 << 20)
	bundleMaxPages       = 200
	bundleConvertTimeout = 60 * time.Second
	bundleTotalTimeout   = 120 * time.Second
	maxBuktiFileSize     = int64(10 << 20)
)

var pdfPagePattern = regexp.MustCompile(`/Type\s*/Page\b`)

type BundleSPJResult struct {
	Filename  string
	FilePath  string
	TempDir   string
	PageCount int
	SizeBytes int64
}

func (r *BundleSPJResult) Cleanup() {
	if r != nil && r.TempDir != "" {
		_ = os.RemoveAll(r.TempDir)
	}
}

type BundleSPJService interface {
	CheckSppd(ctx context.Context, sppdID int64, actor SppdActor) (*dto.BundleSPJCheckResponse, error)
	CheckSpt(ctx context.Context, sptID int64, actor SppdActor) (*dto.BundleSPJCheckResponse, error)
	GenerateSppd(ctx context.Context, sppdID int64, actor SppdActor) (*BundleSPJResult, error)
	GenerateSpt(ctx context.Context, sptID int64, actor SppdActor) (*BundleSPJResult, error)
}

type bundleSPJService struct {
	sptRepo      repository.SuratTugasRepository
	sppdRepo     repository.SppdRepository
	rincianRepo  repository.RincianBiayaRepository
	kwitansiRepo repository.KwitansiRepository
	buktiRepo    repository.BuktiPerjalananRepository
	laporanRepo  repository.LaporanPDRepository
	auditRepo    repository.AuditDokumenRepository
	instansi     InstansiProvider
	converter    converter.BundleConverter
	uploadDir    string
}

func NewBundleSPJService(
	sptRepo repository.SuratTugasRepository,
	sppdRepo repository.SppdRepository,
	rincianRepo repository.RincianBiayaRepository,
	kwitansiRepo repository.KwitansiRepository,
	buktiRepo repository.BuktiPerjalananRepository,
	laporanRepo repository.LaporanPDRepository,
	auditRepo repository.AuditDokumenRepository,
	instansi InstansiProvider,
	uploadDir string,
	conv converter.BundleConverter,
) BundleSPJService {
	if strings.TrimSpace(uploadDir) == "" {
		uploadDir = "uploads"
	}
	return &bundleSPJService{
		sptRepo: sptRepo, sppdRepo: sppdRepo, rincianRepo: rincianRepo,
		kwitansiRepo: kwitansiRepo, buktiRepo: buktiRepo, laporanRepo: laporanRepo,
		auditRepo: auditRepo, instansi: instansi, converter: conv, uploadDir: uploadDir,
	}
}

type bundlePlan struct {
	unit      string
	id        int64
	spt       *entity.SuratTugas
	sppds     []*entity.Sppd
	rincians  map[int64]*entity.SppdRincianBiaya
	kwitansis map[int64]*entity.Kwitansi
	bukti     map[int64][]*entity.BuktiPerjalanan
	laporan   *entity.LaporanPD
	check     dto.BundleSPJCheckResponse
}

func bundleAddItem(plan *bundlePlan, kode, label, status, pesan string) {
	plan.check.Items = append(plan.check.Items, dto.BundleSPJCheckItem{
		Kode: kode, Label: label, Status: status, Pesan: pesan,
	})
}

func bundleHasError(plan *bundlePlan) bool {
	for _, it := range plan.check.Items {
		if it.Status == "error" {
			return true
		}
	}
	return false
}

func bundleNomorSPPD(sp *entity.Sppd) string {
	if sp == nil {
		return ""
	}
	if v := strings.TrimSpace(sp.NomorLengkap); v != "" {
		return v
	}
	if sp.NomorUrut != nil {
		return nomorurut.Format(*sp.NomorUrut)
	}
	return fmt.Sprintf("#%d", sp.ID)
}

func bundleNomorSPT(spt *entity.SuratTugas) string {
	if spt == nil {
		return ""
	}
	if spt.NomorSurat != nil {
		if v := strings.TrimSpace(*spt.NomorSurat); v != "" {
			return v
		}
	}
	if spt.NomorUrut != nil {
		return nomorurut.Format(*spt.NomorUrut)
	}
	return fmt.Sprintf("#%d", spt.ID)
}

func bundleFilename(unit string, nomorUrut *int, id int64, tahun int) string {
	prefix := "SPJ_SPPD"
	if unit == "spt" {
		prefix = "SPJ_SPT"
	}
	if nomorUrut != nil && *nomorUrut > 0 {
		return fmt.Sprintf("%s_%s_%d.pdf", prefix, nomorurut.Format(*nomorUrut), tahun)
	}
	return fmt.Sprintf("%s_%d_%d.pdf", prefix, id, tahun)
}

func (s *bundleSPJService) getInstansi(ctx context.Context) (*entity.PengaturanInstansi, error) {
	if s.instansi == nil {
		return &entity.PengaturanInstansi{}, nil
	}
	inst, err := s.instansi.GetEntity(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, apperror.ErrNotFound) {
			return &entity.PengaturanInstansi{}, nil
		}
		return nil, err
	}
	if inst == nil {
		return &entity.PengaturanInstansi{}, nil
	}
	return inst, nil
}

func (s *bundleSPJService) readLogo(ctx context.Context) []byte {
	if s.instansi == nil {
		return nil
	}
	data, err := s.instansi.ReadLogo(ctx)
	if err != nil {
		return nil
	}
	return data
}

func (s *bundleSPJService) CheckSppd(ctx context.Context, sppdID int64, actor SppdActor) (*dto.BundleSPJCheckResponse, error) {
	if !actor.CanRead() {
		return nil, apperror.ErrForbidden
	}
	plan, err := s.buildSppdPlan(ctx, sppdID)
	if err != nil {
		return nil, err
	}
	return &plan.check, nil
}

func (s *bundleSPJService) CheckSpt(ctx context.Context, sptID int64, actor SppdActor) (*dto.BundleSPJCheckResponse, error) {
	if !actor.CanRead() {
		return nil, apperror.ErrForbidden
	}
	plan, err := s.buildSptPlan(ctx, sptID)
	if err != nil {
		return nil, err
	}
	return &plan.check, nil
}

func (s *bundleSPJService) GenerateSppd(ctx context.Context, sppdID int64, actor SppdActor) (*BundleSPJResult, error) {
	if !actor.CanRead() {
		return nil, apperror.ErrForbidden
	}
	ctx, cancel := context.WithTimeout(ctx, bundleTotalTimeout)
	defer cancel()
	plan, err := s.buildSppdPlan(ctx, sppdID)
	if err != nil {
		return nil, err
	}
	if !plan.check.Siap {
		return nil, apperror.NewUnprocessable("Bundel SPJ belum lengkap", plan.check)
	}
	return s.generatePlan(ctx, plan, actor)
}

func (s *bundleSPJService) GenerateSpt(ctx context.Context, sptID int64, actor SppdActor) (*BundleSPJResult, error) {
	if !actor.CanRead() {
		return nil, apperror.ErrForbidden
	}
	ctx, cancel := context.WithTimeout(ctx, bundleTotalTimeout)
	defer cancel()
	plan, err := s.buildSptPlan(ctx, sptID)
	if err != nil {
		return nil, err
	}
	if !plan.check.Siap {
		return nil, apperror.NewUnprocessable("Bundel SPJ belum lengkap", plan.check)
	}
	return s.generatePlan(ctx, plan, actor)
}

func (s *bundleSPJService) newPlan(unit string, id int64) *bundlePlan {
	return &bundlePlan{
		unit: unit, id: id,
		rincians:  map[int64]*entity.SppdRincianBiaya{},
		kwitansis: map[int64]*entity.Kwitansi{},
		bukti:     map[int64][]*entity.BuktiPerjalanan{},
		check: dto.BundleSPJCheckResponse{
			Unit: unit, ID: id, Items: []dto.BundleSPJCheckItem{},
		},
	}
}

func (s *bundleSPJService) buildSppdPlan(ctx context.Context, sppdID int64) (*bundlePlan, error) {
	sp, err := s.sppdRepo.FindByID(ctx, sppdID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}
	plan := s.newPlan("sppd", sppdID)
	plan.sppds = []*entity.Sppd{sp}
	if sp.SuratTugasID != nil {
		spt, err := s.sptRepo.FindByID(ctx, *sp.SuratTugasID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				bundleAddItem(plan, "spt", "SPT terkait", "error", "SPT terkait tidak ditemukan")
			} else {
				return nil, err
			}
		} else {
			plan.spt = spt
			if spt.Status != "terbit" {
				bundleAddItem(plan, "spt", "SPT terkait", "error", "SPT harus berstatus terbit")
			} else {
				bundleAddItem(plan, "spt", "SPT terkait", "ok", "SPT tersedia dan terbit")
			}
		}
	} else {
		bundleAddItem(plan, "spt", "SPT terkait", "warning", "SPPD tidak tertaut ke SPT; salinan SPT dilewati")
	}
	for _, item := range plan.sppds {
		if err := s.loadSppdDetails(ctx, plan, item); err != nil {
			return nil, err
		}
	}
	if err := s.loadLaporan(ctx, plan); err != nil {
		return nil, err
	}
	s.addKwitansiGabunganWarning(plan)
	s.finalizePlan(plan, sp.TahunSurat)
	return plan, nil
}

func (s *bundleSPJService) buildSptPlan(ctx context.Context, sptID int64) (*bundlePlan, error) {
	spt, err := s.sptRepo.FindByID(ctx, sptID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}
	plan := s.newPlan("spt", sptID)
	plan.spt = spt
	if spt.Status != "terbit" {
		bundleAddItem(plan, "spt", "SPT", "error", "SPT harus berstatus terbit")
	} else {
		bundleAddItem(plan, "spt", "SPT", "ok", "SPT tersedia dan terbit")
	}
	list, _, err := s.sppdRepo.FindAll(ctx, repository.SppdFilter{SuratTugasID: &sptID, Limit: 1000})
	if err != nil {
		return nil, err
	}
	order := map[int]int{}
	for _, p := range spt.Peserta {
		if p.PegawaiID != nil {
			order[*p.PegawaiID] = p.Urutan
		}
	}
	active := make([]*entity.Sppd, 0, len(list))
	excluded := 0
	for _, sp := range list {
		if sp.Status == "terbit" || sp.Status == "selesai" {
			active = append(active, sp)
		} else {
			excluded++
		}
	}
	sort.SliceStable(active, func(i, j int) bool {
		oi, oj := order[active[i].PegawaiID], order[active[j].PegawaiID]
		if oi > 0 && oj > 0 && oi != oj {
			return oi < oj
		}
		if active[i].ID != active[j].ID {
			return active[i].ID < active[j].ID
		}
		return false
	})
	if len(active) == 0 {
		bundleAddItem(plan, "sppd_aktif", "SPPD aktif", "error", "SPT belum memiliki SPPD berstatus terbit/selesai")
	} else {
		bundleAddItem(plan, "sppd_aktif", "SPPD aktif", "ok", fmt.Sprintf("%d SPPD aktif disertakan", len(active)))
	}
	if excluded > 0 {
		bundleAddItem(plan, "sppd_nonaktif", "SPPD draft/batal", "warning", fmt.Sprintf("%d SPPD draft/batal tidak disertakan", excluded))
	}
	plan.sppds = active
	for _, sp := range active {
		if err := s.loadSppdDetails(ctx, plan, sp); err != nil {
			return nil, err
		}
	}
	if err := s.loadLaporan(ctx, plan); err != nil {
		return nil, err
	}
	s.addKwitansiGabunganWarning(plan)
	s.finalizePlan(plan, spt.TahunSurat)
	return plan, nil
}

func (s *bundleSPJService) loadSppdDetails(ctx context.Context, plan *bundlePlan, sp *entity.Sppd) error {
	prefix := fmt.Sprintf("sppd_%d", sp.ID)
	label := bundleNomorSPPD(sp)
	if sp.Status != "terbit" && sp.Status != "selesai" {
		bundleAddItem(plan, prefix, "SPPD "+label, "error", "SPPD harus berstatus terbit atau selesai")
		// Tetap muat data pendukung agar /check menampilkan kekurangan lain bila ada.
	} else {
		bundleAddItem(plan, prefix, "SPPD "+label, "ok", "SPPD berstatus "+sp.Status)
	}

	r, err := s.rincianRepo.FindBySPPDID(ctx, sp.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if errors.Is(err, pgx.ErrNoRows) || r == nil {
		bundleAddItem(plan, prefix+"_rincian", "Rincian Biaya "+label, "error", "Rincian biaya belum disimpan")
	} else {
		plan.rincians[sp.ID] = r
		if r.Status == "disetujui" || r.Status == "lunas" {
			bundleAddItem(plan, prefix+"_rincian", "Rincian Biaya "+label, "ok", "Status rincian "+r.Status)
		} else {
			bundleAddItem(plan, prefix+"_rincian", "Rincian Biaya "+label, "error", "Rincian biaya harus berstatus disetujui atau lunas")
		}
		if len(r.Items) == 0 {
			bundleAddItem(plan, prefix+"_rincian_item", "Item Rincian "+label, "warning", "Rincian biaya belum memiliki item")
		}
		if r.KwitansiID != nil {
			k, err := s.kwitansiRepo.FindByID(ctx, *r.KwitansiID)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			if errors.Is(err, pgx.ErrNoRows) || k == nil {
				bundleAddItem(plan, prefix+"_kwitansi", "Kwitansi "+label, "error", "Kwitansi tertaut tidak ditemukan")
			} else {
				plan.kwitansis[k.ID] = k
				if k.Status == "disetujui_pa" || k.Status == "lunas" {
					bundleAddItem(plan, prefix+"_kwitansi", "Kwitansi "+label, "ok", "Kwitansi "+k.NoBKU)
				} else {
					bundleAddItem(plan, prefix+"_kwitansi", "Kwitansi "+label, "error", "Kwitansi harus berstatus disetujui_pa atau lunas")
				}
			}
		} else {
			bundleAddItem(plan, prefix+"_kwitansi", "Kwitansi "+label, "error", "Rincian biaya belum tertaut ke kwitansi")
		}

		riil := 0
		for _, it := range r.Items {
			if it.IsPengeluaranRiil {
				riil++
			}
		}
		if riil > 0 {
			bundleAddItem(plan, prefix+"_dpr", "DPR "+label, "ok", fmt.Sprintf("DPR disertakan (%d item pengeluaran riil)", riil))
		} else {
			bundleAddItem(plan, prefix+"_dpr", "DPR "+label, "ok", "DPR tidak diperlukan (tidak ada item pengeluaran riil)")
		}
		buktiList, err := s.buktiRepo.FindBySPPDID(ctx, sp.ID)
		if err != nil {
			return err
		}
		plan.bukti[sp.ID] = buktiList
		validBukti := 0
		for _, b := range buktiList {
			if err := s.validateBuktiFile(b); err != nil {
				bundleAddItem(plan, fmt.Sprintf("%s_bukti_%d", prefix, b.ID), "Bukti Perjalanan "+label, "error", err.Error())
				continue
			}
			validBukti++
		}
		if validBukti == 0 {
			if riil > 0 {
				bundleAddItem(plan, prefix+"_bukti", "Bukti Perjalanan "+label, "error", "Bukti perjalanan wajib tersedia karena ada item pengeluaran riil")
			} else {
				bundleAddItem(plan, prefix+"_bukti", "Bukti Perjalanan "+label, "warning", "Tidak ada bukti perjalanan (tidak ada item pengeluaran riil)")
			}
		} else if len(plan.bukti[sp.ID]) > validBukti {
			bundleAddItem(plan, prefix+"_bukti", "Bukti Perjalanan "+label, "error", fmt.Sprintf("%d file bukti tidak valid/hilang", len(plan.bukti[sp.ID])-validBukti))
		} else {
			bundleAddItem(plan, prefix+"_bukti", "Bukti Perjalanan "+label, "ok", fmt.Sprintf("%d file bukti valid", validBukti))
		}
	}

	if sp.Status != "terbit" && sp.Status != "selesai" {
		// Pastikan SPPD draft/batal tetap memunculkan error walau data pendukung lengkap.
		return nil
	}
	return nil
}

func (s *bundleSPJService) validateBuktiFile(b *entity.BuktiPerjalanan) error {
	full, err := resolvePathLampiran(s.uploadDir, b.StoragePath)
	if err != nil {
		return fmt.Errorf("path file bukti #%d tidak valid", b.ID)
	}
	stat, err := os.Stat(full)
	if err != nil {
		return fmt.Errorf("file bukti #%d tidak ditemukan di disk", b.ID)
	}
	if stat.Size() <= 0 || stat.Size() > maxBuktiFileSize {
		return fmt.Errorf("ukuran file bukti #%d tidak valid", b.ID)
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return fmt.Errorf("file bukti #%d tidak dapat dibaca", b.ID)
	}
	mime := strings.ToLower(strings.TrimSpace(b.MimeType))
	if mime == "application/pdf" || strings.HasSuffix(strings.ToLower(b.NamaAsli), ".pdf") {
		if !imageutil.IsPDFValid(data) {
			return fmt.Errorf("file bukti #%d PDF rusak atau terenkripsi", b.ID)
		}
		return nil
	}
	if mime == "image/jpeg" || mime == "image/jpg" || mime == "image/png" {
		if _, _, err := imageutil.NormalizeOrientation(data); err != nil {
			return fmt.Errorf("file bukti #%d gambar tidak valid", b.ID)
		}
		return nil
	}
	if imageutil.DetectMime(data) == "" {
		return fmt.Errorf("format file bukti #%d tidak didukung", b.ID)
	}
	return nil
}

func (s *bundleSPJService) loadLaporan(ctx context.Context, plan *bundlePlan) error {
	if plan.spt == nil {
		return nil
	}
	l, err := s.laporanRepo.FindBySuratTugasID(ctx, plan.spt.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			bundleAddItem(plan, "laporan_pd", "Laporan Perjalanan Dinas", "error", "Laporan perjalanan dinas belum dibuat")
			return nil
		}
		return err
	}
	if strings.TrimSpace(l.HasilLaporan) == "" {
		bundleAddItem(plan, "laporan_pd", "Laporan Perjalanan Dinas", "error", "Laporan perjalanan dinas belum memiliki hasil laporan")
		return nil
	}
	plan.laporan = l
	for _, f := range l.Foto {
		full, err := resolvePathLampiran(s.uploadDir, f.StoragePath)
		if err != nil {
			bundleAddItem(plan, fmt.Sprintf("laporan_foto_%d", f.ID), "Foto Laporan PD", "error", "Path foto laporan tidak valid")
			return nil
		}
		if st, err := os.Stat(full); err != nil || st.Size() <= 0 {
			bundleAddItem(plan, fmt.Sprintf("laporan_foto_%d", f.ID), "Foto Laporan PD", "error", "File foto laporan hilang di disk")
			return nil
		}
	}
	bundleAddItem(plan, "laporan_pd", "Laporan Perjalanan Dinas", "ok", "Laporan perjalanan dinas tersedia")
	return nil
}

func (s *bundleSPJService) addKwitansiGabunganWarning(plan *bundlePlan) {
	allowed := map[int64]bool{}
	for _, r := range plan.rincians {
		allowed[r.ID] = true
	}
	for _, k := range plan.kwitansis {
		for _, rid := range k.RincianBiayaIDs {
			if !allowed[rid] {
				bundleAddItem(plan, fmt.Sprintf("kwitansi_gabungan_%d", k.ID), "Kwitansi Gabungan", "warning",
					fmt.Sprintf("Kwitansi #%d juga mencakup rincian biaya SPPD di luar cakupan bundel ini", k.ID))
				break
			}
		}
	}
}

func (s *bundleSPJService) finalizePlan(plan *bundlePlan, tahun int) {
	plan.check.Siap = !bundleHasError(plan)
	plan.check.Tahun = tahun
	if plan.unit == "sppd" && len(plan.sppds) > 0 {
		plan.check.Nomor = bundleNomorSPPD(plan.sppds[0])
		plan.check.NamaFile = bundleFilename("sppd", plan.sppds[0].NomorUrut, plan.id, tahun)
	} else if plan.unit == "spt" && plan.spt != nil {
		plan.check.Nomor = bundleNomorSPT(plan.spt)
		plan.check.NamaFile = bundleFilename("spt", plan.spt.NomorUrut, plan.id, tahun)
	} else {
		plan.check.NamaFile = bundleFilename(plan.unit, nil, plan.id, tahun)
	}
	if plan.check.Items == nil {
		plan.check.Items = []dto.BundleSPJCheckItem{}
	}
}

func (s *bundleSPJService) generatePlan(ctx context.Context, plan *bundlePlan, actor SppdActor) (*BundleSPJResult, error) {
	if s.converter == nil {
		return nil, apperror.ErrServiceUnavailable
	}
	inst, err := s.getInstansi(ctx)
	if err != nil {
		return nil, err
	}
	logo := s.readLogo(ctx)
	tmpDir, err := os.MkdirTemp("", "spj-bundle-*")
	if err != nil {
		return nil, err
	}
	result := &BundleSPJResult{Filename: plan.check.NamaFile, TempDir: tmpDir}
	cleanupOnErr := func() {
		result.Cleanup()
	}

	var pdfPaths []string
	totalPages := 0
	var totalBytes int64
	addPDF := func(data []byte, name string) error {
		if len(data) == 0 {
			return apperror.ErrServiceUnavailable
		}
		pages := countPDFPages(data)
		if pages < 1 {
			pages = 1
		}
		totalPages += pages
		if totalPages > bundleMaxPages {
			return apperror.NewBadRequest(fmt.Sprintf("bundel melebihi batas %d halaman", bundleMaxPages))
		}
		totalBytes += int64(len(data))
		if totalBytes > bundleMaxBytes {
			return apperror.NewBadRequest("bundel melebihi batas 100 MB")
		}
		path := filepath.Join(tmpDir, fmt.Sprintf("%03d-%s.pdf", len(pdfPaths)+1, sanitizeBundleFilename(name)))
		if err := os.WriteFile(path, data, 0o600); err != nil {
			return err
		}
		pdfPaths = append(pdfPaths, path)
		return nil
	}
	convertDOCX := func(docx []byte, name string) error {
		if len(docx) == 0 {
			return apperror.ErrServiceUnavailable
		}
		convCtx, cancel := context.WithTimeout(ctx, bundleConvertTimeout)
		defer cancel()
		pdf, err := s.converter.ConvertDOCXToPDF(convCtx, name+".docx", docx)
		if err != nil {
			return fmt.Errorf("%w: %v", apperror.ErrServiceUnavailable, err)
		}
		return addPDF(pdf, name)
	}

	if plan.spt != nil {
		docx, err := dokumen.RenderSuratTugas(plan.spt, inst, logo)
		if err != nil {
			cleanupOnErr()
			return nil, fmt.Errorf("gagal generate SPT: %w", err)
		}
		if err := convertDOCX(docx, "spt"); err != nil {
			cleanupOnErr()
			return nil, err
		}
	}
	for _, sp := range plan.sppds {
		docx, err := dokumen.RenderSppdLengkap(sp, inst, logo)
		if err != nil {
			cleanupOnErr()
			return nil, fmt.Errorf("gagal generate SPPD: %w", err)
		}
		if err := convertDOCX(docx, "sppd_"+fmt.Sprint(sp.ID)); err != nil {
			cleanupOnErr()
			return nil, err
		}
	}
	for _, sp := range plan.sppds {
		r := plan.rincians[sp.ID]
		if r == nil {
			continue
		}
		docx, err := dokumen.RenderRincianBiaya(r, sp, inst, logo)
		if err != nil {
			cleanupOnErr()
			return nil, fmt.Errorf("gagal generate rincian biaya: %w", err)
		}
		if err := convertDOCX(docx, "rincian_"+fmt.Sprint(sp.ID)); err != nil {
			cleanupOnErr()
			return nil, err
		}
		riil := 0
		for _, it := range r.Items {
			if it.IsPengeluaranRiil {
				riil++
			}
		}
		if riil > 0 {
			docxDPR, err := dokumen.RenderDPR(r, sp, inst, logo)
			if err != nil {
				cleanupOnErr()
				return nil, fmt.Errorf("gagal generate DPR: %w", err)
			}
			if err := convertDOCX(docxDPR, "dpr_"+fmt.Sprint(sp.ID)); err != nil {
				cleanupOnErr()
				return nil, err
			}
		}
	}
	kwitansiList := make([]*entity.Kwitansi, 0, len(plan.kwitansis))
	for _, k := range plan.kwitansis {
		kwitansiList = append(kwitansiList, k)
	}
	sort.SliceStable(kwitansiList, func(i, j int) bool {
		a, b := kwitansiList[i], kwitansiList[j]
		at, bt := time.Time{}, time.Time{}
		if a.TanggalBKU != nil {
			at = *a.TanggalBKU
		} else if a.TanggalLunas != nil {
			at = *a.TanggalLunas
		}
		if b.TanggalBKU != nil {
			bt = *b.TanggalBKU
		} else if b.TanggalLunas != nil {
			bt = *b.TanggalLunas
		}
		if !at.Equal(bt) {
			return at.Before(bt)
		}
		return a.ID < b.ID
	})
	for _, k := range kwitansiList {
		docx, err := dokumen.RenderKwitansi(k, inst)
		if err != nil {
			cleanupOnErr()
			return nil, fmt.Errorf("gagal generate kwitansi: %w", err)
		}
		if err := convertDOCX(docx, "kwitansi_"+fmt.Sprint(k.ID)); err != nil {
			cleanupOnErr()
			return nil, err
		}
	}
	buktiSeen := map[int64]bool{}
	var buktiList []*entity.BuktiPerjalanan
	for _, sp := range plan.sppds {
		for _, b := range plan.bukti[sp.ID] {
			if buktiSeen[b.ID] {
				continue
			}
			buktiSeen[b.ID] = true
			buktiList = append(buktiList, b)
		}
	}
	sort.SliceStable(buktiList, func(i, j int) bool {
		a, b := buktiList[i], buktiList[j]
		at, bt := time.Time{}, time.Time{}
		if a.TanggalBukti != nil {
			at = *a.TanggalBukti
		}
		if b.TanggalBukti != nil {
			bt = *b.TanggalBukti
		}
		if !at.Equal(bt) {
			return at.Before(bt)
		}
		return a.ID < b.ID
	})
	for _, b := range buktiList {
		if err := s.addBuktiPDF(ctx, tmpDir, b, &pdfPaths, &totalPages, &totalBytes); err != nil {
			cleanupOnErr()
			return nil, err
		}
	}
	if plan.spt != nil && plan.laporan != nil {
		if err := s.loadLaporanPhotoData(plan.laporan); err != nil {
			cleanupOnErr()
			return nil, err
		}
		docx, err := dokumen.RenderLaporanPD(plan.laporan, plan.spt, inst, logo)
		if err != nil {
			cleanupOnErr()
			return nil, fmt.Errorf("gagal generate laporan PD: %w", err)
		}
		if err := convertDOCX(docx, "laporan_pd"); err != nil {
			cleanupOnErr()
			return nil, err
		}
	}
	if len(pdfPaths) == 0 {
		cleanupOnErr()
		return nil, apperror.NewBadRequest("tidak ada dokumen untuk dibundel")
	}
	outPath := filepath.Join(tmpDir, "bundle.pdf")
	out, err := os.Create(outPath)
	if err != nil {
		cleanupOnErr()
		return nil, err
	}
	mergeErr := s.converter.MergePDFs(ctx, pdfPaths, out)
	closeErr := out.Close()
	if mergeErr != nil {
		cleanupOnErr()
		return nil, fmt.Errorf("%w: %v", apperror.ErrServiceUnavailable, mergeErr)
	}
	if closeErr != nil {
		cleanupOnErr()
		return nil, closeErr
	}
	stat, err := os.Stat(outPath)
	if err != nil {
		cleanupOnErr()
		return nil, err
	}
	if stat.Size() <= 0 || stat.Size() > bundleMaxBytes {
		cleanupOnErr()
		return nil, apperror.NewBadRequest("ukuran bundel melebihi batas 100 MB")
	}
	result.FilePath = outPath
	result.PageCount = totalPages
	result.SizeBytes = stat.Size()
	if s.auditRepo != nil {
		var sumberID int64
		var nomorSuratID *int64
		sourceType := "sppd"
		if plan.unit == "sppd" && len(plan.sppds) > 0 {
			sumberID = plan.sppds[0].ID
			nomorSuratID = plan.sppds[0].NomorSuratID
		} else if plan.unit == "spt" && plan.spt != nil {
			sourceType = "surat_tugas"
			sumberID = plan.spt.ID
			nomorSuratID = plan.spt.NomorSuratID
		}
		if err := s.auditRepo.Log(ctx, sourceType, sumberID, nomorSuratID, "print_bundle", actor.UserID, "", map[string]any{
			"unit": plan.unit, "page_count": totalPages, "size_bytes": stat.Size(), "filename": result.Filename,
		}); err != nil {
			cleanupOnErr()
			return nil, err
		}
	}
	return result, nil
}

func (s *bundleSPJService) addBuktiPDF(
	ctx context.Context,
	tmpDir string,
	b *entity.BuktiPerjalanan,
	pdfPaths *[]string,
	totalPages *int,
	totalBytes *int64,
) error {
	full, err := resolvePathLampiran(s.uploadDir, b.StoragePath)
	if err != nil {
		return apperror.NewUnprocessable("File bukti perjalanan tidak valid", map[string]any{"bukti_id": b.ID})
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return apperror.NewUnprocessable("File bukti perjalanan hilang di disk", map[string]any{"bukti_id": b.ID})
	}
	if len(data) == 0 || int64(len(data)) > maxBuktiFileSize {
		return apperror.NewBadRequest("Ukuran file bukti perjalanan tidak valid")
	}
	mime := strings.ToLower(strings.TrimSpace(b.MimeType))
	if mime == "application/pdf" || strings.HasSuffix(strings.ToLower(b.NamaAsli), ".pdf") {
		if !imageutil.IsPDFValid(data) {
			return apperror.NewUnprocessable("File bukti perjalanan PDF rusak atau terenkripsi", map[string]any{"bukti_id": b.ID})
		}
		pages := countPDFPages(data)
		if pages < 1 {
			pages = 1
		}
		*totalPages += pages
		if *totalPages > bundleMaxPages {
			return apperror.NewBadRequest(fmt.Sprintf("bundel melebihi batas %d halaman", bundleMaxPages))
		}
		*totalBytes += int64(len(data))
		if *totalBytes > bundleMaxBytes {
			return apperror.NewBadRequest("bundel melebihi batas 100 MB")
		}
		path := filepath.Join(tmpDir, fmt.Sprintf("bukti-%03d.pdf", len(*pdfPaths)+1))
		if err := os.WriteFile(path, data, 0o600); err != nil {
			return err
		}
		*pdfPaths = append(*pdfPaths, path)
		return nil
	}
	normalized, outMime, err := imageutil.NormalizeOrientation(data)
	if err != nil {
		return apperror.NewUnprocessable("File bukti perjalanan gambar tidak valid", map[string]any{"bukti_id": b.ID})
	}
	docx, err := renderImageAsA4DOCX(normalized, outMime)
	if err != nil {
		return err
	}
	convCtx, cancel := context.WithTimeout(ctx, bundleConvertTimeout)
	defer cancel()
	pdf, err := s.converter.ConvertDOCXToPDF(convCtx, fmt.Sprintf("bukti-%d.docx", b.ID), docx)
	if err != nil {
		return fmt.Errorf("%w: %v", apperror.ErrServiceUnavailable, err)
	}
	*totalPages++
	if *totalPages > bundleMaxPages {
		return apperror.NewBadRequest(fmt.Sprintf("bundel melebihi batas %d halaman", bundleMaxPages))
	}
	*totalBytes += int64(len(pdf))
	if *totalBytes > bundleMaxBytes {
		return apperror.NewBadRequest("bundel melebihi batas 100 MB")
	}
	path := filepath.Join(tmpDir, fmt.Sprintf("bukti-%03d.pdf", len(*pdfPaths)+1))
	if err := os.WriteFile(path, pdf, 0o600); err != nil {
		return err
	}
	*pdfPaths = append(*pdfPaths, path)
	return nil
}

func renderImageAsA4DOCX(data []byte, mime string) ([]byte, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, apperror.NewUnprocessable("Gambar bukti perjalanan tidak valid", nil)
	}
	const pageW, pageH, margin = 11906, 16838, 567
	const twipToEMU = 635
	maxW := int64(pageW-2*margin) * twipToEMU
	maxH := int64(pageH-2*margin) * twipToEMU
	w := maxW
	h := w * int64(cfg.Height) / int64(cfg.Width)
	if h > maxH {
		h = maxH
		w = h * int64(cfg.Width) / int64(cfg.Height)
	}
	name := "bukti.jpg"
	if strings.Contains(mime, "png") {
		name = "bukti.png"
	}
	doc := docgen.NewA4()
	doc.Margins = docgen.Margins{Top: margin, Right: margin, Bottom: margin, Left: margin, Header: 0, Footer: 0}
	doc.AddParagraph(docgen.Paragraph{
		Align: "center",
		Runs: []docgen.Run{{
			Image: &docgen.ImageData{Data: data, WidthEMU: w, HeightEMU: h, Name: name},
		}},
	})
	return doc.Bytes()
}

func (s *bundleSPJService) loadLaporanPhotoData(l *entity.LaporanPD) error {
	for i := range l.Foto {
		full, err := resolvePathLampiran(s.uploadDir, l.Foto[i].StoragePath)
		if err != nil {
			return apperror.NewUnprocessable("Path foto laporan tidak valid", nil)
		}
		data, err := os.ReadFile(full)
		if err != nil {
			return apperror.NewUnprocessable("File foto laporan hilang di disk", nil)
		}
		l.Foto[i].Data = data
	}
	return nil
}

func countPDFPages(data []byte) int {
	return len(pdfPagePattern.FindAllIndex(data, -1))
}

func sanitizeBundleFilename(name string) string {
	replacer := strings.NewReplacer("/", "_", "\\", "_", " ", "_", ":", "_")
	name = strings.TrimSpace(replacer.Replace(name))
	if name == "" {
		return "dokumen"
	}
	return name
}

var _ BundleSPJService = (*bundleSPJService)(nil)

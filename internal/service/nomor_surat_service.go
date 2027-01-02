package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"
	excelutil "si-pesona-backend/internal/service/excel"
	"si-pesona-backend/internal/utils/nomorurut"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/xuri/excelize/v2"
)

type NomorSuratActor struct {
	UserID    int
	PegawaiID int
	Role      string
}

type NomorSuratService interface {
	List(ctx context.Context, jenisKode string, filter repository.NomorSuratFilter, page, limit int, actor NomorSuratActor) (*dto.NomorSuratListResponse, error)
	GetByID(ctx context.Context, jenisKode string, id int64, actor NomorSuratActor) (*dto.NomorSuratResponse, error)
	NextNumber(ctx context.Context, jenisKode string, tahun int) (*dto.NextNomorSuratResponse, error)
	Create(ctx context.Context, jenisKode string, req *dto.CreateNomorSuratRequest, actor NomorSuratActor) (*dto.NomorSuratResponse, error)
	Update(ctx context.Context, jenisKode string, id int64, req *dto.UpdateNomorSuratRequest, actor NomorSuratActor) (*dto.NomorSuratResponse, error)
	Delete(ctx context.Context, jenisKode string, id int64, actor NomorSuratActor) error
	Submit(ctx context.Context, jenisKode string, id int64, req *dto.SubmitDokumenRequest, actor NomorSuratActor) (*dto.NomorSuratResponse, error)
	ReturnToDraft(ctx context.Context, jenisKode string, id int64, req *dto.ReturnDokumenRequest, actor NomorSuratActor) (*dto.NomorSuratResponse, error)
	Publish(ctx context.Context, jenisKode string, id int64, req *dto.PublishNomorSuratRequest, actor NomorSuratActor) (*dto.NomorSuratResponse, error)
	Cancel(ctx context.Context, jenisKode string, id int64, req *dto.BatalNomorSuratRequest, actor NomorSuratActor) (*dto.NomorSuratResponse, error)
	UploadLampiran(ctx context.Context, jenisKode string, id int64, namaAsli string, data []byte, actor NomorSuratActor) (*dto.NomorSuratResponse, error)
	GetLampiran(ctx context.Context, jenisKode string, id int64, actor NomorSuratActor) (*entity.NomorSurat, []byte, error)
	DeleteLampiran(ctx context.Context, jenisKode string, id int64, actor NomorSuratActor) error
	Export(ctx context.Context, jenisKode string, tahun int, includeBatal bool) (*excelize.File, string, error)
	AuditInternal(ctx context.Context, jenisKode string, id int64, actor NomorSuratActor) ([]*entity.AuditInternal, error)
}

type nomorSuratService struct {
	jenisRepo      repository.JenisSuratRepository
	repo           repository.NomorSuratRepository
	instansi       InstansiProvider
	uploadDir      string
	suratTugasRepo repository.SuratTugasRepository
	sppdRepo       repository.SppdRepository
	pegawaiRepo    repository.PegawaiRepository
}

type NomorSuratOption func(*nomorSuratService)

func WithSuratTugasRepository(repo repository.SuratTugasRepository) NomorSuratOption {
	return func(s *nomorSuratService) { s.suratTugasRepo = repo }
}

func WithSppdRepository(repo repository.SppdRepository) NomorSuratOption {
	return func(s *nomorSuratService) { s.sppdRepo = repo }
}

func WithPegawaiRepository(repo repository.PegawaiRepository) NomorSuratOption {
	return func(s *nomorSuratService) { s.pegawaiRepo = repo }
}

func NewNomorSuratService(
	jenisRepo repository.JenisSuratRepository,
	repo repository.NomorSuratRepository,
	instansi InstansiProvider,
	uploadDir string,
	opts ...NomorSuratOption,
) NomorSuratService {
	if strings.TrimSpace(uploadDir) == "" {
		uploadDir = "uploads"
	}
	s := &nomorSuratService{jenisRepo: jenisRepo, repo: repo, instansi: instansi, uploadDir: uploadDir}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func mapNomorSuratError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return apperror.ErrNotFound
	}
	if errors.Is(err, repository.ErrInvalidNomorSuratState) {
		return apperror.NewConflict("status nomor surat tidak mengizinkan aksi ini")
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return apperror.NewConflict("nomor urut untuk jenis dan tahun tersebut sudah digunakan")
		case "23503":
			return apperror.NewBadRequest("data referensi tidak valid")
		case "23514":
			return apperror.NewBadRequest("data tidak memenuhi validasi")
		}
	}
	return err
}

func formatOptionalTime(t *time.Time) *string {
	if t == nil {
		return nil
	}
	v := t.Format("2006-01-02 15:04:05")
	return &v
}

func toNomorSuratResponse(ns *entity.NomorSurat) dto.NomorSuratResponse {
	lampiranAda := ns.LampiranPath != nil && strings.TrimSpace(*ns.LampiranPath) != ""
	formatted := ""
	if ns.NomorUrut != nil {
		formatted = nomorurut.Format(*ns.NomorUrut)
	}
	return dto.NomorSuratResponse{
		ID:                 ns.ID,
		JenisID:            ns.JenisID,
		JenisKode:          ns.JenisKode,
		JenisNama:          ns.JenisNama,
		Tahun:              ns.Tahun,
		NomorUrut:          ns.NomorUrut,
		NomorUrutFormatted: formatted,
		KodeKlasifikasi:    ns.KodeKlasifikasi,
		KodeInstansi:       ns.KodeInstansi,
		NomorLengkap:       ns.NomorLengkap,
		TanggalSurat:       ns.TanggalSurat.Format("2006-01-02"),
		Perihal:            ns.Perihal,
		BidangNama:         ns.BidangNama,
		PengajuPegawaiID:   ns.PengajuPegawaiID,
		PengajuNama:        ns.PengajuNama,
		Keterangan:         ns.Keterangan,
		SourceType:         ns.SourceType,
		SourceID:           ns.SourceID,
		Status:             ns.Status,
		AlasanBatal:        ns.AlasanBatal,
		AlasanAudit:        ns.AlasanAudit,
		IsBackdate:         ns.IsBackdate,
		IsSusulan:          ns.IsSusulan,
		SubmittedAt:        formatOptionalTime(ns.SubmittedAt),
		SubmittedBy:        ns.SubmittedBy,
		CatatanRevisi:      ns.CatatanRevisi,
		PublishedAt:        formatOptionalTime(ns.PublishedAt),
		PublishedBy:        ns.PublishedBy,
		LampiranNamaAsli:   ns.LampiranNamaAsli,
		LampiranMime:       ns.LampiranMime,
		LampiranUkuran:     ns.LampiranUkuran,
		LampiranAda:        lampiranAda,
		CreatedBy:          ns.CreatedBy,
		UpdatedBy:          ns.UpdatedBy,
		CreatedAt:          ns.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:          ns.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

func validateNomorSuratText(reqPerihal string) (string, error) {
	perihal := strings.TrimSpace(reqPerihal)
	if perihal == "" {
		return "", apperror.NewBadRequest("perihal wajib diisi")
	}
	if len([]rune(perihal)) > 5000 {
		return "", apperror.NewBadRequest("perihal maksimal 5000 karakter")
	}
	return perihal, nil
}

func (s *nomorSuratService) resolveJenisInternal(ctx context.Context, jenisKode string, allowSPT bool) (*entity.JenisSurat, error) {
	jenisKode = strings.ToLower(strings.TrimSpace(jenisKode))
	if !isBukuMandiri(jenisKode) && !(allowSPT && (jenisKode == "spt" || jenisKode == "sppd")) {
		return nil, apperror.NewBadRequest("jenis surat tidak valid untuk buku mandiri")
	}
	jenis, err := s.jenisRepo.FindByKode(ctx, jenisKode)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.NewBadRequest("jenis surat tidak ditemukan")
		}
		return nil, err
	}
	if !jenis.Aktif {
		return nil, apperror.NewBadRequest("jenis surat tidak aktif")
	}
	return jenis, nil
}

func (s *nomorSuratService) resolveJenis(ctx context.Context, jenisKode string) (*entity.JenisSurat, error) {
	return s.resolveJenisInternal(ctx, jenisKode, false)
}

func (s *nomorSuratService) resolveJenisRead(ctx context.Context, jenisKode string) (*entity.JenisSurat, error) {
	return s.resolveJenisInternal(ctx, jenisKode, true)
}

func ensureNomorSuratStandalone(ns *entity.NomorSurat) error {
	if ns == nil {
		return nil
	}
	st := strings.TrimSpace(ns.SourceType)
	if st != "" && st != "standalone" {
		return apperror.NewConflict("nomor surat berasal dari modul sumber dan hanya dapat diubah dari modul tersebut")
	}
	return nil
}

func canReadNomorSurat(ns *entity.NomorSurat, actor NomorSuratActor) bool {
	if canReadAllRole(actor.Role) {
		return true
	}
	if ns == nil {
		return false
	}
	if actor.UserID > 0 && ns.CreatedBy != nil && *ns.CreatedBy == actor.UserID {
		return true
	}
	return actor.PegawaiID > 0 && ns.PengajuPegawaiID != nil && *ns.PengajuPegawaiID == actor.PegawaiID
}

func (s *nomorSuratService) ensureRead(ctx context.Context, ns *entity.NomorSurat, actor NomorSuratActor) error {
	if !canReadNomorSurat(ns, actor) {
		return apperror.ErrForbidden
	}
	return nil
}

func (s *nomorSuratService) ensureDraftEditable(ns *entity.NomorSurat, actor NomorSuratActor) error {
	if requireDraftMutationRole(actor.Role) != nil {
		return apperror.ErrForbidden
	}
	if ns.Status != "draft" {
		return apperror.NewConflict("hanya nomor surat draft yang dapat diubah")
	}
	if ns.SubmittedAt != nil {
		return apperror.NewConflict("draft yang sudah diajukan terkunci; minta operator mengembalikan ke draft")
	}
	if isPegawai(actor.Role) && !(actor.UserID > 0 && ns.CreatedBy != nil && *ns.CreatedBy == actor.UserID) {
		return apperror.ErrForbidden
	}
	return nil
}

func (s *nomorSuratService) List(ctx context.Context, jenisKode string, filter repository.NomorSuratFilter, page, limit int, actor NomorSuratActor) (*dto.NomorSuratListResponse, error) {
	jenis, err := s.resolveJenisRead(ctx, jenisKode)
	if err != nil {
		return nil, err
	}
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if filter.Tahun != nil && (*filter.Tahun < 1900 || *filter.Tahun > 2200) {
		return nil, apperror.NewBadRequest("tahun tidak valid")
	}
	if filter.Bulan < 0 || filter.Bulan > 12 {
		return nil, apperror.NewBadRequest("bulan tidak valid")
	}
	if st := strings.TrimSpace(filter.Status); st != "" && st != "draft" && st != "terbit" && st != "batal" {
		return nil, apperror.NewBadRequest("status tidak valid")
	}
	if !canReadAllRole(actor.Role) {
		filter.VisibleUserID = actor.UserID
		filter.VisiblePegawaiID = actor.PegawaiID
	}
	filter.JenisID = jenis.ID
	filter.Limit = limit
	filter.Offset = (page - 1) * limit
	list, total, err := s.repo.FindAll(ctx, filter)
	if err != nil {
		return nil, mapNomorSuratError(err)
	}
	data := make([]dto.NomorSuratResponse, 0, len(list))
	for _, ns := range list {
		data = append(data, toNomorSuratResponse(ns))
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + limit - 1) / limit
	}
	return &dto.NomorSuratListResponse{
		Data: data,
		Pagination: dto.Pagination{
			Page: page, Limit: limit, Total: total, TotalPages: totalPages,
		},
	}, nil
}

func (s *nomorSuratService) GetByID(ctx context.Context, jenisKode string, id int64, actor NomorSuratActor) (*dto.NomorSuratResponse, error) {
	jenis, err := s.resolveJenisRead(ctx, jenisKode)
	if err != nil {
		return nil, err
	}
	ns, err := s.repo.FindByID(ctx, jenis.ID, id)
	if err != nil {
		return nil, mapNomorSuratError(err)
	}
	if err := s.ensureRead(ctx, ns, actor); err != nil {
		return nil, err
	}
	res := toNomorSuratResponse(ns)
	return &res, nil
}

func (s *nomorSuratService) NextNumber(ctx context.Context, jenisKode string, tahun int) (*dto.NextNomorSuratResponse, error) {
	jenis, err := s.resolveJenisRead(ctx, jenisKode)
	if err != nil {
		return nil, err
	}
	if tahun == 0 {
		tahun = time.Now().In(tanggalwitaLocation()).Year()
	}
	if tahun < 1900 || tahun > 2200 {
		return nil, apperror.NewBadRequest("tahun harus antara 1900 dan 2200")
	}
	inst, _ := s.getInstansi(ctx)
	if jenis.Kode == "spt" && inst != nil && inst.SPTNomorAwal != nil && *inst.SPTNomorAwal > jenis.NomorAwal {
		copyJenis := *jenis
		copyJenis.NomorAwal = *inst.SPTNomorAwal
		jenis = &copyJenis
	}
	kodeKlasifikasi := resolveKodeKlasifikasi("", jenis, inst)
	kodeInstansi := resolveKodeInstansi(jenis, inst)
	res := &dto.NextNomorSuratResponse{
		JenisKode:       jenis.Kode,
		Tahun:           tahun,
		ModePenomoran:   jenis.ModePenomoran,
		KodeKlasifikasi: kodeKlasifikasi,
		KodeInstansi:    kodeInstansi,
	}
	if jenis.ModePenomoran == "manual" {
		return res, nil
	}
	urut, err := s.repo.NextNomor(ctx, jenis, tahun)
	if err != nil {
		return nil, mapNomorSuratError(err)
	}
	res.NomorUrut = &urut
	res.NomorUrutFormatted = nomorurut.Format(urut)
	res.NomorLengkap = formatNomorSuratLengkap(&entity.NomorSurat{
		Tahun: tahun, NomorUrut: &urut,
		KodeKlasifikasi: kodeKlasifikasi, KodeInstansi: kodeInstansi,
	}, jenis, inst)
	return res, nil
}

func (s *nomorSuratService) Create(ctx context.Context, jenisKode string, req *dto.CreateNomorSuratRequest, actor NomorSuratActor) (*dto.NomorSuratResponse, error) {
	if requireDraftMutationRole(actor.Role) != nil {
		return nil, apperror.ErrForbidden
	}
	jenis, err := s.resolveJenis(ctx, jenisKode)
	if err != nil {
		return nil, err
	}
	tanggalSurat, err := parseNomorTanggal(req.TanggalSurat)
	if err != nil {
		return nil, apperror.NewBadRequest(err.Error())
	}
	tahun := tanggalSurat.Year()
	perihal, err := validateNomorSuratText(req.Perihal)
	if err != nil {
		return nil, err
	}
	inst, _ := s.getInstansi(ctx)
	ns := &entity.NomorSurat{
		JenisID:          jenis.ID,
		Tahun:            tahun,
		NomorUrut:        nil,
		KodeKlasifikasi:  resolveKodeKlasifikasi(req.KodeKlasifikasi, jenis, inst),
		KodeInstansi:     resolveKodeInstansi(jenis, inst),
		TanggalSurat:     tanggalSurat,
		Perihal:          perihal,
		BidangNama:       strings.TrimSpace(req.BidangNama),
		PengajuPegawaiID: req.PengajuPegawaiID,
		PengajuNama:      strings.TrimSpace(req.PengajuNama),
		Keterangan:       strings.TrimSpace(req.Keterangan),
		AlasanAudit:      strings.TrimSpace(req.AlasanAudit),
		SourceType:       "standalone",
		Status:           "draft",
	}
	if isPegawai(actor.Role) {
		ns.CreatedBy = &actor.UserID
		ns.UpdatedBy = &actor.UserID
	} else if actor.UserID > 0 {
		ns.CreatedBy = &actor.UserID
		ns.UpdatedBy = &actor.UserID
	}
	format := func(n *entity.NomorSurat) string {
		return formatNomorSuratLengkap(n, jenis, inst)
	}
	if err := s.repo.Create(ctx, ns, jenis, format); err != nil {
		return nil, mapNomorSuratError(err)
	}
	return s.GetByID(ctx, jenis.Kode, ns.ID, actor)
}

func (s *nomorSuratService) Update(ctx context.Context, jenisKode string, id int64, req *dto.UpdateNomorSuratRequest, actor NomorSuratActor) (*dto.NomorSuratResponse, error) {
	jenis, err := s.resolveJenis(ctx, jenisKode)
	if err != nil {
		return nil, err
	}
	existing, err := s.repo.FindByID(ctx, jenis.ID, id)
	if err != nil {
		return nil, mapNomorSuratError(err)
	}
	if err := ensureNomorSuratStandalone(existing); err != nil {
		return nil, err
	}
	if existing.Status == "batal" {
		return nil, apperror.NewConflict("nomor surat yang sudah dibatalkan tidak dapat diubah")
	}
	tanggalSurat, err := parseNomorTanggal(req.TanggalSurat)
	if err != nil {
		return nil, apperror.NewBadRequest(err.Error())
	}
	tahun := tahunDariTanggal(tanggalSurat)
	if existing.Status == "draft" {
		if err := s.ensureDraftEditable(existing, actor); err != nil {
			return nil, err
		}
	} else {
		// Edit typo pasca-terbit hanya field non-kunci.
		if !canPublishRole(actor.Role) {
			return nil, apperror.ErrForbidden
		}
		if !tanggalwitaSameDate(existing.TanggalSurat, tanggalSurat) ||
			existing.Tahun != tahun ||
			strings.TrimSpace(req.KodeKlasifikasi) != "" && strings.TrimSpace(req.KodeKlasifikasi) != existing.KodeKlasifikasi ||
			(req.NomorUrut != nil && (existing.NomorUrut == nil || *req.NomorUrut != *existing.NomorUrut)) {
			return nil, apperror.NewBadRequest("tanggal surat, tahun, kode klasifikasi, dan nomor urut terkunci setelah terbit")
		}
		tahun = existing.Tahun
		tanggalSurat = existing.TanggalSurat
	}
	perihal, err := validateNomorSuratText(req.Perihal)
	if err != nil {
		return nil, err
	}
	inst, _ := s.getInstansi(ctx)
	kodeKlasifikasi := strings.TrimSpace(req.KodeKlasifikasi)
	if kodeKlasifikasi == "" {
		kodeKlasifikasi = existing.KodeKlasifikasi
	}
	if existing.Status != "draft" {
		kodeKlasifikasi = existing.KodeKlasifikasi
	}
	kodeInstansi := existing.KodeInstansi
	if strings.TrimSpace(kodeInstansi) == "" {
		kodeInstansi = resolveKodeInstansi(jenis, inst)
	}
	existing.Tahun = tahun
	existing.KodeKlasifikasi = kodeKlasifikasi
	existing.KodeInstansi = kodeInstansi
	existing.TanggalSurat = tanggalSurat
	existing.Perihal = perihal
	existing.BidangNama = strings.TrimSpace(req.BidangNama)
	existing.PengajuPegawaiID = req.PengajuPegawaiID
	existing.PengajuNama = strings.TrimSpace(req.PengajuNama)
	existing.Keterangan = strings.TrimSpace(req.Keterangan)
	existing.AlasanAudit = strings.TrimSpace(req.AlasanAudit)
	if existing.Status == "draft" {
		if jenis.ModePenomoran == "auto" {
			existing.NomorUrut = nil
		} else {
			existing.NomorUrut = nil
		}
	}
	if actor.UserID > 0 {
		existing.UpdatedBy = &actor.UserID
	}
	var format func(*entity.NomorSurat) string
	if existing.Status == "draft" {
		format = func(n *entity.NomorSurat) string { return formatNomorSuratLengkap(n, jenis, inst) }
	}
	if err := s.repo.Update(ctx, existing, format); err != nil {
		return nil, mapNomorSuratError(err)
	}
	if existing.Status != "draft" {
		_ = s.repo.LogAuditNomorSurat(ctx, existing.ID, "update_post_publish", actor.UserID, existing.AlasanAudit, map[string]any{
			"perihal": existing.Perihal,
		})
	}
	return s.GetByID(ctx, jenis.Kode, id, actor)
}

func (s *nomorSuratService) Delete(ctx context.Context, jenisKode string, id int64, actor NomorSuratActor) error {
	jenis, err := s.resolveJenis(ctx, jenisKode)
	if err != nil {
		return err
	}
	existing, err := s.repo.FindByID(ctx, jenis.ID, id)
	if err != nil {
		return mapNomorSuratError(err)
	}
	if err := ensureNomorSuratStandalone(existing); err != nil {
		return err
	}
	if err := s.ensureDraftEditable(existing, actor); err != nil {
		return err
	}
	if err := s.repo.SoftDelete(ctx, jenis.ID, id, actor.UserID); err != nil {
		return mapNomorSuratError(err)
	}
	return nil
}

func (s *nomorSuratService) Submit(ctx context.Context, jenisKode string, id int64, req *dto.SubmitDokumenRequest, actor NomorSuratActor) (*dto.NomorSuratResponse, error) {
	jenis, err := s.resolveJenis(ctx, jenisKode)
	if err != nil {
		return nil, err
	}
	existing, err := s.repo.FindByID(ctx, jenis.ID, id)
	if err != nil {
		return nil, mapNomorSuratError(err)
	}
	if err := ensureNomorSuratStandalone(existing); err != nil {
		return nil, err
	}
	if existing.Status != "draft" {
		return nil, apperror.NewConflict("hanya draft yang dapat diajukan")
	}
	if requireDraftMutationRole(actor.Role) != nil {
		return nil, apperror.ErrForbidden
	}
	if isPegawai(actor.Role) && !(actor.UserID > 0 && existing.CreatedBy != nil && *existing.CreatedBy == actor.UserID) {
		return nil, apperror.ErrForbidden
	}
	alasan := strings.TrimSpace(existing.AlasanAudit)
	if req != nil && strings.TrimSpace(req.AlasanAudit) != "" {
		alasan = strings.TrimSpace(req.AlasanAudit)
	}
	decision := EvaluateTemporal(existing.TanggalSurat, nil)
	if decision.NeedsAuditReason() && alasan == "" {
		return nil, apperror.NewBadRequest("alasan_audit wajib diisi untuk backdate atau penugasan susulan")
	}
	if existing.SubmittedAt != nil {
		return nil, apperror.NewConflict("draft sudah diajukan")
	}
	if err := s.repo.Submit(ctx, jenis.ID, id, actor.UserID, alasan); err != nil {
		return nil, mapNomorSuratError(err)
	}
	return s.GetByID(ctx, jenis.Kode, id, actor)
}

func (s *nomorSuratService) ReturnToDraft(ctx context.Context, jenisKode string, id int64, req *dto.ReturnDokumenRequest, actor NomorSuratActor) (*dto.NomorSuratResponse, error) {
	if !canPublishRole(actor.Role) {
		return nil, apperror.ErrForbidden
	}
	jenis, err := s.resolveJenis(ctx, jenisKode)
	if err != nil {
		return nil, err
	}
	existing, err := s.repo.FindByID(ctx, jenis.ID, id)
	if err != nil {
		return nil, mapNomorSuratError(err)
	}
	if err := ensureNomorSuratStandalone(existing); err != nil {
		return nil, err
	}
	if existing.Status != "draft" || existing.SubmittedAt == nil {
		return nil, apperror.NewConflict("hanya draft yang sudah diajukan yang dapat dikembalikan")
	}
	catatan := ""
	if req != nil {
		catatan = strings.TrimSpace(req.CatatanRevisi)
	}
	if catatan == "" {
		return nil, apperror.NewBadRequest("catatan_revisi wajib diisi")
	}
	if err := s.repo.ReturnToDraft(ctx, jenis.ID, id, actor.UserID, catatan); err != nil {
		return nil, mapNomorSuratError(err)
	}
	return s.GetByID(ctx, jenis.Kode, id, actor)
}

func (s *nomorSuratService) Publish(ctx context.Context, jenisKode string, id int64, req *dto.PublishNomorSuratRequest, actor NomorSuratActor) (*dto.NomorSuratResponse, error) {
	if requirePublishRole(actor.Role) != nil {
		return nil, apperror.ErrForbidden
	}
	jenis, err := s.resolveJenis(ctx, jenisKode)
	if err != nil {
		return nil, err
	}
	existing, err := s.repo.FindByID(ctx, jenis.ID, id)
	if err != nil {
		return nil, mapNomorSuratError(err)
	}
	if err := ensureNomorSuratStandalone(existing); err != nil {
		return nil, err
	}
	if existing.Status != "draft" {
		return nil, apperror.NewConflict("hanya nomor surat draft yang dapat diterbitkan")
	}
	var alasan string
	if req != nil {
		alasan = strings.TrimSpace(req.AlasanAudit)
	}
	if alasan == "" {
		alasan = strings.TrimSpace(existing.AlasanAudit)
	}
	decision, err := validateTemporalPublish(actor.Role, existing.TanggalSurat, nil, alasan)
	if err != nil {
		return nil, err
	}
	var manual *int
	if jenis.ModePenomoran == "manual" {
		raw := ""
		if req != nil {
			raw = strings.TrimSpace(req.NomorUrut)
		}
		if raw == "" {
			return nil, apperror.NewBadRequest("mode manual wajib mengisi nomor urut")
		}
		v, err := nomorurut.Parse(raw)
		if err != nil {
			return nil, apperror.NewBadRequest("nomor urut tidak valid")
		}
		manual = &v
	}
	inst, _ := s.getInstansi(ctx)
	format := func(n *entity.NomorSurat) string {
		return formatNomorSuratLengkap(n, jenis, inst)
	}
	if err := s.repo.PublishDraft(ctx, id, jenis.ID, jenis, format, actor.UserID, manual, alasan, decision.IsBackdate, decision.IsSusulan); err != nil {
		return nil, mapNomorSuratError(err)
	}
	return s.GetByID(ctx, jenis.Kode, id, actor)
}

func (s *nomorSuratService) Cancel(ctx context.Context, jenisKode string, id int64, req *dto.BatalNomorSuratRequest, actor NomorSuratActor) (*dto.NomorSuratResponse, error) {
	if requirePublishRole(actor.Role) != nil {
		return nil, apperror.ErrForbidden
	}
	jenis, err := s.resolveJenis(ctx, jenisKode)
	if err != nil {
		return nil, err
	}
	alasan := ""
	if req != nil {
		alasan = strings.TrimSpace(req.AlasanBatal)
	}
	if alasan == "" {
		return nil, apperror.NewBadRequest("alasan batal wajib diisi")
	}
	existing, err := s.repo.FindByID(ctx, jenis.ID, id)
	if err != nil {
		return nil, mapNomorSuratError(err)
	}
	if err := ensureNomorSuratStandalone(existing); err != nil {
		return nil, err
	}
	if existing.Status != "terbit" {
		return nil, apperror.NewConflict("hanya nomor surat terbit yang dapat dibatalkan")
	}
	if err := s.repo.Cancel(ctx, id, jenis.ID, alasan, actor.UserID); err != nil {
		return nil, mapNomorSuratError(err)
	}
	return s.GetByID(ctx, jenis.Kode, id, actor)
}

func (s *nomorSuratService) ensureLampiranEditable(existing *entity.NomorSurat, actor NomorSuratActor) error {
	if !canMutateDraftRole(actor.Role) {
		return apperror.ErrForbidden
	}
	if existing.SubmittedAt != nil {
		return apperror.NewConflict("draft yang sudah diajukan terkunci; minta operator mengembalikan ke draft")
	}
	if isPegawai(actor.Role) &&
		(existing.Status != "draft" || existing.CreatedBy == nil || *existing.CreatedBy != actor.UserID) {
		return apperror.ErrForbidden
	}
	return nil
}

func (s *nomorSuratService) UploadLampiran(ctx context.Context, jenisKode string, id int64, namaAsli string, data []byte, actor NomorSuratActor) (*dto.NomorSuratResponse, error) {
	if !canMutateDraftRole(actor.Role) {
		return nil, apperror.ErrForbidden
	}
	jenis, err := s.resolveJenis(ctx, jenisKode)
	if err != nil {
		return nil, err
	}
	existing, err := s.repo.FindByID(ctx, jenis.ID, id)
	if err != nil {
		return nil, mapNomorSuratError(err)
	}
	if err := ensureNomorSuratStandalone(existing); err != nil {
		return nil, err
	}
	if err := s.ensureLampiranEditable(existing, actor); err != nil {
		return nil, err
	}
	meta, err := validateLampiranInformasi(namaAsli, data)
	if err != nil {
		return nil, err
	}
	relPath, err := simpanFileNomorSurat(s.uploadDir, existing.ID, meta.Ext, data)
	if err != nil {
		return nil, err
	}
	oldPath := ""
	if existing.LampiranPath != nil {
		oldPath = strings.TrimSpace(*existing.LampiranPath)
	}
	if err := s.repo.UpdateLampiran(ctx, existing.ID, jenis.ID, meta.Nama, relPath, meta.MimeType, int64(len(data)), actor.UserID); err != nil {
		hapusFileLampiran(s.uploadDir, relPath)
		return nil, mapNomorSuratError(err)
	}
	if oldPath != "" && oldPath != relPath {
		hapusFileLampiran(s.uploadDir, oldPath)
	}
	return s.GetByID(ctx, jenis.Kode, id, actor)
}

func (s *nomorSuratService) GetLampiran(ctx context.Context, jenisKode string, id int64, actor NomorSuratActor) (*entity.NomorSurat, []byte, error) {
	jenis, err := s.resolveJenisRead(ctx, jenisKode)
	if err != nil {
		return nil, nil, err
	}
	existing, err := s.repo.FindByID(ctx, jenis.ID, id)
	if err != nil {
		return nil, nil, mapNomorSuratError(err)
	}
	if err := s.ensureRead(ctx, existing, actor); err != nil {
		return nil, nil, err
	}
	if existing.LampiranPath == nil || strings.TrimSpace(*existing.LampiranPath) == "" {
		return nil, nil, apperror.ErrNotFound
	}
	fullPath, err := resolvePathLampiran(s.uploadDir, *existing.LampiranPath)
	if err != nil {
		return nil, nil, err
	}
	data, err := os.ReadFile(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, apperror.ErrNotFound
		}
		return nil, nil, fmt.Errorf("gagal membaca file lampiran: %w", err)
	}
	return existing, data, nil
}

func (s *nomorSuratService) DeleteLampiran(ctx context.Context, jenisKode string, id int64, actor NomorSuratActor) error {
	if !canMutateDraftRole(actor.Role) {
		return apperror.ErrForbidden
	}
	jenis, err := s.resolveJenis(ctx, jenisKode)
	if err != nil {
		return err
	}
	existing, err := s.repo.FindByID(ctx, jenis.ID, id)
	if err != nil {
		return mapNomorSuratError(err)
	}
	if err := ensureNomorSuratStandalone(existing); err != nil {
		return err
	}
	if err := s.ensureLampiranEditable(existing, actor); err != nil {
		return err
	}
	if existing.LampiranPath == nil || strings.TrimSpace(*existing.LampiranPath) == "" {
		return apperror.ErrNotFound
	}
	if err := s.repo.DeleteLampiran(ctx, id, jenis.ID, actor.UserID); err != nil {
		return mapNomorSuratError(err)
	}
	hapusFileLampiran(s.uploadDir, *existing.LampiranPath)
	return nil
}

func (s *nomorSuratService) Export(ctx context.Context, jenisKode string, tahun int, includeBatal bool) (*excelize.File, string, error) {
	jenis, err := s.resolveJenisRead(ctx, jenisKode)
	if err != nil {
		return nil, "", err
	}
	if tahun == 0 {
		tahun = time.Now().In(tanggalwitaLocation()).Year()
	}
	if tahun < 1900 || tahun > 2200 {
		return nil, "", apperror.NewBadRequest("tahun harus antara 1900 dan 2200")
	}
	if jenis.Kode == "spt" {
		f, err := s.exportSPT(ctx, jenis, tahun, includeBatal)
		if err != nil {
			return nil, "", err
		}
		return f, fmt.Sprintf("SPT_%d.xlsx", tahun), nil
	}
	if jenis.Kode == "sppd" {
		f, err := s.exportSPPD(ctx, jenis, tahun, includeBatal)
		if err != nil {
			return nil, "", err
		}
		return f, fmt.Sprintf("SPPD_%d.xlsx", tahun), nil
	}
	list, err := s.repo.FindAllForExport(ctx, repository.NomorSuratFilter{
		JenisID: jenis.ID, Tahun: &tahun, IncludeBatal: includeBatal, IncludeDraft: false,
	})
	if err != nil {
		return nil, "", mapNomorSuratError(err)
	}
	if jenis.Kode == "surat_keluar" {
		list = s.enrichSuratKeluarExportRows(ctx, list)
	}
	f, err := excelutil.BuildNomorSuratExportFile(jenis.Kode, tahun, list)
	if err != nil {
		return nil, "", err
	}
	return f, excelutil.NomorSuratExportFilename(jenis.Kode, tahun), nil
}

func (s *nomorSuratService) enrichSuratKeluarExportRows(ctx context.Context, list []*entity.NomorSurat) []*entity.NomorSurat {
	if s.pegawaiRepo == nil {
		return list
	}
	cache := map[int]*entity.PegawaiLengkap{}
	lookup := func(id int) *entity.PegawaiLengkap {
		if id <= 0 {
			return nil
		}
		if v, ok := cache[id]; ok {
			return v
		}
		v, err := s.pegawaiRepo.FindPegawaiLengkap(ctx, id)
		if err != nil {
			v = nil
		}
		cache[id] = v
		return v
	}
	out := make([]*entity.NomorSurat, 0, len(list))
	for _, row := range list {
		if row == nil {
			continue
		}
		cp := *row
		keterangan := strings.TrimSpace(cp.PengajuNama)
		if keterangan == "" {
			keterangan = strings.TrimSpace(cp.Keterangan)
		}
		if cp.PengajuPegawaiID != nil && *cp.PengajuPegawaiID > 0 {
			if pegawai := lookup(*cp.PengajuPegawaiID); pegawai != nil {
				if nama := strings.TrimSpace(pegawai.NamaPanggilan); nama != "" {
					keterangan = nama
				} else if nama := strings.TrimSpace(cp.PengajuNama); nama != "" {
					keterangan = nama
				} else if nama := strings.TrimSpace(pegawai.Nama); nama != "" {
					keterangan = nama
				}
				if strings.TrimSpace(cp.BidangNama) == "" {
					cp.BidangNama = formatBidangPegawai(pegawai)
				}
			}
		}
		cp.Keterangan = keterangan
		out = append(out, &cp)
	}
	return out
}

func (s *nomorSuratService) exportSPPD(ctx context.Context, jenis *entity.JenisSurat, tahun int, includeBatal bool) (*excelize.File, error) {
	if s.sppdRepo != nil {
		list, err := s.sppdRepo.FindAllForExport(ctx, repository.SppdFilter{
			Tahun: &tahun, IncludeBatal: includeBatal, IncludeDraft: false,
		})
		if err != nil {
			return nil, mapNomorSuratError(err)
		}
		return excelutil.BuildSppdExportFile(tahun, enrichSppdExportRows(ctx, s.pegawaiRepo, list))
	}
	list, err := s.repo.FindAllForExport(ctx, repository.NomorSuratFilter{
		JenisID: jenis.ID, Tahun: &tahun, IncludeBatal: includeBatal, IncludeDraft: false,
	})
	if err != nil {
		return nil, mapNomorSuratError(err)
	}
	rows := make([]*entity.Sppd, 0, len(list))
	for _, ns := range list {
		rows = append(rows, &entity.Sppd{
			ID:                 ns.ID,
			TahunSurat:         ns.Tahun,
			TanggalDikeluarkan: ns.TanggalSurat,
			Perihal:            ns.Perihal,
			PegawaiNama:        ns.PengajuNama,
			KeteranganLain:     ns.Keterangan,
			Status:             ns.Status,
			NomorUrut:          ns.NomorUrut,
			NomorLengkap:       ns.NomorLengkap,
		})
	}
	return excelutil.BuildSppdExportFile(tahun, enrichSppdExportRows(ctx, s.pegawaiRepo, rows))
}

func (s *nomorSuratService) exportSPT(ctx context.Context, jenis *entity.JenisSurat, tahun int, includeBatal bool) (*excelize.File, error) {
	rows := make([]dto.SuratTugasExportRow, 0)
	if s.suratTugasRepo != nil {
		list, err := s.suratTugasRepo.FindAllForExport(ctx, repository.SuratTugasFilter{Tahun: &tahun, IncludeBatal: includeBatal, IncludeDraft: false})
		if err != nil {
			return nil, mapNomorSuratError(err)
		}
		rows = buildSuratTugasExportRows(ctx, s.pegawaiRepo, list)
	} else {
		list, err := s.repo.FindAllForExport(ctx, repository.NomorSuratFilter{
			JenisID: jenis.ID, Tahun: &tahun, IncludeBatal: includeBatal, IncludeDraft: false,
		})
		if err != nil {
			return nil, mapNomorSuratError(err)
		}
		for _, ns := range list {
			rows = append(rows, dto.SuratTugasExportRow{
				ID:           ns.ID,
				NomorUrut:    ns.NomorUrut,
				TanggalSurat: ns.TanggalSurat,
				Perihal:      ns.Perihal,
				PengajuNama:  ns.PengajuNama,
			})
		}
	}
	f, err := excelutil.BuildSuratTugasExportFile(rows)
	if err != nil {
		return nil, err
	}
	return f, nil
}

func (s *nomorSuratService) AuditInternal(ctx context.Context, jenisKode string, id int64, actor NomorSuratActor) ([]*entity.AuditInternal, error) {
	jenis, err := s.resolveJenisRead(ctx, jenisKode)
	if err != nil {
		return nil, err
	}
	existing, err := s.repo.FindByID(ctx, jenis.ID, id)
	if err != nil {
		return nil, mapNomorSuratError(err)
	}
	if err := s.ensureRead(ctx, existing, actor); err != nil {
		return nil, err
	}
	return s.repo.AuditInternal(ctx, id)
}

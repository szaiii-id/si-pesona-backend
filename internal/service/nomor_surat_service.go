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

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/xuri/excelize/v2"
)

type NomorSuratService interface {
	List(ctx context.Context, jenisKode string, filter repository.NomorSuratFilter, page, limit int) (*dto.NomorSuratListResponse, error)
	GetByID(ctx context.Context, jenisKode string, id int64) (*dto.NomorSuratResponse, error)
	NextNumber(ctx context.Context, jenisKode string, tahun int, nomorSisipan string) (*dto.NextNomorSuratResponse, error)
	Create(ctx context.Context, jenisKode string, req *dto.CreateNomorSuratRequest, userID int) (*dto.NomorSuratResponse, error)
	Update(ctx context.Context, jenisKode string, id int64, req *dto.UpdateNomorSuratRequest, userID int) (*dto.NomorSuratResponse, error)
	Delete(ctx context.Context, jenisKode string, id int64, userID int) error
	Publish(ctx context.Context, jenisKode string, id int64, userID int) (*dto.NomorSuratResponse, error)
	Cancel(ctx context.Context, jenisKode string, id int64, alasan string, userID int) (*dto.NomorSuratResponse, error)
	UploadLampiran(ctx context.Context, jenisKode string, id int64, namaAsli string, data []byte, userID int) (*dto.NomorSuratResponse, error)
	GetLampiran(ctx context.Context, jenisKode string, id int64) (*entity.NomorSurat, []byte, error)
	DeleteLampiran(ctx context.Context, jenisKode string, id int64, userID int) error
	Export(ctx context.Context, jenisKode string, tahun int, includeBatal bool) (*excelize.File, string, error)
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
			return apperror.NewConflict("nomor urut untuk jenis, tahun, dan sisipan tersebut sudah digunakan")
		case "23503":
			return apperror.NewBadRequest("data referensi tidak valid")
		case "23514":
			return apperror.NewBadRequest("data tidak memenuhi validasi")
		}
	}
	return err
}

func toNomorSuratResponse(ns *entity.NomorSurat) dto.NomorSuratResponse {
	lampiranAda := ns.LampiranPath != nil && strings.TrimSpace(*ns.LampiranPath) != ""
	return dto.NomorSuratResponse{
		ID:               ns.ID,
		JenisID:          ns.JenisID,
		JenisKode:        ns.JenisKode,
		JenisNama:        ns.JenisNama,
		Tahun:            ns.Tahun,
		NomorUrut:        ns.NomorUrut,
		NomorSisipan:     ns.NomorSisipan,
		KodeKlasifikasi:  ns.KodeKlasifikasi,
		KodeInstansi:     ns.KodeInstansi,
		NomorLengkap:     ns.NomorLengkap,
		TanggalSurat:     ns.TanggalSurat.Format("2006-01-02"),
		Perihal:          ns.Perihal,
		BidangNama:       ns.BidangNama,
		PengajuPegawaiID: ns.PengajuPegawaiID,
		PengajuNama:      ns.PengajuNama,
		Keterangan:       ns.Keterangan,
		SourceType:       ns.SourceType,
		SourceID:         ns.SourceID,
		Status:           ns.Status,
		AlasanBatal:      ns.AlasanBatal,
		LampiranNamaAsli: ns.LampiranNamaAsli,
		LampiranMime:     ns.LampiranMime,
		LampiranUkuran:   ns.LampiranUkuran,
		LampiranAda:      lampiranAda,
		CreatedBy:        ns.CreatedBy,
		UpdatedBy:        ns.UpdatedBy,
		CreatedAt:        ns.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:        ns.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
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

func (s *nomorSuratService) List(ctx context.Context, jenisKode string, filter repository.NomorSuratFilter, page, limit int) (*dto.NomorSuratListResponse, error) {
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

func (s *nomorSuratService) GetByID(ctx context.Context, jenisKode string, id int64) (*dto.NomorSuratResponse, error) {
	jenis, err := s.resolveJenisRead(ctx, jenisKode)
	if err != nil {
		return nil, err
	}
	ns, err := s.repo.FindByID(ctx, jenis.ID, id)
	if err != nil {
		return nil, mapNomorSuratError(err)
	}
	res := toNomorSuratResponse(ns)
	return &res, nil
}

func (s *nomorSuratService) NextNumber(ctx context.Context, jenisKode string, tahun int, nomorSisipan string) (*dto.NextNomorSuratResponse, error) {
	jenis, err := s.resolveJenisRead(ctx, jenisKode)
	if err != nil {
		return nil, err
	}
	if tahun == 0 {
		tahun = time.Now().Year()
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
	sisipan := strings.TrimSpace(nomorSisipan)
	var sisipanPtr *string
	if sisipan != "" {
		sisipanPtr = &sisipan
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
	urut, err := s.repo.NextNomor(ctx, jenis, tahun, sisipan)
	if err != nil {
		return nil, mapNomorSuratError(err)
	}
	res.NomorUrut = &urut
	res.NomorLengkap = formatNomorSuratLengkap(&entity.NomorSurat{
		Tahun: tahun, NomorUrut: &urut, NomorSisipan: sisipanPtr,
		KodeKlasifikasi: kodeKlasifikasi, KodeInstansi: kodeInstansi,
	}, jenis, inst)
	return res, nil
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

func (s *nomorSuratService) Create(ctx context.Context, jenisKode string, req *dto.CreateNomorSuratRequest, userID int) (*dto.NomorSuratResponse, error) {
	jenis, err := s.resolveJenis(ctx, jenisKode)
	if err != nil {
		return nil, err
	}
	tanggalSurat, err := parseNomorTanggal(req.TanggalSurat)
	if err != nil {
		return nil, apperror.NewBadRequest(err.Error())
	}
	tahun := tanggalSurat.Year()
	if req.Tahun != nil {
		tahun = *req.Tahun
	}
	if tahun < 1900 || tahun > 2200 {
		return nil, apperror.NewBadRequest("tahun harus antara 1900 dan 2200")
	}
	perihal, err := validateNomorSuratText(req.Perihal)
	if err != nil {
		return nil, err
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "draft"
	}
	if status != "draft" && status != "terbit" {
		return nil, apperror.NewBadRequest("status harus draft atau terbit")
	}
	sisipan := strings.TrimSpace(req.NomorSisipan)
	var sisipanPtr *string
	if sisipan != "" {
		sisipanPtr = &sisipan
	}
	var nomorUrut *int
	if jenis.ModePenomoran == "manual" {
		if req.NomorUrut != nil {
			if *req.NomorUrut < 1 {
				return nil, apperror.NewBadRequest("nomor urut minimal 1")
			}
			nomorUrut = req.NomorUrut
		}
		if status == "terbit" && nomorUrut == nil {
			return nil, apperror.NewBadRequest("mode manual wajib mengisi nomor urut")
		}
	}
	inst, _ := s.getInstansi(ctx)
	ns := &entity.NomorSurat{
		JenisID: jenis.ID, Tahun: tahun, NomorUrut: nomorUrut, NomorSisipan: sisipanPtr,
		KodeKlasifikasi:  resolveKodeKlasifikasi(req.KodeKlasifikasi, jenis, inst),
		KodeInstansi:     resolveKodeInstansi(jenis, inst),
		TanggalSurat:     tanggalSurat,
		Perihal:          perihal,
		BidangNama:       strings.TrimSpace(req.BidangNama),
		PengajuPegawaiID: req.PengajuPegawaiID,
		PengajuNama:      strings.TrimSpace(req.PengajuNama),
		Keterangan:       strings.TrimSpace(req.Keterangan),
		SourceType:       "standalone",
		Status:           status,
	}
	if userID > 0 {
		ns.CreatedBy = &userID
		ns.UpdatedBy = &userID
	}
	format := func(n *entity.NomorSurat) string {
		return formatNomorSuratLengkap(n, jenis, inst)
	}
	if err := s.repo.Create(ctx, ns, jenis, format); err != nil {
		return nil, mapNomorSuratError(err)
	}
	return s.GetByID(ctx, jenis.Kode, ns.ID)
}

func (s *nomorSuratService) Update(ctx context.Context, jenisKode string, id int64, req *dto.UpdateNomorSuratRequest, userID int) (*dto.NomorSuratResponse, error) {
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
	tahun := existing.Tahun
	if req.Tahun != nil && *req.Tahun != existing.Tahun {
		if existing.Status == "terbit" {
			return nil, apperror.NewBadRequest("tahun tidak dapat diubah setelah nomor diterbitkan")
		}
		if *req.Tahun < 1900 || *req.Tahun > 2200 {
			return nil, apperror.NewBadRequest("tahun harus antara 1900 dan 2200")
		}
		tahun = *req.Tahun
	}
	nomorUrut := existing.NomorUrut
	if req.NomorUrut != nil {
		if existing.Status == "terbit" {
			if existing.NomorUrut == nil || *req.NomorUrut != *existing.NomorUrut {
				return nil, apperror.NewBadRequest("nomor urut tidak dapat diubah setelah nomor diterbitkan")
			}
		} else {
			if *req.NomorUrut < 1 {
				return nil, apperror.NewBadRequest("nomor urut minimal 1")
			}
			nomorUrut = req.NomorUrut
		}
	}
	if jenis.ModePenomoran == "auto" && existing.Status == "draft" {
		nomorUrut = nil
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
	kodeInstansi := existing.KodeInstansi
	if strings.TrimSpace(kodeInstansi) == "" {
		kodeInstansi = resolveKodeInstansi(jenis, inst)
	}
	sisipan := strings.TrimSpace(req.NomorSisipan)
	var sisipanPtr *string
	if sisipan != "" {
		sisipanPtr = &sisipan
	}
	existing.Tahun = tahun
	existing.NomorUrut = nomorUrut
	existing.NomorSisipan = sisipanPtr
	existing.KodeKlasifikasi = kodeKlasifikasi
	existing.KodeInstansi = kodeInstansi
	existing.TanggalSurat = tanggalSurat
	existing.Perihal = perihal
	existing.BidangNama = strings.TrimSpace(req.BidangNama)
	existing.PengajuPegawaiID = req.PengajuPegawaiID
	existing.PengajuNama = strings.TrimSpace(req.PengajuNama)
	existing.Keterangan = strings.TrimSpace(req.Keterangan)
	if userID > 0 {
		existing.UpdatedBy = &userID
	}
	format := func(n *entity.NomorSurat) string {
		return formatNomorSuratLengkap(n, jenis, inst)
	}
	if err := s.repo.Update(ctx, existing, format); err != nil {
		return nil, mapNomorSuratError(err)
	}
	return s.GetByID(ctx, jenis.Kode, id)
}

func (s *nomorSuratService) Delete(ctx context.Context, jenisKode string, id int64, userID int) error {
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
	if existing.Status != "draft" {
		return apperror.NewConflict("hanya nomor surat berstatus draft yang dapat dihapus")
	}
	if err := s.repo.SoftDelete(ctx, jenis.ID, id, userID); err != nil {
		return mapNomorSuratError(err)
	}
	return nil
}

func (s *nomorSuratService) Publish(ctx context.Context, jenisKode string, id int64, userID int) (*dto.NomorSuratResponse, error) {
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
	if jenis.ModePenomoran == "manual" && (existing.NomorUrut == nil || *existing.NomorUrut < 1) {
		return nil, apperror.NewBadRequest("mode manual wajib mengisi nomor urut sebelum diterbitkan")
	}
	inst, _ := s.getInstansi(ctx)
	format := func(n *entity.NomorSurat) string {
		return formatNomorSuratLengkap(n, jenis, inst)
	}
	if err := s.repo.Publish(ctx, id, jenis.ID, jenis, format, userID); err != nil {
		return nil, mapNomorSuratError(err)
	}
	return s.GetByID(ctx, jenis.Kode, id)
}

func (s *nomorSuratService) Cancel(ctx context.Context, jenisKode string, id int64, alasan string, userID int) (*dto.NomorSuratResponse, error) {
	jenis, err := s.resolveJenis(ctx, jenisKode)
	if err != nil {
		return nil, err
	}
	alasan = strings.TrimSpace(alasan)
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
	if err := s.repo.Cancel(ctx, id, jenis.ID, alasan, userID); err != nil {
		return nil, mapNomorSuratError(err)
	}
	return s.GetByID(ctx, jenis.Kode, id)
}

func (s *nomorSuratService) UploadLampiran(ctx context.Context, jenisKode string, id int64, namaAsli string, data []byte, userID int) (*dto.NomorSuratResponse, error) {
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
	if err := s.repo.UpdateLampiran(ctx, existing.ID, jenis.ID, meta.Nama, relPath, meta.MimeType, int64(len(data)), userID); err != nil {
		hapusFileLampiran(s.uploadDir, relPath)
		return nil, mapNomorSuratError(err)
	}
	if oldPath != "" && oldPath != relPath {
		hapusFileLampiran(s.uploadDir, oldPath)
	}
	return s.GetByID(ctx, jenis.Kode, id)
}

func (s *nomorSuratService) GetLampiran(ctx context.Context, jenisKode string, id int64) (*entity.NomorSurat, []byte, error) {
	jenis, err := s.resolveJenisRead(ctx, jenisKode)
	if err != nil {
		return nil, nil, err
	}
	existing, err := s.repo.FindByID(ctx, jenis.ID, id)
	if err != nil {
		return nil, nil, mapNomorSuratError(err)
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

func (s *nomorSuratService) DeleteLampiran(ctx context.Context, jenisKode string, id int64, userID int) error {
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
	if existing.LampiranPath == nil || strings.TrimSpace(*existing.LampiranPath) == "" {
		return apperror.ErrNotFound
	}
	if err := s.repo.DeleteLampiran(ctx, id, jenis.ID, userID); err != nil {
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
		tahun = time.Now().Year()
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
		JenisID: jenis.ID, Tahun: &tahun, IncludeBatal: includeBatal,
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
					bidang := strings.TrimSpace(pegawai.SatuanKerjaAlias)
					if bidang == "" {
						bidang = strings.TrimSpace(pegawai.SatuanKerjaNama)
					}
					cp.BidangNama = bidang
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
			Tahun: &tahun, IncludeBatal: includeBatal,
		})
		if err != nil {
			return nil, mapNomorSuratError(err)
		}
		return excelutil.BuildSppdExportFile(tahun, enrichSppdExportRows(ctx, s.pegawaiRepo, list))
	}
	list, err := s.repo.FindAllForExport(ctx, repository.NomorSuratFilter{
		JenisID: jenis.ID, Tahun: &tahun, IncludeBatal: includeBatal,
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
		list, err := s.suratTugasRepo.FindAllForExport(ctx, repository.SuratTugasFilter{Tahun: &tahun})
		if err != nil {
			return nil, mapNomorSuratError(err)
		}
		rows = buildSuratTugasExportRows(ctx, s.pegawaiRepo, list)
	} else {
		list, err := s.repo.FindAllForExport(ctx, repository.NomorSuratFilter{
			JenisID: jenis.ID, Tahun: &tahun, IncludeBatal: includeBatal,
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
